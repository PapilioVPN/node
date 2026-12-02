package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/PapilioVPN/node/internal/engines/xray/configs/domain"
	"github.com/PapilioVPN/node/internal/engines/xray/configs/runconfig"
)

type validationIssue struct {
	Code   domain.IssueCode `json:"code"`
	Line   uint32           `json:"line,omitempty"`
	Column uint32           `json:"column,omitempty"`
}

func writeResult(w http.ResponseWriter, result domain.Result, err error) {
	if err != nil {
		message, code := domain.ErrFailed.Error(), http.StatusServiceUnavailable
		switch {
		case errors.Is(err, domain.ErrNotFound):
			message, code = domain.ErrNotFound.Error(), http.StatusNotFound
		case errors.Is(err, domain.ErrBusy):
			message, code = domain.ErrBusy.Error(), http.StatusConflict
		case errors.Is(err, runconfig.ErrSourceTooLarge):
			message, code = runconfig.ErrSourceTooLarge.Error(), http.StatusRequestEntityTooLarge
		case errors.Is(err, context.Canceled):
			message, code = "xray validation canceled", http.StatusRequestTimeout
		case errors.Is(err, context.DeadlineExceeded):
			message, code = "xray validation deadline exceeded", http.StatusGatewayTimeout
		}
		http.Error(w, message, code)
		return
	}

	data := struct {
		ID    string           `json:"id"`
		Valid bool             `json:"valid"`
		Issue *validationIssue `json:"issue,omitempty"`
	}{ID: result.ID, Valid: result.Issue == nil}
	if issue := result.Issue; issue != nil {
		data.Issue = &validationIssue{Code: issue.Code, Line: issue.Line, Column: issue.Column}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(data)
}
