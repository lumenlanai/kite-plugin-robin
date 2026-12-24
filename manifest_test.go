package plugin_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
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

	// A card that asks first lists the text and number arguments, leaving out identifiers and
	// versions. Each of those is named in both languages, or the card would show the service's own
	// description of it.
	for _, name := range want {
		tool := parsed.Tools[name]
		if tool.Risk == "read" {
			continue
		}
		var input struct {
			Properties map[string]struct {
				Type any `json:"type"`
			} `json:"properties"`
		}
		if err := json.Unmarshal(tool.InputSchema, &input); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for argument, property := range input.Properties {
			kind := fmt.Sprint(property.Type)
			if !strings.Contains(kind, "string") && !strings.Contains(kind, "integer") && !strings.Contains(kind, "number") {
				continue
			}
			if slices.ContainsFunc([]string{"id", "Id", "ID", "key", "Key", "token", "version", "Version", "digest", "hash"},
				func(suffix string) bool { return strings.HasSuffix(argument, suffix) }) {
				continue
			}
			if named := tool.ArgumentNames[argument]; named.ZH == "" || named.EN == "" {
				t.Errorf("%s: argument %s has no name in both languages", name, argument)
			}
		}
	}

	// Follow each subject through a result shaped like the service's.
	milestone := `{"id":"mls-1","name":"M1","status":"active","version":4,"closeCriteria":[
		{"code":"C1","met":true,"text":"Exports open in a spreadsheet."},
		{"code":"C2","met":false,"text":"A shared link expires after a week."}]}`
	proposals := `{"total":2,"items":[
		{"id":"ppl-1","kind":"todo","status":"pending","title":"Add a dark theme","version":1},
		{"id":"ppl-2","kind":"todo","status":"pending","title":"Keep drafts offline","version":1}]}`
	for _, card := range []struct {
		tool, read, result string
		arguments          map[string]string
		want               string
	}{
		{"remove_criterion", "get_milestone", milestone, map[string]string{"code": "C2"}, "A shared link expires after a week."},
		{"accept_proposal", "list_proposals", proposals, map[string]string{"proposalId": "ppl-2"}, "Keep drafts offline"},
		{"reject_proposal", "list_proposals", proposals, map[string]string{"proposalId": "ppl-1"}, "Add a dark theme"},
	} {
		subject := parsed.Tools[card.tool].Subject
		if subject == nil || subject.Tool != card.read {
			t.Fatalf("%s: subject is %+v, want one read with %s", card.tool, subject, card.read)
		}
		steps, ok := subject.Steps()
		if !ok {
			t.Fatalf("%s: path %q does not parse", card.tool, subject.Path)
		}
		var value any
		if err := json.Unmarshal([]byte(card.result), &value); err != nil {
			t.Fatal(err)
		}
		for _, step := range steps {
			object, _ := value.(map[string]any)
			value = object[step.Field]
			if step.Key == "" {
				continue
			}
			list, _ := value.([]any)
			value = nil
			for _, item := range list {
				if element, _ := item.(map[string]any); element[step.Key] == card.arguments[step.Argument] {
					value = element
					break
				}
			}
		}
		if value != card.want {
			t.Errorf("%s: the card would read %v, want %q", card.tool, value, card.want)
		}
	}
}
