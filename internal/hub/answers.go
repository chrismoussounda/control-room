package hub

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/chrismoussounda/control-room/internal/store"
)

// confirmation is what the passkey is asked for: one answer, to one request as it was shown.
type confirmation struct {
	Machine  string `json:"machine"`
	Approval string `json:"approval"`
	Word     string `json:"word"`
	Seal     string `json:"seal"`
}

type approvalAnswer struct {
	Yes     *bool  `json:"yes"`
	Word    string `json:"word"`
	Passkey bool   `json:"passkey,omitempty"`
	Seal    string `json:"seal,omitempty"`
}

func (h *Hub) answerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/machines/{machine}/approvals/{approval}/answer", func(w http.ResponseWriter, r *http.Request) {
		var asked struct {
			Yes  *bool  `json:"yes"`
			Word string `json:"word"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, relayRequestLimit)).Decode(&asked); err != nil {
			writeError(w, http.StatusBadRequest, "the body is not an answer")
			return
		}
		// Only the hub may say that the passkey was shown: what a page says of it is left out.
		h.answer(w, r, approvalAnswer{Yes: asked.Yes, Word: asked.Word})
	})
	mux.HandleFunc("POST /api/machines/{machine}/approvals/{approval}/passkey/begin", func(w http.ResponseWriter, r *http.Request) {
		asked := confirmation{}
		err := json.NewDecoder(http.MaxBytesReader(w, r.Body, relayRequestLimit)).Decode(&asked)
		if err != nil || asked.Seal == "" {
			writeError(w, http.StatusBadRequest, "the body does not say what the yes is for")
			return
		}
		asked.Machine, asked.Approval = r.PathValue("machine"), r.PathValue("approval")
		about, err := json.Marshal(asked)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not ask for the passkey")
			return
		}
		h.auth.Ask(w, r, string(about))
	})
	mux.HandleFunc("POST /api/machines/{machine}/approvals/{approval}/passkey/finish", func(w http.ResponseWriter, r *http.Request) {
		about, ok := h.auth.Confirmed(w, r)
		if !ok {
			return
		}
		var shown confirmation
		if err := json.Unmarshal([]byte(about), &shown); err != nil || shown.Machine != r.PathValue("machine") || shown.Approval != r.PathValue("approval") {
			writeError(w, http.StatusForbidden, "the passkey was shown for another request")
			return
		}
		yes := true
		h.answer(w, r, approvalAnswer{Yes: &yes, Word: shown.Word, Passkey: true, Seal: shown.Seal})
	})
}

func (h *Hub) answer(w http.ResponseWriter, r *http.Request, given approvalAnswer) {
	body, err := json.Marshal(given)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not relay the answer")
		return
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	status, asked, answer := h.relay(w, r, "/api/approvals/"+url.PathEscape(r.PathValue("approval"))+"/answer")
	if status == http.StatusOK {
		kind, detail := answered(asked, answer)
		h.record(r, kind, r.PathValue("machine"), detail)
	}
}

func answered(asked, answer []byte) (kind, detail string) {
	var given struct {
		Yes bool `json:"yes"`
	}
	var request struct {
		Action  string `json:"action"`
		Title   string `json:"title"`
		Project string `json:"project"`
		Branch  string `json:"branch"`
		Commit  string `json:"commit"`
	}
	_ = json.Unmarshal(asked, &given)
	_ = json.Unmarshal(answer, &request)
	kind = store.KindApprovalNo
	if given.Yes {
		kind = store.KindApprovalYes
	}
	if request.Commit == "" {
		return kind, fmt.Sprintf("%s: %s in %s", request.Action, request.Title, request.Project)
	}
	return kind, fmt.Sprintf("%s %s at %.10s in %s", request.Action, request.Branch, request.Commit, request.Project)
}
