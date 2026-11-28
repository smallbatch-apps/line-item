package outbox

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/smallbatch-apps/line-item/go/internal/record"
)

func TestFlushSendsOnlyUnsent(t *testing.T) {
	var got [][]string
	fail := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if fail {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		var body struct{ Records []record.Record }
		json.NewDecoder(r.Body).Decode(&body)
		var ids []string
		for _, rec := range body.Records {
			ids = append(ids, rec.ID)
		}
		got = append(got, ids)
	}))
	defer srv.Close()

	s := New(t.TempDir())
	ctx := context.Background()
	s.Append([]record.Record{{ID: "a"}, {ID: "b"}})
	if n, err := s.Flush(ctx, srv.URL, "tok"); err != nil || n != 2 {
		t.Fatalf("first flush = %d, %v", n, err)
	}
	s.Append([]record.Record{{ID: "c"}})
	fail = true
	if _, err := s.Flush(ctx, srv.URL, "tok"); err == nil {
		t.Fatal("server error should fail the flush")
	}
	fail = false
	if n, err := s.Flush(ctx, srv.URL, "tok"); err != nil || n != 1 {
		t.Fatalf("retry flush = %d, %v", n, err)
	}
	if len(got) != 2 || len(got[0]) != 2 || got[1][0] != "c" {
		t.Errorf("batches = %v", got)
	}
}
