package registry

import (
	"errors"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ErrHCLTooDeep is returned for a crafted file whose nesting exceeds the cap.
var ErrHCLTooDeep = errors.New("hcl nesting too deep")

// hclBlock is one top-level Terraform block and the raw text of its body.
type hclBlock struct {
	typ    string
	labels []string
	body   string
}

func (b hclBlock) label(index int) string {
	if index < len(b.labels) {
		return b.labels[index]
	}
	return ""
}

// topLevelBlocks finds every top-level block in Terraform HCL without parsing
// expressions. Strings, templates, heredocs and comments are skipped as opaque
// text so braces inside them do not change the nesting. It mirrors upstream's
// HclBlockScanner, which the module details page relies on.
func topLevelBlocks(source string) ([]hclBlock, error) {
	c := &hclCursor{s: source}
	var blocks []hclBlock
	parseHCLItems(c, false, map[string]string{}, &blocks)
	if c.err != nil {
		return nil, c.err
	}
	return blocks, nil
}

// blockAttributes returns the top-level attributes of a block body. Nested
// blocks are ignored.
func blockAttributes(body string) (map[string]string, error) {
	c := &hclCursor{s: body}
	attributes := map[string]string{}
	var ignored []hclBlock
	parseHCLItems(c, false, attributes, &ignored)
	if c.err != nil {
		return nil, c.err
	}
	return attributes, nil
}

// unquote turns a quoted string or heredoc expression into its text; anything
// else is returned as written.
func unquote(raw string) string {
	if strings.HasPrefix(raw, "<<") {
		lines := strings.Split(raw, "\n")
		if len(lines) < 2 {
			return ""
		}
		indent := 0
		if strings.HasPrefix(raw, "<<-") {
			indent = math.MaxInt
			for _, line := range lines[1 : len(lines)-1] {
				if strings.TrimSpace(line) != "" {
					indent = min(indent, leadingWhitespace(line))
				}
			}
		}
		var text strings.Builder
		for _, line := range lines[1 : len(lines)-1] {
			text.WriteString(line[min(indent, leadingWhitespace(line)):])
			text.WriteByte('\n')
		}
		return strings.TrimRightFunc(text.String(), unicode.IsSpace)
	}
	if len(raw) >= 2 && strings.HasPrefix(raw, "\"") && strings.HasSuffix(raw, "\"") {
		return unescapeHCL(raw[1 : len(raw)-1])
	}
	return raw
}

func leadingWhitespace(line string) int {
	return len(line) - len(strings.TrimLeftFunc(line, unicode.IsSpace))
}

// unescapeHCL resolves HCL string escapes in one left-to-right pass; unknown or
// malformed escapes are kept as written.
func unescapeHCL(s string) string {
	var out strings.Builder
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch != '\\' || i+1 == len(s) {
			out.WriteByte(ch)
			continue
		}
		next := s[i+1]
		switch next {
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
			if codePoint, ok := hexCodePoint(s, i+2, digits); ok {
				out.WriteRune(codePoint)
				i += digits
			} else {
				out.WriteByte(ch)
				out.WriteByte(next)
			}
		default:
			out.WriteByte(ch)
			out.WriteByte(next)
		}
		i++
	}
	return out.String()
}

func hexCodePoint(s string, from, digits int) (rune, bool) {
	if from+digits > len(s) {
		return 0, false
	}
	codePoint := 0
	for i := from; i < from+digits; i++ {
		digit := hexDigit(s[i])
		if digit < 0 {
			return 0, false
		}
		codePoint = codePoint*16 + digit
	}
	if codePoint > utf8.MaxRune || (codePoint >= 0xD800 && codePoint <= 0xDFFF) {
		return 0, false
	}
	return rune(codePoint), true
}

func hexDigit(ch byte) int {
	switch {
	case ch >= '0' && ch <= '9':
		return int(ch - '0')
	case ch >= 'a' && ch <= 'f':
		return int(ch-'a') + 10
	case ch >= 'A' && ch <= 'F':
		return int(ch-'A') + 10
	default:
		return -1
	}
}

const maxHCLNestingDepth = 64

type hclCursor struct {
	s     string
	i     int
	depth int
	err   error
}

func (c *hclCursor) eof() bool { return c.i >= len(c.s) }

func (c *hclCursor) peek() byte { return c.s[c.i] }

func (c *hclCursor) enter() {
	c.depth++
	if c.depth > maxHCLNestingDepth {
		c.err = ErrHCLTooDeep
	}
}

func (c *hclCursor) at(token string) bool { return strings.HasPrefix(c.s[c.i:], token) }

func (c *hclCursor) skipTrivia() {
	for !c.eof() {
		ch := c.peek()
		r, size := utf8.DecodeRuneInString(c.s[c.i:])
		switch {
		case unicode.IsSpace(r) || ch == ',':
			c.i += size
		case ch == '#' || c.at("//"):
			c.skipToEOL()
		case c.at("/*"):
			end := strings.Index(c.s[c.i+2:], "*/")
			if end < 0 {
				c.i = len(c.s)
			} else {
				c.i += 2 + end + 2
			}
		default:
			return
		}
	}
}

func (c *hclCursor) skipToEOL() {
	end := strings.IndexByte(c.s[c.i:], '\n')
	if end < 0 {
		c.i = len(c.s)
	} else {
		c.i += end
	}
}

func (c *hclCursor) identifier() string {
	start := c.i
	for !c.eof() {
		r, size := utf8.DecodeRuneInString(c.s[c.i:])
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '-' {
			break
		}
		c.i += size
	}
	return c.s[start:c.i]
}

// quoted consumes a quoted string starting at the opening quote and returns its
// raw content with the cursor after the closing quote.
func (c *hclCursor) quoted() string {
	start := c.i + 1
	c.i++
	for !c.eof() {
		ch := c.peek()
		switch {
		case ch == '\\':
			c.i += 2
		case ch == '"':
			content := c.s[start:c.i]
			c.i++
			return content
		case c.at("$${") || c.at("%%{"):
			c.i += 3
		case c.at("${") || c.at("%{"):
			c.i += 2
			c.enter()
			c.expressionAs(true)
			c.depth--
			if !c.eof() && c.peek() == '}' {
				c.i++
			}
		default:
			c.i++
		}
	}
	if start > len(c.s) {
		start = len(c.s)
	}
	return c.s[start:]
}

// skipHeredoc consumes a heredoc starting at << and leaves the cursor at the
// end of the closing-marker line.
func (c *hclCursor) skipHeredoc() {
	c.i += 2
	if !c.eof() && c.peek() == '-' {
		c.i++
	}
	markerStart := c.i
	for !c.eof() && !unicode.IsSpace(rune(c.peek())) {
		c.i++
	}
	marker := strings.TrimSpace(c.s[markerStart:c.i])
	if len(marker) >= 2 && strings.HasPrefix(marker, "\"") && strings.HasSuffix(marker, "\"") {
		marker = marker[1 : len(marker)-1]
	}
	c.skipToEOL()
	for !c.eof() {
		c.i++
		lineEnd := strings.IndexByte(c.s[c.i:], '\n')
		if lineEnd < 0 {
			lineEnd = len(c.s)
		} else {
			lineEnd += c.i
		}
		line := strings.TrimSpace(c.s[c.i:lineEnd])
		c.i = lineEnd
		if line == marker {
			return
		}
	}
}

func (c *hclCursor) expressionAs(template bool) string {
	start := c.i
	depth := 0
	for !c.eof() {
		ch := c.peek()
		switch {
		case ch == '"':
			c.quoted()
		case c.at("<<"):
			c.skipHeredoc()
		case ch == '#' || c.at("//"):
			if depth == 0 && !template {
				return strings.TrimSpace(c.s[start:c.i])
			}
			c.skipToEOL()
		case c.at("/*"):
			end := strings.Index(c.s[c.i+2:], "*/")
			if end < 0 {
				c.i = len(c.s)
			} else {
				c.i += 2 + end + 2
			}
		case ch == '{' || ch == '[' || ch == '(':
			depth++
			c.i++
		case ch == '}' || ch == ']' || ch == ')':
			if depth == 0 {
				return strings.TrimSpace(c.s[start:c.i])
			}
			depth--
			c.i++
		case (ch == '\n' || ch == ',') && depth == 0 && !template:
			return strings.TrimSpace(c.s[start:c.i])
		default:
			c.i++
		}
	}
	return strings.TrimSpace(c.s[start:c.i])
}

func (c *hclCursor) expression() string { return c.expressionAs(false) }

func parseHCLItems(c *hclCursor, insideBody bool, attributes map[string]string, blocks *[]hclBlock) {
	for c.err == nil {
		c.skipTrivia()
		if c.eof() {
			return
		}
		ch := c.peek()
		if ch == '}' {
			c.i++
			if insideBody {
				return
			}
			continue
		}
		if ch == '"' {
			c.quoted()
			continue
		}
		identifier := c.identifier()
		if identifier == "" {
			c.i++
			continue
		}
		c.skipTrivia()
		if !c.eof() && c.peek() == '=' {
			c.i++
			c.skipTrivia()
			attributes[identifier] = c.expression()
			continue
		}
		var labels []string
		for !c.eof() {
			if c.peek() == '"' {
				labels = append(labels, c.quoted())
			} else {
				label := c.identifier()
				if label == "" {
					break
				}
				labels = append(labels, label)
			}
			c.skipTrivia()
		}
		if !c.eof() && c.peek() == '{' {
			c.i++
			bodyStart := c.i
			c.enter()
			parseHCLItems(c, true, map[string]string{}, &[]hclBlock{})
			c.depth--
			if c.err != nil {
				return
			}
			bodyEnd := len(c.s)
			if !c.eof() {
				bodyEnd = c.i - 1
			}
			if bodyEnd < bodyStart {
				bodyEnd = bodyStart
			}
			*blocks = append(*blocks, hclBlock{typ: identifier, labels: labels, body: c.s[bodyStart:bodyEnd]})
			continue
		}
		c.skipToEOL()
	}
}
