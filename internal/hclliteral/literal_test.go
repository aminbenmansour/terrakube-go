package hclliteral

import (
	"strings"
	"testing"
)

func TestParseKeepsLiteralsAndDecodesStrings(t *testing.T) {
	for _, tc := range []struct {
		literal  string
		want     string
		isString bool
	}{
		{`"from-file"`, "from-file", true},
		{`""`, "", true},
		{"5", "5", false},
		{"true", "true", false},
		{`["a", "b"]`, `["a", "b"]`, false},
		{"{\n  env = \"prod\"\n}", "{\n  env = \"prod\"\n}", false},
		{"<<EOT\nx\nEOT", "x\n", true},
	} {
		got, err := Parse(tc.literal)
		if err != nil {
			t.Errorf("Parse(%q) failed: %v", tc.literal, err)
			continue
		}
		if got.Decoded != tc.want || got.IsString != tc.isString {
			t.Errorf("Parse(%q) = %+v, want decoded %q isString %v", tc.literal, got, tc.want, tc.isString)
		}
	}
}

func TestParseDecodesEscapes(t *testing.T) {
	for _, tc := range []struct {
		literal string
		want    string
	}{
		{`"line one\nline two\r\tend"`, "line one\nline two\r\tend"},
		{`"say \"hi\" \\ path"`, `say "hi" \ path`},
		{`"$${not} %%{interpolated}"`, "${not} %{interpolated}"},
		{`"caf\u00e9 \U0001F600"`, "café 😀"},
		{`"100% $5 {x}"`, "100% $5 {x}"},
	} {
		got, err := Parse(tc.literal)
		if err != nil {
			t.Errorf("Parse(%q) failed: %v", tc.literal, err)
			continue
		}
		if !got.IsString || got.Decoded != tc.want {
			t.Errorf("Parse(%q) = %+v, want string %q", tc.literal, got, tc.want)
		}
	}
}

func TestParseDecodesHeredocs(t *testing.T) {
	for _, tc := range []struct {
		literal string
		want    string
	}{
		{"<<EOT\nline one\nline two\nEOT", "line one\nline two\n"},
		{"<<EOT\n  keep\n  indent\nEOT", "  keep\n  indent\n"},
		{"<<-EOT\n    one\n      two\n\n    three\n    EOT", "one\n  two\n\nthree\n"},
		{"<<EOT\nEOT", ""},
		{"<<EOT\na\\nb \"q\" $${x}\nEOT", "a\\nb \"q\" ${x}\n"},
		{"<<EOT\r\ncrlf\r\nEOT", "crlf\n"},
		{"<<EOT\ninner EOT word\nEOT", "inner EOT word\n"},
	} {
		got, err := Parse(tc.literal)
		if err != nil {
			t.Errorf("Parse(%q) failed: %v", tc.literal, err)
			continue
		}
		if !got.IsString || got.Decoded != tc.want {
			t.Errorf("Parse(%q) = %+v, want string %q", tc.literal, got, tc.want)
		}
	}
}

func TestParseAcceptsTheHCLForms(t *testing.T) {
	for _, literal := range []string{
		"0", "-1", "3.14", "1e3", "-2.5E-10", "100000000000000000000", "true", "false",
		"[]", "[ ]", "[1, 2, 3]", `["a", "b",]`, "[\n  \"a\",\n  \"b\"\n]", "[\n  \"a\"\n  \"b\"\n]",
		"[[1, 2], [3]]", "{}", "{ a = 1 }", "{a = 1, b = \"two\"}", "{\n  a = 1\n  b = [true, null]\n}",
		"{ \"quoted key\" = 1, other-key = { nested = \"v\" } }", "{ a : 1 }", "{\n  a = 1,\n}",
	} {
		if _, err := Parse(literal); err != nil {
			t.Errorf("Parse(%q) = %v, want accepted", literal, err)
		}
	}
}

func TestParseRejectsMalformedLiteralsWithoutEchoingTheValue(t *testing.T) {
	const secret = "private-marker"
	for _, literal := range []string{
		`"` + secret, `"` + secret + `" trailing"`, `"unfinished\"`, `"bad \q escape"`,
		`"short \u12"`, `"nan \uZZZZ"`, `"${interpolated}"`, `"%{if x}y%{endif}"`,
		`"1""2"`, `"`, `"line` + "\n" + `break"`,
		`["` + secret + `", `, "[1 2]", "[1,, 2]", "{ a = }", "{ a 1 }", "{ a = 1 b = 2 }", "{ a = 1",
		`[` + secret + `]`, "var." + secret, `upper("` + secret + `")`, `"` + secret + `" + 1`,
		"1 + 2", "5x", "+5", "0x10", "truee", "[for x in y : x]", "# " + secret,
		"<<EOT\n" + secret, "<<EOT\nline\nEOTX", "<<EOT\n${x}\nEOT", "<<\nx\n",
		"<<EOT\nx\nEOT\nextra", "[<<EOT\nx\nEOT\n]",
	} {
		_, err := Parse(literal)
		if err == nil {
			t.Errorf("Parse(%q) succeeded, want rejected", literal)
			continue
		}
		if strings.Contains(err.Error(), secret) {
			t.Errorf("Parse(%q) error %q echoes the value", literal, err)
		}
	}
}

func TestValidName(t *testing.T) {
	for _, name := range []string{"a", "_x", "my-var_2"} {
		if !ValidName(name) {
			t.Errorf("ValidName(%q) = false", name)
		}
	}
	for _, name := range []string{"", "1a", "a.b", "a b", "TF_VAR_a b"} {
		if ValidName(name) {
			t.Errorf("ValidName(%q) = true", name)
		}
	}
}
