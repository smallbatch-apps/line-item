package outbox

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/smallbatch-apps/line-item/go/internal/record"
)

type Store struct {
	dir string
}

func New(dir string) *Store {
	return &Store{dir: dir}
}

func (s *Store) OutboxPath() string {
	return filepath.Join(s.dir, "outbox.jsonl")
}

// Append writes each record as one line in a single write call, so
// concurrent hooks appending with O_APPEND never interleave records.
func (s *Store) Append(recs []record.Record) error {
	if len(recs) == 0 {
		return nil
	}
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(s.OutboxPath(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	for _, r := range recs {
		line, err := json.Marshal(r)
		if err != nil {
			return err
		}
		if _, err := f.Write(append(line, '\n')); err != nil {
			return err
		}
	}
	return nil
}

// Capture state is stored per session so parallel sessions never write the
// same file. Its shape belongs to the agent adapter.
func (s *Store) statePath(sessionID string) string {
	return filepath.Join(s.dir, "state", sessionID+".json")
}

func (s *Store) LoadState(sessionID string, v any) error {
	data, err := os.ReadFile(s.statePath(sessionID))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

func (s *Store) SaveState(sessionID string, v any) error {
	path := s.statePath(sessionID)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
