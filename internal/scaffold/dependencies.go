package scaffold

import (
	"encoding/json"
	"os"
	"strings"

	"golang.org/x/mod/modfile"
)

type dependencyProjection struct {
	Requirements []string `json:"requirements"`
	Checksums    []string `json:"checksums"`
}

func profileDependencies(root *os.Root, name string, data []byte, result Result) ([]byte, error) {
	projection := dependencyProjection{}
	if !hasComponent(result, "database") {
		const source = "internal/scaffold/templates/dependencies/no_database.json"
		if _, err := inspectSource(root, source); err != nil {
			return nil, err
		}
		raw, err := root.ReadFile(source)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(raw, &projection); err != nil {
			return nil, err
		}
	}
	if name == "go.sum" {
		omitted := map[string]bool{}
		for _, key := range projection.Checksums {
			omitted[key] = true
		}
		lines := []string{}
		for _, line := range strings.Split(string(data), "\n") {
			parts := strings.Fields(line)
			if len(parts) >= 2 && omitted[parts[0]+" "+parts[1]] {
				continue
			}
			lines = append(lines, line)
		}
		return []byte(strings.Join(lines, "\n")), nil
	}
	module, err := modfile.Parse(name, data, nil)
	if err != nil {
		return nil, err
	}
	omitted := map[string]bool{}
	for _, path := range projection.Requirements {
		omitted[path] = true
	}
	kept := []*modfile.Require{}
	for _, requirement := range module.Require {
		if omitted[requirement.Mod.Path] {
			continue
		}
		if requirement.Mod.Path == "github.com/muesli/termenv" || (!result.WithExample && requirement.Mod.Path == "github.com/urfave/cli/v3") {
			requirement.Indirect = true
		}
		kept = append(kept, requirement)
	}
	module.SetRequireSeparateIndirect(kept)
	module.SortBlocks()
	module.Cleanup()
	return module.Format()
}
