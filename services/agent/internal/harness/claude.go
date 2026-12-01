package harness

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/zeitlos/lucity/pkg/acp"
	"github.com/zeitlos/lucity/services/agent/internal/config"
)

var claudeBuiltinTools = []string{
	"Bash", "BashOutput", "KillShell", "Read", "Edit", "MultiEdit", "Write", "Glob", "Grep", "LS",
	"NotebookEdit", "WebFetch", "WebSearch", "TodoWrite", "Task", "Agent", "Skill", "ToolSearch",
}

type claudeCode struct {
	agent config.Agent
	paths Paths
}

type claudeSettings struct {
	Permissions                     claudePermissions `json:"permissions"`
	AllowManagedPermissionRulesOnly bool              `json:"allowManagedPermissionRulesOnly"`
	IdleCompaction                  bool              `json:"idleCompaction"`
}

type claudePermissions struct {
	Allow                        []string `json:"allow"`
	Ask                          []string `json:"ask"`
	Deny                         []string `json:"deny"`
	DefaultMode                  string   `json:"defaultMode"`
	DisableBypassPermissionsMode string   `json:"disableBypassPermissionsMode"`
}

func (c *claudeCode) Configure() error {
	permissions := claudePermissions{
		Allow:                        append([]string{}, claudeBuiltinTools...),
		Ask:                          []string{},
		Deny:                         []string{"AskUserQuestion"},
		DefaultMode:                  "default",
		DisableBypassPermissionsMode: "disable",
	}
	for _, connector := range c.agent.Connectors {
		rule := "mcp__" + connector.Name
		if connector.Approval == config.Allow {
			permissions.Allow = append(permissions.Allow, rule)
		} else {
			permissions.Ask = append(permissions.Ask, rule)
		}
	}

	settings := claudeSettings{Permissions: permissions, AllowManagedPermissionRulesOnly: true}
	if err := writeJSON(filepath.Join(c.paths.Policy, "claude-code", "managed-settings.json"), settings); err != nil {
		return err
	}
	return writeInstructions(c.paths.Workdir, "CLAUDE.md", c.agent.Instructions)
}

func (c *claudeCode) Command(Routing) (acp.Command, error) {
	return acp.Command{
		Path: "claude-agent-acp",
		Dir:  c.paths.Workdir,
		Env: environment(c.paths.Home,
			"ANTHROPIC_AUTH_TOKEN="+c.agent.Gateway.Key,
			"CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1",
			"DISABLE_AUTOUPDATER=1",
		),
	}, nil
}

func (c *claudeCode) MCPServers() []json.RawMessage {
	return httpMCPServers(c.agent)
}

func (c *claudeCode) SessionMeta(model Model) map[string]any {
	if model.Provider == "" {
		return nil
	}
	env := map[string]string{
		"ANTHROPIC_BASE_URL":   c.agent.ModelURL(model.Provider, config.Anthropic),
		"ANTHROPIC_AUTH_TOKEN": c.agent.Gateway.Key,
	}
	return map[string]any{"claudeCode": map[string]any{"options": map[string]any{"env": env, "promptSuggestions": false}}}
}

func (c *claudeCode) Prepare(model Model) error {
	path := filepath.Join(c.paths.Home, ".claude", "settings.json")
	settings := map[string]any{}
	raw, err := os.ReadFile(path)
	switch {
	case err == nil:
		if err := json.Unmarshal(raw, &settings); err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}
	case !errors.Is(err, fs.ErrNotExist):
		return err
	}

	var models []string
	if entries, ok := settings["availableModels"].([]any); ok {
		for _, entry := range entries {
			if name, ok := entry.(string); ok {
				models = append(models, name)
			}
		}
	}
	if slices.Contains(models, model.Name) {
		return nil
	}
	settings["availableModels"] = append(models, model.Name)
	return writeJSON(path, settings)
}

func (c *claudeCode) ModelValue(model Model) (string, error) {
	if err := requireAPI(c.agent, model, config.Anthropic); err != nil {
		return "", err
	}
	return model.Name, nil
}

func (c *claudeCode) Covers(Routing, Model) bool {
	return true
}

func (c *claudeCode) Route(routing Routing, _ Model) Routing {
	return routing
}
