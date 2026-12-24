package db

import (
	"context"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ca-risken/common/pkg/logging"
	"github.com/stretchr/testify/require"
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
			// A scheduled preflight records nothing until dispatch initialization.
			require.NoError(t, c.MasterDB.Exec("UPDATE "+tt.table+" SET scan_at=CURRENT_TIMESTAMP WHERE project_id=1 AND code_github_setting_id=3").Error)
			ok, err = c.TryStartCodeScan(WithScheduledCodeScan(context.Background()), 1, 3, tt.kind)
			require.NoError(t, err)
			require.False(t, ok)

		})
	}
}

func TestScheduledCodeScanWithoutAdmissionTable(t *testing.T) {
	schema := os.Getenv("SCHEDULED_CODE_SCAN_TEST_SCHEMA")
	if schema == "" {
		t.Skip("dedicated local fixture without the admission table required")
	}
	client, err := NewClient(&Config{
		MasterHost: "db.middleware.svc.cluster.local", SlaveHost: "db.middleware.svc.cluster.local",
		MasterUser: "root", SlaveUser: "root", Schema: schema, Port: 3306,
	}, logging.NewLogger())
	require.NoError(t, err)
	require.False(t, client.MasterDB.Migrator().HasTable("code_scan_admission"))

	ctx := WithScheduledCodeScan(context.Background())
	cases := []struct {
		kind, settingTable, repositoryTable string
		initialize                          func(context.Context, uint32, uint32, []string, time.Time) error
	}{
		{"gitleaks", "code_gitleaks_setting", "code_gitleaks_repository", client.InitializeGitleaksRepositories},
		{"dependency", "code_dependency_setting", "code_dependency_repository", client.InitializeDependencyRepositories},
		{"codescan", "code_codescan_setting", "code_codescan_repository", client.InitializeCodeScanRepositories},
	}
	for _, tt := range cases {
		t.Run(tt.kind, func(t *testing.T) {
			require.NoError(t, client.MasterDB.Exec("DELETE FROM "+tt.repositoryTable+" WHERE code_github_setting_id=2").Error)
			require.NoError(t, client.MasterDB.Exec("UPDATE "+tt.settingTable+" SET status='OK', scan_at=NULL WHERE project_id=1 AND code_github_setting_id=2").Error)

			const attempts = 4
			for i := 0; i < attempts; i++ {
				allowed, err := client.TryStartCodeScan(ctx, 1, 2, tt.kind)
				require.NoError(t, err)
				require.True(t, allowed)
			}

			start := make(chan struct{})
			results := make(chan error, attempts)
			timestamp := time.Now().Truncate(time.Second)
			for i := 0; i < attempts; i++ {
				go func() {
					<-start
					repos := []string{fmt.Sprintf("owner/repo-%d", i)}
					results <- tt.initialize(ctx, 1, 2, repos, timestamp)
				}()
			}
			close(start)

			accepted := 0
			for i := 0; i < attempts; i++ {
				if err := <-results; err != nil {
					require.ErrorIs(t, err, errScheduledCodeScanAlreadyStarted)
				} else {
					accepted++
				}
			}
			require.Equal(t, 1, accepted)
			var count int64
			require.NoError(t, client.MasterDB.Table(tt.repositoryTable).Where("code_github_setting_id = ?", 2).Count(&count).Error)
			require.EqualValues(t, 1, count)

			// The losing invocation had observed a NULL scan_at before dispatch.
			require.NoError(t, client.recordScheduledCodeScanFailure(ctx, tt.settingTable, 1, 2, time.Time{}.Unix(), "listing failed"))
			var setting struct {
				Status string
				ScanAt time.Time
			}
			require.NoError(t, client.MasterDB.Table(tt.settingTable).Where("project_id = ? AND code_github_setting_id = ?", 1, 2).Take(&setting).Error)
			require.Equal(t, "IN_PROGRESS", setting.Status)
			require.Equal(t, timestamp.Unix(), setting.ScanAt.Unix())

			allowed, err := client.TryStartCodeScan(ctx, 1, 2, tt.kind)
			require.NoError(t, err)
			require.False(t, allowed)

			require.NoError(t, client.MasterDB.Exec("UPDATE "+tt.settingTable+" SET status='OK', scan_at=CURRENT_TIMESTAMP - INTERVAL 2 HOUR WHERE project_id=1 AND code_github_setting_id=2").Error)
			allowed, err = client.TryStartCodeScan(ctx, 1, 2, tt.kind)
			require.NoError(t, err)
			require.True(t, allowed)

			require.NoError(t, client.MasterDB.Exec("UPDATE "+tt.settingTable+" SET status='IN_PROGRESS' WHERE project_id=1 AND code_github_setting_id=2").Error)
			allowed, err = client.TryStartCodeScan(ctx, 1, 2, tt.kind)
			require.NoError(t, err)
			require.False(t, allowed)

			require.NoError(t, client.MasterDB.Exec("UPDATE "+tt.settingTable+" SET status='OK', scan_at=NULL WHERE project_id=1 AND code_github_setting_id=2").Error)
			require.NoError(t, client.recordScheduledCodeScanFailure(ctx, tt.settingTable, 1, 2, time.Time{}.Unix(), "listing failed"))
			require.NoError(t, client.MasterDB.Table(tt.settingTable).Where("project_id = ? AND code_github_setting_id = ?", 1, 2).Pluck("status", &setting.Status).Error)
			require.Equal(t, "ERROR", setting.Status)
		})
	}
}
