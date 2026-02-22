# Dusk Core Go

Dusk Core Go is the shared utility and domain-agnostic helper library for Go code in the Dusk monorepo.

## Organization

Source lives under:
- `src/functions` for pure helper functions.
- `src/models` for shared data models and typed errors.
- `src/tokens` for constants, mappings, and regex patterns.
- `src/tests` for cross-domain behavior tests.

Current helper domains:
- `api` - API error body parsing and error factory helpers.
- `async` - stream reader helpers.
- `bytes` - UTF-8, hex, base64, base64url, and byte composition helpers.
- `crypto` - random digits and random hex generation.
- `date` - RFC3339 ISO normalization helpers.
- `env` - environment value normalization and parsing.
- `errors` - error model conversion, envelope generation, and HTTP status mapping.
- `http` - strict header value helpers.
- `json` - canonical JSON sorting and serialization guards.
- `strings` - string guard helpers.
- `transform` - selector-based nested mapping utilities.
- `url` - URL composition helpers.

## Public API

The root package `src` re-exports frequently used error and API helpers from `src/functions`, plus key error code constants from `src/tokens`.

Import root helpers:

```go
import core "github.com/dusk-inc/dusk-ocean/repos/libs/dusk-core-go/src"
```

Import domain helpers directly:

```go
import "github.com/dusk-inc/dusk-ocean/repos/libs/dusk-core-go/src/functions"
```

## Usage Example

```go
package example

import (
    "fmt"

    "github.com/dusk-inc/dusk-ocean/repos/libs/dusk-core-go/src/functions"
)

func buildCorrelationCode() (string, error) {
    suffix, err := functions.RandomHex(8)
    if err != nil {
        return "", err
    }

    value, err := functions.ToURL("https://api.example.com/v1", "/events")
    if err != nil {
        return "", err
    }

    return fmt.Sprintf("%s#%s", value, suffix), nil
}
```

## Validation

Run from `repos/libs/dusk-core-go`:

```bash
go test ./...
```
