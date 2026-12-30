package tui

import (
	"fmt"
	"image/color"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// plain makes stored text safe to draw. Agents write the memories, and an
// escape sequence in one could otherwise take control of the terminal.
func plain(s string) string {
	s = strings.ReplaceAll(ansi.Strip(s), "\t", "    ")
	return strings.Map(func(r rune) rune {
		if r != '\n' && unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
}

// fit cuts or pads a line to an exact width.
func fit(s string, width int) string {
	s = ansi.Truncate(s, max(width, 0), "…")
	return s + strings.Repeat(" ", max(width-ansi.StringWidth(s), 0))
}

// spread puts one text at each end of a line. The left one gives way.
func spread(left, right string, width int) string {
	return fit(left, width-ansi.StringWidth(right)) + right
}

// pane draws a box of the given outer size with labels in its border.
func pane(title, footer string, lines []string, width, height int, border, label color.Color) string {
	edge, text := fg(border), fg(label).Bold(true)
	rule := func(left, right, s string, atEnd bool) string {
		if s = ansi.Truncate(s, max(width-6, 0), "…"); s != "" {
			s = " " + s + " "
		}
		fill := strings.Repeat("─", max(width-3-ansi.StringWidth(s), 0))
		if atEnd {
			return edge.Render(left+fill) + text.Render(s) + edge.Render("─"+right)
		}
		return edge.Render(left+"─") + text.Render(s) + edge.Render(fill+right)
	}
	out := []string{rule("╭", "╮", title, false)}
	for i := range height - 2 {
		line := ""
		if i < len(lines) {
			line = lines[i]
		}
		out = append(out, edge.Render("│")+fit(line, width-2)+edge.Render("│"))
	}
	return strings.Join(append(out, rule("╰", "╯", footer, true)), "\n")
}

func center(lines []string, width, height int) []string {
	out := make([]string, max((height-len(lines))/2, 0))
	for _, line := range lines {
		out = append(out, strings.Repeat(" ", max((width-ansi.StringWidth(line))/2, 0))+line)
	}
	return out
}

func age(d time.Duration) string {
	switch {
	case d < time.Minute:
		return ""
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	return fmt.Sprintf("%dd", int(d.Hours()/24))
}

var variants = map[rune]string{
	'a': "[aá]", 'e': "[eé]", 'i': "[ií]", 'o': "[oó]", 'u': "[uúü]", 'n': "[nñ]",
	'á': "[aá]", 'é': "[eé]", 'í': "[ií]", 'ó': "[oó]", 'ú': "[uúü]", 'ü': "[uúü]", 'ñ': "[nñ]",
}

// highlighter matches the words of a search, or is nil if there are none.
func highlighter(query string) *regexp.Regexp {
	var words []string
	for _, w := range strings.FieldsFunc(strings.ToLower(query), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	}) {
		if utf8.RuneCountInString(w) < 3 {
			continue
		}
		var b strings.Builder
		for _, r := range w {
			if v, ok := variants[r]; ok {
				b.WriteString(v)
			} else {
				b.WriteRune(r)
			}
		}
		words = append(words, b.String())
	}
	if len(words) == 0 {
		return nil
	}
	return regexp.MustCompile("(?i)" + strings.Join(words, "|"))
}

func (t theme) paint(s string, style lipgloss.Style, marks *regexp.Regexp) string {
	if marks == nil {
		return style.Render(s)
	}
	var b strings.Builder
	last := 0
	for _, m := range marks.FindAllStringIndex(s, -1) {
		if m[0] > last {
			b.WriteString(style.Render(s[last:m[0]]))
		}
		b.WriteString(style.Foreground(t.surface).Bold(true).Underline(true).Render(s[m[0]:m[1]]))
		last = m[1]
	}
	if last < len(s) {
		b.WriteString(style.Render(s[last:]))
	}
	return b.String()
}

var inlineMarks = regexp.MustCompile("`[^`]+`|\\*\\*[^*]+\\*\\*")

// inline is paint for prose, where code and strong text stand out.
func (t theme) inline(s string, style lipgloss.Style, marks *regexp.Regexp) string {
	var b strings.Builder
	last := 0
	for _, m := range inlineMarks.FindAllStringIndex(s, -1) {
		b.WriteString(t.paint(s[last:m[0]], style, marks))
		special := style.Bold(true)
		if s[m[0]] == '`' {
			special = style.Foreground(t.code)
		}
		b.WriteString(t.paint(s[m[0]:m[1]], special, marks))
		last = m[1]
	}
	return b.String() + t.paint(s[last:], style, marks)
}

// markdown colors headings, lists, quotes and code. The text itself is not
// changed: what you read is what was saved.
func (t theme) markdown(content string, width int, marks *regexp.Regexp) []string {
	var out []string
	inCode := false
	for line := range strings.SplitSeq(plain(content), "\n") {
		trimmed := strings.TrimSpace(line)
		fence := strings.HasPrefix(trimmed, "```")
		if fence || inCode {
			gutter, style := fg(t.deep).Render("▎ "), fg(t.code)
			if fence {
				inCode = !inCode
				style = fg(t.dim)
			}
			for l := range strings.SplitSeq(ansi.Hardwrap(line, max(width-2, 1), true), "\n") {
				out = append(out, gutter+t.paint(l, style, marks))
			}
			continue
		}
		style := fg(t.text)
		switch {
		case strings.HasPrefix(trimmed, "#") && strings.HasPrefix(strings.TrimLeft(trimmed, "#"), " "):
			style = fg(t.water).Bold(true)
		case strings.HasPrefix(trimmed, ">"):
			style = fg(t.dim).Italic(true)
		}
		bullet := strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ")
		for i, l := range strings.Split(ansi.Wrap(line, max(width, 1), ""), "\n") {
			if at := strings.IndexAny(l, "-*"); bullet && i == 0 && at >= 0 {
				out = append(out, l[:at]+fg(t.water).Bold(true).Render(l[at:at+1])+t.inline(l[at+1:], style, marks))
				continue
			}
			out = append(out, t.inline(l, style, marks))
		}
	}
	return out
}
