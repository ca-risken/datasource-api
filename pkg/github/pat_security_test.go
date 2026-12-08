package github

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestPATBaseURLTrustBoundary(t *testing.T) {
	cases := []struct {
		name, url string
		allowed   bool
	}{
		{"default", "", true}, {"public", "https://api.github.com", true}, {"untrusted", "https://attacker.example/", false}, {"plaintext", "http://api.github.com/", false}, {"userinfo", "https://secret@api.github.com/", false}, {"port", "https://api.github.com:8443/", false}, {"query", "https://api.github.com/?x=y", false}, {"enterprise", "https://github.example/api/v3/", true},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			client := &riskenGitHubClient{allowedPATHosts: map[string]struct{}{"github.example": {}}}
			_, err := client.validatePATBaseURL(tt.url)
			require.Equal(t, !tt.allowed, err != nil)
		})
	}
}
