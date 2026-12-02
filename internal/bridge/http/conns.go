package http

import (
	"errors"
	"net"
	"sync"

	"github.com/valyala/fasthttp"
)

// connections owns the sockets left open when fasthttp's drain times out.
type connections struct {
	mu   sync.Mutex
	live map[net.Conn]struct{}
}

func (c *connections) update(conn net.Conn, state fasthttp.ConnState) {
	switch state {
	case fasthttp.StateNew:
		c.mu.Lock()
		if c.live == nil {
			c.mu.Unlock()
			conn.Close()
			return
		}
		c.live[conn] = struct{}{}
		c.mu.Unlock()
	case fasthttp.StateClosed, fasthttp.StateHijacked:
		c.mu.Lock()
		delete(c.live, conn)
		c.mu.Unlock()
	}
}

func (c *connections) close() error {
	c.mu.Lock()
	live := c.live
	c.live = nil
	c.mu.Unlock()
	var closeErr error
	for conn := range live {
		if err := conn.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
			closeErr = errors.Join(closeErr, err)
		}
	}
	return closeErr
}
