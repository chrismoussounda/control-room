// The agent opens the connection, so that a machine never listens for the hub.
package relay

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/hashicorp/yamux"
)

func config() *yamux.Config {
	cfg := yamux.DefaultConfig()
	cfg.LogOutput = io.Discard
	return cfg
}

func Serve(ctx context.Context, conn net.Conn, handler http.Handler) error {
	session, err := yamux.Server(conn, config())
	if err != nil {
		return fmt.Errorf("start the relay session: %w", err)
	}
	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return ctx },
	}
	stop := context.AfterFunc(ctx, func() { _ = srv.Close() })
	defer stop()
	err = srv.Serve(session)
	_ = srv.Close()
	if ctx.Err() != nil || errors.Is(err, http.ErrServerClosed) || session.IsClosed() {
		return nil
	}
	return fmt.Errorf("serve the relay session: %w", err)
}

// yamux only closes its own half and leaves the read waiting for the other end, which may never answer.
type linkConn struct{ net.Conn }

func (c linkConn) Close() error {
	_ = c.SetDeadline(time.Now())
	return c.Conn.Close()
}

type Link struct {
	session *yamux.Session
	client  *http.Client
}

func NewLink(conn net.Conn) (*Link, error) {
	session, err := yamux.Client(conn, config())
	if err != nil {
		return nil, fmt.Errorf("start the relay session: %w", err)
	}
	transport := &http.Transport{
		DialContext: func(context.Context, string, string) (net.Conn, error) {
			conn, err := session.Open()
			if err != nil {
				return nil, err
			}
			return linkConn{conn}, nil
		},
		MaxIdleConns:    4,
		IdleConnTimeout: time.Minute,
	}
	return &Link{session: session, client: &http.Client{Transport: transport}}, nil
}

func (l *Link) Client() *http.Client {
	return l.client
}

func (l *Link) Done() <-chan struct{} {
	return l.session.CloseChan()
}

func (l *Link) Close() error {
	l.client.CloseIdleConnections()
	return l.session.Close()
}
