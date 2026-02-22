package functions

import (
	"fmt"
	"time"
)

func ToISO(value any) (string, error) {
	switch typedValue := value.(type) {
	case time.Time:
		return typedValue.UTC().Format(time.RFC3339Nano), nil
	case string:
		parsed, parseError := time.Parse(time.RFC3339Nano, typedValue)
		if parseError != nil {
			return "", parseError
		}
		return parsed.UTC().Format(time.RFC3339Nano), nil
	default:
		return "", fmt.Errorf("value must be time.Time or RFC3339 string")
	}
}
