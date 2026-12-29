package auth

import (
	"errors"
	"net/http"
	"strings"
)

// Get the API Key from the request Headers
// Example:
// Authorization: ApiKey {insert apikey here}
func GetAPIKey(headers http.Header) (string, error) {
	val := headers.Get("Authorization")
	if val == "" {
		return "", errors.New("No Authentication Info Found")
	}

	vals := strings.Split(val, " ")

	if len(vals) != 2 {
		return "", errors.New("Malformed Auth Header")
	}

	if vals[0] != "ApiKey" {
		return "", errors.New("Malformed Auth Header")
	}

	return vals[1], nil

}
