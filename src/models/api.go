package models

type APIErrorPayload struct {
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

type APIErrorInput struct {
	Code    string
	Message string
	Status  int
}

type APIErrorFactory func(input APIErrorInput) error
