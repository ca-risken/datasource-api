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
		name               string
		scheduled, limited bool
	}{
		{name: "manual available"},
		{name: "manual project cooldown", limited: true},
		{name: "scheduled available", scheduled: true},
		{name: "scheduled setting busy", scheduled: true, limited: true},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			client, m, err := newDBMock()
			require.NoError(t, err)
			ctx := context.Background()
			if tt.scheduled {
				ctx = WithScheduledCodeScan(ctx)
			}
			m.ExpectQuery("SELECT COALESCE.*FROM code_gitleaks_setting WHERE project_id").
				WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), uint32(1), uint32(2)).
				WillReturnRows(sqlmock.NewRows([]string{"limited"}).AddRow(tt.scheduled && tt.limited))
			if !tt.scheduled {
				m.ExpectQuery("SELECT EXISTS.*FROM code_gitleaks_setting WHERE project_id").
					WithArgs(uint32(1), sqlmock.AnyArg()).
					WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(tt.limited))
			}
			got, err := client.TryStartCodeScan(ctx, 1, 2, "gitleaks")
			require.NoError(t, err)
			require.Equal(t, !tt.limited, got)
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
