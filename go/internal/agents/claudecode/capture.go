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

// State is what capture remembers between runs, per transcript file.
type State map[string]*FileState

type FileState struct {
	Offset int64  `json:"offset"`
	Ledger ledger `json:"ledger"`
}

// Session captures new inferences from a session's main transcript and every
// subagent transcript beside it, advancing state in place.
func Session(transcriptPath string, state State, resolve Resolve) ([]record.Record, error) {
	var out []record.Record

	recs, err := scanSource(transcriptPath, source{main: true}, state, resolve)
	if err != nil {
		return nil, err
	}
	out = append(out, recs...)

	subagents, _ := filepath.Glob(filepath.Join(strings.TrimSuffix(transcriptPath, ".jsonl"), "subagents", "agent-*.jsonl"))
	for _, path := range subagents {
		recs, err := scanSource(path, subagentSource(path), state, resolve)
		if err != nil {
			return nil, err
		}
		out = append(out, recs...)
	}
	return out, nil
}

func scanSource(path string, src source, state State, resolve Resolve) ([]record.Record, error) {
	fs := state[path]
	if fs == nil {
		fs = &FileState{}
		state[path] = fs
	}
	recs, offset, err := scanFile(path, fs.Offset, newScanner(src, resolve, &fs.Ledger))
	if err != nil {
		return nil, err
	}
	fs.Offset = offset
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
