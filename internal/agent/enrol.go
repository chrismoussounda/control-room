package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const enrolAnswerLimit = 4 << 10

// Enrol trades a one-time code for this machine's token.
func Enrol(ctx context.Context, client *http.Client, hub, code, name string) (Config, error) {
	endpoint, err := hubURL(hub, "/api/agents/enrol", map[string]string{"http": "http", "https": "https"})
	if err != nil {
		return Config{}, err
	}
	body, err := json.Marshal(map[string]string{"code": code, "name": name})
	if err != nil {
		return Config{}, fmt.Errorf("enrol: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return Config{}, fmt.Errorf("enrol: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return Config{}, fmt.Errorf("reach the hub: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck
	answer, err := io.ReadAll(io.LimitReader(resp.Body, enrolAnswerLimit))
	if err != nil {
		return Config{}, fmt.Errorf("read the hub's answer: %w", err)
	}
	if resp.StatusCode != http.StatusCreated {
		var refusal struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(answer, &refusal) == nil && refusal.Error != "" {
			return Config{}, fmt.Errorf("the hub refused: %s", refusal.Error)
		}
		return Config{}, fmt.Errorf("the hub answered %s", resp.Status)
	}
	var enrolled struct {
		ID    string `json:"id"`
		Token string `json:"token"`
	}
	if err := json.Unmarshal(answer, &enrolled); err != nil || enrolled.Token == "" {
		return Config{}, fmt.Errorf("the hub's answer is not an enrolment")
	}
	return Config{Hub: strings.TrimRight(hub, "/"), MachineID: enrolled.ID, Token: enrolled.Token}, nil
}
