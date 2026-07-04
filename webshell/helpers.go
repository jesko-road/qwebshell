package webshell

import (
	"regexp"
	"strings"
)

var ansiRE = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]|\x1b\].*?(?:\x07|\x1b\\)`)

func stripANSI(text string) string {
	cleaned := ansiRE.ReplaceAllString(text, "")
	return strings.ReplaceAll(cleaned, "\r", "")
}
