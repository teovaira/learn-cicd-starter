package auth

import (
	"errors"
	"net/http"
	"testing"
)

func TestGetAPIKey(t *testing.T) {
	headers := http.Header{}
	headers.Set("Authorization", "ApiKey my-secret-key")

	got, err := GetAPIKey(headers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "my-secret-key" {
		t.Fatalf("got key %q, want %q", got, "my-secret-key")
	}
}

func TestGetAPIKeyNoAuthHeader(t *testing.T) {
	_, err := GetAPIKey(http.Header{})
	if !errors.Is(err, ErrNoAuthHeaderIncluded) {
		t.Fatalf("got error %v, want %v", err, ErrNoAuthHeaderIncluded)
	}
}
