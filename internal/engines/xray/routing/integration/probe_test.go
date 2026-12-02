package integration_test

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/PapilioVPN/node/internal/engines/xray"
	lifecycle "github.com/PapilioVPN/node/internal/engines/xray/instances/services"
	routingv1 "github.com/PapilioVPN/node/internal/engines/xray/routing/bridge/grpc/proto/v1"
	"github.com/PapilioVPN/node/internal/settings"
	"github.com/go-chi/chi/v5"
	"go.uber.org/fx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"
)

const probeConfig = `{
  "log": {"loglevel":"none"},
  "dns": {"hosts":{"resolved.route.test":"198.51.100.18"},"servers":["localhost"]},
  "outbounds":[{"protocol":"freedom","tag":"direct"},{"protocol":"blackhole","tag":"blocked"}],
  "routing":{"domainStrategy":"IPOnDemand","rules":[
    {"vlessRoute":"4321","outboundTag":"blocked"},
    {"ip":["198.51.100.0/24"],"outboundTag":"blocked"},
    {"network":"tcp","outboundTag":"direct"}
  ]}
}`

func TestRouteNativeProjection(t *testing.T) {
	executable := os.Getenv("NODE_TEST_XRAY")
	if executable == "" {
		t.Skip("set NODE_TEST_XRAY to Xray v26.11.9")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "xray.json")
	require(t, os.WriteFile(path, []byte(probeConfig), 0600))

	router := chi.NewRouter()
	server := grpc.NewServer()
	var instance *lifecycle.Service
	config := settings.Xray{ID: "primary", Executable: executable, ConfigFile: path, RuntimeDirectory: dir}
	app := fx.New(fx.NopLogger, xray.Module, fx.Supply(router, server, config), fx.Populate(&instance))
	ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
	t.Cleanup(cancel)
	require(t, app.Start(ctx))
	t.Cleanup(func() {
		stopCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		require(t, app.Stop(stopCtx))
	})
	client := routingv1.NewXrayRoutingServiceClient(connectManagement(t, server))
	_, err := instance.Start(ctx, "primary")
	require(t, err)

	post := func(body string, code int) map[string]json.RawMessage {
		t.Helper()
		raw := routingRequest(t, ctx, router, http.MethodPost, base+"/tests", body, code)
		fields := make(map[string]json.RawMessage)
		if code == http.StatusOK {
			require(t, json.Unmarshal(raw, &fields))
		}
		return fields
	}
	legacy := post(`{"network":"tcp","target_ip":"192.0.2.1"}`, http.StatusOK)
	if len(legacy) != 1 || string(legacy["outbound_tag"]) != `"direct"` {
		t.Fatalf("legacy HTTP projection = %v", legacy)
	}
	legacyRPC, err := client.TestRoute(ctx, &routingv1.XrayTestRouteRequest{Id: "primary", Network: "tcp", TargetIp: "192.0.2.1"})
	require(t, err)
	if legacyRPC.GetOutboundTag() != "direct" {
		t.Fatalf("legacy gRPC selection = %v", legacyRPC)
	}
	fields := post(`{"network":"tcp","user":"not-selected","target_domain":"resolved.route.test","field_selectors":["outbound","ip_target"]}`, http.StatusOK)
	if len(fields) != 2 || string(fields["outbound_tag"]) != `"blocked"` || string(fields["target_ips"]) != `["198.51.100.18"]` {
		t.Fatalf("native DNS-derived projection = %v", fields)
	}
	selected := &routingv1.XrayRouteFieldSelectors{Prefixes: []string{"outbound", "ip_target"}}
	got, err := client.TestRoute(ctx, &routingv1.XrayTestRouteRequest{
		Id: "primary", Network: "tcp", User: "not-selected", TargetDomain: "resolved.route.test", FieldSelectors: selected,
	})
	require(t, err)
	if !proto.Equal(got, &routingv1.XrayRouteSelection{OutboundTag: "blocked", TargetIps: []string{"198.51.100.18"}}) {
		t.Fatalf("gRPC native DNS-derived projection = %v", got)
	}

	allInput := &routingv1.XrayTestRouteRequest{
		Id: "primary", Network: "tcp", SourceIps: []string{"::ffff:192.0.2.3", "::ffff:192.0.2.3"}, SourcePort: 65535,
		TargetIps: []string{"192.0.2.1"}, TargetPort: 443, LocalIps: []string{"2001:db8::4"}, LocalPort: 123,
		InboundTag: " in ", Protocol: "tls", User: " alice ", Attributes: map[string]string{"key": "value"},
		VlessRoute: 4321, FieldSelectors: &routingv1.XrayRouteFieldSelectors{}, PublishResult: true,
	}
	const allBody = `{"network":"tcp","source_ips":["::ffff:192.0.2.3","::ffff:192.0.2.3"],"source_port":65535,
	"target_ips":["192.0.2.1"],"target_port":443,"local_ips":["2001:db8::4"],"local_port":123,
	"inbound_tag":" in ","protocol":"tls","user":" alice ","attributes":{"key":"value"},
	"vless_route":4321,"field_selectors":[],"publish_result":true}`
	want := &routingv1.XrayRouteSelection{
		OutboundTag: "blocked", InboundTag: allInput.InboundTag, Network: allInput.Network, Protocol: allInput.Protocol,
		User: allInput.User, Attributes: allInput.Attributes, SourceIps: allInput.SourceIps, SourcePort: allInput.SourcePort,
		TargetIps: allInput.TargetIps, TargetPort: allInput.TargetPort, LocalIps: allInput.LocalIps, LocalPort: allInput.LocalPort,
	}
	got, err = client.TestRoute(ctx, allInput)
	require(t, err)
	if !proto.Equal(got, want) {
		t.Fatalf("gRPC explicit all = %v, want %v", got, want)
	}
	raw := routingRequest(t, ctx, router, http.MethodPost, base+"/tests", allBody, http.StatusOK)
	got = new(routingv1.XrayRouteSelection)
	require(t, json.Unmarshal(raw, got))
	if !proto.Equal(got, want) || strings.Contains(string(raw), "vless_route") {
		t.Fatalf("HTTP explicit all = %s, want native projection %v", raw, want)
	}

	// Prefixes are forwarded verbatim. An empty prefix matches all fields,
	// and a selector which matches nothing does not cause a fallback.
	for _, tc := range []struct {
		prefixes []string
		full     bool
	}{
		{[]string{"", "unrecognized"}, true},
		{[]string{"OUTBOUND", "unrecognized"}, false},
	} {
		allInput.FieldSelectors.Prefixes = tc.prefixes
		allInput.PublishResult = false
		expected := new(routingv1.XrayRouteSelection)
		if tc.full {
			expected = want
		}
		got, err := client.TestRoute(ctx, allInput)
		require(t, err)
		if !proto.Equal(got, expected) {
			t.Fatalf("gRPC prefixes %q = %v, want %v", tc.prefixes, got, expected)
		}
		httpInput := strings.Replace(allBody, `"field_selectors":[]`, `"field_selectors":["`+strings.Join(tc.prefixes, `","`)+`"]`, 1)
		raw := routingRequest(t, ctx, router, http.MethodPost, base+"/tests", httpInput, http.StatusOK)
		got = new(routingv1.XrayRouteSelection)
		require(t, json.Unmarshal(raw, got))
		if !proto.Equal(got, expected) {
			t.Fatalf("HTTP prefixes %q = %s, want %v", tc.prefixes, raw, expected)
		}
	}

	for _, bad := range []string{
		`{"target_ip":"192.0.2.1","target_ips":["192.0.2.2"]}`,
		`{"source_ips":["fe80::1%eth0"]}`,
		`{"vless_route":65536}`,
		`{"local_port":65536}`,
	} {
		post(bad, http.StatusBadRequest)
	}
	for _, bad := range []*routingv1.XrayTestRouteRequest{
		{TargetIp: "192.0.2.1", TargetIps: []string{"192.0.2.2"}},
		{LocalIps: []string{"fe80::1%eth0"}},
		{SourcePort: 65536},
		{SourceIps: slices.Repeat([]string{"192.0.2.1"}, 65)},
		{FieldSelectors: &routingv1.XrayRouteFieldSelectors{Prefixes: slices.Repeat([]string{"user"}, 33)}},
	} {
		bad.Id = "primary"
		if _, err := client.TestRoute(ctx, bad); status.Code(err) != codes.InvalidArgument {
			t.Fatalf("invalid gRPC probe = %v", err)
		}
	}

	// Successful publish_result probes do not enable a subscription on stock Xray.
	native, err := instance.NativeConnection("primary")
	require(t, err)
	stream, err := native.NewStream(ctx, &grpc.StreamDesc{ServerStreams: true}, "/xray.app.router.command.RoutingService/SubscribeRoutingStats")
	require(t, err)
	require(t, stream.SendMsg(&emptypb.Empty{}))
	require(t, stream.CloseSend())
	if err := stream.RecvMsg(&emptypb.Empty{}); status.Code(err) != codes.Unknown ||
		!strings.Contains(status.Convert(err).Message(), "Routing statistics not enabled") {
		t.Fatalf("stock Xray subscription = %v", err)
	}
}
