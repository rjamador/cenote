package mcpserver

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/rjamador/cenote/internal/store"
)

func TestServer(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(filepath.Join(t.TempDir(), "memory.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	serverSide, clientSide := mcp.NewInMemoryTransports()
	if _, err := New(st, "test").Connect(ctx, serverSide, nil); err != nil {
		t.Fatal(err)
	}
	session, err := mcp.NewClient(&mcp.Implementation{Name: "some-agent", Version: "1"}, nil).Connect(ctx, clientSide, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()

	call := func(tool string, args map[string]any, out any) string {
		t.Helper()
		res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: tool, Arguments: args})
		if err != nil {
			t.Fatal(err)
		}
		if res.IsError {
			return res.Content[0].(*mcp.TextContent).Text
		}
		data, _ := json.Marshal(res.StructuredContent)
		if err := json.Unmarshal(data, out); err != nil {
			t.Fatal(err)
		}
		return ""
	}

	var empty searchOutput
	if msg := call("search", nil, &empty); msg != "" || empty.Memories == nil {
		t.Errorf("empty search = %+v %s", empty, msg)
	}
	var first, second saveOutput
	call("save", map[string]any{"title": "DB", "content": "Use Postgres", "tags": []string{"almena"}}, &first)
	call("save", map[string]any{"title": "DB", "content": "Use SQLite", "replaces": first.ID, "related": []int64{first.ID}}, &second)
	if !first.Created || !second.Created {
		t.Fatalf("saved %+v and %+v", first, second)
	}
	var results searchOutput
	call("search", map[string]any{"query": "db"}, &results)
	if len(results.Memories) != 1 || results.Memories[0].ID != second.ID || results.Memories[0].Snippet != "Use SQLite" {
		t.Errorf("search = %+v", results)
	}
	var old readOutput
	call("read", map[string]any{"id": first.ID}, &old)
	if old.Content != "Use Postgres" || old.ReplacedBy != second.ID || old.Author != "some-agent" || len(old.Related) != 1 || old.Related[0] != second.ID {
		t.Errorf("read = %+v", old)
	}
	uses, _ := st.Uses(time.Now().Add(-time.Hour))
	if len(uses) != 5 || uses[3].Query != "db" || uses[4].Memory != first.ID || uses[4].Tokens == 0 || uses[4].Client != "some-agent" {
		t.Errorf("uses = %+v", uses)
	}
	if n, err := SessionTokens(st); err != nil || n < 300 || n > 2000 {
		t.Errorf("SessionTokens = %d, %v", n, err)
	}
	if msg := call("read", map[string]any{"id": 99}, &old); !strings.Contains(msg, "not found") {
		t.Errorf("reading a missing memory: %q", msg)
	}
	if msg := call("save", map[string]any{"title": "x", "content": " "}, &first); !strings.Contains(msg, "content is empty") {
		t.Errorf("saving an empty memory: %q", msg)
	}
}
