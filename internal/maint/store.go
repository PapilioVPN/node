package maint

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/unix"
)

type Store struct{ dir string }

func Prepare(dir string) error {
	if !filepath.IsAbs(dir) {
		return errors.New("maintenance directory must be absolute")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	if err := privateDir(dir); err != nil {
		return err
	}
	for _, name := range []string{"queue", "done", "assets"} {
		if err := os.Mkdir(filepath.Join(dir, name), 0700); err != nil && !errors.Is(err, os.ErrExist) {
			return err
		}
	}
	_, err := Open(dir)
	return err
}

func Open(dir string) (*Store, error) {
	if !filepath.IsAbs(dir) {
		return nil, errors.New("maintenance directory must be absolute")
	}
	for _, name := range []string{"", "queue", "done", "assets"} {
		if err := privateDir(filepath.Join(dir, name)); err != nil {
			return nil, err
		}
	}
	return &Store{dir: dir}, nil
}

func privateDir(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	stat := info.Sys().(*syscall.Stat_t)
	if !info.IsDir() || info.Mode().Perm() != 0700 || stat.Uid != uint32(os.Geteuid()) {
		return fmt.Errorf("%s must be an owned directory with mode 0700", path)
	}
	return nil
}

func (s *Store) Get(id string) (Operation, error) {
	if !hexValue(id, 32) {
		return Operation{}, ErrInput
	}
	// Complete writes the result before deleting the active record.
	active, activeErr := s.read("queue", id)
	done, doneErr := s.read("done", id)
	if !errors.Is(doneErr, ErrMissing) {
		return done, doneErr
	}
	return active, activeErr
}

func (s *Store) Start(req Request) (Operation, error) {
	if err := req.Validate(); err != nil {
		return Operation{}, err
	}
	lock, err := s.lock("queue.lock", false)
	if err != nil {
		return Operation{}, err
	}
	defer lock.Close()
	previous, err := s.Get(req.ID)
	if err == nil {
		if previous.Request != req {
			return Operation{}, ErrConflict
		}
		return previous, nil
	}
	if !errors.Is(err, ErrMissing) {
		return Operation{}, err
	}
	active, err := os.ReadDir(filepath.Join(s.dir, "queue"))
	if err != nil {
		return Operation{}, err
	}
	if len(active) != 0 {
		return Operation{}, ErrBusy
	}
	operation := Operation{Request: req, State: Queued}
	return operation, s.write("queue", operation)
}

func (s *Store) path(state, id string) string {
	return filepath.Join(s.dir, state, id+".json")
}

func (s *Store) read(state, id string) (Operation, error) {
	data, err := os.ReadFile(s.path(state, id))
	if errors.Is(err, os.ErrNotExist) {
		return Operation{}, ErrMissing
	}
	if err != nil {
		return Operation{}, err
	}
	var op Operation
	err = json.Unmarshal(data, &op)
	return op, err
}

func (s *Store) write(state string, op Operation) error {
	file, err := os.CreateTemp(s.dir, ".op-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	err = json.NewEncoder(file).Encode(op)
	if err == nil {
		err = file.Sync()
	}
	if err = errors.Join(err, file.Close()); err != nil {
		return err
	}
	if err := os.Rename(file.Name(), s.path(state, op.Request.ID)); err != nil {
		return err
	}
	return syncDir(filepath.Join(s.dir, state))
}

func syncDir(path string) error {
	dir, err := os.Open(path)
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}

func (s *Store) lock(name string, nowait bool) (*os.File, error) {
	file, err := os.OpenFile(filepath.Join(s.dir, name), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	flags := unix.LOCK_EX
	if nowait {
		flags |= unix.LOCK_NB
	}
	if err := unix.Flock(int(file.Fd()), flags); err != nil {
		_ = file.Close()
		return nil, err
	}
	return file, nil
}
