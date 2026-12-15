package grpcapi

import (
	"context"
	"errors"
	"io/fs"

	"github.com/PapilioVPN/node/v2/internal/geopolicy"
	"github.com/PapilioVPN/node/v2/internal/grpcapi/nodev1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type geoIPService struct {
	nodev1.UnimplementedGeoIPServer
	dir string
}

func RegisterGeoIP(server *grpc.Server, dir string) {
	nodev1.RegisterGeoIPServer(server, &geoIPService{dir: dir})
}

func (s *geoIPService) Block(ctx context.Context, req *nodev1.GeoIPBlockRequest) (*nodev1.GeoIPResponse, error) {
	return geoIPResponse(geopolicy.BlockStored(ctx, s.dir, geopolicy.Selection{
		Interfaces: req.GetInterfaces(), SHA256: req.GetSha256(), Group: req.GetGroup(),
	}))
}

func (s *geoIPService) Status(ctx context.Context, req *nodev1.GeoIPInterfaces) (*nodev1.GeoIPResponse, error) {
	return geoIPResponse(geopolicy.List(ctx, req.GetInterfaces()))
}

func (s *geoIPService) Clear(ctx context.Context, req *nodev1.GeoIPInterfaces) (*nodev1.GeoIPResponse, error) {
	return geoIPResponse(geopolicy.Clear(ctx, req.GetInterfaces()))
}

func geoIPResponse(policies []geopolicy.Status, err error) (*nodev1.GeoIPResponse, error) {
	if err != nil {
		switch {
		case errors.Is(err, geopolicy.ErrInvalidRequest):
			return nil, status.Error(codes.InvalidArgument, err.Error())
		case errors.Is(err, fs.ErrNotExist):
			return nil, status.Error(codes.NotFound, "GeoIP artifact is unavailable")
		default:
			return nil, status.Error(codes.FailedPrecondition, err.Error())
		}
	}
	result := &nodev1.GeoIPResponse{}
	for _, policy := range policies {
		result.Policies = append(result.Policies, &nodev1.GeoIPPolicy{
			Interface: policy.Interface, Active: policy.Active, Group: policy.Group, Sha256: policy.SHA256,
			Ipv4Prefixes: uint32(policy.IPv4), Ipv6Prefixes: uint32(policy.IPv6),
		})
	}
	return result, nil
}
