package github

import (
	"context"
	"fmt"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
)

func TestPATRedirectRemainsOnOrigin(t *testing.T) {
	cases := []struct {
		name        string
		crossOrigin bool
	}{{"same origin", false}, {"other origin", true}}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			var received atomic.Int32
			sink := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				received.Add(1)
				_, _ = fmt.Fprint(w, `{"login":"test"}`)
			}))
			defer sink.Close()
			source := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/user" {
					target := "/allowed"
					if tt.crossOrigin {
						target = sink.URL + "/allowed"
					}
					http.Redirect(w, r, target, http.StatusFound)
					return
				}
				_, _ = fmt.Fprint(w, `{"login":"test"}`)
			}))
			defer source.Close()
			u, err := url.Parse(source.URL)
			require.NoError(t, err)
			ctx := context.WithValue(context.Background(), oauth2.HTTPClient, source.Client())
			service := &riskenGitHubClient{allowedPATHosts: map[string]struct{}{u.Hostname(): {}}}
			client, err := service.newV3Client(ctx, "test-only-marker", source.URL)
			require.NoError(t, err)
			_, _, err = client.Users.Get(ctx, "")
			require.Equal(t, tt.crossOrigin, err != nil)
			require.Equal(t, int32(0), received.Load())
		})
	}
}
