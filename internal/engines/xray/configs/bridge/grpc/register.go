// Package grpc exposes Xray config validation over Node's gRPC API.
package grpc

import (
	"github.com/PapilioVPN/node/internal/engines/xray/configs/bridge/grpc/proto/v1"
	validation "github.com/PapilioVPN/node/internal/engines/xray/configs/services"
	"google.golang.org/grpc"
)

func Register(registrar grpc.ServiceRegistrar, service *validation.Service) {
	configsv1.RegisterXrayConfigsServiceServer(registrar, &handlers{service: service})
}
