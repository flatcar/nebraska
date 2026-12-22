package auth

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLocalRedirectTarget(t *testing.T) {
	tests := []struct {
		requestURI string
		want       string
	}{
		{"/", "/"},
		{"/apps/123?period=1d", "/apps/123?period=1d"},
		{"/%2F%2Fevil.example", "/%2F%2Fevil.example"},
		{`/\evil.example`, "/%5Cevil.example"},
		{"//evil.example/phish", "/"},
		{"///evil.example", "/"},
		{"//evil.example?x=1", "/"},
		{"http://evil.example/phish", "/phish"},
	}

	for _, tt := range tests {
		t.Run(tt.requestURI, func(t *testing.T) {
			u, err := url.ParseRequestURI(tt.requestURI)
			require.NoError(t, err)
			assert.Equal(t, tt.want, localRedirectTarget(u))
		})
	}
}
