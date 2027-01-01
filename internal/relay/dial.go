package relay

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/coder/websocket"
)

const (
	firstRetry = time.Second
	lastRetry  = 30 * time.Second
	// A link that held this long was a working one: the next drop starts again from the first retry.
	settled = time.Minute
)

var ErrRejected = errors.New("the hub does not know this machine")

func Accept(ctx context.Context, w http.ResponseWriter, r *http.Request) (net.Conn, error) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return nil, err
	}
	return stream(ctx, conn), nil
}

func stream(ctx context.Context, conn *websocket.Conn) net.Conn {
	// The session frames its own data; the WebSocket message limit would cut large ones.
	conn.SetReadLimit(-1)
	return websocket.NetConn(ctx, conn, websocket.MessageBinary)
}

type Agent struct {
	URL     string
	Token   string
	Handler http.Handler
	Linked  func(up bool)
	Failed  func(err error, retry time.Duration)
	wait    func(context.Context, time.Duration) error
}

func (a Agent) Run(ctx context.Context) error {
	wait := a.wait
	if wait == nil {
		wait = sleep
	}
	retry := firstRetry
	for {
		started := time.Now()
		err := a.once(ctx)
		if ctx.Err() != nil {
			return nil
		}
		if errors.Is(err, ErrRejected) {
			return err
		}
		if time.Since(started) >= settled {
			retry = firstRetry
		}
		if err != nil && a.Failed != nil {
			a.Failed(err, retry)
		}
		if wait(ctx, retry) != nil {
			return nil
		}
		retry = min(retry*2, lastRetry)
	}
}

func (a Agent) once(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	//nolint:bodyclose // websocket.Dial closes the response body itself
	conn, resp, err := websocket.Dial(ctx, a.URL, &websocket.DialOptions{
		HTTPHeader: http.Header{"Authorization": {"Bearer " + a.Token}},
	})
	if err != nil {
		if resp != nil && resp.StatusCode == http.StatusUnauthorized {
			return ErrRejected
		}
		return fmt.Errorf("reach the hub: %w", err)
	}
	defer conn.CloseNow() //nolint:errcheck
	if a.Linked != nil {
		a.Linked(true)
		defer a.Linked(false)
	}
	return Serve(ctx, stream(ctx, conn), a.Handler)
}

func sleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
