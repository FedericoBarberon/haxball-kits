package httpapi

import (
	"encoding/json"
	"log"
)

type apiError struct {
	Error string `json:"error"`
}

func newApiError(msg string) *apiError {
	return &apiError{msg}
}

func logInternalError(operation string, err error) {
	log.Printf("httpapi: %s failed (%T)", operation, err)
}

func (e apiError) toJSON() []byte {
	jsonBytes, _ := json.Marshal(e)
	return jsonBytes
}
