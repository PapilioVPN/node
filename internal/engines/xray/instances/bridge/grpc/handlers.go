package grpc

import (
	"context"

	accountsgrpc "github.com/PapilioVPN/node/internal/engines/xray/accounts/bridge/grpc"
	accountsdomain "github.com/PapilioVPN/node/internal/engines/xray/accounts/domain"
	membership "github.com/PapilioVPN/node/internal/engines/xray/accounts/services"
	"github.com/PapilioVPN/node/internal/engines/xray/instances/bridge/grpc/proto/v1"
	"github.com/PapilioVPN/node/internal/engines/xray/instances/domain"
	lifecycle "github.com/PapilioVPN/node/internal/engines/xray/instances/services"
)

type handlers struct {
	instancesv1.UnimplementedXrayInstancesServiceServer
	service *lifecycle.Service
}

func (h *handlers) GetStatus(_ context.Context, req *instancesv1.XrayInstanceRequest) (*instancesv1.XrayInstanceStatus, error) {
	return response(h.service.GetStatus(req.GetId()))
}

func (h *handlers) Start(ctx context.Context, req *instancesv1.XrayInstanceRequest) (*instancesv1.XrayInstanceStatus, error) {
	groups := req.GetInitialUsers()
	if len(groups) > lifecycle.MaxInitialInbounds {
		return h.invalidStart(req.GetId())
	}
	var users []domain.InboundUsers
	var total int
	for _, group := range groups {
		total += len(group.GetAccounts())
		if total > membership.MaxSyncAccounts {
			return h.invalidStart(req.GetId())
		}
		accounts := make([]accountsdomain.AccountInput, len(group.GetAccounts()))
		for i, account := range group.GetAccounts() {
			input := accountsdomain.AccountInput{Email: account.GetEmail()}
			if credential := account.GetCredential(); credential != nil {
				if account.GetUuid() != "" {
					return h.invalidStart(req.GetId())
				}
				var err error
				input.Credential, err = accountsgrpc.DecodeCredential(credential)
				if err != nil {
					return h.invalidStart(req.GetId())
				}
			} else {
				input.UUID = new(account.GetUuid())
			}
			accounts[i] = input
		}
		users = append(users, domain.InboundUsers{InboundTag: group.GetInboundTag(), Accounts: accounts})
	}
	input := domain.StartRequest{ID: req.GetId(), ConfigJSON: req.GetConfigJson(),
		InitialUsers: users, ExcludedInbounds: req.GetExcludeInbounds()}
	if req != nil {
		input.KeepAliveSeconds = req.KeepAliveSeconds
	}
	return response(h.service.StartWith(ctx, input))
}

func (h *handlers) invalidStart(id string) (*instancesv1.XrayInstanceStatus, error) {
	observed, err := h.service.GetStatus(id)
	if err != nil {
		return response(observed, err)
	}
	return response(observed, domain.ErrInvalidStart)
}

func (h *handlers) Stop(ctx context.Context, req *instancesv1.XrayInstanceRequest) (*instancesv1.XrayInstanceStatus, error) {
	return response(h.service.Stop(ctx, req.GetId()))
}
