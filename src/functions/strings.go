package functions

import "strings"

func IsNonEmptyString(value any) bool {
	input, isString := value.(string)
	return isString && strings.TrimSpace(input) != ""
}
