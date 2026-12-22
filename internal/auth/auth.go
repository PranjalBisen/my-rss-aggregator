package auth

import (
	"errors"
	"net/http"
	"strings"
)

// GetAPIKey extracts an API key from the HTTP Authorization header.
// Expected format: "Authorization: ApiKey <your-api-key>"
func GetAPIKey(headers http.Header) (string, error) {
	val := headers.Get("Authorization")
	if val == "" {
		return "", errors.New("no authentication info found")
	}

	vals := strings.Split(val, " ")
	if len(vals) != 2 || vals[0] != "ApiKey" || vals[1] == "" {
		return "", errors.New("malformed auth header")
	}

	return vals[1], nil
}
