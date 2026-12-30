package setup

import (
	"errors"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// tomlFormat is for Codex. It changes its own tables and leaves every other line
// as it was.
type tomlFormat struct{}

var (
	ownTable = regexp.MustCompile(`^\s*\[\s*mcp_servers\s*\.\s*["']?` + name + `["']?\s*(?:\.[^\]]*)?\]\s*(?:#.*)?$`)
	anyTable = regexp.MustCompile(`^\s*\[`)
	// The same server written in one line, which this does not know how to edit.
	inlineEnv = regexp.MustCompile(`(?m)^\s*env\s*[.=]`)
	inline    = regexp.MustCompile(`(?m)^\s*(?:mcp_servers\s*[.=]|["']?` + name + `["']?\s*[.=])`)
)

func (tomlFormat) values(s Server) (command, env []string) {
	var args []string
	for _, a := range s.Args {
		args = append(args, tomlString(a))
	}
	command = []string{"command = " + tomlString(s.Command), "args = [" + strings.Join(args, ", ") + "]"}
	for _, key := range slices.Sorted(maps.Keys(s.Env)) {
		env = append(env, key+" = "+tomlString(s.Env[key]))
	}
	return command, env
}

// table finds the header [mcp_servers.cenote] or, with a child, the one under it.
func table(lines []string, child string) int {
	want := "mcp_servers." + name + child
	return slices.IndexFunc(lines, func(l string) bool {
		inside, _, _ := strings.Cut(strings.TrimLeft(l, " \t["), "]")
		return anyTable.MatchString(l) && strings.NewReplacer(" ", "", "'", "", `"`, "").Replace(inside) == want
	})
}

// put writes values in a table, in place of those with the same keys, and adds
// the table if it does not exist.
func put(lines []string, child string, values []string) ([]string, error) {
	if len(values) == 0 {
		return lines, nil
	}
	at := table(lines, child)
	if at < 0 {
		header := "[mcp_servers." + name + child + "]"
		if child == "" { // before its children
			if len(lines) > 0 {
				values = append(values, "")
			}
			return slices.Concat([]string{header}, values, lines), nil
		}
		return slices.Concat(lines, []string{"", header}, values), nil
	}
	out := slices.Concat(lines[:at+1], values)
	rest := lines[at+1:]
	end := slices.IndexFunc(rest, anyTable.MatchString)
	if end < 0 {
		end = len(rest)
	}
	for _, l := range rest[:end] {
		key, value, _ := strings.Cut(l, "=")
		key = strings.Trim(strings.TrimSpace(key), `'"`)
		ours := slices.ContainsFunc(values, func(v string) bool { return strings.HasPrefix(v, key+" = ") })
		if !ours {
			out = append(out, l)
			continue
		}
		if value = strings.TrimSpace(value); strings.HasPrefix(value, "[") && !strings.Contains(value, "]") || strings.HasPrefix(value, `"""`) || strings.HasPrefix(value, "'''") {
			return nil, errByHand // it goes on in the next lines
		}
	}
	return append(out, rest[end:]...), nil
}

func tomlString(s string) string {
	if !strings.ContainsAny(s, "'\n") {
		return "'" + s + "'" // as it is: good for Windows paths
	}
	return strconv.Quote(s)
}

var errByHand = errors.New("the servers are written in a way that cenote cannot edit: change the file by hand")

// cut separates the tables of Cenote from the rest.
func (tomlFormat) cut(config string) (own, rest string) {
	var mine, others []string
	inside := false
	for _, line := range strings.SplitAfter(config, "\n") {
		if anyTable.MatchString(line) {
			ours := ownTable.MatchString(strings.TrimRight(line, "\r\n"))
			if inside && !ours {
				// Comments right above the next table belong to it.
				at := len(mine)
				for at > 0 && (strings.TrimSpace(mine[at-1]) == "" || strings.HasPrefix(strings.TrimSpace(mine[at-1]), "#")) {
					at--
				}
				moved := mine[at:]
				for len(moved) > 0 && len(others) > 0 && strings.TrimSpace(moved[0]) == "" && strings.TrimSpace(others[len(others)-1]) == "" {
					moved = moved[1:]
				}
				others = append(others, moved...)
				mine = mine[:at]
			}
			inside = ours
		}
		if inside {
			mine = append(mine, line)
		} else {
			others = append(others, line)
		}
	}
	return strings.Join(mine, ""), strings.Join(others, "")
}

func (f tomlFormat) check(config string) error {
	if inline.MatchString(config) {
		return errByHand
	}
	return nil
}

func (f tomlFormat) state(config []byte, s Server) (State, error) {
	own, _ := f.cut(string(config))
	if own == "" {
		return Disconnected, f.check(string(config))
	}
	// Both kinds of quotes mean the same here.
	same := strings.NewReplacer(`"`, "'")
	command, env := f.values(s)
	for _, value := range append(command, env...) {
		if !strings.Contains(same.Replace(own), same.Replace(value)) {
			return Outdated, nil
		}
	}
	return Connected, nil
}

func (f tomlFormat) connect(config []byte, s Server) ([]byte, error) {
	own, rest := f.cut(string(config))
	if err := f.check(rest); err != nil {
		return nil, err
	}
	var lines []string
	if own = strings.TrimRight(own, "\r\n\t "); own != "" {
		lines = strings.Split(strings.ReplaceAll(own, "\r\n", "\n"), "\n")
	}
	command, env := f.values(s)
	if len(env) > 0 && inlineEnv.MatchString(own) {
		return nil, errByHand
	}
	lines, err := put(lines, "", command)
	if err != nil {
		return nil, err
	}
	if lines, err = put(lines, ".env", env); err != nil {
		return nil, err
	}
	if rest = strings.TrimRight(rest, "\r\n\t "); rest != "" {
		rest += "\n\n"
	}
	return []byte(rest + strings.Join(lines, "\n") + "\n"), nil
}

func (f tomlFormat) disconnect(config []byte) ([]byte, error) {
	own, rest := f.cut(string(config))
	if own == "" {
		return config, f.check(string(config))
	}
	if rest = strings.TrimRight(rest, "\r\n\t "); rest != "" {
		rest += "\n"
	}
	return []byte(rest), nil
}
