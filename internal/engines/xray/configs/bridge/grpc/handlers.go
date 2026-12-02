package grpc

import (
	"context"

	"github.com/PapilioVPN/node/internal/engines/xray/configs/bridge/grpc/proto/v1"
	"github.com/PapilioVPN/node/internal/engines/xray/configs/domain"
	validation "github.com/PapilioVPN/node/internal/engines/xray/configs/services"
)

type handlers struct {
	configsv1.UnimplementedXrayConfigsServiceServer
	service *validation.Service
}

func (h *handlers) ValidateConfig(ctx context.Context, request *configsv1.ValidateXrayConfigRequest) (*configsv1.XrayConfigValidation, error) {
	return response(h.service.Validate(ctx, domain.Request{ID: request.GetId(), ConfigJSON: request.GetConfigJson()}))
}
