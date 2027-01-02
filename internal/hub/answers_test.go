package hub

import (
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"testing"

	"github.com/descope/virtualwebauthn"

	"github.com/chrismoussounda/control-room/internal/auth"
)

// phone keeps its cookies, as the passkey is asked for and shown in two requests.
type phone struct {
	t      *testing.T
	client *http.Client
	url    string
	rp     virtualwebauthn.RelyingParty
	device virtualwebauthn.Authenticator
	key    virtualwebauthn.Credential
}

func (p *phone) post(path, body string) (int, string) {
	p.t.Helper()
	req, err := http.NewRequestWithContext(p.t.Context(), http.MethodPost, p.url+path, strings.NewReader(body))
	if err != nil {
		p.t.Fatal(err)
	}
	// The hub is on https, so its cookies are Secure, and this test server is not.
	secure := &url.URL{Scheme: "https", Host: req.URL.Host}
	for _, cookie := range p.client.Jar.Cookies(secure) {
		req.AddCookie(cookie)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		p.t.Fatal(err)
	}
	defer resp.Body.Close() //nolint:errcheck
	p.client.Jar.SetCookies(secure, resp.Cookies())
	answer, err := io.ReadAll(resp.Body)
	if err != nil {
		p.t.Fatal(err)
	}
	return resp.StatusCode, strings.TrimSpace(string(answer))
}

func (p *phone) shows(path, body string) string {
	p.t.Helper()
	status, options := p.post(path, body)
	parsed, err := virtualwebauthn.ParseAssertionOptions(options)
	if status != http.StatusOK || err != nil {
		p.t.Fatalf("%s: %d %s, %v", path, status, options, err)
	}
	return virtualwebauthn.CreateAssertionResponse(p.rp, p.device, p.key, *parsed)
}

func newPhone(t *testing.T, f *fixture) *phone {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	p := &phone{
		t: t, client: &http.Client{Jar: jar}, url: f.url, device: virtualwebauthn.NewAuthenticator(), key: virtualwebauthn.NewCredential(virtualwebauthn.KeyTypeEC2),
		rp: virtualwebauthn.RelyingParty{Name: "Régie", ID: "hub.example", Origin: "https://hub.example"},
	}
	code, _, err := f.codes.Issue(t.Context(), auth.PurposePasskey)
	if err != nil {
		t.Fatal(err)
	}
	status, options := p.post("/api/auth/register/begin", `{"code":"`+code+`"}`)
	parsed, err := virtualwebauthn.ParseAttestationOptions(options)
	if status != http.StatusOK || err != nil {
		t.Fatalf("%d %s, %v", status, options, err)
	}
	if status, body := p.post("/api/auth/register/finish", virtualwebauthn.CreateAttestationResponse(p.rp, p.device, p.key, *parsed)); status != http.StatusNoContent {
		t.Fatalf("registration: %d %s", status, body)
	}
	p.device.AddCredential(p.key)
	return p
}

func TestOnlyThePasskeyMakesTheHubSayThatItWasShown(t *testing.T) {
	f := newFixture(t)
	desk := f.enrol("desk")
	var got []string
	agentAPI := http.NewServeMux()
	agentAPI.HandleFunc("POST /api/approvals/{id}/answer", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got = append(got, r.PathValue("id")+" "+string(body))
		writeJSON(w, http.StatusOK, map[string]string{"action": "action", "title": "Reload", "project": "shop"})
	})
	f.connect(desk, agentAPI)
	p := newPhone(t, f)
	path := "/api/machines/" + desk.MachineID + "/approvals/"

	if status, body := p.post(path+"a/answer", `{"yes":true,"word":"go","passkey":true,"seal":"s"}`); status != http.StatusOK {
		t.Fatalf("plain answer: %d %s", status, body)
	}
	if status, _ := p.post(path+"a/passkey/begin", `{"word":"go"}`); status != http.StatusBadRequest {
		t.Errorf("without what was shown: %d", status)
	}
	if status, _ := p.post(path+"b/passkey/finish", p.shows(path+"a/passkey/begin", `{"seal":"s"}`)); status != http.StatusForbidden {
		t.Errorf("for another request: %d", status)
	}
	other := "/api/machines/" + f.enrol("other").MachineID + "/approvals/"
	if status, _ := p.post(path+"a/passkey/finish", p.shows(other+"a/passkey/begin", `{"seal":"s"}`)); status != http.StatusForbidden {
		t.Errorf("for another machine: %d", status)
	}
	shown := p.shows(path+"a/passkey/begin", `{"word":"go","seal":"s","approval":"b"}`)
	if status, body := p.post(path+"a/passkey/finish", shown); status != http.StatusOK {
		t.Fatalf("with the passkey: %d %s", status, body)
	}
	if status, _ := p.post(path+"a/passkey/finish", shown); status != http.StatusBadRequest {
		t.Errorf("twice: %d", status)
	}
	want := []string{`a {"yes":true,"word":"go"}`, `a {"yes":true,"word":"go","passkey":true,"seal":"s"}`}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("the agent got %q", got)
	}
}
