package http

import (
	"context"
	"errors"
	"io"
	stdhttp "net/http"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
)

func TestDrainHTTP(t *testing.T) {
	for _, tt := range []struct {
		name    string
		timeout time.Duration
		force   bool
	}{
		{"completed", time.Second, false},
		{"forced", 150 * time.Millisecond, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			listener := localListener(t)
			ctx, cancel := context.WithCancel(t.Context())
			started, draining, release := make(chan struct{}), make(chan struct{}), make(chan struct{})
			handlerDone := make(chan struct{})
			finish := sync.OnceFunc(func() { close(release) })
			app := newApp(nil)
			app.Get("/work", func(c fiber.Ctx) error {
				close(started)
				defer close(handlerDone)
				<-release
				return c.SendString("done")
			})
			app.Hooks().OnPreShutdown(func() error { close(draining); return nil })
			served := make(chan struct{})
			var serveErr error
			go func() {
				defer close(served)
				serveErr = serve(ctx, listener, app, tt.timeout, nil)
			}()
			defer func() {
				finish()
				cancel()
				select {
				case <-served:
				case <-time.After(3 * time.Second):
					t.Error("HTTP server did not stop")
				}
				select {
				case <-started:
					select {
					case <-handlerDone:
					case <-time.After(time.Second):
						t.Error("test handler did not exit")
					}
				default:
				}
			}()

			transport := &stdhttp.Transport{}
			defer transport.CloseIdleConnections()
			client := &stdhttp.Client{Timeout: 3 * time.Second, Transport: transport}
			type outcome struct {
				status int
				body   string
				err    error
			}
			result := make(chan outcome, 1)
			go func() {
				response, err := client.Get("http://" + listener.Addr().String() + "/work")
				if err != nil {
					result <- outcome{err: err}
					return
				}
				defer response.Body.Close()
				body, err := io.ReadAll(response.Body)
				result <- outcome{status: response.StatusCode, body: string(body), err: err}
			}()
			select {
			case <-started:
			case <-time.After(2 * time.Second):
				t.Fatal("HTTP request did not start")
			}
			cancel()
			select {
			case <-draining:
			case <-time.After(2 * time.Second):
				t.Fatal("HTTP drain did not start")
			}
			if !tt.force {
				finish()
			}
			select {
			case <-served:
			case <-time.After(2 * time.Second):
				t.Fatal("HTTP drain did not finish")
			}
			select {
			case got := <-result:
				if tt.force {
					if !errors.Is(serveErr, context.DeadlineExceeded) || !errors.Is(got.err, io.EOF) {
						t.Errorf("forced drain: server = %v, client = %+v, want deadline and closed connection", serveErr, got)
					}
				} else if serveErr != nil || got.err != nil || got.status != 200 || got.body != "done" {
					t.Errorf("completed drain: server = %v, client = %+v", serveErr, got)
				}
			case <-time.After(time.Second):
				t.Fatal("HTTP connection was not closed at the end of the drain")
			}
		})
	}
}
