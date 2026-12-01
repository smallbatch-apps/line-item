package claudecode

import (
	"bytes"
	"encoding/json"
	"io"
	"os"

	"github.com/smallbatch-apps/line-item/go/internal/classify"
	"github.com/smallbatch-apps/line-item/go/internal/record"
)

type source struct {
	main         bool
	subagentID   string
	subagentType string
	skill        string
}

type scanner struct {
	src      source
	resolve  Resolve
	mode     string
	input    record.Category
	skill    string
	toolCats map[string]record.Category
	skillIDs map[string]string
	pending  map[string]*inference
	order    []string
	ledger   *ledger
}

type inference struct {
	rec    record.Record
	input  record.Category
	output record.Category
}

func newScanner(src source, resolve Resolve, l *ledger) *scanner {
	return &scanner{
		src:      src,
		ledger:   l,
		resolve:  resolve,
		input:    record.Development,
		toolCats: map[string]record.Category{},
		skillIDs: map[string]string{},
		pending:  map[string]*inference{},
	}
}

// scanFile reads complete lines from offset onwards and returns the records
// found plus the offset just past the last complete line. A partially
// written final line is left for the next run.
func scanFile(path string, offset int64, sc *scanner) ([]record.Record, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, offset, err
	}
	defer f.Close()

	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return nil, offset, err
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, offset, err
	}
	end := bytes.LastIndexByte(data, '\n') + 1
	for _, line := range bytes.Split(data[:end], []byte{'\n'}) {
		if len(line) == 0 {
			continue
		}
		var r row
		if json.Unmarshal(line, &r) != nil {
			continue
		}
		sc.row(r)
	}
	return sc.records(), offset + int64(end), nil
}

func (s *scanner) row(r row) {
	switch r.Type {
	case "user":
		s.user(r)
	case "assistant":
		s.assistant(r)
	}
}

func (s *scanner) user(r row) {
	if r.PermissionMode != "" {
		s.mode = r.PermissionMode
		s.skill = ""
		s.input = record.Development
		return
	}
	var m userMessage
	if json.Unmarshal(r.Message, &m) != nil {
		return
	}
	var blocks []block
	if json.Unmarshal(m.Content, &blocks) != nil {
		return
	}
	var cat record.Category
	for _, b := range blocks {
		if b.Type != "tool_result" {
			continue
		}
		cat = classify.Stronger(cat, s.toolCats[b.ToolUseID])
		if name, ok := s.skillIDs[b.ToolUseID]; ok {
			var meta toolResultMeta
			json.Unmarshal(r.ToolUseResult, &meta)
			if meta.Status != "forked" {
				s.skill = name
			}
		}
	}
	if cat != "" {
		s.input = cat
	}
}

func (s *scanner) assistant(r row) {
	var m assistantMessage
	if json.Unmarshal(r.Message, &m) != nil || m.ID == "" || m.Model == "<synthetic>" {
		return
	}
	inf, ok := s.pending[m.ID]
	if !ok {
		inf = &inference{input: s.input, rec: record.Record{
			ID:           m.ID,
			SessionID:    r.SessionID,
			Agent:        Name,
			SubagentID:   s.src.subagentID,
			SubagentType: s.src.subagentType,
			Skill:        s.src.skill,
		}}
		if s.src.main {
			inf.rec.Skill = s.skill
		}
		s.pending[m.ID] = inf
		s.order = append(s.order, m.ID)
	}

	for _, b := range m.Content {
		if b.Type != "tool_use" {
			continue
		}
		cat := classify.Tool(b.Name)
		switch b.Name {
		case "Bash":
			var in struct {
				Command string `json:"command"`
			}
			json.Unmarshal(b.Input, &in)
			cat = classify.Command(in.Command)
		case "Skill":
			var in struct {
				Skill string `json:"skill"`
			}
			json.Unmarshal(b.Input, &in)
			s.skillIDs[b.ID] = in.Skill
		}
		s.toolCats[b.ID] = cat
		inf.output = classify.Stronger(inf.output, cat)
	}

	inf.rec.Model = m.Model
	inf.rec.Speed = m.Usage.Speed
	inf.rec.InferenceGeo = m.Usage.InferenceGeo
	inf.rec.Effort = r.Effort
	inf.rec.Timestamp = r.Timestamp
	inf.rec.WorkItemKey, inf.rec.Repo = s.resolve(r.Cwd, r.GitBranch)
	inf.rec.Usage = toUsage(m.Usage)
	if s.mode == "plan" {
		inf.input = record.Planning
	}
}

func (s *scanner) records() []record.Record {
	out := make([]record.Record, 0, len(s.order))
	for _, id := range s.order {
		inf := s.pending[id]
		rec := inf.rec
		if s.src.main {
			rec.OutputCategory = classify.Stronger(record.Development, inf.output)
			if inf.input == record.Planning {
				rec.OutputCategory = record.Planning
			}
			rec.InputShares = s.ledger.attribute(rec.Usage, inf.input, rec.OutputCategory)
		}
		out = append(out, rec)
	}
	return out
}

func toUsage(u usage) record.Usage {
	out := record.Usage{
		InputTokens:       u.InputTokens,
		OutputTokens:      u.OutputTokens,
		ThinkingTokens:    u.OutputTokensDetails.ThinkingTokens,
		CacheReadTokens:   u.CacheReadInputTokens,
		WebSearchRequests: u.ServerToolUse.WebSearchRequests,
		WebFetchRequests:  u.ServerToolUse.WebFetchRequests,
	}
	if u.CacheCreation != nil {
		out.CacheWrite5mTokens = u.CacheCreation.Ephemeral5m
		out.CacheWrite1hTokens = u.CacheCreation.Ephemeral1h
	} else {
		out.CacheWrite5mTokens = u.CacheCreationInputTokens
	}
	return out
}
