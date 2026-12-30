// Package setup connects Cenote to the AI clients of this computer, by editing
// the configuration file of each one.
package setup

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// name is the key of the server in every configuration.
const name = "cenote"

// Server is the command that clients have to run.
type Server struct {
	Command string
	Args    []string
	Env     map[string]string
}

// State says if a client is connected.
type State int

const (
	Disconnected State = iota
	Connected
	Outdated // connected with another command
)

// Client is a program that can use MCP servers.
type Client struct {
	ID       string
	Name     string
	Path     string // of its configuration
	Detected bool   // it seems to be installed
	format   format
}

// format knows how a client writes its servers down.
type format interface {
	state(config []byte, s Server) (State, error)
	connect(config []byte, s Server) ([]byte, error)
	disconnect(config []byte) ([]byte, error)
}

// Clients returns every client that Cenote knows, in a fixed order.
func Clients() ([]Client, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	return clients(home, runtime.GOOS, os.Getenv, func(program string) bool {
		_, err := exec.LookPath(program)
		return err == nil
	}), nil
}

func clients(home, system string, getenv func(string) string, installed func(string) bool) []Client {
	at := func(parts ...string) string { return filepath.Join(append([]string{home}, parts...)...) }
	or := func(value, fallback string) string {
		if value != "" {
			return value
		}
		return fallback
	}
	exists := func(paths ...string) bool {
		for _, p := range paths {
			if _, err := os.Stat(p); err == nil {
				return true
			}
		}
		return false
	}
	// Where desktop programs keep their files.
	var apps string
	switch system {
	case "darwin":
		apps = at("Library", "Application Support")
	case "windows":
		apps = or(getenv("APPDATA"), at("AppData", "Roaming"))
	default:
		apps = or(getenv("XDG_CONFIG_HOME"), at(".config"))
	}

	claude := filepath.Join(or(getenv("CLAUDE_CONFIG_DIR"), home), ".claude.json")
	desktop := filepath.Join(apps, "Claude")
	codex := or(getenv("CODEX_HOME"), at(".codex"))
	code := filepath.Join(apps, "Code", "User")
	opencode := filepath.Join(or(getenv("XDG_CONFIG_HOME"), at(".config")), "opencode")
	opencodeFile := filepath.Join(opencode, "opencode.json")
	if exists(opencodeFile + "c") {
		opencodeFile += "c"
	}
	servers := jsonFormat{keys: []string{"mcpServers"}}

	return []Client{
		{"claude-code", "Claude Code", claude, exists(claude, at(".claude")) || installed("claude"), jsonFormat{keys: []string{"mcpServers"}, typed: true}},
		{"claude-desktop", "Claude Desktop", filepath.Join(desktop, "claude_desktop_config.json"), exists(desktop), servers},
		{"codex", "Codex", filepath.Join(codex, "config.toml"), exists(codex) || installed("codex"), tomlFormat{}},
		{"cursor", "Cursor", at(".cursor", "mcp.json"), exists(at(".cursor")), servers},
		{"vscode", "VS Code", filepath.Join(code, "mcp.json"), exists(code), jsonFormat{keys: []string{"servers"}, typed: true}},
		{"gemini-cli", "Gemini CLI", at(".gemini", "settings.json"), exists(at(".gemini", "settings.json")) || installed("gemini"), servers},
		{"antigravity", "Antigravity", at(".gemini", "config", "mcp_config.json"), exists(at(".gemini", "config"), at(".gemini", "antigravity")), servers},
		{"windsurf", "Windsurf", at(".codeium", "windsurf", "mcp_config.json"), exists(at(".codeium", "windsurf")), servers},
		{"opencode", "OpenCode", opencodeFile, exists(opencode) || installed("opencode"), openCodeFormat{}},
	}
}

// ThisProgram returns how to start the MCP server of the running program. It has
// the full path, because apps that are not opened from a terminal do not know
// the PATH that the terminal has.
func ThisProgram() (Server, error) {
	path, err := os.Executable()
	if err != nil {
		return Server{}, err
	}
	if strings.Contains(filepath.ToSlash(path), "/go-build") {
		return Server{}, errors.New(`"go run" makes a temporary program: use "go install ./cmd/cenote" first`)
	}
	// Prefer the path that the user types: the real one may have a version in it
	// and stop working after an update.
	if typed, err := exec.LookPath(name); err == nil {
		a, errA := os.Stat(typed)
		b, errB := os.Stat(path)
		if abs, err := filepath.Abs(typed); err == nil && errA == nil && errB == nil && os.SameFile(a, b) {
			path = abs
		}
	}
	s := Server{Command: path, Args: []string{"mcp"}}
	if db := os.Getenv("CENOTE_DB"); db != "" {
		// Agents must use the same memories that this person sees.
		if db, err = filepath.Abs(db); err != nil {
			return Server{}, err
		}
		s.Env = map[string]string{"CENOTE_DB": db}
	}
	return s, nil
}

// State says if the client is connected to this server.
func (c Client) State(s Server) (State, error) {
	config, err := os.ReadFile(c.Path)
	if errors.Is(err, os.ErrNotExist) {
		return Disconnected, nil
	}
	if err != nil {
		return Disconnected, err
	}
	return c.format.state(config, s)
}

// Connect adds the server to the client, or updates it.
func (c Client) Connect(s Server) error {
	return change(c.Path, func(config []byte) ([]byte, error) { return c.format.connect(config, s) })
}

// Disconnect removes the server from the client.
func (c Client) Disconnect() error {
	if _, err := os.Stat(c.Path); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return change(c.Path, c.format.disconnect)
}

// change edits a file in one step: other programs see the old content or the
// new one, never a half.
func change(path string, edit func([]byte) ([]byte, error)) error {
	// People who keep their configuration elsewhere have links: follow them.
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	for range 5 {
		before, err := os.ReadFile(path)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		after, err := edit(before)
		if err != nil {
			return err
		}
		if bytes.Equal(before, after) {
			return nil
		}
		done, err := replace(path, before, after)
		if done || err != nil {
			return err
		}
	}
	return errors.New("another program keeps changing the file: close it and try again")
}

// replace writes the new content, unless the file is no longer what it was.
func replace(path string, before, after []byte) (done bool, err error) {
	mode := os.FileMode(0o600)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return false, err
	}
	f, err := os.CreateTemp(dir, ".cenote-*")
	if err != nil {
		return false, err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(after)
	if err = errors.Join(err, f.Close(), os.Chmod(f.Name(), mode)); err != nil {
		return false, err
	}
	now, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	if !bytes.Equal(now, before) {
		return false, nil
	}
	return true, os.Rename(f.Name(), path)
}
