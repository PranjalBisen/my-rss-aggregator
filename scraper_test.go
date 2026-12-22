package main

import (
	"testing"
	"time"
)

func TestParsePubDate(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    time.Time
		wantErr bool
	}{
		{
			name: "RFC1123Z two-digit day",
			raw:  "Tue, 22 Dec 2026 10:00:00 +0000",
			want: time.Date(2026, time.December, 22, 10, 0, 0, 0, time.UTC),
		},
		{
			name: "single-digit day regression (Golang Weekly)",
			raw:  "Fri, 4 Dec 2026 00:00:00 +0000",
			want: time.Date(2026, time.December, 4, 0, 0, 0, 0, time.UTC),
		},
		{
			name: "RFC1123 with MST",
			raw:  "Tue, 22 Dec 2026 10:00:00 GMT",
			want: time.Date(2026, time.December, 22, 10, 0, 0, 0, time.UTC),
		},
		{
			name: "RFC3339",
			raw:  "2026-12-22T10:30:00Z",
			want: time.Date(2026, time.December, 22, 10, 30, 0, 0, time.UTC),
		},
		{
			name:    "invalid date string",
			raw:     "not-a-real-date",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parsePubDate(tc.raw)
			if (err != nil) != tc.wantErr {
				t.Fatalf("parsePubDate(%q) error = %v, wantErr %v", tc.raw, err, tc.wantErr)
			}
			if !tc.wantErr && !got.Equal(tc.want) {
				t.Fatalf("parsePubDate(%q) = %v, want %v", tc.raw, got, tc.want)
			}
		})
	}
}
