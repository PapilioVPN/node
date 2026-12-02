package grpc

//go:generate protoc -I . --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative proto/v1/configs.proto

import (
	"context"
	"errors"

	"github.com/PapilioVPN/node/internal/engines/xray/configs/bridge/grpc/proto/v1"
	"github.com/PapilioVPN/node/internal/engines/xray/configs/domain"
	"github.com/PapilioVPN/node/internal/engines/xray/configs/runconfig"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func response(result domain.Result, err error) (*configsv1.XrayConfigValidation, error) {
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			return nil, status.Error(codes.NotFound, domain.ErrNotFound.Error())
		case errors.Is(err, domain.ErrBusy):
			return nil, status.Error(codes.Aborted, domain.ErrBusy.Error())
		case errors.Is(err, runconfig.ErrSourceTooLarge):
			return nil, status.Error(codes.ResourceExhausted, runconfig.ErrSourceTooLarge.Error())
		case errors.Is(err, context.Canceled):
			return nil, status.Error(codes.Canceled, "xray validation canceled")
		case errors.Is(err, context.DeadlineExceeded):
			return nil, status.Error(codes.DeadlineExceeded, "xray validation deadline exceeded")
		default:
			return nil, status.Error(codes.Unavailable, domain.ErrFailed.Error())
		}
	}

	data := &configsv1.XrayConfigValidation{Id: result.ID, Valid: result.Issue == nil}
	if issue := result.Issue; issue != nil {
		code := configsv1.XrayConfigIssueCode_XRAY_CONFIG_ISSUE_CODE_CONFIG_REJECTED
		if issue.Code == domain.DecodeError {
			code = configsv1.XrayConfigIssueCode_XRAY_CONFIG_ISSUE_CODE_CONFIG_DECODE_ERROR
		}
		data.Issue = &configsv1.XrayConfigValidationIssue{Code: code, Line: issue.Line, Column: issue.Column}
	}
	return data, nil
}
