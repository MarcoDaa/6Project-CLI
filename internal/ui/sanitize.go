package ui

import (
	"regexp"
	"strings"
)

var (
	ansiEscapeRE = regexp.MustCompile(`\x1b(?:\[[0-?]*[ -/]*[@-~]|\][^\x07]*(?:\x07|\x1b\\)|[PX^_][^\x1b]*\x1b\\|[@-_])`)
	bearerRE     = regexp.MustCompile(`(?i)(bearer\s+)[a-z0-9._~+/-]+=*`)
	secretRE     = regexp.MustCompile(`(?i)\b(token|password|passwd|secret|api[_ -]?key)\s*([:=])\s*([^\s,;]+)`)
)

// SanitizeText removes terminal control sequences and masks credential-like text.
func SanitizeText(input string) string {
	input = ansiEscapeRE.ReplaceAllString(input, "")
	var clean strings.Builder
	for _, r := range input {
		if r == '\n' || r == '\t' || r >= 0x20 && r != 0x7f && (r < 0x80 || r > 0x9f) {
			clean.WriteRune(r)
		}
	}
	input = bearerRE.ReplaceAllString(clean.String(), "${1}[REDACTED]")
	return secretRE.ReplaceAllString(input, "${1}${2}[REDACTED]")
}

func objectRows(values []any) ([]map[string]any, bool) {
	rows := make([]map[string]any, 0, len(values))
	for _, value := range values {
		row, ok := value.(map[string]any)
		if !ok {
			return nil, false
		}
		rows = append(rows, row)
	}
	return rows, len(rows) > 0
}

func SanitizeValue(value any) any {
	switch item := value.(type) {
	case string:
		return SanitizeText(item)
	case map[string]any:
		clean := make(map[string]any, len(item))
		for key, child := range item {
			normalized := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(key, "-", "_"), " ", "_"))
			if normalized == "token" || normalized == "api_token" || normalized == "password" || normalized == "secret" || normalized == "authorization" {
				clean[key] = "[REDACTED]"
			} else if normalized == "download_url" || normalized == "vpn_download_url" {
				clean[key] = "[SENSITIVE; run 6project vpn link]"
			} else {
				clean[key] = SanitizeValue(child)
			}
		}
		return clean
	case []any:
		clean := make([]any, len(item))
		for i, child := range item {
			clean[i] = SanitizeValue(child)
		}
		return clean
	default:
		return value
	}
}

func sortStrings(values []string) {
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
}
