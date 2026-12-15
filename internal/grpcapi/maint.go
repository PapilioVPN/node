package grpcapi

import (
	"context"
	"errors"
	"log"

	"github.com/PapilioVPN/node/v2/internal/grpcapi/nodev1"
	"github.com/PapilioVPN/node/v2/internal/maint"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type maintenance struct {
	nodev1.UnimplementedMaintenanceServer
	store *maint.Store
}

func RegisterMaint(server *grpc.Server, store *maint.Store) {
	if store != nil {
		nodev1.RegisterMaintenanceServer(server, maintenance{store: store})
	}
}

var kinds = map[nodev1.MaintKind]maint.Kind{
	nodev1.MaintKind_MAINT_KIND_GEODATA: maint.Geodata,
	nodev1.MaintKind_MAINT_KIND_XRAY:    maint.Xray,
	nodev1.MaintKind_MAINT_KIND_NODE:    maint.Node,
}

var states = map[maint.State]nodev1.MaintState{
	maint.Queued:      nodev1.MaintState_MAINT_STATE_QUEUED,
	maint.Running:     nodev1.MaintState_MAINT_STATE_RUNNING,
	maint.Succeeded:   nodev1.MaintState_MAINT_STATE_SUCCEEDED,
	maint.Failed:      nodev1.MaintState_MAINT_STATE_FAILED,
	maint.Interrupted: nodev1.MaintState_MAINT_STATE_INTERRUPTED,
}

func (s maintenance) Start(_ context.Context, req *nodev1.MaintRequest) (*nodev1.MaintOperation, error) {
	op, err := s.store.Start(maint.Request{
		ID: req.GetId(), Kind: kinds[req.GetKind()], GeoIP: req.GetGeoip(), GeoSite: req.GetGeosite(),
		Binary: req.GetBinary(), Bundle: req.GetBundle(), Version: req.GetVersion(),
	})
	return encodeMaint(op, err)
}

func (s maintenance) Get(_ context.Context, req *nodev1.MaintID) (*nodev1.MaintOperation, error) {
	op, err := s.store.Get(req.GetId())
	return encodeMaint(op, err)
}

func encodeMaint(op maint.Operation, err error) (*nodev1.MaintOperation, error) {
	switch {
	case errors.Is(err, maint.ErrInput):
		return nil, status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, maint.ErrConflict):
		return nil, status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, maint.ErrBusy):
		return nil, status.Error(codes.ResourceExhausted, err.Error())
	case errors.Is(err, maint.ErrMissing):
		return nil, status.Error(codes.NotFound, err.Error())
	case err != nil:
		log.Printf("maintenance record: %v", err)
		return nil, status.Error(codes.Internal, "maintenance record unavailable")
	}
	req := &nodev1.MaintRequest{
		Id: op.Request.ID, Geoip: op.Request.GeoIP, Geosite: op.Request.GeoSite, Binary: op.Request.Binary,
		Bundle: op.Request.Bundle, Version: op.Request.Version,
	}
	for wire, kind := range kinds {
		if op.Request.Kind == kind {
			req.Kind = wire
			break
		}
	}
	reply := &nodev1.MaintOperation{Request: req, State: states[op.State], Error: op.Error}
	if op.Result != nil {
		reply.Result = &nodev1.MaintResult{
			NodeVersion: op.Result.NodeVersion, CoreVersion: op.Result.CoreVersion, Sha256: op.Result.SHA256,
		}
	}
	return reply, nil
}
