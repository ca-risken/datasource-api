package db

import (
	"context"
	"github.com/ca-risken/common/pkg/logging"
	"github.com/stretchr/testify/require"
	"os"
	"sync"
	"sync/atomic"
	"testing"
)

func TestCodeScanAdmissionMySQL(t *testing.T) {
	if os.Getenv("BUGMAP_MYSQL_TEST") != "1" {
		t.Skip("dedicated local fixture required")
	}
	c, err := NewClient(&Config{MasterHost: "db.middleware.svc.cluster.local", SlaveHost: "db.middleware.svc.cluster.local", MasterUser: "root", SlaveUser: "root", Schema: "bugmap_20261209", Port: 3306}, logging.NewLogger())
	require.NoError(t, err)
	cases := []struct{ name, kind, table string }{{"gitleaks", "gitleaks", "code_gitleaks_setting"}, {"dependency", "dependency", "code_dependency_setting"}, {"codescan", "codescan", "code_codescan_setting"}}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			require.NoError(t, c.MasterDB.Exec("DELETE FROM code_scan_admission").Error)
			require.NoError(t, c.MasterDB.Exec("DELETE FROM "+tt.table).Error)
			require.NoError(t, c.MasterDB.Exec("INSERT INTO "+tt.table+" (project_id,code_github_setting_id,code_data_source_id,status) VALUES(1,2,1,'OK')").Error)
			var accepted atomic.Int32
			var wg sync.WaitGroup
			for i := 0; i < 8; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					ok, err := c.TryStartCodeScan(context.Background(), 1, 2, tt.kind)
					if err != nil {
						t.Error(err)
					}
					if ok {
						accepted.Add(1)
					}
				}()
			}
			wg.Wait()
			require.Equal(t, int32(1), accepted.Load())
			require.NoError(t, c.MasterDB.Exec("UPDATE "+tt.table+" SET status='OK',scan_at=NULL").Error)
			ok, err := c.TryStartCodeScan(context.Background(), 1, 2, tt.kind)
			require.NoError(t, err)
			require.False(t, ok)
			require.NoError(t, c.MasterDB.Exec("INSERT INTO "+tt.table+" (project_id,code_github_setting_id,code_data_source_id,status) VALUES(1,3,1,'OK')").Error)
			ok, err = c.TryStartCodeScan(WithScheduledCodeScan(context.Background()), 1, 3, tt.kind)
			require.NoError(t, err)
			require.True(t, ok)
			ok, err = c.TryStartCodeScan(WithScheduledCodeScan(context.Background()), 1, 3, tt.kind)
			require.NoError(t, err)
			require.False(t, ok)

		})
	}
}
