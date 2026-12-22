package auth

import (
	"net/http"
	"testing"
)

func TestGetAPIKey(t *testing.T) {
	tests := []struct {
		name    string
		header  string
		wantKey string
		wantErr bool
	}{
		{
			name:    "valid ApiKey header",
			header:  "ApiKey abc123",
			wantKey: "abc123",
			wantErr: false,
		},
		{
			name:    "missing Authorization header",
			header:  "",
			wantKey: "",
			wantErr: true,
		},
		{
			name:    "wrong auth scheme",
			header:  "Bearer abc123",
			wantKey: "",
			wantErr: true,
		},
		{
			name:    "missing token after prefix",
			header:  "ApiKey ",
			wantKey: "",
			wantErr: true,
		},
		{
			name:    "missing space and token",
			header:  "ApiKey",
			wantKey: "",
			wantErr: true,
		},
		{
			name:    "extra space-separated parts",
			header:  "ApiKey abc123 extra",
			wantKey: "",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			headers := http.Header{}
			if tc.header != "" {
				headers.Set("Authorization", tc.header)
			}

			got, err := GetAPIKey(headers)
			if (err != nil) != tc.wantErr {
				t.Fatalf("GetAPIKey() error = %v, wantErr %v", err, tc.wantErr)
			}
			if got != tc.wantKey {
				t.Fatalf("GetAPIKey() = %q, want %q", got, tc.wantKey)
			}
		})
	}
}
