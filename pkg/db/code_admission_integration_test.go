package db

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/ca-risken/common/pkg/logging"
	"github.com/stretchr/testify/require"
)

func TestCodeScanWithoutAdmissionTable(t *testing.T) {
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

	manual := WithCodeScanPreparation(context.Background())
	scheduled := WithScheduledCodeScan(manual)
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
				allowed, err := client.TryStartCodeScan(scheduled, 1, 2, tt.kind)
				require.NoError(t, err)
				require.True(t, allowed)
			}
			allowed, err := client.TryStartCodeScan(manual, 1, 2, tt.kind)
			require.NoError(t, err)
			require.True(t, allowed)

			start := make(chan struct{})
			results := make(chan error, attempts)
			timestamp := time.Now().Truncate(time.Second)
			for i := 0; i < attempts; i++ {
				go func() {
					<-start
					repos := []string{fmt.Sprintf("owner/repo-%d", i)}
					ctx := manual
					if i%2 == 0 {
						ctx = scheduled
					}
					results <- tt.initialize(ctx, 1, 2, repos, timestamp)
				}()
			}
			close(start)

			accepted := 0
			for i := 0; i < attempts; i++ {
				if err := <-results; err != nil {
					require.ErrorIs(t, err, ErrCodeScanAlreadyStarted)
				} else {
					accepted++
				}
			}
			require.Equal(t, 1, accepted)
			var count int64
			require.NoError(t, client.MasterDB.Table(tt.repositoryTable).Where("code_github_setting_id = ?", 2).Count(&count).Error)
			require.EqualValues(t, 1, count)

			// The losing invocation had observed a NULL scan_at before dispatch.
			require.NoError(t, client.recordCodeScanPreparationFailure(manual, tt.settingTable, 1, 2, time.Time{}.Unix(), "listing failed"))
			var setting struct {
				Status string
				ScanAt time.Time
			}
			require.NoError(t, client.MasterDB.Table(tt.settingTable).Where("project_id = ? AND code_github_setting_id = ?", 1, 2).Take(&setting).Error)
			require.Equal(t, "IN_PROGRESS", setting.Status)
			require.Equal(t, timestamp.Unix(), setting.ScanAt.Unix())

			allowed, err = client.TryStartCodeScan(scheduled, 1, 2, tt.kind)
			require.NoError(t, err)
			require.False(t, allowed)
			require.NoError(t, client.MasterDB.Exec("INSERT IGNORE INTO "+tt.settingTable+" (project_id,code_github_setting_id,code_data_source_id,status) VALUES (1,3,1,'OK')").Error)
			allowed, err = client.TryStartCodeScan(manual, 1, 3, tt.kind)
			require.NoError(t, err)
			require.False(t, allowed)
			allowed, err = client.TryStartCodeScan(scheduled, 1, 3, tt.kind)
			require.NoError(t, err)
			require.True(t, allowed)

			require.NoError(t, client.MasterDB.Exec("UPDATE "+tt.settingTable+" SET status='OK', scan_at=? WHERE project_id=1 AND code_github_setting_id=2", timestamp.Add(-2*time.Hour)).Error)
			allowed, err = client.TryStartCodeScan(scheduled, 1, 2, tt.kind)
			require.NoError(t, err)
			require.True(t, allowed)

			require.NoError(t, client.MasterDB.Exec("UPDATE "+tt.settingTable+" SET status='IN_PROGRESS' WHERE project_id=1 AND code_github_setting_id=2").Error)
			allowed, err = client.TryStartCodeScan(scheduled, 1, 2, tt.kind)
			require.NoError(t, err)
			require.False(t, allowed)

			require.NoError(t, client.MasterDB.Exec("UPDATE "+tt.settingTable+" SET status='OK', scan_at=NULL WHERE project_id=1 AND code_github_setting_id=2").Error)
			require.NoError(t, client.recordCodeScanPreparationFailure(manual, tt.settingTable, 1, 2, time.Time{}.Unix(), "listing failed"))
			require.NoError(t, client.MasterDB.Table(tt.settingTable).Where("project_id = ? AND code_github_setting_id = ?", 1, 2).Pluck("status", &setting.Status).Error)
			require.Equal(t, "ERROR", setting.Status)
		})
	}
}
