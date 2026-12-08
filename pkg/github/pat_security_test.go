package github

import (
	"context"
	"github.com/ca-risken/common/pkg/logging"
	"github.com/google/go-github/v44/github"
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

func TestRepositoryEnumerationBudgetOnlyForScans(t *testing.T) {
	cases := []struct {
		name          string
		count         int
		scan, blocked bool
	}{
		{"101 before filtering", 101, true, false}, {"scan over budget", 1001, true, true}, {"verification unaffected", 1001, false, false},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			repos := make([]*github.Repository, tt.count)
			for i := range repos {
				repos[i] = &github.Repository{}
			}
			api := &fakeGitHubRepoService{repos: repos, resp: &github.Response{}}
			ctx := context.Background()
			if tt.scan {
				ctx = WithRepositoryBudget(ctx)
			}
			client := NewGithubClient("", logging.NewLogger())
			_, err := client.listRepositoryForOrgWithOption(ctx, api, "owner")
			require.Equal(t, tt.blocked, err != nil)
		})
	}
}
