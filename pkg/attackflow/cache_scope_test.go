package attackflow

import (
	"context"
	"github.com/ca-risken/datasource-api/proto/datasource"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestGCPCacheTenantScope(t *testing.T) {
	cases := []struct {
		name   string
		reader uint32
		found  bool
	}{{"same project", 1, true}, {"other project", 2, false}}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			owner := WithGCPProjectScope(context.Background(), 1)
			reader := WithGCPProjectScope(context.Background(), tt.reader)
			require.NoError(t, SetAttackFlowCache(GCPScopedCacheID(owner, "cloud"), tt.name, &datasource.Resource{ResourceName: tt.name}))
			got, err := GetAttackFlowCache(GCPScopedCacheID(reader, "cloud"), tt.name)
			require.NoError(t, err)
			require.Equal(t, tt.found, got != nil)
		})
	}
}
