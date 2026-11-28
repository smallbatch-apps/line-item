package claudecode

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/smallbatch-apps/line-item/go/internal/record"
)

// Name identifies this agent on every record it produces.
const Name = "claude-code"

// Resolve returns the work item and repo for a row's cwd and branch.
type Resolve func(dir, branch string) (workItem, repo string)

// Cursors maps each transcript file to the byte offset already captured.
type Cursors map[string]int64

// Session captures new inferences from a session's main transcript and every
// subagent transcript beside it, advancing cursors in place.
func Session(transcriptPath string, cursors Cursors, resolve Resolve) ([]record.Record, error) {
	var out []record.Record

	recs, err := scanSource(transcriptPath, source{main: true}, cursors, resolve)
	if err != nil {
		return nil, err
	}
	out = append(out, recs...)

	subagents, _ := filepath.Glob(filepath.Join(strings.TrimSuffix(transcriptPath, ".jsonl"), "subagents", "agent-*.jsonl"))
	for _, path := range subagents {
		recs, err := scanSource(path, subagentSource(path), cursors, resolve)
		if err != nil {
			return nil, err
		}
		out = append(out, recs...)
	}
	return out, nil
}

func scanSource(path string, src source, cursors Cursors, resolve Resolve) ([]record.Record, error) {
	recs, offset, err := scanFile(path, cursors[path], newScanner(src, resolve))
	if err != nil {
		return nil, err
	}
	cursors[path] = offset
	return recs, nil
}

func subagentSource(path string) source {
	base := strings.TrimSuffix(path, ".jsonl")
	src := source{subagentID: strings.TrimPrefix(filepath.Base(base), "agent-")}

	var meta subagentMeta
	if readJSON(base+".meta.json", &meta) == nil {
		src.subagentType = meta.AgentType
	}
	var fork forkedSkill
	if readJSON(base+".forked-skill.json", &fork) == nil {
		src.skill = fork.SkillName
	}
	return src
}

func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}
