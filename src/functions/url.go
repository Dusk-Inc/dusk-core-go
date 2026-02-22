package functions

import (
	"fmt"
	"net/url"
	"strings"
)

func ToURL(baseURL string, path string) (string, error) {
	trimmedPath := strings.TrimSpace(path)
	if strings.HasPrefix(trimmedPath, "http://") || strings.HasPrefix(trimmedPath, "https://") {
		return trimmedPath, nil
	}

	base, parseError := url.Parse(baseURL)
	if parseError != nil {
		return "", fmt.Errorf("invalid base URL: %w", parseError)
	}

	if strings.HasPrefix(trimmedPath, "/") {
		basePath := base.Path
		if strings.HasSuffix(basePath, "/") {
			basePath = strings.TrimSuffix(basePath, "/")
		}
		if basePath == "/" {
			base.Path = trimmedPath
		} else {
			base.Path = basePath + trimmedPath
		}
		base.RawQuery = ""
		base.Fragment = ""
		return base.String(), nil
	}

	if !strings.HasSuffix(base.Path, "/") {
		base.Path = base.Path + "/"
	}
	resolved, resolveError := base.Parse(trimmedPath)
	if resolveError != nil {
		return "", resolveError
	}
	return resolved.String(), nil
}
