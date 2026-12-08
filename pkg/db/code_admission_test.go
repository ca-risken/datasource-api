package db

import (
	"context"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/ca-risken/datasource-api/proto/code"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestCodeScanAdmission(t *testing.T) {
	cases := []struct {
		name, kind               string
		recent, running, allowed bool
	}{
		{"first gitleaks", "gitleaks", false, false, true}, {"first dependency", "dependency", false, false, true}, {"first codescan", "codescan", false, false, true}, {"project cooldown", "gitleaks", true, false, false}, {"in progress", "gitleaks", false, true, false},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			client, m, err := newDBMock()
			require.NoError(t, err)

			m.ExpectBegin()
			keys := []uint32{0, 2}
			if tt.recent {
				keys = keys[:1]
			}
			for _, key := range keys {
				m.ExpectExec("INSERT INTO code_scan_admission").WithArgs(uint32(1), key, tt.kind).WillReturnResult(sqlmock.NewResult(0, 1))
				m.ExpectQuery("SELECT started_at > CURRENT_TIMESTAMP").WithArgs(uint32(1), key, tt.kind).WillReturnRows(sqlmock.NewRows([]string{"limited"}).AddRow(tt.recent))
			}

			if !tt.recent {
				table := map[string]string{"gitleaks": "code_gitleaks_setting", "dependency": "code_dependency_setting", "codescan": "code_codescan_setting"}[tt.kind]
				m.ExpectQuery("SELECT COALESCE.* FROM "+table).WithArgs(uint32(1), uint32(2)).WillReturnRows(sqlmock.NewRows([]string{"running"}).AddRow(tt.running))

				if tt.allowed {
					for _, key := range keys {
						m.ExpectExec("UPDATE code_scan_admission SET started_at").WithArgs(uint32(1), key, tt.kind).WillReturnResult(sqlmock.NewResult(0, 1))
					}
				}
			}
			m.ExpectCommit()
			got, err := client.TryStartCodeScan(context.Background(), 1, 2, tt.kind)
			require.NoError(t, err)
			require.Equal(t, tt.allowed, got)
			require.NoError(t, m.ExpectationsWereMet())
		})
	}
}
func TestPATDestinationChangeRequiresToken(t *testing.T) {
	cases := []struct {
		name     string
		newToken string
		blocked  bool
	}{{"preserve secret", "", true}, {"new secret", "new", false}}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			client, m, err := newDBMock()
			require.NoError(t, err)
			m.ExpectBegin()
			m.ExpectQuery("SELECT \\* FROM code_github_setting WHERE project_id").WillReturnRows(sqlmock.NewRows([]string{"code_github_setting_id", "project_id", "base_url", "personal_access_token"}).AddRow(2, 1, "https://old.example/", "encrypted"))
			if !tt.blocked {
				m.ExpectExec("UPDATE code_github_setting").WillReturnError(context.Canceled)
			}
			m.ExpectRollback()
			_, err = client.UpdateGitHubSetting(context.Background(), &code.GitHubSettingForUpsert{GithubSettingId: 2, ProjectId: 1, BaseUrl: "https://new.example/", PersonalAccessToken: tt.newToken})
			require.Error(t, err)
			if tt.blocked {
				require.Contains(t, err.Error(), "requires a new PAT")
			} else {
				require.ErrorIs(t, err, context.Canceled)
			}
			require.NoError(t, m.ExpectationsWereMet())
		})
	}
}
