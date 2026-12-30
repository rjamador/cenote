package setup

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

var server = Server{Command: "/opt/my apps/cenote", Args: []string{"mcp"}}

func TestJSONKeepsTheRestOfTheFile(t *testing.T) {
	f := jsonFormat{keys: []string{"mcpServers"}}
	const entry = `"cenote": {
      "command": "/opt/my apps/cenote",
      "args": [
        "mcp"
      ]
    }`
	for _, tt := range []struct{ name, before, after string }{
		{"no file", "", "{\n  \"mcpServers\": {\n    " + entry + "\n  }\n}\n"},
		{"other settings", "{\n  \"z\": 1.0,\n  \"a\": \"<&>\"\n}\n",
			"{\n  \"z\": 1.0,\n  \"a\": \"<&>\",\n  \"mcpServers\": {\n    " + entry + "\n  }\n}\n"},
		{"another server", "{\n  \"mcpServers\": {\n    \"x\": {\"command\": \"x\"}\n  }\n}",
			"{\n  \"mcpServers\": {\n    \"x\": {\"command\": \"x\"},\n    " + entry + "\n  }\n}"},
		{"comments and commas", "{\n  // mine\n  \"mcpServers\": {\n    \"x\": {}, // why\n  },\n}\n",
			"{\n  // mine\n  \"mcpServers\": {\n    \"x\": {}, // why\n    " + entry + ",\n  },\n}\n"},
		{"comment at the end", "{\n\t\"mcpServers\": {\n\t\t\"x\": {} // why\n\t}\n}",
			"{\n\t\"mcpServers\": {\n\t\t\"x\": {}, // why\n\t\t" + strings.NewReplacer("  ", "\t").Replace(entry) + "\n\t}\n}"},
		{"one line", `{"a":1,"mcpServers":{}}`,
			`{"a":1,"mcpServers":{"cenote":{"command":"/opt/my apps/cenote","args":["mcp"]}}}`},
	} {
		got, err := f.connect([]byte(tt.before), server)
		if err != nil || string(got) != tt.after {
			t.Errorf("%s: %v\ngot  %s\nwant %s", tt.name, err, got, tt.after)
			continue
		}
		if again, _ := f.connect(got, server); string(again) != string(got) {
			t.Errorf("%s: connecting twice changed the file:\n%s", tt.name, again)
		}
		if s, err := f.state(got, server); s != Connected || err != nil {
			t.Errorf("%s: state = %v, %v", tt.name, s, err)
		}
		if s, _ := f.state(got, Server{Command: "cenote"}); s != Outdated {
			t.Errorf("%s: another command is not noticed", tt.name)
		}
		removed, err := f.disconnect(got)
		if err != nil || strings.Contains(string(removed), "cenote") {
			t.Errorf("%s: disconnect = %s, %v", tt.name, removed, err)
		}
		if s, err := f.state(removed, server); s != Disconnected || err != nil {
			t.Errorf("%s: after disconnecting: %v, %v", tt.name, s, err)
		}
		if tt.name != "no file" && tt.name != "other settings" && tt.name != "comment at the end" {
			if string(removed) != tt.before {
				t.Errorf("%s: disconnecting left %s", tt.name, removed)
			}
		}
	}
	for _, broken := range []string{"{", "[]", `{"mcpServers": []}`} {
		if _, err := f.connect([]byte(broken), server); err == nil {
			t.Errorf("%s was accepted", broken)
		}
	}
}

func TestOpenCodeVersions(t *testing.T) {
	f := openCodeFormat{}
	for before, want := range map[string]string{
		``:                           `"servers"`,
		`{"mcp":{"timeout":1}}`:      `"servers"`,
		`{"mcp":{"x":{"type":"a"}}}`: `{"x":{"type":"a"},"cenote":{"type":"local"`,
	} {
		got, err := f.connect([]byte(before), server)
		if err != nil || !strings.Contains(string(got), want) {
			t.Errorf("%q became %s, %v", before, got, err)
		}
		if s, _ := f.state(got, server); s != Connected {
			t.Errorf("%q: state = %v", before, s)
		}
	}
}

func TestTOML(t *testing.T) {
	f := tomlFormat{}
	withEnv := server
	withEnv.Env = map[string]string{"CENOTE_DB": `C:\data\it's.db`}
	const before = "model = \"x\" # mine\n\n[mcp_servers.other]\ncommand = \"o\"\n"
	got, err := f.connect([]byte(before), withEnv)
	want := before + "\n[mcp_servers.cenote]\ncommand = '/opt/my apps/cenote'\nargs = ['mcp']\n\n[mcp_servers.cenote.env]\nCENOTE_DB = \"C:\\\\data\\\\it's.db\"\n"
	if err != nil || string(got) != want {
		t.Fatalf("got %s, %v", got, err)
	}
	if s, _ := f.state(got, withEnv); s != Connected {
		t.Errorf("state = %v", s)
	}
	// A table after ours, with its comment, must survive.
	got = append(got, "\n# about tui\n[tui]\ntheme = 1\n"...)
	if s, _ := f.state(got, server); s != Connected {
		t.Errorf("state without env = %v", s)
	}
	got, err = f.disconnect(got)
	if err != nil || string(got) != before+"\n# about tui\n[tui]\ntheme = 1\n" {
		t.Errorf("disconnect left %q, %v", got, err)
	}
	for _, odd := range []string{"mcp_servers = { a = {} }", "[mcp_servers]\ncenote = { command = 'x' }"} {
		if _, err := f.connect([]byte(odd), server); err == nil {
			t.Errorf("%s was accepted", odd)
		}
	}
}

func TestEveryClient(t *testing.T) {
	for _, system := range []string{"darwin", "linux", "windows"} {
		home := t.TempDir()
		none := func(string) string { return "" }
		for _, c := range clients(home, system, none, func(string) bool { return false }) {
			if c.Detected {
				t.Errorf("%s: %s detected in an empty home", system, c.ID)
			}
			if err := c.Disconnect(); err != nil {
				t.Errorf("%s: %v", c.ID, err)
			}
			if err := c.Connect(server); err != nil {
				t.Errorf("%s: %v", c.ID, err)
			}
			if s, err := c.State(server); s != Connected || err != nil {
				t.Errorf("%s: state = %v, %v", c.ID, s, err)
			}
		}
		for _, c := range clients(home, system, none, func(string) bool { return false }) {
			if !c.Detected {
				t.Errorf("%s: %s is not detected after connecting", system, c.ID)
			}
		}
	}
}

func TestChangeFollowsLinksAndKeepsPermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("links need permissions on Windows")
	}
	dir := t.TempDir()
	real, link := filepath.Join(dir, "real.json"), filepath.Join(dir, "link.json")
	if err := os.WriteFile(real, []byte("{}"), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	c := Client{Path: link, format: jsonFormat{keys: []string{"mcpServers"}}}
	if err := c.Connect(server); err != nil {
		t.Fatal(err)
	}
	info, _ := os.Lstat(link)
	target, _ := os.Stat(real)
	data, _ := os.ReadFile(real)
	if info.Mode()&os.ModeSymlink == 0 || target.Mode().Perm() != 0o640 || !strings.Contains(string(data), "cenote") {
		t.Errorf("link %v, mode %v, content %s", info.Mode(), target.Mode(), data)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".cenote-*")); len(left) > 0 {
		t.Errorf("temporary files left: %v", left)
	}
}

func TestUpdatingKeepsWhatThePersonAdded(t *testing.T) {
	j := jsonFormat{keys: []string{"mcpServers"}}
	got, err := j.connect([]byte(`{"mcpServers":{"cenote":{"command":"cenote","timeout":9}}}`), server)
	if want := `{"mcpServers":{"cenote":{"command":"/opt/my apps/cenote","timeout":9,"args":["mcp"]}}}`; err != nil || string(got) != want {
		t.Errorf("JSON became %s, %v", got, err)
	}
	c := tomlFormat{}
	got, err = c.connect([]byte("[mcp_servers.cenote]\ncommand = \"cenote\"\nargs = [\"mcp\"]\nstartup_timeout_sec = 9\n\n[mcp_servers.cenote.tools.save]\napproval_mode = \"approve\"\n"), server)
	want := "[mcp_servers.cenote]\ncommand = '/opt/my apps/cenote'\nargs = ['mcp']\nstartup_timeout_sec = 9\n\n[mcp_servers.cenote.tools.save]\napproval_mode = \"approve\"\n"
	if err != nil || string(got) != want {
		t.Errorf("TOML became %s, %v", got, err)
	}
	if s, _ := c.state([]byte("[mcp_servers.cenote]\ncommand = \"/opt/my apps/cenote\"\nargs = [\"mcp\"]\n"), server); s != Connected {
		t.Error("double quotes look like another command")
	}
	if _, err := c.connect([]byte("[mcp_servers.cenote]\ncommand = 'x'\nargs = [\n  'mcp',\n]\n"), server); err == nil {
		t.Error("a list in several lines was accepted")
	}
}
