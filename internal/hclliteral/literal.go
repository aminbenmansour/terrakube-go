// Package hclliteral validates the HCL literal values Terraform and OpenTofu
// CLIs send as run variables and decodes string literals for -var arguments.
// It ports upstream's CliRunVariables.Reader.
package hclliteral

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ErrInvalid marks a value that is not a valid HCL literal.
var ErrInvalid = errors.New("not a valid HCL literal")

var (
	namePattern       = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*$`)
	numberPattern     = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?([eE][+-]?[0-9]+)?`)
	identifierPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*`)
)

// Literal is a parsed run variable literal. Decoded is the string value for
// quoted strings and heredocs, and the literal itself for every other form.
type Literal struct {
	Decoded  string
	IsString bool
}

// ValidName reports whether name is a Terraform variable name.
func ValidName(name string) bool {
	return namePattern.MatchString(name)
}

// Parse validates one HCL literal.
func Parse(text string) (Literal, error) {
	reader := &reader{text: []rune(text)}
	if strings.HasPrefix(text, "<<") {
		decoded, err := reader.heredoc()
		if err != nil {
			return Literal{}, err
		}
		if reader.at != len(reader.text) {
			return Literal{}, ErrInvalid
		}
		return Literal{Decoded: decoded, IsString: true}, nil
	}
	decoded, isString, err := reader.value(true)
	if err != nil {
		return Literal{}, err
	}
	reader.skipSpace()
	if reader.at != len(reader.text) {
		return Literal{}, ErrInvalid
	}
	if !isString {
		return Literal{Decoded: text}, nil
	}
	return Literal{Decoded: decoded, IsString: true}, nil
}

type reader struct {
	text []rune
	at   int
}

// value reads one HCL literal. The decoded string is only meaningful when
// isString is true; structured top-level literals report their original text.
func (r *reader) value(top bool) (decoded string, isString bool, err error) {
	r.skipSpace()
	if r.at >= len(r.text) {
		return "", false, ErrInvalid
	}
	c := r.text[r.at]
	switch {
	case c == '"':
		decoded, err = r.quoted()
		return decoded, true, err
	case c == '[':
		if err := r.tuple(); err != nil {
			return "", false, err
		}
		return r.topText(top), false, nil
	case c == '{':
		if err := r.object(); err != nil {
			return "", false, err
		}
		return r.topText(top), false, nil
	case c == '-' || unicode.IsDigit(c):
		if err := r.number(); err != nil {
			return "", false, err
		}
		return r.topText(top), false, nil
	}
	for _, word := range []string{"true", "false", "null"} {
		if r.hasPrefix(word) && !r.identifierChar(r.at+len(word)) {
			r.at += len(word)
			return r.topText(top), false, nil
		}
	}
	return "", false, ErrInvalid
}

func (r *reader) topText(top bool) string {
	if !top {
		return ""
	}
	return string(r.text)
}

func (r *reader) hasPrefix(word string) bool {
	runes := []rune(word)
	if r.at+len(runes) > len(r.text) {
		return false
	}
	for i, c := range runes {
		if r.text[r.at+i] != c {
			return false
		}
	}
	return true
}

func (r *reader) identifierChar(index int) bool {
	if index < 0 || index >= len(r.text) {
		return false
	}
	c := r.text[index]
	return unicode.IsLetter(c) || unicode.IsDigit(c) || c == '_' || c == '-'
}

func (r *reader) number() error {
	rest := string(r.text[r.at:])
	location := numberPattern.FindStringIndex(rest)
	if location == nil || location[0] != 0 {
		return ErrInvalid
	}
	end := r.at + utf8.RuneCountInString(rest[:location[1]])
	if r.identifierChar(end) {
		return ErrInvalid
	}
	r.at = end
	return nil
}

func (r *reader) tuple() error {
	r.at++
	expectValue := true
	for {
		r.skipSpaceAndNewlines()
		if r.at >= len(r.text) {
			return ErrInvalid
		}
		if r.text[r.at] == ']' {
			r.at++
			return nil
		}
		if !expectValue {
			return ErrInvalid
		}
		if _, _, err := r.value(false); err != nil {
			return err
		}
		expectValue = r.separator()
	}
}

func (r *reader) object() error {
	r.at++
	expectEntry := true
	for {
		r.skipSpaceAndNewlines()
		if r.at >= len(r.text) {
			return ErrInvalid
		}
		if r.text[r.at] == '}' {
			r.at++
			return nil
		}
		if !expectEntry {
			return ErrInvalid
		}
		if err := r.key(); err != nil {
			return err
		}
		r.skipSpace()
		if r.at >= len(r.text) || (r.text[r.at] != '=' && r.text[r.at] != ':') {
			return ErrInvalid
		}
		r.at++
		if _, _, err := r.value(false); err != nil {
			return err
		}
		expectEntry = r.separator()
	}
}

func (r *reader) separator() bool {
	r.skipSpace()
	if r.at < len(r.text) && r.text[r.at] == ',' {
		r.at++
		return true
	}
	return r.at < len(r.text) && (r.text[r.at] == '\n' || r.text[r.at] == '\r')
}

func (r *reader) key() error {
	if r.at < len(r.text) && r.text[r.at] == '"' {
		_, err := r.quoted()
		return err
	}
	rest := string(r.text[r.at:])
	location := identifierPattern.FindStringIndex(rest)
	if location == nil || location[0] != 0 {
		return ErrInvalid
	}
	r.at += utf8.RuneCountInString(rest[:location[1]])
	return nil
}

func (r *reader) quoted() (string, error) {
	var out strings.Builder
	i := r.at + 1
	for i < len(r.text) {
		c := r.text[i]
		if c == '"' {
			r.at = i + 1
			return out.String(), nil
		}
		if c == '\n' || c == '\r' {
			return "", ErrInvalid
		}
		if c == '\\' {
			next, err := r.escape(i, &out)
			if err != nil {
				return "", err
			}
			i = next
			continue
		}
		next, ok := templateCharacter(r.text, i, &out)
		if !ok {
			return "", ErrInvalid
		}
		i = next
	}
	return "", ErrInvalid
}

func templateCharacter(text []rune, i int, out *strings.Builder) (int, bool) {
	c := text[i]
	if (c == '$' || c == '%') && i+2 < len(text) && text[i+1] == c && text[i+2] == '{' {
		out.WriteRune(c)
		out.WriteRune('{')
		return i + 3, true
	}
	if (c == '$' || c == '%') && i+1 < len(text) && text[i+1] == '{' {
		return i, false
	}
	out.WriteRune(c)
	return i + 1, true
}

func (r *reader) escape(i int, out *strings.Builder) (int, error) {
	if i+1 >= len(r.text) {
		return 0, ErrInvalid
	}
	switch next := r.text[i+1]; next {
	case 'n':
		out.WriteByte('\n')
	case 'r':
		out.WriteByte('\r')
	case 't':
		out.WriteByte('\t')
	case '"':
		out.WriteByte('"')
	case '\\':
		out.WriteByte('\\')
	case 'u', 'U':
		digits := 4
		if next == 'U' {
			digits = 8
		}
		end := i + 2 + digits
		if end > len(r.text) {
			return 0, ErrInvalid
		}
		value, err := strconv.ParseUint(string(r.text[i+2:end]), 16, 32)
		if err != nil || value > utf8.MaxRune {
			return 0, ErrInvalid
		}
		out.WriteRune(rune(value))
		return end, nil
	default:
		return 0, ErrInvalid
	}
	return i + 2, nil
}

func (r *reader) heredoc() (string, error) {
	i := 2
	indented := i < len(r.text) && r.text[i] == '-'
	if indented {
		i++
	}
	markerStart := i
	for i < len(r.text) && (unicode.IsLetter(r.text[i]) || unicode.IsDigit(r.text[i]) || r.text[i] == '_') {
		i++
	}
	marker := r.text[markerStart:i]
	if len(marker) == 0 || unicode.IsDigit(marker[0]) {
		return "", ErrInvalid
	}
	if i < len(r.text) && r.text[i] == '\r' {
		i++
	}
	if i >= len(r.text) || r.text[i] != '\n' {
		return "", ErrInvalid
	}
	i++
	var lines []string
	markerText := string(marker)
	for {
		if i > len(r.text) {
			return "", ErrInvalid
		}
		end := -1
		for j := i; j < len(r.text); j++ {
			if r.text[j] == '\n' {
				end = j
				break
			}
		}
		last := end < 0
		lineEnd := len(r.text)
		if !last {
			lineEnd = end
		}
		lineRunes := r.text[i:lineEnd]
		if len(lineRunes) > 0 && lineRunes[len(lineRunes)-1] == '\r' {
			lineRunes = lineRunes[:len(lineRunes)-1]
		}
		line := string(lineRunes)
		candidate := line
		if indented {
			candidate = strings.TrimLeftFunc(line, unicode.IsSpace)
		}
		if candidate == markerText {
			if last {
				r.at = len(r.text)
			} else {
				r.at = end + 1
			}
			r.skipSpaceAndNewlines()
			break
		}
		if last {
			return "", ErrInvalid
		}
		lines = append(lines, line)
		i = end + 1
	}
	if indented {
		lines = removeIndentation(lines)
	}
	var out strings.Builder
	for _, line := range lines {
		runes := []rune(line)
		j := 0
		for j < len(runes) {
			next, ok := templateCharacter(runes, j, &out)
			if !ok {
				return "", ErrInvalid
			}
			j = next
		}
		out.WriteByte('\n')
	}
	return out.String(), nil
}

func removeIndentation(lines []string) []string {
	minimum := -1
	for _, line := range lines {
		if strings.TrimFunc(line, unicode.IsSpace) == "" {
			continue
		}
		spaces := 0
		for spaces < len(line) && line[spaces] == ' ' {
			spaces++
		}
		if minimum < 0 || spaces < minimum {
			minimum = spaces
		}
	}
	if minimum < 0 {
		minimum = 0
	}
	stripped := make([]string, len(lines))
	for i, line := range lines {
		remove := 0
		for remove < minimum && remove < len(line) && line[remove] == ' ' {
			remove++
		}
		stripped[i] = line[remove:]
	}
	return stripped
}

func (r *reader) skipSpace() {
	for r.at < len(r.text) && (r.text[r.at] == ' ' || r.text[r.at] == '\t') {
		r.at++
	}
}

func (r *reader) skipSpaceAndNewlines() {
	for r.at < len(r.text) && unicode.IsSpace(r.text[r.at]) {
		r.at++
	}
}
