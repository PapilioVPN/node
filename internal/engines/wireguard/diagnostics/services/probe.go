package services

import (
	"context"
	"errors"
	"net"
	"net/http"
	"syscall"
	"time"

	"github.com/PapilioVPN/node/internal/engines/wireguard/diagnostics/domain"
	interfacesdomain "github.com/PapilioVPN/node/internal/engines/wireguard/interfaces/domain"
	"golang.org/x/sys/unix"
)

type Probe struct {
	target string
	ready  func(context.Context, string) error
	client *http.Client
	slots  chan struct{}
}

func NewProbe(target, device string, timeout time.Duration) *Probe {
	service := &Probe{target: target, slots: make(chan struct{}, 4)}
	if target == "" {
		return service
	}
	dialer := net.Dialer{Control: func(_, _ string, conn syscall.RawConn) error {
		var bindErr error
		err := conn.Control(func(fd uintptr) { bindErr = unix.BindToDevice(int(fd), device) })
		return errors.Join(err, bindErr)
	}}
	service.client = &http.Client{
		Timeout:       timeout,
		Transport:     &http.Transport{DialContext: dialer.DialContext, DisableKeepAlives: true, MaxResponseHeaderBytes: 32 << 10},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return service
}

func (service *Probe) Bind(ready func(context.Context, string) error) {
	service.ready = ready
}

func (service *Probe) Run(ctx context.Context, name string) (domain.ProbeResult, error) {
	if service.client == nil || service.ready == nil {
		return domain.ProbeResult{}, interfacesdomain.ErrUnavailable
	}
	select {
	case service.slots <- struct{}{}:
		defer func() { <-service.slots }()
	default:
		return domain.ProbeResult{}, interfacesdomain.ErrBusy
	}
	if err := service.ready(ctx, name); err != nil {
		return domain.ProbeResult{}, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodHead, service.target, nil)
	if err != nil {
		return domain.ProbeResult{}, interfacesdomain.ErrUnavailable
	}
	start := time.Now()
	reply, err := service.client.Do(request)
	result := domain.ProbeResult{ElapsedNanoseconds: uint64(time.Since(start)), ObservedAt: time.Now().UTC()}
	if err != nil {
		if ctx.Err() != nil {
			return domain.ProbeResult{}, ctx.Err()
		}
		return result, nil
	}
	_ = reply.Body.Close()
	result.Reachable, result.HTTPStatus = true, reply.StatusCode
	return result, nil
}
