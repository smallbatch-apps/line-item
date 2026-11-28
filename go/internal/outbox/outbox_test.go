package outbox

import (
	"bufio"
	"encoding/json"
	"os"
	"testing"

	"github.com/smallbatch-apps/line-item/go/internal/record"
)

func TestAppendAndState(t *testing.T) {
	s := New(t.TempDir())

	if err := s.Append([]record.Record{{ID: "a"}, {ID: "b"}}); err != nil {
		t.Fatal(err)
	}
	if err := s.Append([]record.Record{{ID: "c"}}); err != nil {
		t.Fatal(err)
	}

	f, err := os.Open(s.OutboxPath())
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var ids []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var r record.Record
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, r.ID)
	}
	if len(ids) != 3 || ids[0] != "a" || ids[2] != "c" {
		t.Fatalf("outbox ids = %v", ids)
	}

	c := map[string]int64{}
	if err := s.LoadState("s1", &c); err != nil || len(c) != 0 {
		t.Fatalf("fresh state = %v, %v", c, err)
	}
	if err := s.SaveState("s1", map[string]int64{"/t.jsonl": 42}); err != nil {
		t.Fatal(err)
	}
	if err := s.LoadState("s1", &c); err != nil || c["/t.jsonl"] != 42 {
		t.Fatalf("loaded state = %v, %v", c, err)
	}
}
