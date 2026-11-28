package outbox

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/smallbatch-apps/line-item/go/internal/capture"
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

// Cursors are stored per session so parallel sessions never write the same file.
func (s *Store) cursorPath(sessionID string) string {
	return filepath.Join(s.dir, "cursors", sessionID+".json")
}

func (s *Store) LoadCursors(sessionID string) (capture.Cursors, error) {
	c := capture.Cursors{}
	data, err := os.ReadFile(s.cursorPath(sessionID))
	if os.IsNotExist(err) {
		return c, nil
	}
	if err != nil {
		return nil, err
	}
	return c, json.Unmarshal(data, &c)
}

func (s *Store) SaveCursors(sessionID string, c capture.Cursors) error {
	path := s.cursorPath(sessionID)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.Marshal(c)
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
