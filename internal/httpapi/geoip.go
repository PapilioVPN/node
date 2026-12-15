package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"

	"github.com/PapilioVPN/node/v2/internal/geopolicy"
)

func registerGeoIP(mux *http.ServeMux, dir string) {
	mux.HandleFunc("PUT /v1/host/geoip", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		var selection geopolicy.Selection
		if err := decoder.Decode(&selection); err != nil || decoder.Decode(new(any)) != io.EOF {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid GeoIP request body"})
			return
		}
		policies, err := geopolicy.BlockStored(r.Context(), dir, selection)
		writeGeoIP(w, policies, err)
	})
	mux.HandleFunc("GET /v1/host/geoip", func(w http.ResponseWriter, r *http.Request) {
		policies, err := geopolicy.List(r.Context(), r.URL.Query()["interface"])
		writeGeoIP(w, policies, err)
	})
	mux.HandleFunc("DELETE /v1/host/geoip", func(w http.ResponseWriter, r *http.Request) {
		policies, err := geopolicy.Clear(r.Context(), r.URL.Query()["interface"])
		writeGeoIP(w, policies, err)
	})
}

func writeGeoIP(w http.ResponseWriter, policies []geopolicy.Status, err error) {
	if err == nil {
		writeJSON(w, http.StatusOK, policies)
		return
	}
	status, message := http.StatusConflict, err.Error()
	switch {
	case errors.Is(err, geopolicy.ErrInvalidRequest):
		status = http.StatusBadRequest
	case errors.Is(err, fs.ErrNotExist):
		status, message = http.StatusNotFound, "GeoIP artifact is unavailable"
	}
	writeJSON(w, status, map[string]string{"error": message})
}
