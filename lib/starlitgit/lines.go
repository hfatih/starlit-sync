// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
package starlitgit

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

const bom = "\ufeff"
const maxLineEdits = 10000

var errSelection = errors.New("Invalid line selection. Compare again.")
var hunkHeader = regexp.MustCompile("(?m)^@@ -([0-9]+)(?:,([0-9]+))? \\+([0-9]+)(?:,([0-9]+))? @@")

// Edit describes a single replacement, addition or deletion. Line numbers
// start at one. Zero means that the line does not exist on that side.
type Edit struct {
	ID      string `json:"id"`
	OldLine int    `json:"oldLine"`
	NewLine int    `json:"newLine"`
	Old     string `json:"old"`
	New     string `json:"new"`
	OldEOF  bool   `json:"oldEOF,omitempty"`
	NewEOF  bool   `json:"newEOF,omitempty"`
	offset  int
	setting string // single-valued .cfg setting that Git split into +/- rows
}

func splitLines(b []byte) []string {
	lines := strings.SplitAfter(strings.TrimPrefix(string(b), bom), "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func body(s string) string {
	return strings.TrimSuffix(strings.TrimSuffix(s, "\r\n"), "\n")
}

// Include the variable or resource name in the key for FiveM commands.
func lineKey(line string) string {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return ""
	}
	if len(fields) > 1 {
		switch fields[0] {
		case "set", "setr", "sets", "ensure", "start", "stop", "restart", "exec":
			return fields[0] + " " + fields[1]
		}
	}
	name, _, _ := strings.Cut(fields[0], "=")
	return name
}

// Do not treat two access rules, bindings or resource commands as a value
// change just because they start with the same verb. If a quoted argument
// spans words, keep the rows separate rather than guessing its boundaries.
func configKey(line string) string {
	fields := strings.Fields(line)
	if len(fields) == 0 || strings.HasPrefix(fields[0], "//") || fields[0][0] == '#' || fields[0][0] == ';' {
		return ""
	}
	n := 1
	switch strings.ToLower(fields[0]) {
	case "set", "setr", "sets", "ensure", "start", "stop", "restart", "exec":
		n = 2
	case "add_ace", "remove_ace", "add_principal", "remove_principal", "bind", "unbind":
		n = 3
	case "rbind", "add_convar_permission":
		n = 4
	case "endpoint_add_tcp", "endpoint_add_udp":
		return ""
	default:
		name, _, _ := strings.Cut(fields[0], "=")
		return name
	}
	if len(fields) < n {
		return ""
	}
	for _, arg := range fields[1:n] {
		if strings.ContainsAny(arg, "\"'") && (len(arg) < 2 || arg[0] != arg[len(arg)-1] || (arg[0] != '"' && arg[0] != '\'')) {
			return ""
		}
	}
	return strings.Join(fields[:n], " ")
}

func settingName(line string) string {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return ""
	}
	name, _, assignment := strings.Cut(fields[0], "=")
	if strings.HasPrefix(name, "#") || strings.HasPrefix(name, ";") || strings.HasPrefix(name, "//") {
		return ""
	}
	name = strings.ToLower(name)
	switch name {
	case "set", "setr", "sets":
		if len(fields) > 1 && configKey(line) != "" {
			return strings.ToLower(strings.Trim(fields[1], "\"'"))
		}
	case "port", "name", "slots", "mode", "trace":
		return name
	default:
		if assignment || (len(fields) > 1 && fields[1] == "=") || strings.HasPrefix(name, "sv_") {
			return name
		}
	}
	return ""
}

// A removed setting and a new one can leave a hunk the same length. Match
// only unambiguous keys in order, so picking a value cannot delete another
// setting at the same line number. Unmatched rows stay independently selectable.
func configEdits(old, next []string, add func(bool, bool)) {
	positions := make(map[string]int, len(next))
	for i, line := range next {
		key := configKey(line)
		if _, exists := positions[key]; exists || key == "" {
			positions[key] = -1
		} else {
			positions[key] = i
		}
	}
	counts := make(map[string]int, len(old))
	for _, line := range old {
		counts[configKey(line)]++
	}
	cursor := 0
	for _, line := range old {
		key := configKey(line)
		pos, ok := positions[key]
		if !ok || pos < cursor || counts[key] != 1 {
			add(true, false)
			continue
		}
		for cursor < pos {
			add(false, true)
			cursor++
		}
		add(true, true)
		cursor++
	}
	for cursor < len(next) {
		add(false, true)
		cursor++
	}
}

// A zero-length Git range points at the preceding line. Other ranges
// point at the first affected line.
func span(start, count string) (int, int) {
	pos, _ := strconv.Atoi(start)
	n := 1
	if count != "" {
		n, _ = strconv.Atoi(count)
	}
	if n > 0 {
		pos--
	}
	return pos, n
}

// Source is the review path or the immutable commit:path for a restore.
func (g repository) edits(ctx context.Context, data contents, source string) ([]Edit, error) {
	normalize := func(b []byte) []byte {
		b = bytes.TrimPrefix(b, []byte(bom))
		if bytes.IndexByte(b, '\r') < 0 {
			return b
		}
		return bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
	}
	for _, b := range [][]byte{data.before, data.after} {
		if len(b) > 512<<10 || !utf8.Valid(b) || bytes.IndexByte(b, 0) >= 0 {
			return nil, nil
		}
	}
	// Compute coordinates from Git, then read content from the original bytes.
	// A change of platform line endings must not mark every setting as edited.
	normalized := contents{normalize(data.before), normalize(data.after)}
	// A bare CR can hide multiple settings in a single apparent Git line.
	if bytes.IndexByte(normalized.before, '\r') >= 0 || bytes.IndexByte(normalized.after, '\r') >= 0 {
		return nil, nil
	}
	diff, err := g.diffContext(ctx, normalized, "--unified=0")
	if err != nil || diff == "" {
		return nil, err
	}
	old, newLines := splitLines(data.before), splitLines(data.after)
	config := strings.HasSuffix(strings.ToLower(source), ".cfg")
	// Bind coordinates to this exact comparison, including missing vs empty.
	scope := sum(fmt.Appendf(nil, "%s\x00%s\x00%t:%s:%t:%s", g.dir, source,
		data.before == nil, sum(data.before), data.after == nil, sum(data.after)))
	var result []Edit
	for _, m := range hunkHeader.FindAllStringSubmatch(diff, maxLineEdits+1) {
		a, n := span(m[1], m[2])
		b, k := span(m[3], m[4])
		if a < 0 || b < 0 || a+n > len(old) || b+k > len(newLines) {
			return nil, errSelection
		}
		add := func(remove, insert bool) {
			e := Edit{offset: a}
			if remove {
				e.OldLine = a + 1
				e.Old = body(old[a])
				e.OldEOF = !strings.HasSuffix(old[a], "\n")
				a++
			}
			if insert {
				e.NewLine = b + 1
				e.New = body(newLines[b])
				e.NewEOF = !strings.HasSuffix(newLines[b], "\n")
				b++
			}
			if config && remove != insert {
				e.setting = settingName(e.Old + e.New)
			}
			e.ID = sum(fmt.Appendf(nil, "%s:%d:%d:%d", scope, e.offset, e.OldLine, e.NewLine))[:32]
			result = append(result, e)
		}
		if len(result)+max(n, k) > maxLineEdits {
			return nil, nil
		}
		if config && n > 0 && k > 0 {
			configEdits(old[a:a+n], newLines[b:b+k], add)
			if len(result) > maxLineEdits {
				return nil, nil
			}
			continue
		}
		for n > 0 && k > 0 && (n == k || lineKey(old[a]) == lineKey(newLines[b])) {
			add(true, true)
			n--
			k--
		}
		tail := 0
		for n > 0 && k > 0 && lineKey(old[a+n-1]) == lineKey(newLines[b+k-1]) {
			n--
			k--
			tail++
		}
		if len(result)+n+k+tail > maxLineEdits {
			return nil, nil
		}
		for range n {
			add(true, false)
		}
		for range k {
			add(false, true)
		}
		for range tail {
			add(true, true)
		}
	}
	return result, nil
}

// A setting moved across a hunk may appear as two independent edits. Never
// create more copies than either file contains. Unchanged rows cancel out.
func checkSettings(edits []Edit, chosen map[string]bool) error {
	type counts struct{ old, next, merged int }
	settings := make(map[string]counts)
	for _, e := range edits {
		if e.setting == "" {
			continue
		}
		c := settings[e.setting]
		if e.OldLine != 0 {
			c.old++
			if !chosen[e.ID] {
				c.merged++
			}
		} else {
			c.next++
			if chosen[e.ID] {
				c.merged++
			}
		}
		settings[e.setting] = c
	}
	for key, c := range settings {
		if c.merged > max(c.old, c.next) {
			return fmt.Errorf("Select the removal and addition together to avoid a duplicate setting: %s", key)
		}
	}
	return nil
}

func applyLines(data contents, edits []Edit, ids []string) ([]byte, error) {
	if len(ids) == 0 || len(ids) > len(edits) {
		return nil, errSelection
	}
	chosen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if chosen[id] {
			return nil, errSelection
		}
		chosen[id] = true
	}
	if err := checkSettings(edits, chosen); err != nil {
		return nil, err
	}
	old, newLines := splitLines(data.before), splitLines(data.after)
	eol := "\n"
	if bytes.Contains(data.before, []byte("\r\n")) || (len(data.before) == 0 && bytes.Contains(data.after, []byte("\r\n"))) {
		eol = "\r\n"
	}
	var out bytes.Buffer
	if bytes.HasPrefix(data.before, []byte(bom)) || (len(data.before) == 0 && bytes.HasPrefix(data.after, []byte(bom))) {
		out.WriteString(bom)
	}
	// Preserve unselected bytes verbatim. Joining a new row after an
	// unterminated final line needs exactly one separator.
	pending := ""
	write := func(s, sep string) {
		if pending != "" {
			out.WriteString(pending)
			pending = ""
		}
		out.WriteString(s)
		if !strings.HasSuffix(s, "\n") {
			pending = sep
		}
	}
	cursor := 0
	for _, e := range edits {
		if !chosen[e.ID] {
			continue
		}
		delete(chosen, e.ID)
		for _, line := range old[cursor:e.offset] {
			write(line, eol)
		}
		cursor = e.offset
		if e.OldLine != 0 {
			cursor++
		}
		if e.NewLine != 0 {
			line := newLines[e.NewLine-1]
			sep := eol
			if e.OldLine > 0 && !e.OldEOF {
				sep = "\n"
				if strings.HasSuffix(old[e.offset], "\r\n") {
					sep = "\r\n"
				}
			}
			if !e.NewEOF {
				line = body(line) + sep
			}
			write(line, sep)
		}
	}
	for _, line := range old[cursor:] {
		write(line, eol)
	}
	if len(chosen) > 0 || bytes.Equal(out.Bytes(), data.before) {
		return nil, errSelection
	}
	return out.Bytes(), nil
}

// A client can only choose edit IDs. Recompute them against the verified
// inputs and snapshot the merged result, never unselected test contents.
func (g repository) prepareLines(ctx context.Context, files []Change, blobs []contents) error {
	var size int64
	for i, c := range files {
		if c.Lines != nil {
			edits, err := g.edits(ctx, blobs[i], c.Path)
			if err != nil {
				return err
			}
			merged, err := applyLines(blobs[i], edits, c.Lines)
			if err != nil {
				return err
			}
			blobs[i].after = merged
			files[i].Source = c.After
			files[i].Total = len(edits)
			files[i].After = sum(merged)
			files[i].Size = int64(len(merged))
			if c.After == "" && len(c.Lines) == len(edits) {
				blobs[i].after = nil
				files[i].After = ""
				files[i].Size = 0
			}
		}
		size += files[i].OldSize + files[i].Size
		if size > maxBatch {
			return errors.New("Size limit exceeded. Select fewer files or narrow the subfolder.")
		}
	}
	return nil
}
