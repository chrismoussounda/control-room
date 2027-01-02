package server

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chrismoussounda/control-room/internal/limits"
)

func TestUsageEndpoint(t *testing.T) {
	for _, tt := range []struct {
		err    error
		status int
		want   string
	}{
		{nil, http.StatusOK, `"limits":{"fiveHour":{"used":12`},
		{limits.ErrNoUse, http.StatusNotFound, "has not told"},
		{errors.New("C:/private failed"), http.StatusInternalServerError, "could not read"},
	} {
		deps := Deps{
			Usage: func(string) (limits.SessionUse, error) {
				return limits.SessionUse{Profile: "claude-2", Tokens: 9}, tt.err
			},
			Limits: func(profile string) (limits.Limits, error) {
				if profile != "claude-2" {
					t.Errorf("asked for %q", profile)
				}
				return limits.Limits{FiveHour: &limits.Window{Used: 12}}, nil
			},
		}
		rec := httptest.NewRecorder()
		API(deps).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/sessions/abc/usage", nil))
		if rec.Code != tt.status || !strings.Contains(rec.Body.String(), tt.want) {
			t.Errorf("%v: status %d, body %s", tt.err, rec.Code, rec.Body)
		}
	}
}
