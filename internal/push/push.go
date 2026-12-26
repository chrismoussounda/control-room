// Package push sends notifications to the devices that asked for them, through the push service of
// each device's browser.
package push

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"sync"
	"time"
	"unicode/utf8"

	webpush "github.com/SherClockHolmes/webpush-go"

	"github.com/chrismoussounda/control-room/internal/store"
)

const (
	keysSetting = "vapid_keys"
	// The push services want a contact; the hub's address or its owner's would tell them who runs it.
	contact   = "regie@example.com"
	keptFor   = time.Hour
	sendLimit = 15 * time.Second
	// Messages are padded to this size; Firefox for Android does not take the full 4096 bytes.
	recordSize = 3000
	// JSON may write one byte as six: even so, both fit in a record with the path and the tag.
	titleLimit = 120
	bodyLimit  = 280
)

// Message is what the service worker of the page shows.
type Message struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	// Path is the page a tap opens.
	Path string `json:"path"`
	// Tag makes a newer notification replace the one shown with the same tag.
	Tag string `json:"tag"`
}

type Sender struct {
	store  *store.Store
	client *http.Client
	now    func() time.Time
	keys   keys
}

type keys struct {
	Private string `json:"private"`
	Public  string `json:"public"`
}

// New makes the hub's own keys on first use: a device's subscription is bound to them.
func New(ctx context.Context, db *store.Store, client *http.Client, now func() time.Time) (*Sender, error) {
	private, public, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		return nil, fmt.Errorf("make the push keys: %w", err)
	}
	offered, err := json.Marshal(keys{Private: private, Public: public})
	if err != nil {
		return nil, fmt.Errorf("make the push keys: %w", err)
	}
	kept, err := db.Setting(ctx, keysSetting, string(offered))
	if err != nil {
		return nil, err
	}
	s := &Sender{store: db, client: client, now: now}
	if err := json.Unmarshal([]byte(kept), &s.keys); err != nil {
		return nil, fmt.Errorf("read the push keys: %w", err)
	}
	return s, nil
}

func (s *Sender) PublicKey() string { return s.keys.Public }

// Send returns once every device's push service has answered or given up.
func (s *Sender) Send(ctx context.Context, message Message) {
	subscriptions, err := s.store.Subscriptions(ctx, s.now())
	if err != nil {
		slog.ErrorContext(ctx, "send a notification", "error", err)
		return
	}
	message.Title, message.Body = shorten(message.Title, titleLimit), shorten(message.Body, bodyLimit)
	body, err := json.Marshal(message)
	if err != nil {
		slog.ErrorContext(ctx, "send a notification", "error", err)
		return
	}
	var sending sync.WaitGroup
	for _, subscription := range subscriptions {
		sending.Go(func() {
			if err := s.sendTo(ctx, subscription, body); err != nil {
				slog.ErrorContext(ctx, "send a notification", "error", err)
			}
		})
	}
	sending.Wait()
}

func shorten(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	const mark = "…"
	end := limit - len(mark)
	for end > 0 && !utf8.RuneStart(text[end]) {
		end--
	}
	return text[:end] + mark
}

func (s *Sender) sendTo(ctx context.Context, to store.Subscription, body []byte) error {
	ctx, cancel := context.WithTimeout(ctx, sendLimit)
	defer cancel()
	// The library pads the message in place, and the other devices are sent the same one.
	response, err := webpush.SendNotificationWithContext(ctx, slices.Clone(body),
		&webpush.Subscription{Endpoint: to.Endpoint, Keys: webpush.Keys{P256dh: to.P256dh, Auth: to.Auth}},
		&webpush.Options{
			HTTPClient: s.client, Subscriber: contact, TTL: int(keptFor.Seconds()), RecordSize: recordSize, Urgency: webpush.UrgencyHigh,
			VAPIDPublicKey: s.keys.Public, VAPIDPrivateKey: s.keys.Private,
		})
	if err != nil {
		return err
	}
	defer response.Body.Close() //nolint:errcheck
	switch {
	case response.StatusCode == http.StatusNotFound, response.StatusCode == http.StatusGone:
		return s.store.RemoveSubscription(ctx, to.Endpoint)
	case response.StatusCode >= http.StatusBadRequest:
		reason, _ := io.ReadAll(io.LimitReader(response.Body, 512))
		return fmt.Errorf("the push service answered %s: %s", response.Status, reason)
	}
	return nil
}
