package executor

import (
	"strings"
	"unicode"
)

// stripBackendConfigArguments removes the -backend-config arguments from a
// TF_CLI_ARGS_init value and names what each one pointed at, never its value.
// The executor replaces the workspace backend with the HTTP one, which only
// knows `address`, so arguments written for S3, azurerm or gcs make
// terraform init fail (#3858).
//
// It returns the arguments unchanged, with no names, when there is nothing to
// remove or the value has an unbalanced quote that Terraform should report
// itself. An empty result means the variable should be dropped.
func stripBackendConfigArguments(arguments string) (string, []string) {
	const name = "-backend-config"
	if !strings.Contains(arguments, name) {
		return arguments, nil
	}
	words, ok := splitShellWords(arguments)
	if !ok {
		return arguments, nil
	}

	kept := make([]string, 0, len(words))
	var removed []string
	for i := 0; i < len(words); i++ {
		flag := words[i].value
		if strings.HasPrefix(flag, "--") {
			flag = flag[1:]
		}
		switch {
		case strings.HasPrefix(flag, name+"="):
			removed = append(removed, backendConfigName(flag[len(name)+1:]))
		case flag == name:
			if i+1 < len(words) {
				i++
				removed = append(removed, backendConfigName(words[i].value))
			} else {
				removed = append(removed, "(no value)")
			}
		default:
			kept = append(kept, words[i].source)
		}
	}
	if removed == nil {
		return arguments, nil
	}
	return strings.Join(kept, " "), removed
}

// backendConfigName names a key=value pair by its key and a file by its path.
func backendConfigName(arg string) string {
	if equals := strings.Index(arg, "="); equals > 0 {
		return strings.TrimSpace(arg[:equals])
	}
	return arg
}

// envWord is one word of a shell-like value: as it was written, and as
// Terraform reads it once the quotes are gone.
type envWord struct {
	source string
	value  string
}

// splitShellWords splits a value the way Terraform does, honoring single and
// double quotes and backslashes. It reports false for an unbalanced quote.
func splitShellWords(text string) ([]envWord, bool) {
	runes := []rune(text)
	var words []envWord
	var source, value strings.Builder
	inWord := false
	var quote rune
	endWord := func() {
		if inWord {
			words = append(words, envWord{source.String(), value.String()})
			source.Reset()
			value.Reset()
			inWord = false
		}
	}

	for i := 0; i < len(runes); i++ {
		c := runes[i]
		if quote != 0 {
			source.WriteRune(c)
			switch {
			case c == quote:
				quote = 0
			case c == '\\' && quote == '"':
				if i+1 < len(runes) {
					i++
					source.WriteRune(runes[i])
					value.WriteRune(runes[i])
				} else {
					value.WriteRune(c)
				}
			default:
				value.WriteRune(c)
			}
			continue
		}
		if unicode.IsSpace(c) {
			endWord()
			continue
		}
		inWord = true
		source.WriteRune(c)
		switch {
		case c == '\'' || c == '"':
			quote = c
		case c == '\\':
			if i+1 < len(runes) {
				i++
				source.WriteRune(runes[i])
				value.WriteRune(runes[i])
			} else {
				value.WriteRune(c)
			}
		default:
			value.WriteRune(c)
		}
	}
	if quote != 0 {
		return nil, false
	}
	endWord()
	return words, true
}
