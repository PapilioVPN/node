package http

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/PapilioVPN/node/internal/engines/xray/accounts/domain"
	membership "github.com/PapilioVPN/node/internal/engines/xray/accounts/services"
)

type streamFrame struct {
	Index       *uint32        `json:"index"`
	Last        bool           `json:"last"`
	Accounts    []accountInput `json:"accounts"`
	InboundTags []string       `json:"inbound_tags"`
}

func syncUsersChunked(service *membership.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		ctx, cancel := context.WithTimeout(r.Context(), membership.StreamTimeout)
		defer cancel()
		deadline, _ := ctx.Deadline()
		controller := http.NewResponseController(w)
		if err := controller.SetReadDeadline(deadline); err != nil {
			writeError(w, domain.ErrUnavailable)
			return
		}
		defer controller.SetReadDeadline(time.Time{})
		body := http.MaxBytesReader(w, r.Body, 2<<20)
		defer body.Close()
		scanner := bufio.NewScanner(body)
		scanner.Buffer(nil, 512<<10)
		inbound := scope(r)
		result, err := service.SyncUsersChunked(ctx, func() (domain.UsersChunk, error) {
			return readFrame(scanner, inbound)
		})
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "Xray account request is too large", http.StatusRequestEntityTooLarge)
			return
		}
		writeSync(w, result, err)
	}
}

func readFrame(scanner *bufio.Scanner, inbound domain.Scope) (domain.UsersChunk, error) {
	if !scanner.Scan() {
		err := scanner.Err()
		var tooLarge *http.MaxBytesError
		switch {
		case err == nil:
			return domain.UsersChunk{}, io.EOF
		case errors.As(err, &tooLarge):
			return domain.UsersChunk{}, err
		case errors.Is(err, os.ErrDeadlineExceeded):
			return domain.UsersChunk{}, context.DeadlineExceeded
		default:
			return domain.UsersChunk{}, domain.ErrInvalid
		}
	}
	var input streamFrame
	decoder := json.NewDecoder(bytes.NewReader(scanner.Bytes()))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil || input.Index == nil || input.Accounts == nil ||
		len(input.Accounts) > membership.MaxChunkAccounts {
		return domain.UsersChunk{}, domain.ErrInvalid
	}
	var extra json.RawMessage
	if err := decoder.Decode(&extra); err != io.EOF {
		return domain.UsersChunk{}, domain.ErrInvalid
	}
	accounts, err := decodeAccounts(input.Accounts)
	return domain.UsersChunk{Scope: inbound, InboundTags: input.InboundTags, Index: *input.Index, Last: input.Last, Accounts: accounts}, err
}
