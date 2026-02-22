package functions

import "github.com/dusk-inc/dusk-ocean/repos/libs/dusk-core-go/src/models"

func cloneValue(value any) any {
	switch typedValue := value.(type) {
	case []any:
		output := make([]any, len(typedValue))
		for index := range typedValue {
			output[index] = cloneValue(typedValue[index])
		}
		return output
	case map[string]any:
		output := make(map[string]any, len(typedValue))
		for key, nested := range typedValue {
			output[key] = cloneValue(nested)
		}
		return output
	default:
		return value
	}
}

func readPathValue(root any, selector models.FieldSelector) (any, bool) {
	if len(selector) == 0 {
		return root, true
	}

	cursor := root
	for _, segment := range selector {
		switch current := cursor.(type) {
		case []any:
			index, isInt := segment.(int)
			if !isInt || index < 0 || index >= len(current) {
				return nil, false
			}
			cursor = current[index]
		case map[string]any:
			key, isString := segment.(string)
			if !isString {
				return nil, false
			}
			value, exists := current[key]
			if !exists {
				return nil, false
			}
			cursor = value
		default:
			return nil, false
		}
	}
	return cursor, true
}

func writePathValue(root any, selector models.FieldSelector, value any) any {
	if len(selector) == 0 {
		return value
	}

	head := selector[0]
	tail := selector[1:]

	switch current := root.(type) {
	case []any:
		index, isInt := head.(int)
		if !isInt || index < 0 || index >= len(current) {
			return root
		}
		copySlice := make([]any, len(current))
		copy(copySlice, current)
		copySlice[index] = writePathValue(copySlice[index], tail, value)
		return copySlice
	case map[string]any:
		key, isString := head.(string)
		if !isString {
			return root
		}
		next, exists := current[key]
		if !exists {
			return root
		}
		copyMap := make(map[string]any, len(current))
		for mapKey, mapValue := range current {
			copyMap[mapKey] = mapValue
		}
		copyMap[key] = writePathValue(next, tail, value)
		return copyMap
	default:
		return root
	}
}

func MapFieldSelectors[T any](
	input T,
	selectors []models.FieldSelector,
	mapper models.FieldValueMapper,
) (T, error) {
	var output any = cloneValue(input)
	for _, selector := range selectors {
		selected, found := readPathValue(output, selector)
		if !found {
			continue
		}
		mapped, mapError := mapper(selected)
		if mapError != nil {
			return input, mapError
		}
		output = writePathValue(output, selector, mapped)
	}

	cast, ok := output.(T)
	if ok {
		return cast, nil
	}

	return input, nil
}

func ToErrorMessage(errorValue any) string {
	if inputError, isError := errorValue.(error); isError {
		return inputError.Error()
	}
	return "unknown"
}

func ToUniqueKeys(keys ...[]string) []string {
	seen := map[string]struct{}{}
	output := make([]string, 0)
	for _, group := range keys {
		for _, key := range group {
			if _, exists := seen[key]; exists {
				continue
			}
			seen[key] = struct{}{}
			output = append(output, key)
		}
	}
	return output
}
