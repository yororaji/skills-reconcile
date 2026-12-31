package tests

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSkillRevisionEvent(t *testing.T) {
	workflow, err := os.ReadFile("../.github/workflows/00-semantic-pr-check.yaml")
	if err != nil {
		t.Fatal(err)
	}
	_, block, start := strings.Cut(string(workflow), "          # BEGIN skill-revision\n")
	script, _, end := strings.Cut(block, "          # END skill-revision")
	if !start || !end {
		t.Fatal("missing skill-revision script markers")
	}
	script = strings.ReplaceAll("\n"+script, "\n          ", "\n")

	line := "SKILL Revision: " + strings.Repeat("abcdef1234", 4)
	for _, tc := range []struct {
		name, body string
		valid      bool
	}{
		{"visible", "## Verification\n\n" + line, true},
		{"multiple revisions", line + ", " + strings.Repeat("0123456789", 4), true},
		{"missing", "", false},
		{"duplicate lines", line + "\n\n" + line, false},
		{"comment", "<!--\n" + line + "\n-->", false},
		{"fence", "~~~text\n" + line + "\n~~~", false},
		{"link title", "[docs](docs.md \"\n" + line + "\n\")", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			event, err := json.Marshal(map[string]map[string]string{"pull_request": {"body": tc.body}})
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "event.json")
			if err := os.WriteFile(path, event, 0600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("python3", "-I", "-B", "-c", script, "--event")
			cmd.Env = []string{"GITHUB_EVENT_PATH=" + path}
			out, err := cmd.CombinedOutput()
			if tc.valid {
				if err != nil {
					t.Fatalf("valid revision rejected: %v %s", err, out)
				}
				return
			}
			if err == nil || !strings.Contains(string(out), "Expected one visible SKILL Revision") {
				t.Fatalf("expected a revision error, got %v %s", err, out)
			}
		})
	}
}
