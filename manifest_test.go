package plugin_test

import (
	"encoding/json"
	"maps"
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/lumenlanai/kite/pluginsdk/manifest"
)

func TestToolsMatchSnapshotAndRisks(t *testing.T) {
	// Written by hand: it decides what the plugin offers and when Kite asks first.
	// It is never derived from plugin.json.
	risks := map[string]string{
		"list_projects":              "read",
		"get_project":                "read",
		"list_milestones":            "read",
		"get_milestone":              "read",
		"get_board":                  "read",
		"list_plan_items":            "read",
		"list_proposals":             "read",
		"draft_milestone":            "write",
		"update_milestone":           "write",
		"transition_milestone":       "write",
		"add_criterion":              "write",
		"update_criterion":           "write",
		"draft_plan_item":            "write",
		"start_plan_item":            "write",
		"submit_acceptance_evidence": "write",
		"create_proposal":            "write",
		"confirm_criterion":          "write",
		"remove_criterion":           "unrated",
		"accept_proposal":            "unrated",
		"reject_proposal":            "unrated",
	}
	pluginJSON, err := os.ReadFile("plugin.json")
	if err != nil {
		t.Fatal(err)
	}
	mcpJSON, err := os.ReadFile("mcp.json")
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := manifest.Parse(pluginJSON, mcpJSON)
	if err != nil {
		t.Fatal(err)
	}
	recorded, err := os.ReadFile("testdata/tools.json")
	if err != nil {
		t.Fatal(err)
	}
	var snapshot struct {
		Tools []struct {
			Name        string `json:"name"`
			InputSchema any    `json:"inputSchema"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(recorded, &snapshot); err != nil {
		t.Fatal(err)
	}
	schemas := make(map[string]any, len(snapshot.Tools))
	for _, tool := range snapshot.Tools {
		schemas[tool.Name] = tool.InputSchema
	}
	got, want := slices.Sorted(maps.Keys(parsed.Tools)), slices.Sorted(maps.Keys(risks))
	if !slices.Equal(got, want) {
		t.Fatalf("tool set is %v, want %v", got, want)
	}
	if len(schemas) != len(want) {
		t.Fatalf("snapshot has %d tools, want %d", len(schemas), len(want))
	}
	for _, name := range want {
		tool := parsed.Tools[name]
		if tool.Risk != risks[name] {
			t.Errorf("%s: risk is %q, want %q", name, tool.Risk, risks[name])
		}
		upstream := parsed.ToolPrefix + "_" + name
		if tool.Upstream != upstream {
			t.Errorf("%s: upstream is %q, want %q", name, tool.Upstream, upstream)
		}
		var schema any
		if err := json.Unmarshal(tool.InputSchema, &schema); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if schemas[upstream] == nil || !reflect.DeepEqual(schema, schemas[upstream]) {
			t.Errorf("%s: inputSchema differs from testdata/tools.json", name)
		}
	}
}
