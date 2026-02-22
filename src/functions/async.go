package functions

import (
	"io"
)

func ReadStreamToBuffer(stream io.Reader) ([]byte, error) {
	if stream == nil {
		return []byte{}, nil
	}

	buffer, readError := io.ReadAll(stream)
	if readError != nil {
		return nil, readError
	}
	return buffer, nil
}
