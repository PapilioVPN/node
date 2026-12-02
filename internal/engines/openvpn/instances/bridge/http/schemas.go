package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	accessdomain "github.com/PapilioVPN/node/internal/engines/openvpn/access/domain"
	"github.com/PapilioVPN/node/internal/engines/openvpn/instances/domain"
)

type statusResponse struct {
	ID                  string             `json:"id"`
	State               domain.State       `json:"state"`
	NodeVersion         string             `json:"node_version"`
	OpenVPNVersion      string             `json:"openvpn_version,omitempty"`
	ExecutionID         string             `json:"execution_id,omitempty"`
	AppliedConfigSHA256 string             `json:"applied_config_sha256,omitempty"`
	StartAction         domain.StartAction `json:"start_action,omitempty"`
}

type failureResponse struct {
	Message string          `json:"message"`
	Status  *statusResponse `json:"status,omitempty"`
}

type validationResponse struct {
	ID    string         `json:"id"`
	Valid bool           `json:"valid"`
	Issue *issueResponse `json:"issue,omitempty"`
}

type issueResponse struct {
	Code string `json:"code"`
	Line uint32 `json:"line,omitempty"`
}

func writeStatus(w http.ResponseWriter, result domain.Status, err error) {
	status := statusResponse(result)
	if err == nil {
		writeJSON(w, http.StatusOK, status)
		return
	}
	code, message := publicError(err)
	failure := failureResponse{Message: message}
	if status.ID != "" {
		failure.Status = &status
	}
	writeJSON(w, code, failure)
}

func writeJSON(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(body)
}

func publicError(err error) (int, string) {
	switch {
	case errors.Is(err, accessdomain.ErrRevocationDisabled):
		return http.StatusConflict, accessdomain.ErrRevocationDisabled.Error()
	case errors.Is(err, accessdomain.ErrRevocationRejected):
		return http.StatusBadRequest, accessdomain.ErrRevocationRejected.Error()
	case errors.Is(err, accessdomain.ErrRevocationUnavailable):
		return http.StatusServiceUnavailable, accessdomain.ErrRevocationUnavailable.Error()
	case errors.Is(err, domain.ErrSessionNotFound):
		return http.StatusNotFound, domain.ErrSessionNotFound.Error()
	case errors.Is(err, domain.ErrNotReady):
		return http.StatusConflict, domain.ErrNotReady.Error()
	case errors.Is(err, domain.ErrExecutionChanged):
		return http.StatusConflict, domain.ErrExecutionChanged.Error()
	case errors.Is(err, domain.ErrManagement):
		return http.StatusServiceUnavailable, domain.ErrManagement.Error()
	case errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound, domain.ErrNotFound.Error()
	case errors.Is(err, domain.ErrBusy):
		return http.StatusConflict, domain.ErrBusy.Error()
	case errors.Is(err, domain.ErrTooLarge):
		return http.StatusRequestEntityTooLarge, domain.ErrTooLarge.Error()
	case errors.Is(err, domain.ErrRejected):
		return http.StatusBadRequest, domain.ErrRejected.Error()
	case errors.Is(err, context.DeadlineExceeded):
		return http.StatusGatewayTimeout, "openvpn operation deadline exceeded"
	case errors.Is(err, context.Canceled):
		return http.StatusRequestTimeout, "openvpn operation canceled"
	case errors.Is(err, domain.ErrSourceUnavailable):
		return http.StatusServiceUnavailable, domain.ErrSourceUnavailable.Error()
	case errors.Is(err, domain.ErrCheckFailed):
		return http.StatusServiceUnavailable, domain.ErrCheckFailed.Error()
	case errors.Is(err, domain.ErrStopFailed):
		return http.StatusServiceUnavailable, domain.ErrStopFailed.Error()
	default:
		return http.StatusServiceUnavailable, domain.ErrStartFailed.Error()
	}
}
