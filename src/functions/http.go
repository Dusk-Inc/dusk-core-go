package functions

import (
	"fmt"
	"net/http"
)

func GetHeaderValue(headers http.Header, name string) (string, error) {
	values := headers.Values(name)
	if len(values) > 1 {
		return "", fmt.Errorf("multiple values provided for header: %s", name)
	}
	if len(values) == 1 {
		return values[0], nil
	}
	return "", nil
}

func EnsureHTTPClient(client *http.Client) (*http.Client, error) {
	if client == nil {
		return nil, fmt.Errorf("HTTP client is not available")
	}
	return client, nil
}
