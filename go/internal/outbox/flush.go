package outbox

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const batchSize = 1000

func (s *Store) sentPath() string {
	return filepath.Join(s.dir, "sent.offset")
}

// Flush sends every record after the sent offset to the server, in batches,
// advancing the offset after each accepted batch. A failure leaves the rest
// for the next flush; re-sending is harmless because the server upserts.
func (s *Store) Flush(ctx context.Context, baseURL, token string) (int, error) {
	offset := s.sentOffset()
	f, err := os.Open(s.OutboxPath())
	if os.IsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	defer f.Close()
	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return 0, err
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return 0, err
	}
	data = data[:bytes.LastIndexByte(data, '\n')+1]

	client := &http.Client{Timeout: 30 * time.Second}
	sent := 0
	for len(data) > 0 {
		end, n := 0, 0
		for end < len(data) && n < batchSize {
			end += bytes.IndexByte(data[end:], '\n') + 1
			n++
		}
		if err := post(ctx, client, baseURL, token, data[:end]); err != nil {
			return sent, err
		}
		offset += int64(end)
		if err := s.saveSentOffset(offset); err != nil {
			return sent, err
		}
		data = data[end:]
		sent += n
	}
	return sent, nil
}

func post(ctx context.Context, c *http.Client, baseURL, token string, lines []byte) error {
	body := append([]byte(`{"records":[`), bytes.ReplaceAll(bytes.TrimSuffix(lines, []byte{'\n'}), []byte{'\n'}, []byte{','})...)
	body = append(body, "]}"...)
	req, err := http.NewRequestWithContext(ctx, "POST", strings.TrimSuffix(baseURL, "/")+"/v1/records", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("server returned %s: %s", resp.Status, bytes.TrimSpace(msg))
	}
	return nil
}

func (s *Store) sentOffset() int64 {
	data, err := os.ReadFile(s.sentPath())
	if err != nil {
		return 0
	}
	n, _ := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
	return n
}

func (s *Store) saveSentOffset(n int64) error {
	tmp := s.sentPath() + ".tmp"
	if err := os.WriteFile(tmp, []byte(strconv.FormatInt(n, 10)), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.sentPath())
}

// Pending counts records not yet accepted by the server, and returns when the
// last batch was (zero if never).
func (s *Store) Pending() (int, time.Time, error) {
	var last time.Time
	if info, err := os.Stat(s.sentPath()); err == nil {
		last = info.ModTime()
	}
	f, err := os.Open(s.OutboxPath())
	if os.IsNotExist(err) {
		return 0, last, nil
	}
	if err != nil {
		return 0, last, err
	}
	defer f.Close()
	if _, err := f.Seek(s.sentOffset(), io.SeekStart); err != nil {
		return 0, last, err
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return 0, last, err
	}
	return bytes.Count(data, []byte{'\n'}), last, nil
}
