// Package grpc exposes Xray runtime statistics over Node's gRPC API.
package grpc

import (
	online "github.com/PapilioVPN/node/internal/engines/xray/presence/services"
	"github.com/PapilioVPN/node/internal/engines/xray/stats/bridge/grpc/proto/v1"
	runtime "github.com/PapilioVPN/node/internal/engines/xray/stats/services"
	traffic "github.com/PapilioVPN/node/internal/engines/xray/usage/services"
	"google.golang.org/grpc"
)

func Register(registrar grpc.ServiceRegistrar, service *runtime.Service, trafficService *traffic.Service, onlineService *online.Service) {
	statsv1.RegisterXrayStatsServiceServer(registrar, &handlers{service: service, traffic: trafficService, online: onlineService})
}
