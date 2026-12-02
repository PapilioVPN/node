package http

import (
	"encoding/base64"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"net/http"

	lifecycle "github.com/PapilioVPN/node/internal/engines/wireguard/interfaces/services"
	"github.com/PapilioVPN/node/internal/engines/wireguard/peers/domain"
	"github.com/go-chi/chi/v5"
)

func registerPeerDelta(router chi.Router, path string, managed *lifecycle.Service) {
	router.Patch(path+"/chunks", peerDeltaChunks(managed))
	router.Put(path+"/{key}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		key, err := peerKey(r)
		if err != nil {
			writeError(w, err)
			return
		}
		var body *struct {
			PresharedKey []byte   `json:"preshared_key"`
			AllowedIPs   []string `json:"allowed_ips"`
		}
		if err := readPeerBody(w, r, &body); err != nil {
			writeError(w, err)
			return
		}
		if body == nil {
			writeError(w, domain.ErrInvalid)
			return
		}
		result, err := managed.UpsertPeer(r.Context(), interfaceName(r), domain.Input{
			PublicKey: key, PresharedKey: body.PresharedKey, AllowedIPs: body.AllowedIPs,
		})
		writePeerDelta(w, result, err)
	})
	router.Delete(path+"/{key}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		key, err := peerKey(r)
		if err == nil {
			err = managed.RemovePeer(r.Context(), interfaceName(r), key)
		}
		if err != nil {
			writeError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	router.Patch(path, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		var input domain.DeltaInput
		if err := readPeerBody(w, r, &input); err != nil {
			writeError(w, err)
			return
		}
		result, err := managed.ApplyPeerDelta(r.Context(), interfaceName(r), input)
		writePeerDelta(w, result, err)
	})
}

func peerKey(r *http.Request) ([]byte, error) {
	value := chi.URLParam(r, "key")
	if len(value) != base64.RawURLEncoding.EncodedLen(32) {
		return nil, domain.ErrInvalid
	}
	key, err := base64.RawURLEncoding.Strict().DecodeString(value)
	if err != nil {
		return nil, domain.ErrInvalid
	}
	return key, nil
}

func readPeerBody(w http.ResponseWriter, r *http.Request, out any) error {
	source, err := readConfig(w, r)
	if err != nil {
		return err
	}
	if err := jsonv2.Unmarshal(source, out, json.DefaultOptionsV1(), jsonv2.RejectUnknownMembers(true)); err != nil {
		return domain.ErrInvalid
	}
	return nil
}

func writePeerDelta(w http.ResponseWriter, result domain.Result, err error) {
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}
