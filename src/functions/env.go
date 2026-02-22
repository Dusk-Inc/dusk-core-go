package functions

import (
	"sort"
	"strconv"
	"strings"
)

func ReadBoolean(value *string, fallback bool) bool {
	if value == nil {
		return fallback
	}
	return strings.ToLower(*value) == "true"
}

func ReadNumber(value *string, fallback int) int {
	if value == nil {
		return fallback
	}

	parsed, parseError := strconv.Atoi(*value)
	if parseError != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

func NormalizePEM(value *string) *string {
	if value == nil || *value == "" {
		return nil
	}

	normalized := strings.ReplaceAll(*value, "\\n", "\n")
	return &normalized
}

func NormalizeStringList(input []string) []string {
	set := map[string]struct{}{}
	for _, entry := range input {
		normalized := strings.TrimSpace(entry)
		if normalized == "" {
			continue
		}
		set[normalized] = struct{}{}
	}

	output := make([]string, 0, len(set))
	for value := range set {
		output = append(output, value)
	}
	sort.Strings(output)
	return output
}

func ReadCSVList(value *string, fallback []string) []string {
	if value == nil {
		copyFallback := append([]string{}, fallback...)
		return copyFallback
	}

	normalized := NormalizeStringList(strings.Split(*value, ","))
	if len(normalized) == 0 {
		copyFallback := append([]string{}, fallback...)
		return copyFallback
	}
	return normalized
}
