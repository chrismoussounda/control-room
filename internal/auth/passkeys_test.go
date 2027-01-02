package auth

import (
	"context"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/descope/virtualwebauthn"

	"github.com/chrismoussounda/control-room/internal/store"
)

type browser struct {
	t      *testing.T
	client *http.Client
	url    string
	rp     virtualwebauthn.RelyingParty
	device virtualwebauthn.Authenticator
	key    virtualwebauthn.Credential
}

type site struct {
	t       *testing.T
	db      *store.Store
	service *Service
	codes   *Codes
	clock   *clock
	url     string
}

func newSite(t *testing.T) *site {
	t.Helper()
	db, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "hub.db"))
	if err != nil {
		t.Fatal(err)
	}
	c := &clock{at: time.Now()}
	codes := NewCodes(db, c.now)
	service, err := New(Config{Store: db, Codes: codes, Now: c.now, URL: &url.URL{Scheme: "http", Host: "localhost"}})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	service.Routes(mux)
	mux.Handle("GET /private", service.Require(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "in")
	})))
	mux.Handle("POST /ask", service.Require(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { service.Ask(w, r, "this") })))
	mux.HandleFunc("POST /confirm", func(w http.ResponseWriter, r *http.Request) {
		if about, ok := service.Confirmed(w, r); ok {
			_, _ = io.WriteString(w, about)
		}
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(func() {
		srv.Close()
		_ = db.Close()
	})
	return &site{t: t, db: db, service: service, codes: codes, clock: c, url: srv.URL}
}

func (s *site) browser() *browser {
	jar, err := cookiejar.New(nil)
	if err != nil {
		s.t.Fatal(err)
	}
	return &browser{
		t:      s.t,
		client: &http.Client{Jar: jar},
		url:    s.url,
		rp:     virtualwebauthn.RelyingParty{Name: "Régie", ID: "localhost", Origin: "http://localhost"},
		device: virtualwebauthn.NewAuthenticator(),
		key:    virtualwebauthn.NewCredential(virtualwebauthn.KeyTypeEC2),
	}
}

func (s *site) passkeyCode() string {
	s.t.Helper()
	code, _, err := s.codes.Issue(context.Background(), PurposePasskey)
	if err != nil {
		s.t.Fatal(err)
	}
	return code
}

func (b *browser) send(method, path, body string) (int, string) {
	b.t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), method, b.url+path, strings.NewReader(body))
	if err != nil {
		b.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := b.client.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	defer resp.Body.Close() //nolint:errcheck
	answer, err := io.ReadAll(resp.Body)
	if err != nil {
		b.t.Fatal(err)
	}
	return resp.StatusCode, strings.TrimSpace(string(answer))
}

func (b *browser) register(code string) int {
	b.t.Helper()
	status, options := b.send(http.MethodPost, "/api/auth/register/begin", `{"code":"`+code+`"}`)
	if status != http.StatusOK {
		return status
	}
	parsed, err := virtualwebauthn.ParseAttestationOptions(options)
	if err != nil {
		b.t.Fatalf("registration options %s: %v", options, err)
	}
	response := virtualwebauthn.CreateAttestationResponse(b.rp, b.device, b.key, *parsed)
	status, _ = b.send(http.MethodPost, "/api/auth/register/finish", response)
	if status == http.StatusNoContent {
		b.device.AddCredential(b.key)
	}
	return status
}

func (b *browser) signIn() int {
	b.t.Helper()
	status, options := b.send(http.MethodPost, "/api/auth/login/begin", "")
	if status != http.StatusOK {
		return status
	}
	parsed, err := virtualwebauthn.ParseAssertionOptions(options)
	if err != nil {
		b.t.Fatalf("login options %s: %v", options, err)
	}
	response := virtualwebauthn.CreateAssertionResponse(b.rp, b.device, b.key, *parsed)
	status, _ = b.send(http.MethodPost, "/api/auth/login/finish", response)
	return status
}

func (b *browser) state() string {
	b.t.Helper()
	_, body := b.send(http.MethodGet, "/api/auth/state", "")
	return body
}

func (b *browser) forgetLogin() {
	jar, _ := cookiejar.New(nil)
	b.client.Jar = jar
}

func TestRegisterThenSignIn(t *testing.T) {
	s := newSite(t)
	b := s.browser()
	if got := b.state(); got != `{"authenticated":false,"registered":false}` {
		t.Fatalf("state at first = %s", got)
	}
	if status := b.signIn(); status != http.StatusConflict {
		t.Fatalf("sign-in with no passkey registered = %d", status)
	}
	if status := b.register("AAAA-AAAA"); status != http.StatusForbidden {
		t.Fatalf("registration with a wrong code = %d", status)
	}
	if status := b.register(s.passkeyCode()); status != http.StatusNoContent {
		t.Fatalf("registration = %d", status)
	}
	if got := b.state(); got != `{"authenticated":true,"registered":true}` {
		t.Fatalf("state after registration = %s", got)
	}
	if status, body := b.send(http.MethodGet, "/private", ""); status != http.StatusOK || body != "in" {
		t.Fatalf("private route = %d %s", status, body)
	}

	if status, _ := b.send(http.MethodPost, "/api/auth/logout", ""); status != http.StatusNoContent {
		t.Fatalf("logout = %d", status)
	}
	if status, _ := b.send(http.MethodGet, "/private", ""); status != http.StatusUnauthorized {
		t.Fatalf("private route after logout = %d", status)
	}
	if status := b.signIn(); status != http.StatusNoContent {
		t.Fatalf("sign-in = %d", status)
	}
	if status, _ := b.send(http.MethodGet, "/private", ""); status != http.StatusOK {
		t.Fatalf("private route after sign-in = %d", status)
	}
}

func TestStrangerPasskeyIsRefused(t *testing.T) {
	s := newSite(t)
	if status := s.browser().register(s.passkeyCode()); status != http.StatusNoContent {
		t.Fatalf("registration = %d", status)
	}
	stranger := s.browser()
	if status := stranger.signIn(); status != http.StatusUnauthorized {
		t.Fatalf("sign-in with an unknown passkey = %d", status)
	}
	if got := stranger.state(); got != `{"authenticated":false,"registered":true}` {
		t.Fatalf("state of the stranger = %s", got)
	}
}

func TestCodeSurvivesACancelledPromptOnTheSamePage(t *testing.T) {
	s := newSite(t)
	b := s.browser()
	code := s.passkeyCode()
	if status, _ := b.send(http.MethodPost, "/api/auth/register/begin", `{"code":"`+code+`"}`); status != http.StatusOK {
		t.Fatalf("first begin = %d", status)
	}
	if status := s.browser().register(code); status != http.StatusForbidden {
		t.Fatalf("the same code from another browser = %d", status)
	}
	if status := b.register(code); status != http.StatusNoContent {
		t.Fatalf("second try on the page that spent the code = %d", status)
	}
}

func TestSecondDeviceNeedsACodeFromASignedInOne(t *testing.T) {
	s := newSite(t)
	first := s.browser()
	if status := first.register(s.passkeyCode()); status != http.StatusNoContent {
		t.Fatalf("registration = %d", status)
	}
	phone := s.browser()
	if status, _ := phone.send(http.MethodPost, "/api/auth/codes", ""); status != http.StatusUnauthorized {
		t.Fatalf("a code asked by a stranger = %d", status)
	}
	status, body := first.send(http.MethodPost, "/api/auth/codes", "")
	if status != http.StatusCreated {
		t.Fatalf("code = %d %s", status, body)
	}
	code := body[strings.Index(body, `"code":"`)+8:][:9]
	if status := phone.register(code); status != http.StatusNoContent {
		t.Fatalf("registration of the second device = %d", status)
	}
	phone.forgetLogin()
	if status := phone.signIn(); status != http.StatusNoContent {
		t.Fatalf("sign-in of the second device = %d", status)
	}
	first.forgetLogin()
	if status := first.signIn(); status != http.StatusNoContent {
		t.Fatalf("sign-in of the first device afterwards = %d", status)
	}
}

func TestLoginExpires(t *testing.T) {
	s := newSite(t)
	b := s.browser()
	if status := b.register(s.passkeyCode()); status != http.StatusNoContent {
		t.Fatalf("registration = %d", status)
	}
	s.clock.at = s.clock.at.Add(30 * 24 * time.Hour)
	if status, _ := b.send(http.MethodGet, "/private", ""); status != http.StatusUnauthorized {
		t.Fatalf("private route after 30 days = %d", status)
	}
}

func TestChallengeIsAnsweredOnce(t *testing.T) {
	s := newSite(t)
	b := s.browser()
	if status := b.register(s.passkeyCode()); status != http.StatusNoContent {
		t.Fatalf("registration = %d", status)
	}
	_, options := b.send(http.MethodPost, "/api/auth/login/begin", "")
	parsed, err := virtualwebauthn.ParseAssertionOptions(options)
	if err != nil {
		t.Fatal(err)
	}
	response := virtualwebauthn.CreateAssertionResponse(b.rp, b.device, b.key, *parsed)
	site, err := url.Parse(b.url)
	if err != nil {
		t.Fatal(err)
	}
	ceremony := b.client.Jar.Cookies(site)
	if status, _ := b.send(http.MethodPost, "/api/auth/login/finish", response); status != http.StatusNoContent {
		t.Fatalf("first answer = %d", status)
	}
	b.client.Jar.SetCookies(site, ceremony)
	if status, _ := b.send(http.MethodPost, "/api/auth/login/finish", response); status != http.StatusBadRequest {
		t.Fatalf("the same answer again = %d", status)
	}
}

func TestJournalNamesEachSignIn(t *testing.T) {
	s := newSite(t)
	b := s.browser()
	if status := b.register(s.passkeyCode()); status != http.StatusNoContent {
		t.Fatalf("registration = %d", status)
	}
	if status := b.signIn(); status != http.StatusNoContent {
		t.Fatalf("sign-in = %d", status)
	}
	if status := s.browser().signIn(); status != http.StatusUnauthorized {
		t.Fatalf("sign-in of a stranger = %d", status)
	}
	entries, err := s.db.Journal(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].Kind != store.KindLogin || entries[1].Kind != store.KindPasskeyAdded {
		t.Fatalf("journal = %+v", entries)
	}
}

func TestClonedPasskeyIsRefused(t *testing.T) {
	s := newSite(t)
	b := s.browser()
	if status := b.register(s.passkeyCode()); status != http.StatusNoContent {
		t.Fatalf("registration = %d", status)
	}
	b.key.Counter = 10
	if status := b.signIn(); status != http.StatusNoContent {
		t.Fatalf("sign-in with a counter that moved on = %d", status)
	}
	b.forgetLogin()
	b.key.Counter = 4
	if status := b.signIn(); status != http.StatusUnauthorized {
		t.Fatalf("sign-in with an older counter = %d", status)
	}
	if got := b.state(); got != `{"authenticated":false,"registered":true}` {
		t.Fatalf("state after the refusal = %s", got)
	}
	b.key.Counter = 11
	if status := b.signIn(); status != http.StatusNoContent {
		t.Fatalf("sign-in of the real passkey afterwards = %d", status)
	}
}

func TestSignInsBegunByStrangersDoNotPushOutARegistration(t *testing.T) {
	s := newSite(t)
	if status := s.browser().register(s.passkeyCode()); status != http.StatusNoContent {
		t.Fatalf("registration = %d", status)
	}
	phone := s.browser()
	code := s.passkeyCode()
	status, options := phone.send(http.MethodPost, "/api/auth/register/begin", `{"code":"`+code+`"}`)
	if status != http.StatusOK {
		t.Fatalf("begin = %d %s", status, options)
	}
	for range ceremonyLimit + 1 {
		if status, _ := s.browser().send(http.MethodPost, "/api/auth/login/begin", ""); status != http.StatusOK {
			t.Fatalf("a stranger's sign-in begun = %d", status)
		}
	}
	parsed, err := virtualwebauthn.ParseAttestationOptions(options)
	if err != nil {
		t.Fatal(err)
	}
	response := virtualwebauthn.CreateAttestationResponse(phone.rp, phone.device, phone.key, *parsed)
	if status, body := phone.send(http.MethodPost, "/api/auth/register/finish", response); status != http.StatusNoContent {
		t.Fatalf("the registration afterwards = %d %s", status, body)
	}
}

func TestJournalNamesAPasskeyWhoseOwnerHungUp(t *testing.T) {
	s := newSite(t)
	gone, leave := context.WithCancel(context.Background())
	leave()
	s.service.signIn(httptest.NewRecorder(), httptest.NewRequestWithContext(gone, http.MethodPost, "/", nil), store.KindPasskeyAdded)

	entries, err := s.db.Journal(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Kind != store.KindPasskeyAdded {
		t.Fatalf("journal = %+v", entries)
	}
}

func (b *browser) assertion(path string) string {
	b.t.Helper()
	status, options := b.send(http.MethodPost, path, "")
	if status != http.StatusOK {
		b.t.Fatalf("%s = %d %s", path, status, options)
	}
	parsed, err := virtualwebauthn.ParseAssertionOptions(options)
	if err != nil {
		b.t.Fatal(err)
	}
	return virtualwebauthn.CreateAssertionResponse(b.rp, b.device, b.key, *parsed)
}

func TestAConfirmationIsGivenOnceAndForItsOwnPurpose(t *testing.T) {
	s := newSite(t)
	b := s.browser()
	if status := b.register(s.passkeyCode()); status != http.StatusNoContent {
		t.Fatalf("registration = %d", status)
	}
	shown := b.assertion("/ask")
	if status, body := b.send(http.MethodPost, "/confirm", shown); status != http.StatusOK || body != "this" {
		t.Fatalf("confirmation = %d %s", status, body)
	}
	if status, _ := b.send(http.MethodPost, "/confirm", shown); status != http.StatusBadRequest {
		t.Errorf("the same one again = %d", status)
	}
	if status, _ := b.send(http.MethodPost, "/confirm", b.assertion("/api/auth/login/begin")); status != http.StatusBadRequest {
		t.Errorf("with a login = %d", status)
	}
	if status, _ := b.send(http.MethodPost, "/api/auth/login/finish", b.assertion("/ask")); status != http.StatusBadRequest {
		t.Errorf("a login with a confirmation = %d", status)
	}

	old := b.assertion("/ask")
	b.assertion("/ask")
	if status, _ := b.send(http.MethodPost, "/confirm", old); status != http.StatusForbidden {
		t.Errorf("the answer to another challenge = %d", status)
	}
	late := b.assertion("/ask")
	s.clock.at = s.clock.at.Add(ceremonyLife + time.Second)
	if status, _ := b.send(http.MethodPost, "/confirm", late); status != http.StatusBadRequest {
		t.Errorf("too late = %d", status)
	}
	b.device.Options.UserNotVerified = true
	if status, _ := b.send(http.MethodPost, "/confirm", b.assertion("/ask")); status != http.StatusForbidden {
		t.Errorf("without the lock of the device = %d", status)
	}
	b.forgetLogin()
	if status, _ := b.send(http.MethodPost, "/ask", ""); status != http.StatusUnauthorized {
		t.Errorf("without a login = %d", status)
	}
}

func TestLoginsDoNotPushAConfirmationOut(t *testing.T) {
	s := newSite(t)
	b := s.browser()
	if status := b.register(s.passkeyCode()); status != http.StatusNoContent {
		t.Fatalf("registration = %d", status)
	}
	shown := b.assertion("/ask")
	for range ceremonyLimit + 1 {
		s.browser().send(http.MethodPost, "/api/auth/login/begin", "")
	}
	if status, _ := b.send(http.MethodPost, "/confirm", shown); status != http.StatusOK {
		t.Errorf("confirmation = %d", status)
	}
}
