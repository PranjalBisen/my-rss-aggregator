package auth

import (
	"errors"
	"net/http"
	"strings"
)

func GetAPIKey(headers http.Header) (string, error) {
	val := headers.Get("Authorization")
	if val == "" {
		return "", errors.New("no authentication info found")
	}
	/*
	FOrmat is:
		Authorization: ApiKey <your-api-key>
	*/
	vals := strings.Split(val, " ")
	if len(vals) != 2 || vals[0] != "ApiKey" || vals[1] == "" {
		return "", errors.New("malformed auth header")
	}

	return vals[1], nil
}
