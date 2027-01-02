package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"

	"github.com/chrismoussounda/control-room/internal/store"
)

const (
	loginCookie    = "regie_session"
	ceremonyCookie = "regie_ceremony"
	loginLife      = 30 * 24 * time.Hour
	ceremonyLife   = 5 * time.Minute
	// Anyone who reaches the hub can start a login ceremony; the oldest ones give way past this count.
	ceremonyLimit = 64
	bodyLimit     = 16 << 10
	// The journal names the device by its User-Agent, which the client chooses.
	deviceNameLimit = 200
)

type Config struct {
	Store *store.Store
	Codes *Codes
	Now   func() time.Time
	// URL is the address people type to reach the hub; passkeys are bound to its host.
	URL *url.URL
}

type ceremony struct {
	data     webauthn.SessionData
	register bool
	codeHash []byte
	// about is what a login already open asks the passkey for, and nothing else.
	about     string
	expiresAt time.Time
}

type Service struct {
	web    *webauthn.WebAuthn
	store  *store.Store
	codes  *Codes
	now    func() time.Time
	secure bool

	mu         sync.Mutex
	ceremonies map[string]ceremony
	onLogout   func(login []byte)
}

func New(cfg Config) (*Service, error) {
	web, err := webauthn.New(&webauthn.Config{
		RPID:          cfg.URL.Hostname(),
		RPDisplayName: "Régie",
		RPOrigins:     []string{cfg.URL.Scheme + "://" + cfg.URL.Host},
	})
	if err != nil {
		return nil, fmt.Errorf("set up passkeys for %s: %w", cfg.URL, err)
	}
	return &Service{
		web:        web,
		store:      cfg.Store,
		codes:      cfg.Codes,
		now:        cfg.Now,
		secure:     cfg.URL.Scheme == "https",
		ceremonies: map[string]ceremony{},
	}, nil
}

type owner struct {
	credentials []webauthn.Credential
}

func (owner) WebAuthnID() []byte                           { return []byte("regie-owner") }
func (owner) WebAuthnName() string                         { return "Régie" }
func (owner) WebAuthnDisplayName() string                  { return "Régie" }
func (o owner) WebAuthnCredentials() []webauthn.Credential { return o.credentials }

func (s *Service) owner(ctx context.Context) (owner, error) {
	stored, err := s.store.Passkeys(ctx)
	if err != nil {
		return owner{}, err
	}
	o := owner{credentials: make([]webauthn.Credential, 0, len(stored))}
	for _, raw := range stored {
		var credential webauthn.Credential
		if err := json.Unmarshal(raw, &credential); err != nil {
			return owner{}, fmt.Errorf("read a stored passkey: %w", err)
		}
		o.credentials = append(o.credentials, credential)
	}
	return o, nil
}

func (s *Service) Registered(ctx context.Context) (bool, error) {
	o, err := s.owner(ctx)
	return len(o.credentials) > 0, err
}

func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/auth/state", s.state)
	mux.HandleFunc("POST /api/auth/register/begin", s.beginRegistration)
	mux.HandleFunc("POST /api/auth/register/finish", s.finishRegistration)
	mux.HandleFunc("POST /api/auth/login/begin", s.beginLogin)
	mux.HandleFunc("POST /api/auth/login/finish", s.finishLogin)
	mux.HandleFunc("POST /api/auth/logout", s.logout)
	mux.Handle("POST /api/auth/codes", s.Require(http.HandlerFunc(s.issuePasskeyCode)))
}

func (s *Service) Require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		in, err := s.loggedIn(r)
		if err != nil {
			slog.ErrorContext(r.Context(), "check a login", "error", err)
			writeError(w, http.StatusInternalServerError, "could not check the login")
			return
		}
		if !in {
			writeError(w, http.StatusUnauthorized, "login required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Service) loggedIn(r *http.Request) (bool, error) {
	login := s.LoginHash(r)
	if login == nil {
		return false, nil
	}
	return s.LoginValid(r.Context(), login)
}

func (s *Service) LoginHash(r *http.Request) []byte {
	cookie, err := r.Cookie(loginCookie)
	if err != nil || cookie.Value == "" {
		return nil
	}
	return HashToken(cookie.Value)
}

func (s *Service) LoginValid(ctx context.Context, login []byte) (bool, error) {
	return s.store.LoginValid(ctx, login, s.now())
}

func (s *Service) OnLogout(closed func(login []byte)) {
	s.onLogout = closed
}

func (s *Service) Login(ctx context.Context) (*http.Cookie, error) {
	token, hash := NewToken()
	now := s.now()
	if err := s.store.AddLogin(ctx, hash, now.Add(loginLife), now); err != nil {
		return nil, err
	}
	return s.cookie(loginCookie, token, loginLife), nil
}

func (s *Service) cookie(name, value string, life time.Duration) *http.Cookie {
	// Secure follows the hub's address, which is plain http://localhost when the hub is tried on
	// its own machine; there a browser may not keep a Secure cookie.
	//nolint:gosec
	return &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		MaxAge:   int(life / time.Second),
		HttpOnly: true,
		Secure:   s.secure,
		SameSite: http.SameSiteStrictMode,
	}
}

func (s *Service) state(w http.ResponseWriter, r *http.Request) {
	registered, err := s.Registered(r.Context())
	if err != nil {
		s.fail(w, r, "read the passkeys", err)
		return
	}
	in, err := s.loggedIn(r)
	if err != nil {
		s.fail(w, r, "check a login", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"authenticated": in, "registered": registered})
}

func (s *Service) beginRegistration(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, bodyLimit)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "the body is not a registration request")
		return
	}
	codeHash := hashCode(req.Code)
	// A cancelled passkey prompt must not cost the code: the page that spent it may begin again.
	if previous, found := s.take(r); !found || !previous.register || !bytes.Equal(previous.codeHash, codeHash) {
		err := s.codes.Spend(r.Context(), PurposePasskey, req.Code)
		switch {
		case errors.Is(err, ErrBadCode):
			writeError(w, http.StatusForbidden, err.Error())
			return
		case errors.Is(err, ErrTooManyTries):
			writeError(w, http.StatusTooManyRequests, err.Error())
			return
		case err != nil:
			s.fail(w, r, "spend a passkey code", err)
			return
		}
	}
	o, err := s.owner(r.Context())
	if err != nil {
		s.fail(w, r, "read the passkeys", err)
		return
	}
	options, data, err := s.web.BeginRegistration(o,
		webauthn.WithExclusions(webauthn.Credentials(o.credentials).CredentialDescriptors()),
		webauthn.WithAuthenticatorSelection(protocol.AuthenticatorSelection{
			ResidentKey:      protocol.ResidentKeyRequirementPreferred,
			UserVerification: protocol.VerificationRequired,
		}))
	if err != nil {
		s.fail(w, r, "begin a registration", err)
		return
	}
	s.keep(w, ceremony{data: *data, register: true, codeHash: codeHash})
	writeJSON(w, http.StatusOK, options)
}

func (s *Service) finishRegistration(w http.ResponseWriter, r *http.Request) {
	pending, found := s.take(r)
	if !found || !pending.register {
		writeError(w, http.StatusBadRequest, "no registration is in progress")
		return
	}
	o, err := s.owner(r.Context())
	if err != nil {
		s.fail(w, r, "read the passkeys", err)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, bodyLimit)
	credential, err := s.web.FinishRegistration(o, pending.data, r)
	if err != nil {
		// The ceremony stays open for another try with the same code.
		s.keep(w, pending)
		writeError(w, http.StatusBadRequest, "the passkey was not accepted")
		return
	}
	stored, err := json.Marshal(credential)
	if err != nil {
		s.fail(w, r, "store a passkey", err)
		return
	}
	if err := s.store.AddPasskey(context.WithoutCancel(r.Context()), credential.ID, stored, s.now()); err != nil {
		s.fail(w, r, "store a passkey", err)
		return
	}
	s.signIn(w, r, store.KindPasskeyAdded)
}

func (s *Service) beginLogin(w http.ResponseWriter, r *http.Request) {
	s.challenge(w, r, ceremony{})
}

// Ask has the owner show their passkey again, for one thing only. The caller checks the login.
func (s *Service) Ask(w http.ResponseWriter, r *http.Request, about string) {
	s.challenge(w, r, ceremony{about: about})
}

// Confirmed gives what the passkey was asked for, once. When it was refused, the response is written.
func (s *Service) Confirmed(w http.ResponseWriter, r *http.Request) (about string, ok bool) {
	pending, found := s.take(r)
	if !found || pending.about == "" {
		writeError(w, http.StatusBadRequest, "no confirmation is in progress")
		return "", false
	}
	return pending.about, s.shown(w, r, pending, http.StatusForbidden)
}

func (s *Service) challenge(w http.ResponseWriter, r *http.Request, asked ceremony) {
	o, err := s.owner(r.Context())
	if err != nil {
		s.fail(w, r, "read the passkeys", err)
		return
	}
	if len(o.credentials) == 0 {
		writeError(w, http.StatusConflict, "no passkey is registered yet")
		return
	}
	options, data, err := s.web.BeginLogin(o, webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		s.fail(w, r, "begin a login", err)
		return
	}
	asked.data = *data
	s.keep(w, asked)
	writeJSON(w, http.StatusOK, options)
}

func (s *Service) finishLogin(w http.ResponseWriter, r *http.Request) {
	pending, found := s.take(r)
	if !found || pending.register || pending.about != "" {
		writeError(w, http.StatusBadRequest, "no login is in progress")
		return
	}
	if s.shown(w, r, pending, http.StatusUnauthorized) {
		s.signIn(w, r, store.KindLogin)
	}
}

func (s *Service) shown(w http.ResponseWriter, r *http.Request, pending ceremony, refused int) bool {
	o, err := s.owner(r.Context())
	if err != nil {
		s.fail(w, r, "read the passkeys", err)
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, bodyLimit)
	credential, err := s.web.FinishLogin(o, pending.data, r)
	if err != nil {
		writeError(w, refused, "the passkey was not accepted")
		return false
	}
	// A counter that went backwards means two devices hold this passkey; the library only flags it.
	if credential.Authenticator.CloneWarning {
		slog.WarnContext(r.Context(), "a passkey answered with an older counter and was refused")
		writeError(w, refused, "the passkey was not accepted")
		return false
	}
	if stored, err := json.Marshal(credential); err == nil {
		if err := s.store.UpdatePasskey(r.Context(), credential.ID, stored); err != nil {
			slog.ErrorContext(r.Context(), "update a passkey", "error", err)
		}
	}
	return true
}

func (s *Service) signIn(w http.ResponseWriter, r *http.Request, kind string) {
	cookie, err := s.Login(context.WithoutCancel(r.Context()))
	if err != nil {
		s.fail(w, r, "open a login", err)
		return
	}
	device := r.UserAgent()
	if len(device) > deviceNameLimit {
		device = device[:deviceNameLimit]
	}
	entry := store.Entry{At: s.now().UTC(), Kind: kind, Detail: device}
	if err := s.store.Record(context.WithoutCancel(r.Context()), entry); err != nil {
		slog.ErrorContext(r.Context(), "write the journal", "error", err)
	}
	http.SetCookie(w, cookie)
	http.SetCookie(w, s.cookie(ceremonyCookie, "", -time.Second))
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) logout(w http.ResponseWriter, r *http.Request) {
	if login := s.LoginHash(r); login != nil {
		if err := s.store.RemoveLogin(context.WithoutCancel(r.Context()), login); err != nil {
			s.fail(w, r, "close a login", err)
			return
		}
		if s.onLogout != nil {
			s.onLogout(login)
		}
	}
	http.SetCookie(w, s.cookie(loginCookie, "", -time.Second))
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) issuePasskeyCode(w http.ResponseWriter, r *http.Request) {
	code, expiresAt, err := s.codes.Issue(r.Context(), PurposePasskey)
	if err != nil {
		s.fail(w, r, "issue a passkey code", err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"code": code, "expiresAt": expiresAt})
}

func (s *Service) keep(w http.ResponseWriter, c ceremony) {
	id, _ := NewToken()
	now := s.now()
	c.expiresAt = now.Add(ceremonyLife)
	s.mu.Lock()
	var oldest string
	logins := 0
	for key, other := range s.ceremonies {
		if !other.expiresAt.After(now) {
			delete(s.ceremonies, key)
			continue
		}
		// Only logins give way: anyone can begin one, the others take a code or an open login.
		if other.register || other.about != "" {
			continue
		}
		logins++
		if oldest == "" || other.expiresAt.Before(s.ceremonies[oldest].expiresAt) {
			oldest = key
		}
	}
	if !c.register && c.about == "" && logins >= ceremonyLimit {
		delete(s.ceremonies, oldest)
	}
	s.ceremonies[id] = c
	s.mu.Unlock()
	http.SetCookie(w, s.cookie(ceremonyCookie, id, ceremonyLife))
}

// take removes the request's ceremony, so that a challenge is answered once.
func (s *Service) take(r *http.Request) (ceremony, bool) {
	cookie, err := r.Cookie(ceremonyCookie)
	if err != nil {
		return ceremony{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c, found := s.ceremonies[cookie.Value]
	delete(s.ceremonies, cookie.Value)
	if !found || !c.expiresAt.After(s.now()) {
		return ceremony{}, false
	}
	return c, true
}

func (s *Service) fail(w http.ResponseWriter, r *http.Request, action string, err error) {
	slog.ErrorContext(r.Context(), action, "error", err)
	writeError(w, http.StatusInternalServerError, "could not "+action)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
