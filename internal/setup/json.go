package setup

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/tailscale/hujson"
)

// jsonFormat is for clients that keep an object with all their servers. Only
// that part of the file changes: the rest keeps its order, its comments and its
// spaces.
type jsonFormat struct {
	keys  []string // where the servers are
	typed bool     // each one says that it is of type stdio
}

type jsonServer struct {
	Type    string            `json:"type,omitempty"`
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env,omitempty"`
}

func (f jsonFormat) entry(s Server) any {
	e := jsonServer{Command: s.Command, Args: s.Args, Env: s.Env}
	if f.typed {
		e.Type = "stdio"
	}
	return e
}

func (f jsonFormat) state(config []byte, s Server) (State, error) {
	return stateAt(config, f.keys, f.entry(s))
}

func (f jsonFormat) connect(config []byte, s Server) ([]byte, error) {
	return setAt(config, f.keys, f.entry(s))
}

func (f jsonFormat) disconnect(config []byte) ([]byte, error) {
	return removeAt(config, f.keys)
}

// openCodeFormat is for OpenCode. Version 1 has the servers in "mcp", and version
// 2 in "mcp.servers".
type openCodeFormat struct{}

type openCodeServer struct {
	Type        string            `json:"type"`
	Command     []string          `json:"command"`
	Environment map[string]string `json:"environment,omitempty"`
}

func (openCodeFormat) entry(s Server) any {
	return openCodeServer{"local", append([]string{s.Command}, s.Args...), s.Env}
}

func (openCodeFormat) keys(config []byte) []string {
	root, err := parse(config)
	if err != nil {
		return []string{"mcp"} // whoever uses it finds the error again
	}
	if mcp, err := object(root, []string{"mcp"}); err == nil && mcp != nil {
		for _, m := range mcp.Members {
			if key := keyOf(m); key != "servers" && key != "timeout" {
				return []string{"mcp"}
			}
		}
	}
	return []string{"mcp", "servers"}
}

func (f openCodeFormat) state(config []byte, s Server) (State, error) {
	return stateAt(config, f.keys(config), f.entry(s))
}

func (f openCodeFormat) connect(config []byte, s Server) ([]byte, error) {
	return setAt(config, f.keys(config), f.entry(s))
}

func (f openCodeFormat) disconnect(config []byte) ([]byte, error) {
	return removeAt(config, f.keys(config))
}

func parse(config []byte) (*hujson.Value, error) {
	if len(bytes.TrimSpace(config)) == 0 {
		config = []byte("{}\n")
	}
	root, err := hujson.Parse(config)
	if err != nil {
		return nil, fmt.Errorf("the file is not valid JSON: %w", err)
	}
	if _, ok := root.Value.(*hujson.Object); !ok {
		return nil, errors.New("the file is not a JSON object")
	}
	return &root, nil
}

func keyOf(m hujson.ObjectMember) string {
	return m.Name.Value.(hujson.Literal).String()
}

func find(o *hujson.Object, key string) int {
	return slices.IndexFunc(o.Members, func(m hujson.ObjectMember) bool { return keyOf(m) == key })
}

// object returns the object at some keys, or nil if it does not exist.
func object(root *hujson.Value, keys []string) (*hujson.Object, error) {
	o := root.Value.(*hujson.Object)
	for _, key := range keys {
		i := find(o, key)
		if i < 0 {
			return nil, nil
		}
		next, ok := o.Members[i].Value.Value.(*hujson.Object)
		if !ok {
			return nil, fmt.Errorf("%q is not an object", key)
		}
		o = next
	}
	return o, nil
}

func stateAt(config []byte, keys []string, want any) (State, error) {
	root, err := parse(config)
	if err != nil {
		return Disconnected, err
	}
	o, err := object(root, keys)
	if o == nil || err != nil {
		return Disconnected, err
	}
	i := find(o, name)
	if i < 0 {
		return Disconnected, nil
	}
	have := o.Members[i].Value.Clone()
	have.Standardize()
	var a, b any
	wanted, err := json.Marshal(want)
	if err != nil {
		return Disconnected, err
	}
	if json.Unmarshal(have.Pack(), &a) != nil || json.Unmarshal(wanted, &b) != nil {
		return Outdated, nil
	}
	// What else the person added, such as a timeout, does not matter.
	ours, _ := b.(map[string]any)
	theirs, _ := a.(map[string]any)
	for key, value := range ours {
		if fmt.Sprint(theirs[key]) != fmt.Sprint(value) && key != "type" {
			return Outdated, nil
		}
	}
	return Connected, nil
}

// style is how a file separates its members.
type style struct {
	unit    string // of indentation
	newline string // empty if everything is in one line
}

func styleOf(root *hujson.Value) style {
	o := root.Value.(*hujson.Object)
	if len(o.Members) == 0 {
		return style{"  ", "\n"}
	}
	before := string(o.Members[0].Name.BeforeExtra)
	i := strings.LastIndex(before, "\n")
	if i < 0 {
		return style{}
	}
	if unit := before[i+1:]; unit != "" && strings.TrimLeft(unit, " \t") == "" {
		return style{unit, "\n"}
	}
	return style{"  ", "\n"}
}

func (s style) indent(depth int) string {
	return s.newline + strings.Repeat(s.unit, depth)
}

func setAt(config []byte, keys []string, entry any) ([]byte, error) {
	root, err := parse(config)
	if err != nil {
		return nil, err
	}
	standard := root.IsStandard()
	look := styleOf(root)
	o := root.Value.(*hujson.Object)
	for depth, key := range keys {
		i := find(o, key)
		if i < 0 {
			add(o, key, hujson.Value{Value: &hujson.Object{}}, look, depth+1)
			i = len(o.Members) - 1
		}
		next, ok := o.Members[i].Value.Value.(*hujson.Object)
		if !ok {
			return nil, fmt.Errorf("%q is not an object", key)
		}
		o = next
	}

	depth := len(keys) + 1
	var data []byte
	if look.newline == "" {
		data, err = json.Marshal(entry)
	} else {
		data, err = json.MarshalIndent(entry, strings.Repeat(look.unit, depth), look.unit)
	}
	if err != nil {
		return nil, err
	}
	value, err := hujson.Parse(data)
	if err != nil {
		return nil, err
	}
	if i := find(o, name); i >= 0 {
		merge(&o.Members[i].Value, value, look, depth+1)
	} else {
		add(o, name, value, look, depth)
	}
	out := root.Pack()
	check, err := hujson.Parse(out)
	if state, _ := stateAt(out, keys, entry); err != nil || state != Connected || standard && !check.IsStandard() {
		return nil, errors.New("could not edit the file safely, so it was not changed")
	}
	return out, nil
}

// merge updates a server and keeps what else the person wrote in it.
func merge(old *hujson.Value, value hujson.Value, look style, depth int) {
	have, ok := old.Value.(*hujson.Object)
	if !ok {
		old.Value = value.Value
		return
	}
	for _, m := range value.Value.(*hujson.Object).Members {
		if i := find(have, keyOf(m)); i >= 0 {
			have.Members[i].Value.Value = m.Value.Value
		} else {
			add(have, keyOf(m), hujson.Value{Value: m.Value.Value}, look, depth)
		}
	}
}

// add puts a member at the end of an object that is depth levels deep.
func add(o *hujson.Object, key string, value hujson.Value, look style, depth int) {
	m := hujson.ObjectMember{Name: hujson.Value{Value: hujson.String(key)}, Value: value}
	before, end := look.indent(depth), look.indent(depth-1)
	// A comment after the last member stays with it.
	if comment := strings.TrimRight(string(o.AfterExtra), " \t\r\n"); comment != "" {
		if look.newline == "" {
			comment += "\n" // or it would hide the new member
		}
		before = comment + before
		o.AfterExtra = hujson.Extra(end)
	}
	n := len(o.Members)
	if n == 0 {
		o.AfterExtra = hujson.Extra(end)
	} else if o.Members[n-1].Value.AfterExtra != nil {
		m.Value.AfterExtra = hujson.Extra{} // this is how hujson notes a comma after the last one
	}
	m.Name.BeforeExtra = hujson.Extra(before)
	if look.newline != "" {
		m.Value.BeforeExtra = hujson.Extra(" ")
	}
	o.Members = append(o.Members, m)
}

func removeAt(config []byte, keys []string) ([]byte, error) {
	root, err := parse(config)
	if err != nil {
		return nil, err
	}
	o, err := object(root, keys)
	if err != nil {
		return nil, err
	}
	if o == nil {
		return config, nil
	}
	i := find(o, name)
	if i < 0 {
		return config, nil
	}
	gone := o.Members[i]
	o.Members = slices.Delete(o.Members, i, i+1)
	next := &o.AfterExtra
	if i < len(o.Members) {
		next = &o.Members[i].Name.BeforeExtra
	} else if i > 0 {
		last := &o.Members[i-1].Value
		if gone.Value.AfterExtra == nil {
			*next, last.AfterExtra = append(last.AfterExtra, *next...), nil
		} else if last.AfterExtra == nil {
			last.AfterExtra = hujson.Extra{}
		}
	}
	// A comment on the line above belongs to the member of that line.
	if comment, _, _ := strings.Cut(string(gone.Name.BeforeExtra), "\n"); strings.TrimSpace(comment) != "" {
		*next = append(hujson.Extra(comment), *next...)
	}
	if len(o.Members) == 0 && len(bytes.TrimSpace(o.AfterExtra)) == 0 {
		o.AfterExtra = nil
	}
	return root.Pack(), nil
}
