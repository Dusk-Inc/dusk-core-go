package models

const (
	TransformPhaseEncode = "encode"
	TransformPhaseDecode = "decode"
)

type DataTransformError struct {
	Code    string
	Phase   string
	Target  string
	Message string
}

func NewDataTransformError(phase string, target string, message string) *DataTransformError {
	return &DataTransformError{
		Code:    "DATA_TRANSFORM_ERROR",
		Phase:   phase,
		Target:  target,
		Message: message,
	}
}

func (errorModel *DataTransformError) Error() string {
	return errorModel.Message
}

type FieldSelector []any

type FieldValueMapper func(value any) (any, error)
