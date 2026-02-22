package functions

import (
	"encoding/json"
	"fmt"
	"sort"
)

func SortJSON(value any) any {
	switch typedValue := value.(type) {
	case []any:
		output := make([]any, len(typedValue))
		for index := range typedValue {
			output[index] = SortJSON(typedValue[index])
		}
		return output
	case map[string]any:
		keys := make([]string, 0, len(typedValue))
		for key := range typedValue {
			keys = append(keys, key)
		}
		sort.Strings(keys)

		output := make(map[string]any, len(typedValue))
		for _, key := range keys {
			output[key] = SortJSON(typedValue[key])
		}
		return output
	default:
		return value
	}
}

func MakeCanonicalJSON(value any) (string, error) {
	sorted := SortJSON(value)
	serialized, marshalError := json.Marshal(sorted)
	if marshalError != nil {
		return "", marshalError
	}
	return string(serialized), nil
}

func ToJSONBody(value any) (string, error) {
	serialized, marshalError := json.Marshal(value)
	if marshalError != nil {
		return "", marshalError
	}
	return string(serialized), nil
}

func EnsureSerializable(value any, label string) (string, error) {
	if label == "" {
		label = "Value"
	}
	serialized, marshalError := json.Marshal(value)
	if marshalError != nil {
		return "", fmt.Errorf("%s must be JSON-serializable", label)
	}
	return string(serialized), nil
}
