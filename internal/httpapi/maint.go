package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"github.com/PapilioVPN/node/v2/internal/maint"
)

func registerMaint(mux *http.ServeMux, store *maint.Store) {
	if store == nil {
		return
	}
	mux.HandleFunc("POST /v1/maintenance", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		var request maint.Request
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&request); err != nil || decoder.Decode(new(any)) != io.EOF {
			maintReply(w, maint.Operation{}, maint.ErrInput)
			return
		}
		op, err := store.Start(request)
		maintReply(w, op, err)
	})
	mux.HandleFunc("GET /v1/maintenance/{id}", func(w http.ResponseWriter, r *http.Request) {
		op, err := store.Get(r.PathValue("id"))
		maintReply(w, op, err)
	})
}

func maintReply(w http.ResponseWriter, op maint.Operation, err error) {
	if err == nil {
		writeJSON(w, http.StatusOK, op)
		return
	}
	code, message := http.StatusInternalServerError, "maintenance record unavailable"
	switch {
	case errors.Is(err, maint.ErrInput):
		code, message = http.StatusBadRequest, err.Error()
	case errors.Is(err, maint.ErrMissing):
		code, message = http.StatusNotFound, err.Error()
	case errors.Is(err, maint.ErrConflict):
		code, message = http.StatusConflict, err.Error()
	case errors.Is(err, maint.ErrBusy):
		code, message = http.StatusTooManyRequests, err.Error()
	default:
		log.Printf("maintenance record: %v", err)
	}
	writeJSON(w, code, map[string]string{"error": message})
}
