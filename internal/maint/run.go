package maint

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/PapilioVPN/node/v2/internal/xraymaint"
)

func (s *Store) Run(ctx context.Context, engineDir string, log io.Writer) error {
	return s.run(ctx, log, func(ctx context.Context, request Request) (Result, error) {
		ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
		defer cancel()
		if request.Kind == Node {
			version, err := s.upgrade(ctx, request, log)
			return Result{NodeVersion: version, SHA256: map[string]string{"bundle": request.Bundle}}, err
		}
		result, err := xraymaint.Update(ctx, filepath.Join(engineDir, "papiliovpn-xray-node"), xraymaint.UpdateRequest{
			GeoIP: s.file(request.GeoIP), GeoSite: s.file(request.GeoSite), Core: s.file(request.Binary),
		}, log)
		if errors.Is(err, xraymaint.ErrRollback) {
			err = errors.Join(ErrRollback, err)
		}
		return Result{NodeVersion: result.NodeVersion, CoreVersion: result.CoreVersion, SHA256: result.SHA256}, err
	})
}

func (s *Store) file(digest string) xraymaint.File {
	if digest == "" {
		return xraymaint.File{}
	}
	return xraymaint.File{Path: filepath.Join(s.dir, "assets", digest), SHA256: digest}
}

func (s *Store) run(ctx context.Context, log io.Writer, apply func(context.Context, Request) (Result, error)) error {
	runner, err := s.lock("run.lock", true)
	if err != nil {
		return err
	}
	defer runner.Close()
	entries, err := os.ReadDir(filepath.Join(s.dir, "queue"))
	if err != nil || len(entries) == 0 {
		return err
	}
	if len(entries) != 1 {
		return errors.New("maintenance queue contains multiple active operations")
	}
	id, ok := strings.CutSuffix(entries[0].Name(), ".json")
	if !ok || !hexValue(id, 32) {
		return errors.New("invalid maintenance queue entry")
	}
	if _, err := s.read("done", id); err == nil {
		return s.remove(id)
	} else if !errors.Is(err, ErrMissing) {
		return err
	}
	op, err := s.read("queue", id)
	if err != nil {
		return err
	}
	if op.Request.ID != id || op.Request.Validate() != nil {
		return ErrInput
	}
	switch op.State {
	case Running:
		op.State, op.Error = Interrupted, "outcome_unknown"
	case Queued:
		op.State = Running
		if err := s.write("queue", op); err != nil {
			return err
		}
		result, applyErr := apply(ctx, op.Request)
		if applyErr == nil {
			op.State, op.Result = Succeeded, &result
		} else {
			fmt.Fprintln(log, applyErr)
			op.State, op.Error = Failed, "apply_failed"
			if errors.Is(applyErr, ErrRollback) {
				op.State, op.Error = Interrupted, "rollback_failed"
			} else if ctx.Err() != nil {
				op.State, op.Error = Interrupted, "outcome_unknown"
			}
		}
	default:
		return errors.New("unknown maintenance queue state")
	}
	if err := s.write("done", op); err != nil {
		return err
	}
	return s.remove(id)
}

func (s *Store) remove(id string) error {
	if err := os.Remove(s.path("queue", id)); err != nil {
		return err
	}
	return syncDir(filepath.Join(s.dir, "queue"))
}
