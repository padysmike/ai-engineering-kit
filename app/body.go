package main

import (
	"encoding/json"
	"io"
	"net/http"
)

const maxRequestBodyBytes = 16 << 10

// decodeBody reads a JSON request body into target. It answers the refusal
// itself and returns false when the body is too large or is not valid JSON.
func decodeBody(w http.ResponseWriter, r *http.Request, target any) bool {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxRequestBodyBytes))
	if err == nil {
		err = json.Unmarshal(body, target)
	}
	if err != nil {
		refuse(w, http.StatusBadRequest, invalidRequestMessage)
		return false
	}
	return true
}
