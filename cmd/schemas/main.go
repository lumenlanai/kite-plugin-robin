// Command schemas copies each tool's input schema from testdata/tools.json into plugin.json.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
)

// titles names the arguments a confirmation card lists. The service publishes
// none, so they are added here.
var titles = map[string]map[string]string{
	"accept_proposal":  {"rationale": "Reason"},
	"reject_proposal":  {"rationale": "Reason"},
	"remove_criterion": {"code": "Requirement code"},
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	var snapshot struct {
		Tools []map[string]any `json:"tools"`
	}
	if err := read("testdata/tools.json", &snapshot); err != nil {
		return err
	}
	schemas := make(map[any]any, len(snapshot.Tools))
	for _, tool := range snapshot.Tools {
		schemas[tool["name"]] = tool["inputSchema"]
	}
	var manifest map[string]any
	if err := read("plugin.json", &manifest); err != nil {
		return err
	}
	extensions, _ := manifest["extensions"].(map[string]any)
	kite, _ := extensions["com.lumenlan.kite"].(map[string]any)
	tools, _ := kite["tools"].(map[string]any)
	if len(tools) == 0 {
		return fmt.Errorf("plugin.json declares no tools")
	}
	for name, value := range tools {
		tool, _ := value.(map[string]any)
		schema := schemas[tool["upstream"]]
		if schema == nil {
			return fmt.Errorf("tool %s is not in testdata/tools.json", name)
		}
		tool["inputSchema"] = schema
		for argument, title := range titles[name] {
			properties, _ := schema.(map[string]any)["properties"].(map[string]any)
			property, _ := properties[argument].(map[string]any)
			if property == nil {
				return fmt.Errorf("tool %s has no argument %s", name, argument)
			}
			property["title"] = title
		}
	}
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(manifest); err != nil {
		return err
	}
	return os.WriteFile("plugin.json", out.Bytes(), 0o644)
}

func read(name string, value any) error {
	body, err := os.ReadFile(name)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	if err := decoder.Decode(value); err != nil {
		return fmt.Errorf("decode %s: %w", name, err)
	}
	return nil
}
