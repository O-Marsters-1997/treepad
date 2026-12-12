// Package config loads optional per-repo configuration from .treepad.toml.
// All fields have sane defaults so the file is never required.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"

	"github.com/BurntSushi/toml"

	"github.com/O-Marsters-1997/treepad/internal/hook"
)

const configFileName = ".treepad.toml"

// legacyConfigFileName is the old JSON config name. Its presence triggers a
// migration hint so users know to update.
const legacyConfigFileName = ".treepad.json"

// defaultArtifactFilenameTemplate and defaultArtifactContentTemplate produce
// VS Code .code-workspace files — the default editor experience — when no
// [artifact] block is present in .treepad.toml.
const defaultArtifactFilenameTemplate = `{{.Slug}}-{{.Branch}}.code-workspace`
const defaultArtifactContentTemplate = `{
  "folders": [
    {{- range $i, $w := .Worktrees}}
    {{- if $i}},{{end}}
    {"name": "{{$w.Branch}}", "path": "{{$w.RelPath}}"}
    {{- end}}
  ]
}
`

func defaultSyncInclude() []string {
	return []string{
		".claude/",
		".agents/",
		"node_modules/",
		".env",
		".env.docker-compose",
		".vscode/settings.json",
		".vscode/tasks.json",
		".vscode/launch.json",
		".vscode/extensions.json",
		".vscode/*.code-snippets",
	}
}

// SyncConfig holds gitignore-style patterns controlling which files are copied across worktrees.
type SyncConfig struct {
	// Include replaces defaultSyncInclude entirely when non-empty.
	// Patterns use gitignore syntax: ** crosses directories, trailing / matches
	// a directory and all its contents, ! prefix negates a pattern.
	Include []string `toml:"include"`
	// Link entries are symlinked to the main worktree's copy instead of copied.
	// An entry may not also appear in Include.
	Link []string `toml:"link"`
}

// ArtifactConfig holds per-worktree artifact settings; leave FilenameTemplate empty to skip generation.
type ArtifactConfig struct {
	FilenameTemplate string `toml:"filename"`
	ContentTemplate  string `toml:"content"`
}

func (a ArtifactConfig) IsZero() bool {
	return a.FilenameTemplate == ""
}

type OpenConfig struct {
	Command []string `toml:"command"`
}

func (o OpenConfig) IsZero() bool {
	return len(o.Command) == 0
}

type DiffConfig struct {
	Base string `toml:"base"` // default "origin/main"
}

func (d DiffConfig) IsZero() bool {
	return d.Base == ""
}

type ExecConfig struct {
	// Runner overrides auto-detection. Valid values: just, npm, pnpm, yarn, bun,
	// make, pip, poetry, uv.
	Runner string `toml:"runner"`
}

func (e ExecConfig) IsZero() bool {
	return e.Runner == ""
}

type FromSpecConfig struct {
	// AgentCommand is invoked once the worktree exists. Each element is a
	// text/template string. Empty means create the worktree and exit 0.
	// Available template data: .Branch, .Slug, .WorktreePath, .TicketURL.
	AgentCommand []string `toml:"agent_command"`
	// TicketURL expands a bare Ref into a Ticket URL. Empty means only full
	// URLs are accepted. Template data: .Ref
	TicketURL string `toml:"ticket_url"`
}

func (f FromSpecConfig) IsZero() bool {
	return len(f.AgentCommand) == 0 && f.TicketURL == ""
}

// BatchConfig configures the Batch orchestration Launcher.
type BatchConfig struct {
	// Launch starts an agent in a materialised Chain member's worktree.
	// Each element is a text/template string. Empty means materialise only:
	// `tp batch sync --launch` reports members ready to launch and spawns
	// nothing. Template data: .Branch, .Slug, .WorktreePath, .TicketURL,
	// .Ref, .ActivityFile, .Batch, .Chain, .Position.
	Launch []string `toml:"launch"`
}

func (b BatchConfig) IsZero() bool {
	return len(b.Launch) == 0
}

type GuardConfig struct {
	ProtectMain *bool `toml:"protect_main"`
}

func (g GuardConfig) IsZero() bool {
	return g.ProtectMain == nil
}

type Config struct {
	Sync     SyncConfig     `toml:"sync"`
	Artifact ArtifactConfig `toml:"artifact"`
	Open     OpenConfig     `toml:"open"`
	Hooks    hook.Config    `toml:"hooks"`
	Exec     ExecConfig     `toml:"exec"`
	FromSpec FromSpecConfig `toml:"from_spec"`
	Diff     DiffConfig     `toml:"diff"`
	Batch    BatchConfig    `toml:"batch"`
	Guard    GuardConfig    `toml:"guard"`
}

// GlobalConfigPath returns the path to the global config file.
// Resolution order: $TREEPAD_CONFIG → $XDG_CONFIG_HOME/treepad/config.toml → ~/.config/treepad/config.toml
func GlobalConfigPath() (string, error) {
	if envPath := os.Getenv("TREEPAD_CONFIG"); envPath != "" {
		return envPath, nil
	}
	xdg := os.Getenv("XDG_CONFIG_HOME")
	if xdg == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("determine home directory: %w", err)
		}
		xdg = filepath.Join(home, ".config")
	}
	return filepath.Join(xdg, "treepad", "config.toml"), nil
}

// Load reads .treepad.toml from repoRoot. Returns defaults when the file is absent.
// Returns an error with a migration hint when only the legacy .treepad.json is present.
func Load(repoRoot string) (Config, error) {
	cfg := defaults()

	tomlPath := filepath.Join(repoRoot, configFileName)
	data, err := os.ReadFile(tomlPath)
	if errors.Is(err, os.ErrNotExist) {
		if _, jsonErr := os.Stat(filepath.Join(repoRoot, legacyConfigFileName)); jsonErr == nil {
			return cfg, fmt.Errorf(
				"found %s but treepad now uses TOML; move your config to %s or re-run `treepad config init --local`",
				legacyConfigFileName, configFileName,
			)
		}
		slog.Debug("no .treepad.toml found, using defaults", "dir", repoRoot)
		return cfg, nil
	}
	if err != nil {
		return cfg, fmt.Errorf("reading %s: %w", configFileName, err)
	}

	var fileCfg Config
	if _, err := toml.Decode(string(data), &fileCfg); err != nil {
		return cfg, fmt.Errorf("parsing %s: %w", configFileName, err)
	}

	// An explicit empty include array is treated as unset — defaults apply.
	if len(fileCfg.Sync.Include) > 0 {
		cfg.Sync.Include = fileCfg.Sync.Include
	}
	if len(fileCfg.Sync.Link) > 0 {
		for _, l := range fileCfg.Sync.Link {
			if slices.Contains(cfg.Sync.Include, l) {
				return cfg, fmt.Errorf("%s: %q is in both sync.include and sync.link", configFileName, l)
			}
		}
		cfg.Sync.Link = fileCfg.Sync.Link
	}
	if !fileCfg.Artifact.IsZero() {
		cfg.Artifact = fileCfg.Artifact
	}
	if !fileCfg.Open.IsZero() {
		cfg.Open = fileCfg.Open
	}
	if !fileCfg.Hooks.IsZero() {
		cfg.Hooks = fileCfg.Hooks
	}
	if !fileCfg.Exec.IsZero() {
		cfg.Exec = fileCfg.Exec
	}
	if !fileCfg.FromSpec.IsZero() {
		cfg.FromSpec = fileCfg.FromSpec
	}
	if !fileCfg.Diff.IsZero() {
		cfg.Diff = fileCfg.Diff
	}
	if !fileCfg.Batch.IsZero() {
		cfg.Batch = fileCfg.Batch
	}
	if !fileCfg.Guard.IsZero() {
		cfg.Guard = fileCfg.Guard
	}

	slog.Debug("loaded .treepad.toml", "dir", repoRoot, "syncInclude", cfg.Sync.Include)
	return cfg, nil
}

func defaults() Config {
	return Config{
		Sync: SyncConfig{Include: defaultSyncInclude()},
		Artifact: ArtifactConfig{
			FilenameTemplate: defaultArtifactFilenameTemplate,
			ContentTemplate:  defaultArtifactContentTemplate,
		},
		Open:  OpenConfig{Command: []string{"open", "{{.ArtifactPath}}"}},
		Diff:  DiffConfig{Base: "origin/main"},
		Guard: GuardConfig{ProtectMain: new(false)},
	}
}
