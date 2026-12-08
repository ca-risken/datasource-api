package db

import (
	"context"
	"errors"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/ca-risken/datasource-api/pkg/model"
	"github.com/ca-risken/datasource-api/proto/code"
)

func TestListGitHubSetting(t *testing.T) {
	now := time.Now()
	type args struct {
		ProjectID           uint32
		CodeGitHubSettingID uint32
	}

	cases := []struct {
		name        string
		args        args
		want        *[]model.CodeGitHubSetting
		wantErr     bool
		mockClosure func(mock sqlmock.Sqlmock)
	}{
		{
			name: "OK no param",
			args: args{ProjectID: 0, CodeGitHubSettingID: 0},
			want: &[]model.CodeGitHubSetting{
				{CodeGitHubSettingID: 1, Name: "github_setting1", ProjectID: 1, Type: "USER", TargetResource: "target", CreatedAt: now, UpdatedAt: now},
				{CodeGitHubSettingID: 2, Name: "github_setting2", ProjectID: 1, Type: "USER", TargetResource: "target", CreatedAt: now, UpdatedAt: now},
			},
			wantErr: false,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("select * from code_github_setting where 1=1")).WillReturnRows(sqlmock.NewRows([]string{
					"code_github_setting_id", "name", "project_id", "type", "target_resource", "created_at", "updated_at"}).
					AddRow(uint32(1), "github_setting1", uint32(1), "USER", "target", now, now).
					AddRow(uint32(2), "github_setting2", uint32(1), "USER", "target", now, now))
			},
		},
		{
			name: "OK (project_id)",
			args: args{ProjectID: 1, CodeGitHubSettingID: 0},
			want: &[]model.CodeGitHubSetting{
				{CodeGitHubSettingID: 1, Name: "github_setting1", ProjectID: 1, Type: "USER", TargetResource: "target", CreatedAt: now, UpdatedAt: now},
				{CodeGitHubSettingID: 2, Name: "github_setting2", ProjectID: 1, Type: "USER", TargetResource: "target", CreatedAt: now, UpdatedAt: now},
			},
			wantErr: false,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("select * from code_github_setting where 1=1 and project_id = ?")).WillReturnRows(sqlmock.NewRows([]string{
					"code_github_setting_id", "name", "project_id", "type", "target_resource", "created_at", "updated_at"}).
					AddRow(uint32(1), "github_setting1", uint32(1), "USER", "target", now, now).
					AddRow(uint32(2), "github_setting2", uint32(1), "USER", "target", now, now))
			},
		},
		{
			name: "OK (code_github_setting_id)",
			args: args{ProjectID: 0, CodeGitHubSettingID: 1},
			want: &[]model.CodeGitHubSetting{
				{CodeGitHubSettingID: 1, Name: "github_setting1", ProjectID: 1, Type: "USER", TargetResource: "target", CreatedAt: now, UpdatedAt: now},
				{CodeGitHubSettingID: 2, Name: "github_setting2", ProjectID: 1, Type: "USER", TargetResource: "target", CreatedAt: now, UpdatedAt: now},
			},
			wantErr: false,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("select * from code_github_setting where 1=1 and code_github_setting_id = ?")).WillReturnRows(sqlmock.NewRows([]string{
					"code_github_setting_id", "name", "project_id", "type", "target_resource", "created_at", "updated_at"}).
					AddRow(uint32(1), "github_setting1", uint32(1), "USER", "target", now, now).
					AddRow(uint32(2), "github_setting2", uint32(1), "USER", "target", now, now))
			},
		},
		{
			name:    "NG DB error",
			args:    args{ProjectID: 1, CodeGitHubSettingID: 1},
			want:    nil,
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("select * from code_github_setting where 1=1 and project_id = ? and code_github_setting_id = ?")).WillReturnError(errors.New("DB error"))
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			db, mock, err := newDBMock()
			if err != nil {
				t.Fatalf("An error '%s' was not expected when opening a stub database connection", err)
			}
			c.mockClosure(mock)
			got, err := db.ListGitHubSetting(ctx, c.args.ProjectID, c.args.CodeGitHubSettingID)
			if err != nil && !c.wantErr {
				t.Fatalf("Unexpected error: %+v", err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("Unexpected mapping: want=%+v, got=%+v", c.want, got)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
		})
	}
}

func TestGetGitHubSetting(t *testing.T) {
	now := time.Now()
	type args struct {
		ProjectID           uint32
		CodeGitHubSettingID uint32
	}

	cases := []struct {
		name        string
		args        args
		want        *model.CodeGitHubSetting
		wantErr     bool
		mockClosure func(mock sqlmock.Sqlmock)
	}{
		{
			name:    "OK",
			args:    args{ProjectID: 1, CodeGitHubSettingID: 1},
			want:    &model.CodeGitHubSetting{CodeGitHubSettingID: 1, Name: "github_setting1", ProjectID: 1, Type: "USER", TargetResource: "target", CreatedAt: now, UpdatedAt: now},
			wantErr: false,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `code_github_setting` WHERE project_id = ? AND code_github_setting_id = ?")).WillReturnRows(sqlmock.NewRows([]string{
					"code_github_setting_id", "name", "project_id", "type", "target_resource", "created_at", "updated_at"}).
					AddRow(uint32(1), "github_setting1", uint32(1), "USER", "target", now, now))
			},
		},
		{
			name:    "NG DB error",
			args:    args{ProjectID: 1, CodeGitHubSettingID: 1},
			want:    nil,
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `code_github_setting` WHERE project_id = ? AND code_github_setting_id = ?")).WillReturnError(errors.New("DB error"))
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			db, mock, err := newDBMock()
			if err != nil {
				t.Fatalf("An error '%s' was not expected when opening a stub database connection", err)
			}
			c.mockClosure(mock)
			got, err := db.GetGitHubSetting(ctx, c.args.ProjectID, c.args.CodeGitHubSettingID)
			if err != nil && !c.wantErr {
				t.Fatalf("Unexpected error: %+v", err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("Unexpected mapping: want=%+v, got=%+v", c.want, got)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
		})
	}
}

func TestGetGitHubSettingByID(t *testing.T) {
	now := time.Now()
	db, mock, err := newDBMock()
	if err != nil {
		t.Fatalf("An error '%s' was not expected when opening a stub database connection", err)
	}
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `code_github_setting` WHERE code_github_setting_id = ?")).WillReturnRows(sqlmock.NewRows([]string{"code_github_setting_id", "project_id", "name", "created_at", "updated_at"}).
		AddRow(uint32(1), uint32(2), "setting", now, now))

	got, err := db.GetGitHubSettingByID(context.Background(), 1)
	if err != nil {
		t.Fatalf("Unexpected error: %+v", err)
	}
	if got.CodeGitHubSettingID != 1 || got.ProjectID != 2 || got.Name != "setting" {
		t.Fatalf("Unexpected result: %+v", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("there were unfulfilled expectations: %s", err)
	}
}

func TestCreateGitHubSetting(t *testing.T) {
	now := time.Now()
	installationID := uint64(12345)
	type args struct {
		data *code.GitHubSettingForUpsert
	}

	cases := []struct {
		name        string
		args        args
		want        *model.CodeGitHubSetting
		wantErr     bool
		mockClosure func(mock sqlmock.Sqlmock)
	}{
		{
			name: "OK with token",
			args: args{
				data: &code.GitHubSettingForUpsert{GithubSettingId: 1, Name: "name", ProjectId: 1, Type: code.Type_ORGANIZATION, TargetResource: "target", GithubUser: "user", PersonalAccessToken: "token"},
			},
			want:    &model.CodeGitHubSetting{CodeGitHubSettingID: 1, Name: "github_setting1", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "user", PersonalAccessToken: "token", CreatedAt: now, UpdatedAt: now},
			wantErr: false,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(regexp.QuoteMeta(createGitHubWithToken)).WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectQuery(regexp.QuoteMeta(selectGetCodeGitHubSettingByUniqueIndex)).WillReturnRows(sqlmock.NewRows([]string{
					"code_github_setting_id", "name", "project_id", "type", "target_resource", "github_user", "personal_access_token", "created_at", "updated_at"}).
					AddRow(uint32(1), "github_setting1", uint32(1), "ORGANIZATION", "target", "user", "token", now, now))
			},
		},
		{
			name: "OK github app",
			args: args{
				data: &code.GitHubSettingForUpsert{GithubSettingId: 1, Name: "name", ProjectId: 1, Type: code.Type_ORGANIZATION, TargetResource: "target", GithubUser: "user", AuthMode: code.GitHubAuthModeGitHubApp, InstallationId: installationID},
			},
			want:    &model.CodeGitHubSetting{CodeGitHubSettingID: 1, Name: "github_setting1", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "user", InstallationID: &installationID, AuthMode: code.GitHubAuthModeGitHubApp, CreatedAt: now, UpdatedAt: now},
			wantErr: false,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(regexp.QuoteMeta(createGitHubAppAuth)).WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectQuery(regexp.QuoteMeta(selectGetCodeGitHubSettingByUniqueIndex)).WillReturnRows(sqlmock.NewRows([]string{
					"code_github_setting_id", "name", "project_id", "type", "target_resource", "github_user", "installation_id", "auth_mode", "created_at", "updated_at"}).
					AddRow(uint32(1), "github_setting1", uint32(1), "ORGANIZATION", "target", "user", installationID, code.GitHubAuthModeGitHubApp, now, now))
			},
		},
		{
			name: "OK github app without installation id",
			args: args{
				data: &code.GitHubSettingForUpsert{GithubSettingId: 1, Name: "name", ProjectId: 1, Type: code.Type_ORGANIZATION, TargetResource: "target", GithubUser: "user", AuthMode: code.GitHubAuthModeGitHubApp},
			},
			want:    &model.CodeGitHubSetting{CodeGitHubSettingID: 1, Name: "github_setting1", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "user", AuthMode: code.GitHubAuthModeGitHubApp, CreatedAt: now, UpdatedAt: now},
			wantErr: false,
			mockClosure: func(mock sqlmock.Sqlmock) {
				query := strings.Replace(createGitHubAppAuth, "?, ?, ?, ?, ?, ?, ?, ?, ?, ?", "?, ?, ?, ?, ?, ?, ?, ?, NULL, ?", 1)
				mock.ExpectExec(regexp.QuoteMeta(query)).WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectQuery(regexp.QuoteMeta(selectGetCodeGitHubSettingByUniqueIndex)).WillReturnRows(sqlmock.NewRows([]string{
					"code_github_setting_id", "name", "project_id", "type", "target_resource", "github_user", "auth_mode", "created_at", "updated_at"}).
					AddRow(uint32(1), "github_setting1", uint32(1), "ORGANIZATION", "target", "user", code.GitHubAuthModeGitHubApp, now, now))
			},
		},
		{
			name: "OK personal access token auth mode",
			args: args{
				data: &code.GitHubSettingForUpsert{GithubSettingId: 1, Name: "name", ProjectId: 1, Type: code.Type_ORGANIZATION, TargetResource: "target", GithubUser: "user", AuthMode: code.GitHubAuthModePersonalAccessToken},
			},
			want:    &model.CodeGitHubSetting{CodeGitHubSettingID: 1, Name: "github_setting1", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "user", PersonalAccessToken: "token", AuthMode: code.GitHubAuthModePersonalAccessToken, CreatedAt: now, UpdatedAt: now},
			wantErr: false,
			mockClosure: func(mock sqlmock.Sqlmock) {
				query := strings.Replace(createGitHubPATAuth, "?, ?, ?, ?, ?, ?, ?, ?, ?, ?", "?, ?, ?, ?, ?, ?, ?, NULL, ?, ?", 1)
				mock.ExpectExec(regexp.QuoteMeta(query)).WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectQuery(regexp.QuoteMeta(selectGetCodeGitHubSettingByUniqueIndex)).WillReturnRows(sqlmock.NewRows([]string{
					"code_github_setting_id", "name", "project_id", "type", "target_resource", "github_user", "personal_access_token", "auth_mode", "created_at", "updated_at"}).
					AddRow(uint32(1), "github_setting1", uint32(1), "ORGANIZATION", "target", "user", "token", code.GitHubAuthModePersonalAccessToken, now, now))
			},
		},
		{
			name: "OK without token",
			args: args{
				data: &code.GitHubSettingForUpsert{GithubSettingId: 1, Name: "name", ProjectId: 1, Type: code.Type_ORGANIZATION, TargetResource: "target", GithubUser: "user"},
			},
			want:    &model.CodeGitHubSetting{CodeGitHubSettingID: 1, Name: "github_setting1", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "user", PersonalAccessToken: "token", CreatedAt: now, UpdatedAt: now},
			wantErr: false,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(regexp.QuoteMeta(createGitHubSettingWithoutToken)).WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectQuery(regexp.QuoteMeta(selectGetCodeGitHubSettingByUniqueIndex)).WillReturnRows(sqlmock.NewRows([]string{
					"code_github_setting_id", "name", "project_id", "type", "target_resource", "github_user", "personal_access_token", "created_at", "updated_at"}).
					AddRow(uint32(1), "github_setting1", uint32(1), "ORGANIZATION", "target", "user", "token", now, now))
			},
		},
		{
			name: "NG DB error",
			args: args{
				data: &code.GitHubSettingForUpsert{GithubSettingId: 1, Name: "name", ProjectId: 1, Type: code.Type_ORGANIZATION, TargetResource: "target", GithubUser: "user", PersonalAccessToken: "token"},
			},
			want:    nil,
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(regexp.QuoteMeta(createGitHubWithToken)).WillReturnError(errors.New("DB error"))
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			db, mock, err := newDBMock()
			if err != nil {
				t.Fatalf("An error '%s' was not expected when opening a stub database connection", err)
			}
			c.mockClosure(mock)
			got, err := db.CreateGitHubSetting(ctx, c.args.data)
			if err != nil && !c.wantErr {
				t.Fatalf("Unexpected error: %+v", err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("Unexpected mapping: want=%+v, got=%+v", c.want, got)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
		})
	}
}

func TestUpdateGitHubSetting(t *testing.T) {
	now := time.Now()
	db, mock, err := newDBMock()
	if err != nil {
		t.Fatalf("An error '%s' was not expected when opening a stub database connection", err)
	}
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT \* FROM code_github_setting WHERE project_id = \? AND code_github_setting_id = \? FOR UPDATE`).WithArgs(uint32(1), uint32(1)).WillReturnRows(sqlmock.NewRows([]string{"code_github_setting_id", "project_id", "base_url", "personal_access_token"}).AddRow(1, 1, "", "old-token"))
	mock.ExpectExec(regexp.QuoteMeta(updateGitHubWithToken)).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `code_github_setting` WHERE code_github_setting_id = ?")).WillReturnRows(sqlmock.NewRows([]string{
		"code_github_setting_id", "name", "project_id", "type", "target_resource", "github_user", "personal_access_token", "created_at", "updated_at"}).
		AddRow(uint32(1), "updated", uint32(1), "ORGANIZATION", "target", "user", "token", now, now))

	mock.ExpectCommit()
	got, err := db.UpdateGitHubSetting(context.Background(), &code.GitHubSettingForUpsert{
		GithubSettingId:     1,
		Name:                "updated",
		ProjectId:           1,
		Type:                code.Type_ORGANIZATION,
		TargetResource:      "target",
		GithubUser:          "user",
		PersonalAccessToken: "token",
	})
	if err != nil {
		t.Fatalf("Unexpected error: %+v", err)
	}
	if got.CodeGitHubSettingID != 1 || got.ProjectID != 1 || got.Name != "updated" {
		t.Fatalf("Unexpected result: %+v", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("there were unfulfilled expectations: %s", err)
	}
}

func TestUpdateGitHubAppVerification(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name        string
		want        *model.CodeGitHubSetting
		wantErr     bool
		mockClosure func(mock sqlmock.Sqlmock)
	}{
		{
			name: "OK",
			want: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1,
				ProjectID:           1,
				AuthMode:            code.GitHubAuthModeGitHubApp,
				VerificationStatus:  code.GitHubVerificationStatusSuccess,
				VerifiedGitHubUser:  "octocat",
				VerifiedAt:          now,
			},
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(regexp.QuoteMeta(updateGitHubAppVerification)).
					WithArgs(code.GitHubVerificationStatusSuccess, code.GitHubVerificationStatusSuccess, code.GitHubVerificationStatusSuccess, "octocat", now, uint32(1), uint32(1), code.GitHubAuthModeGitHubApp).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `code_github_setting` WHERE project_id = ? AND code_github_setting_id = ?")).WillReturnRows(sqlmock.NewRows([]string{
					"code_github_setting_id", "project_id", "auth_mode", "verification_status", "verified_github_user", "verified_at"}).
					AddRow(uint32(1), uint32(1), code.GitHubAuthModeGitHubApp, code.GitHubVerificationStatusSuccess, "octocat", now))
			},
		},
		{
			name:    "NG no rows updated",
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(regexp.QuoteMeta(updateGitHubAppVerification)).
					WithArgs(code.GitHubVerificationStatusSuccess, code.GitHubVerificationStatusSuccess, code.GitHubVerificationStatusSuccess, "octocat", now, uint32(1), uint32(1), code.GitHubAuthModeGitHubApp).
					WillReturnResult(sqlmock.NewResult(1, 0))
			},
		},
		{
			name:    "NG DB error",
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(regexp.QuoteMeta(updateGitHubAppVerification)).
					WithArgs(code.GitHubVerificationStatusSuccess, code.GitHubVerificationStatusSuccess, code.GitHubVerificationStatusSuccess, "octocat", now, uint32(1), uint32(1), code.GitHubAuthModeGitHubApp).
					WillReturnError(errors.New("DB error"))
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			db, mock, err := newDBMock()
			if err != nil {
				t.Fatalf("An error '%s' was not expected when opening a stub database connection", err)
			}
			c.mockClosure(mock)
			got, err := db.UpdateGitHubAppVerification(ctx, 1, 1, code.GitHubVerificationStatusSuccess, "octocat", now)
			if err != nil && !c.wantErr {
				t.Fatalf("Unexpected error: %+v", err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("Unexpected mapping: want=%+v, got=%+v", c.want, got)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
		})
	}
}

func TestUpdateGitHubAppInstallationVerification(t *testing.T) {
	now := time.Now()
	installationID := uint64(12345)
	cases := []struct {
		name        string
		want        *model.CodeGitHubSetting
		wantErr     bool
		mockClosure func(mock sqlmock.Sqlmock)
	}{
		{
			name: "OK",
			want: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1,
				ProjectID:           1,
				InstallationID:      &installationID,
				AuthMode:            code.GitHubAuthModeGitHubApp,
				VerificationStatus:  code.GitHubVerificationStatusSuccess,
				VerifiedGitHubUser:  "octocat",
				VerifiedAt:          now,
			},
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(regexp.QuoteMeta(updateGitHubAppInstallationVerification)).
					WithArgs(installationID, code.GitHubVerificationStatusSuccess, code.GitHubVerificationStatusSuccess, code.GitHubVerificationStatusSuccess, "octocat", now, uint32(1), uint32(1), code.GitHubAuthModeGitHubApp).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `code_github_setting` WHERE project_id = ? AND code_github_setting_id = ?")).WillReturnRows(sqlmock.NewRows([]string{
					"code_github_setting_id", "project_id", "installation_id", "auth_mode", "verification_status", "verified_github_user", "verified_at"}).
					AddRow(uint32(1), uint32(1), installationID, code.GitHubAuthModeGitHubApp, code.GitHubVerificationStatusSuccess, "octocat", now))
			},
		},
		{
			name:    "NG installation_id is zero",
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
			},
		},
		{
			name:    "NG no rows updated",
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(regexp.QuoteMeta(updateGitHubAppInstallationVerification)).
					WithArgs(installationID, code.GitHubVerificationStatusSuccess, code.GitHubVerificationStatusSuccess, code.GitHubVerificationStatusSuccess, "octocat", now, uint32(1), uint32(1), code.GitHubAuthModeGitHubApp).
					WillReturnResult(sqlmock.NewResult(1, 0))
			},
		},
		{
			name:    "NG DB error",
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(regexp.QuoteMeta(updateGitHubAppInstallationVerification)).
					WithArgs(installationID, code.GitHubVerificationStatusSuccess, code.GitHubVerificationStatusSuccess, code.GitHubVerificationStatusSuccess, "octocat", now, uint32(1), uint32(1), code.GitHubAuthModeGitHubApp).
					WillReturnError(errors.New("DB error"))
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			db, mock, err := newDBMock()
			if err != nil {
				t.Fatalf("An error '%s' was not expected when opening a stub database connection", err)
			}
			c.mockClosure(mock)
			inputInstallationID := installationID
			if c.name == "NG installation_id is zero" {
				inputInstallationID = 0
			}
			got, err := db.UpdateGitHubAppInstallationVerification(ctx, 1, 1, inputInstallationID, code.GitHubVerificationStatusSuccess, "octocat", now)
			if err != nil && !c.wantErr {
				t.Fatalf("Unexpected error: %+v", err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("Unexpected mapping: want=%+v, got=%+v", c.want, got)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
		})
	}
}

func TestCompleteGitHubAppVerification(t *testing.T) {
	now := time.Now()
	installationID := uint64(12345)
	repositories := []*code.GitHubAppSettingRepositoryForUpsert{
		{GithubSettingId: 1, GithubRepositoryId: 67890, GithubRepositoryFullName: "owner/repo"},
	}
	wantSetting := &model.CodeGitHubSetting{
		CodeGitHubSettingID: 1,
		ProjectID:           1,
		InstallationID:      &installationID,
		AuthMode:            code.GitHubAuthModeGitHubApp,
		VerificationStatus:  code.GitHubVerificationStatusPendingUserVerification,
		VerifiedAt:          now,
	}
	wantRepositories := &[]model.GitHubAppSettingRepository{
		{
			GitHubAppSettingRepositoryID: 10,
			CodeGitHubSettingID:          1,
			GitHubRepositoryID:           67890,
			GitHubRepositoryFullName:     "owner/repo",
			CreatedAt:                    now,
			UpdatedAt:                    now,
		},
	}
	cases := []struct {
		name        string
		inputRepos  []*code.GitHubAppSettingRepositoryForUpsert
		wantSetting *model.CodeGitHubSetting
		wantRepos   *[]model.GitHubAppSettingRepository
		wantErr     bool
		mockClosure func(mock sqlmock.Sqlmock)
	}{
		{
			name:        "OK",
			inputRepos:  repositories,
			wantSetting: wantSetting,
			wantRepos:   wantRepositories,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta(updateGitHubAppInstallationVerification)).
					WithArgs(installationID, code.GitHubVerificationStatusPendingUserVerification, code.GitHubVerificationStatusPendingUserVerification, code.GitHubVerificationStatusSuccess, "octocat", now, uint32(1), uint32(1), code.GitHubAuthModeGitHubApp).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectExec(regexp.QuoteMeta(deleteGitHubAppSettingRepository)).
					WithArgs(uint32(1)).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectExec(regexp.QuoteMeta(insertGitHubAppSettingRepository)).
					WithArgs(uint32(1), uint64(67890), "owner/repo").
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `code_github_setting` WHERE project_id = ? AND code_github_setting_id = ?")).
					WillReturnRows(sqlmock.NewRows([]string{
						"code_github_setting_id", "project_id", "installation_id", "auth_mode", "verification_status", "verified_github_user", "verified_at"}).
						AddRow(uint32(1), uint32(1), installationID, code.GitHubAuthModeGitHubApp, code.GitHubVerificationStatusPendingUserVerification, "", now))
				mock.ExpectQuery(regexp.QuoteMeta(selectListGitHubAppSettingRepository+" and repo.code_github_setting_id = ?")).
					WithArgs(uint32(1), uint32(1)).
					WillReturnRows(sqlmock.NewRows([]string{
						"ghapp_setting_repository_id", "code_github_setting_id", "github_repository_id", "github_repository_full_name", "created_at", "updated_at"}).
						AddRow(uint32(10), uint32(1), uint64(67890), "owner/repo", now, now))
				mock.ExpectCommit()
			},
		},
		{
			name:       "NG installation_id is zero",
			inputRepos: repositories,
			wantErr:    true,
			mockClosure: func(mock sqlmock.Sqlmock) {
			},
		},
		{
			name: "NG github setting id mismatch",
			inputRepos: []*code.GitHubAppSettingRepositoryForUpsert{
				{GithubSettingId: 2, GithubRepositoryId: 67890, GithubRepositoryFullName: "owner/repo"},
			},
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
			},
		},
		{
			name:       "NG no rows updated",
			inputRepos: repositories,
			wantErr:    true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta(updateGitHubAppInstallationVerification)).
					WithArgs(installationID, code.GitHubVerificationStatusPendingUserVerification, code.GitHubVerificationStatusPendingUserVerification, code.GitHubVerificationStatusSuccess, "octocat", now, uint32(1), uint32(1), code.GitHubAuthModeGitHubApp).
					WillReturnResult(sqlmock.NewResult(1, 0))
				mock.ExpectRollback()
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			db, mock, err := newDBMock()
			if err != nil {
				t.Fatalf("An error '%s' was not expected when opening a stub database connection", err)
			}
			c.mockClosure(mock)
			inputInstallationID := installationID
			if c.name == "NG installation_id is zero" {
				inputInstallationID = 0
			}
			gotSetting, gotRepos, err := db.CompleteGitHubAppVerification(ctx, 1, 1, inputInstallationID, c.inputRepos, "octocat", now)
			if err != nil && !c.wantErr {
				t.Fatalf("Unexpected error: %+v", err)
			}
			if !reflect.DeepEqual(gotSetting, c.wantSetting) {
				t.Fatalf("Unexpected setting mapping: want=%+v, got=%+v", c.wantSetting, gotSetting)
			}
			if !reflect.DeepEqual(gotRepos, c.wantRepos) {
				t.Fatalf("Unexpected repository mapping: want=%+v, got=%+v", c.wantRepos, gotRepos)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
		})
	}
}

func TestListGitHubAppSettingRepository(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name            string
		githubSettingID uint32
		want            *[]model.GitHubAppSettingRepository
		wantErr         bool
		mockClosure     func(mock sqlmock.Sqlmock)
	}{
		{
			name: "OK list all repositories in project",
			want: &[]model.GitHubAppSettingRepository{
				{
					GitHubAppSettingRepositoryID: 10,
					CodeGitHubSettingID:          1,
					GitHubRepositoryID:           67890,
					GitHubRepositoryFullName:     "owner/repo",
					CreatedAt:                    now,
					UpdatedAt:                    now,
				},
			},
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(selectListGitHubAppSettingRepository)).
					WithArgs(uint32(1)).
					WillReturnRows(sqlmock.NewRows([]string{
						"ghapp_setting_repository_id", "code_github_setting_id", "github_repository_id", "github_repository_full_name", "created_at", "updated_at"}).
						AddRow(uint32(10), uint32(1), uint64(67890), "owner/repo", now, now))
			},
		},
		{
			name:            "OK list repositories by github setting",
			githubSettingID: 1,
			want:            &[]model.GitHubAppSettingRepository{},
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(selectListGitHubAppSettingRepository+" and repo.code_github_setting_id = ?")).
					WithArgs(uint32(1), uint32(1)).
					WillReturnRows(sqlmock.NewRows([]string{
						"ghapp_setting_repository_id", "code_github_setting_id", "github_repository_id", "github_repository_full_name", "created_at", "updated_at"}))
			},
		},
		{
			name:    "NG DB error",
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(selectListGitHubAppSettingRepository)).
					WithArgs(uint32(1)).
					WillReturnError(errors.New("DB error"))
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			db, mock, err := newDBMock()
			if err != nil {
				t.Fatalf("An error '%s' was not expected when opening a stub database connection", err)
			}
			c.mockClosure(mock)
			got, err := db.ListGitHubAppSettingRepository(ctx, 1, c.githubSettingID)
			if err != nil && !c.wantErr {
				t.Fatalf("Unexpected error: %+v", err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("Unexpected mapping: want=%+v, got=%+v", c.want, got)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
		})
	}
}

func TestListGitHubAppSettingRepositoryImmediately(t *testing.T) {
	now := time.Now()
	ctx := context.Background()
	db, mock, err := newDBMock()
	if err != nil {
		t.Fatalf("An error '%s' was not expected when opening a stub database connection", err)
	}
	mock.ExpectQuery(regexp.QuoteMeta(selectListGitHubAppSettingRepository+" and repo.code_github_setting_id = ?")).
		WithArgs(uint32(1), uint32(1)).
		WillReturnRows(sqlmock.NewRows([]string{
			"ghapp_setting_repository_id", "code_github_setting_id", "github_repository_id", "github_repository_full_name", "created_at", "updated_at"}).
			AddRow(uint32(10), uint32(1), uint64(67890), "owner/repo", now, now))

	got, err := db.ListGitHubAppSettingRepositoryImmediately(ctx, 1, 1)
	if err != nil {
		t.Fatalf("Unexpected error: %+v", err)
	}
	want := &[]model.GitHubAppSettingRepository{{
		GitHubAppSettingRepositoryID: 10,
		CodeGitHubSettingID:          1,
		GitHubRepositoryID:           67890,
		GitHubRepositoryFullName:     "owner/repo",
		CreatedAt:                    now,
		UpdatedAt:                    now,
	}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Unexpected mapping: want=%+v, got=%+v", want, got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("there were unfulfilled expectations: %s", err)
	}
}

func TestDeleteGitHubAppSettingRepository(t *testing.T) {
	cases := []struct {
		name        string
		wantErr     bool
		mockClosure func(mock sqlmock.Sqlmock)
	}{
		{
			name:    "OK",
			wantErr: false,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("DELETE FROM `ghapp_setting_repository` WHERE code_github_setting_id = ?")).
					WithArgs(uint32(1)).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
		},
		{
			name:    "NG DB error",
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("DELETE FROM `ghapp_setting_repository` WHERE code_github_setting_id = ?")).
					WithArgs(uint32(1)).
					WillReturnError(errors.New("DB error"))
				mock.ExpectRollback()
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			db, mock, err := newDBMock()
			if err != nil {
				t.Fatalf("An error '%s' was not expected when opening a stub database connection", err)
			}
			c.mockClosure(mock)
			err = db.DeleteGitHubAppSettingRepository(ctx, 1)
			if err != nil && !c.wantErr {
				t.Fatalf("Unexpected error: %+v", err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
		})
	}
}

func TestDeleteGitHubSetting(t *testing.T) {
	type args struct {
		ProjectID           uint32
		CodeGitHubSettingID uint32
	}

	cases := []struct {
		name        string
		args        args
		wantErr     bool
		mockClosure func(mock sqlmock.Sqlmock)
	}{
		{
			name:    "OK",
			args:    args{ProjectID: 1, CodeGitHubSettingID: 1},
			wantErr: false,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("DELETE FROM `code_github_setting` WHERE project_id = ? AND code_github_setting_id = ?")).WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
		},
		{
			name:    "NG DB error",
			args:    args{ProjectID: 1, CodeGitHubSettingID: 1},
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("DELETE FROM `code_github_setting` WHERE project_id = ? AND code_github_setting_id = ?")).WillReturnError(errors.New("DB error"))
				mock.ExpectRollback()
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			db, mock, err := newDBMock()
			if err != nil {
				t.Fatalf("An error '%s' was not expected when opening a stub database connection", err)
			}
			c.mockClosure(mock)
			err = db.DeleteGitHubSetting(ctx, c.args.ProjectID, c.args.CodeGitHubSettingID)
			if err != nil && !c.wantErr {
				t.Fatalf("Unexpected error: %+v", err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
		})
	}
}

func TestListGitleaksSetting(t *testing.T) {
	now := time.Now()
	type args struct {
		ProjectID uint32
	}

	cases := []struct {
		name        string
		args        args
		want        *[]model.CodeGitleaksSetting
		wantErr     bool
		mockClosure func(mock sqlmock.Sqlmock)
	}{
		{
			name: "OK",
			args: args{ProjectID: 1},
			want: &[]model.CodeGitleaksSetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, ScanPublic: true, ScanInternal: true, ScanPrivate: true, Status: "OK", ScanAt: now, CreatedAt: now, UpdatedAt: now},
				{CodeGitHubSettingID: 2, CodeDataSourceID: 1, ProjectID: 1, ScanPublic: false, ScanInternal: true, ScanPrivate: false, Status: "OK", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			wantErr: false,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("select * from code_gitleaks_setting where project_id = ?")).WillReturnRows(sqlmock.NewRows([]string{
					"code_github_setting_id", "code_data_source_id", "project_id", "scan_public", "scan_internal", "scan_private", "status", "scan_at", "created_at", "updated_at"}).
					AddRow(uint32(1), uint32(1), uint32(1), true, true, true, "OK", now, now, now).
					AddRow(uint32(2), uint32(1), uint32(1), false, true, false, "OK", now, now, now))
			},
		},
		{
			name: "OK project_id 0 value",
			args: args{ProjectID: 0},
			want: &[]model.CodeGitleaksSetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, ScanPublic: true, ScanInternal: true, ScanPrivate: true, Status: "OK", ScanAt: now, CreatedAt: now, UpdatedAt: now},
				{CodeGitHubSettingID: 2, CodeDataSourceID: 1, ProjectID: 1, ScanPublic: false, ScanInternal: true, ScanPrivate: false, Status: "OK", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			wantErr: false,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("select * from code_gitleaks_setting")).WillReturnRows(sqlmock.NewRows([]string{
					"code_github_setting_id", "code_data_source_id", "project_id", "scan_public", "scan_internal", "scan_private", "status", "scan_at", "created_at", "updated_at"}).
					AddRow(uint32(1), uint32(1), uint32(1), true, true, true, "OK", now, now, now).
					AddRow(uint32(2), uint32(1), uint32(1), false, true, false, "OK", now, now, now))
			},
		},
		{
			name:    "NG DB error",
			args:    args{ProjectID: 1},
			want:    nil,
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("select * from code_gitleaks_setting where project_id = ?")).WillReturnError(errors.New("DB error"))
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			db, mock, err := newDBMock()
			if err != nil {
				t.Fatalf("An error '%s' was not expected when opening a stub database connection", err)
			}
			c.mockClosure(mock)
			got, err := db.ListGitleaksSetting(ctx, c.args.ProjectID)
			if err != nil && !c.wantErr {
				t.Fatalf("Unexpected error: %+v", err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("Unexpected mapping: want=%+v, got=%+v", c.want, got)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
		})
	}
}

func TestGetGitleaksSetting(t *testing.T) {
	now := time.Now()
	type args struct {
		ProjectID           uint32
		CodeGitHubSettingID uint32
	}

	cases := []struct {
		name        string
		args        args
		want        *model.CodeGitleaksSetting
		wantErr     bool
		mockClosure func(mock sqlmock.Sqlmock)
	}{
		{
			name:    "OK",
			args:    args{ProjectID: 1, CodeGitHubSettingID: 1},
			want:    &model.CodeGitleaksSetting{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, ScanPublic: true, ScanInternal: true, ScanPrivate: true, Status: "OK", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			wantErr: false,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `code_gitleaks_setting` WHERE project_id = ? AND code_github_setting_id = ?")).WillReturnRows(sqlmock.NewRows([]string{
					"code_github_setting_id", "code_data_source_id", "project_id", "scan_public", "scan_internal", "scan_private", "status", "scan_at", "created_at", "updated_at"}).
					AddRow(uint32(1), uint32(1), uint32(1), true, true, true, "OK", now, now, now))
			},
		},
		{
			name:    "NG DB error",
			args:    args{ProjectID: 1, CodeGitHubSettingID: 1},
			want:    nil,
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `code_gitleaks_setting` WHERE project_id = ? AND code_github_setting_id = ?")).WillReturnError(errors.New("DB error"))
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			db, mock, err := newDBMock()
			if err != nil {
				t.Fatalf("An error '%s' was not expected when opening a stub database connection", err)
			}
			c.mockClosure(mock)
			got, err := db.GetGitleaksSetting(ctx, c.args.ProjectID, c.args.CodeGitHubSettingID)
			if err != nil && !c.wantErr {
				t.Fatalf("Unexpected error: %+v", err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("Unexpected mapping: want=%+v, got=%+v", c.want, got)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
		})
	}
}

func TestUpsertGitleaksSetting(t *testing.T) {
	now := time.Now()
	type args struct {
		data *code.GitleaksSettingForUpsert
	}

	cases := []struct {
		name        string
		args        args
		want        *model.CodeGitleaksSetting
		wantErr     bool
		mockClosure func(mock sqlmock.Sqlmock)
	}{
		{
			name: "OK",
			args: args{
				data: &code.GitleaksSettingForUpsert{GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, RepositoryPattern: "repo", ScanPublic: true, ScanInternal: true, ScanPrivate: true, Status: code.Status_OK, StatusDetail: "detail", ScanAt: now.Unix()},
			},
			want:    &model.CodeGitleaksSetting{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, ScanPublic: true, ScanInternal: true, ScanPrivate: true, Status: "OK", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			wantErr: false,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(regexp.QuoteMeta(upsertGitleaksWithToken)).WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `code_gitleaks_setting` WHERE project_id = ? AND code_github_setting_id = ?")).WillReturnRows(sqlmock.NewRows([]string{
					"code_github_setting_id", "code_data_source_id", "project_id", "scan_public", "scan_internal", "scan_private", "status", "scan_at", "created_at", "updated_at"}).
					AddRow(uint32(1), uint32(1), uint32(1), true, true, true, "OK", now, now, now))
			},
		},
		{
			name: "NG DB error",
			args: args{
				data: &code.GitleaksSettingForUpsert{GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, RepositoryPattern: "repo", ScanPublic: true, ScanInternal: true, ScanPrivate: true, Status: code.Status_OK, StatusDetail: "detail", ScanAt: now.Unix()},
			},
			want:    nil,
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(regexp.QuoteMeta(upsertGitleaksWithToken)).WillReturnError(errors.New("DB error"))
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			db, mock, err := newDBMock()
			if err != nil {
				t.Fatalf("An error '%s' was not expected when opening a stub database connection", err)
			}
			c.mockClosure(mock)
			got, err := db.UpsertGitleaksSetting(ctx, c.args.data)
			if err != nil && !c.wantErr {
				t.Fatalf("Unexpected error: %+v", err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("Unexpected mapping: want=%+v, got=%+v", c.want, got)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
		})
	}
}

func TestDeleteGitleaksSetting(t *testing.T) {
	type args struct {
		ProjectID           uint32
		CodeGitHubSettingID uint32
	}

	cases := []struct {
		name        string
		args        args
		wantErr     bool
		mockClosure func(mock sqlmock.Sqlmock)
	}{
		{
			name:    "OK",
			args:    args{ProjectID: 1, CodeGitHubSettingID: 1},
			wantErr: false,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("DELETE FROM `code_gitleaks_setting` WHERE project_id = ? AND code_github_setting_id = ?")).WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
		},
		{
			name:    "NG DB error",
			args:    args{ProjectID: 1, CodeGitHubSettingID: 1},
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("DELETE FROM `code_gitleaks_setting` WHERE project_id = ? AND code_github_setting_id = ?")).WillReturnError(errors.New("DB error"))
				mock.ExpectRollback()
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			db, mock, err := newDBMock()
			if err != nil {
				t.Fatalf("An error '%s' was not expected when opening a stub database connection", err)
			}
			c.mockClosure(mock)
			err = db.DeleteGitleaksSetting(ctx, c.args.ProjectID, c.args.CodeGitHubSettingID)
			if err != nil && !c.wantErr {
				t.Fatalf("Unexpected error: %+v", err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
		})
	}
}

var codeGitleaksCacheTableColumn = []string{"code_github_setting_id", "repository_full_name", "scan_at", "created_at", "updated_at"}

var codeCodeScanRepositoryTableColumn = []string{
	"code_codescan_repository_id",
	"code_github_setting_id",
	"repository_full_name",
	"status",
	"status_detail",
	"scan_at",
	"created_at",
	"updated_at",
}

func TestListGitleaksCache(t *testing.T) {
	now := time.Now()
	type args struct {
		ProjectID           uint32
		CodeGitHubSettingID uint32
	}
	cases := []struct {
		name        string
		args        *args
		want        *[]model.CodeGitleaksCache
		wantErr     bool
		mockClosure func(mock sqlmock.Sqlmock)
	}{
		{
			name: "OK",
			args: &args{ProjectID: 1, CodeGitHubSettingID: 1},
			want: &[]model.CodeGitleaksCache{
				{CodeGitHubSettingID: 1, RepositoryFullName: "owner/repo", ScanAt: now, CreatedAt: now, UpdatedAt: now},
				{CodeGitHubSettingID: 2, RepositoryFullName: "owner/repo2", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			wantErr: false,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(
					regexp.QuoteMeta(selectListGitleaksCache)).
					WillReturnRows(sqlmock.NewRows(codeGitleaksCacheTableColumn).
						AddRow(uint32(1), "owner/repo", now, now, now).
						AddRow(uint32(2), "owner/repo2", now, now, now),
					)
			},
		},
		{
			name:    "NG DB error",
			args:    &args{ProjectID: 1, CodeGitHubSettingID: 1},
			want:    nil,
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(
					regexp.QuoteMeta(selectListGitleaksCache)).
					WillReturnError(errors.New("DB error"))
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db, mock, err := newDBMock()
			if err != nil {
				t.Fatalf("An error '%+v' was not expected when opening a stub database connection", err)
			}
			c.mockClosure(mock)
			got, err := db.ListGitleaksCache(context.TODO(), c.args.ProjectID, c.args.CodeGitHubSettingID)
			if err != nil && !c.wantErr {
				t.Fatalf("Unexpected error: %+v", err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("Unexpected mapping: want=%+v, got=%+v", c.want, got)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
		})
	}
}

func TestGetGitleaksCache(t *testing.T) {
	now := time.Now()
	type args struct {
		ProjectID           uint32
		CodeGitHubSettingID uint32
		RepositoryFullName  string
		Immediately         bool
	}
	cases := []struct {
		name        string
		args        *args
		want        *model.CodeGitleaksCache
		wantErr     bool
		mockClosure func(mock sqlmock.Sqlmock)
	}{
		{
			name:    "OK(immediately: true)",
			args:    &args{ProjectID: 1, CodeGitHubSettingID: 1, RepositoryFullName: "owner/repo", Immediately: true},
			want:    &model.CodeGitleaksCache{CodeGitHubSettingID: 1, RepositoryFullName: "owner/repo", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			wantErr: false,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(
					regexp.QuoteMeta(selectGetGitleaksCache)).
					WillReturnRows(sqlmock.NewRows(codeGitleaksCacheTableColumn).
						AddRow(uint32(1), "owner/repo", now, now, now),
					)
			},
		},
		{
			name:    "OK(immediately: false)",
			args:    &args{ProjectID: 1, CodeGitHubSettingID: 1, RepositoryFullName: "owner/repo", Immediately: false},
			want:    &model.CodeGitleaksCache{CodeGitHubSettingID: 1, RepositoryFullName: "owner/repo", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			wantErr: false,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(
					regexp.QuoteMeta(selectGetGitleaksCache)).
					WillReturnRows(sqlmock.NewRows(codeGitleaksCacheTableColumn).
						AddRow(uint32(1), "owner/repo", now, now, now))
			},
		},
		{
			name:    "NG DB error",
			args:    &args{ProjectID: 1, CodeGitHubSettingID: 1, RepositoryFullName: "owner/repo"},
			want:    nil,
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(
					regexp.QuoteMeta(selectGetGitleaksCache)).
					WillReturnError(errors.New("DB error"))
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db, mock, err := newDBMock()
			if err != nil {
				t.Fatalf("An error '%+v' was not expected when opening a stub database connection", err)
			}
			c.mockClosure(mock)
			got, err := db.GetGitleaksCache(context.TODO(), c.args.ProjectID, c.args.CodeGitHubSettingID, c.args.RepositoryFullName, false)
			if err != nil && !c.wantErr {
				t.Fatalf("Unexpected error: %+v", err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("Unexpected mapping: want=%+v, got=%+v", c.want, got)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
		})
	}
}

func TestUpsertGitleaksCache(t *testing.T) {
	now := time.Now()
	type args struct {
		ProjectID uint32
		Data      *code.GitleaksCacheForUpsert
	}

	cases := []struct {
		name        string
		args        args
		want        *model.CodeGitleaksCache
		wantErr     bool
		mockClosure func(mock sqlmock.Sqlmock)
	}{
		{
			name: "OK",
			args: args{
				ProjectID: 1,
				Data:      &code.GitleaksCacheForUpsert{GithubSettingId: 1, RepositoryFullName: "owner/repo", ScanAt: now.Unix()},
			},
			want:    &model.CodeGitleaksCache{CodeGitHubSettingID: 1, RepositoryFullName: "owner/repo", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			wantErr: false,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(
					regexp.QuoteMeta(upsertGitleaksCache)).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectQuery(
					regexp.QuoteMeta(selectGetGitleaksCache)).
					WillReturnRows(sqlmock.NewRows(codeGitleaksCacheTableColumn).
						AddRow(uint32(1), "owner/repo", now, now, now))
			},
		},
		{
			name: "NG DB error",
			args: args{
				ProjectID: 1,
				Data:      &code.GitleaksCacheForUpsert{GithubSettingId: 1, RepositoryFullName: "owner/repo", ScanAt: now.Unix()},
			},
			want:    nil,
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(
					regexp.QuoteMeta(upsertGitleaksCache)).
					WillReturnError(errors.New("DB error"))
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db, mock, err := newDBMock()
			if err != nil {
				t.Fatalf("An error '%s' was not expected when opening a stub database connection", err)
			}
			c.mockClosure(mock)
			got, err := db.UpsertGitleaksCache(context.TODO(), c.args.ProjectID, c.args.Data)
			if err != nil && !c.wantErr {
				t.Fatalf("Unexpected error: %+v", err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("Unexpected mapping: want=%+v, got=%+v", c.want, got)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
		})
	}
}

func TestDeleteGitleaksCache(t *testing.T) {
	type args struct {
		CodeGitHubSettingID uint32
	}
	cases := []struct {
		name        string
		args        args
		wantErr     bool
		mockClosure func(mock sqlmock.Sqlmock)
	}{
		{
			name:    "OK",
			args:    args{CodeGitHubSettingID: 1},
			wantErr: false,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec("DELETE FROM .*").
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
		},
		{
			name:    "NG DB error",
			args:    args{CodeGitHubSettingID: 1},
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec("DELETE FROM .*").
					WillReturnError(errors.New("DB error"))
				mock.ExpectRollback()
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			db, mock, err := newDBMock()
			if err != nil {
				t.Fatalf("An error '%s' was not expected when opening a stub database connection", err)
			}
			c.mockClosure(mock)
			err = db.DeleteGitleaksCache(ctx, c.args.CodeGitHubSettingID)
			if err != nil && !c.wantErr {
				t.Fatalf("Unexpected error: %+v", err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
		})
	}
}

func TestListDependencySetting(t *testing.T) {
	now := time.Now()
	type args struct {
		ProjectID uint32
	}

	cases := []struct {
		name        string
		args        args
		want        *[]model.CodeDependencySetting
		wantErr     bool
		mockClosure func(mock sqlmock.Sqlmock)
	}{
		{
			name: "OK",
			args: args{ProjectID: 1},
			want: &[]model.CodeDependencySetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, RepositoryPattern: "repo", Status: "OK", ScanAt: now, CreatedAt: now, UpdatedAt: now},
				{CodeGitHubSettingID: 2, CodeDataSourceID: 1, ProjectID: 1, RepositoryPattern: "repo", Status: "OK", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			wantErr: false,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("select * from code_dependency_setting where project_id = ?")).WillReturnRows(sqlmock.NewRows([]string{
					"code_github_setting_id", "code_data_source_id", "project_id", "repository_pattern", "status", "scan_at", "created_at", "updated_at"}).
					AddRow(uint32(1), uint32(1), uint32(1), "repo", "OK", now, now, now).
					AddRow(uint32(2), uint32(1), uint32(1), "repo", "OK", now, now, now))
			},
		},
		{
			name: "OK project_id 0 value",
			args: args{ProjectID: 0},
			want: &[]model.CodeDependencySetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, RepositoryPattern: "repo", Status: "OK", ScanAt: now, CreatedAt: now, UpdatedAt: now},
				{CodeGitHubSettingID: 2, CodeDataSourceID: 1, ProjectID: 1, RepositoryPattern: "repo", Status: "OK", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			wantErr: false,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("select * from code_dependency_setting")).WillReturnRows(sqlmock.NewRows([]string{
					"code_github_setting_id", "code_data_source_id", "project_id", "repository_pattern", "status", "scan_at", "created_at", "updated_at"}).
					AddRow(uint32(1), uint32(1), uint32(1), "repo", "OK", now, now, now).
					AddRow(uint32(2), uint32(1), uint32(1), "repo", "OK", now, now, now))
			},
		},
		{
			name:    "NG DB error",
			args:    args{ProjectID: 1},
			want:    nil,
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("select * from code_dependency_setting where project_id = ?")).WillReturnError(errors.New("DB error"))
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			db, mock, err := newDBMock()
			if err != nil {
				t.Fatalf("An error '%s' was not expected when opening a stub database connection", err)
			}
			c.mockClosure(mock)
			got, err := db.ListDependencySetting(ctx, c.args.ProjectID)
			if err != nil && !c.wantErr {
				t.Fatalf("Unexpected error: %+v", err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("Unexpected mapping: want=%+v, got=%+v", c.want, got)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
		})
	}
}

func TestGetDependencySetting(t *testing.T) {
	now := time.Now()
	type args struct {
		ProjectID           uint32
		CodeGitHubSettingID uint32
	}

	cases := []struct {
		name        string
		args        args
		want        *model.CodeDependencySetting
		wantErr     bool
		mockClosure func(mock sqlmock.Sqlmock)
	}{
		{
			name:    "OK",
			args:    args{ProjectID: 1, CodeGitHubSettingID: 1},
			want:    &model.CodeDependencySetting{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, RepositoryPattern: "repo", Status: "OK", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			wantErr: false,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `code_dependency_setting` WHERE project_id = ? AND code_github_setting_id = ?")).WillReturnRows(sqlmock.NewRows([]string{
					"code_github_setting_id", "code_data_source_id", "project_id", "repository_pattern", "status", "scan_at", "created_at", "updated_at"}).
					AddRow(uint32(1), uint32(1), uint32(1), "repo", "OK", now, now, now))
			},
		},
		{
			name:    "NG DB error",
			args:    args{ProjectID: 1, CodeGitHubSettingID: 1},
			want:    nil,
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `code_dependency_setting` WHERE project_id = ? AND code_github_setting_id = ?")).WillReturnError(errors.New("DB error"))
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			db, mock, err := newDBMock()
			if err != nil {
				t.Fatalf("An error '%s' was not expected when opening a stub database connection", err)
			}
			c.mockClosure(mock)
			got, err := db.GetDependencySetting(ctx, c.args.ProjectID, c.args.CodeGitHubSettingID)
			if err != nil && !c.wantErr {
				t.Fatalf("Unexpected error: %+v", err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("Unexpected mapping: want=%+v, got=%+v", c.want, got)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
		})
	}
}

func TestUpsertDependencySetting(t *testing.T) {
	now := time.Now()
	type args struct {
		data *code.DependencySettingForUpsert
	}

	cases := []struct {
		name        string
		args        args
		want        *model.CodeDependencySetting
		wantErr     bool
		mockClosure func(mock sqlmock.Sqlmock)
	}{
		{
			name: "OK",
			args: args{
				data: &code.DependencySettingForUpsert{GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, RepositoryPattern: "repo", Status: code.Status_OK, StatusDetail: "detail", ScanAt: now.Unix()},
			},
			want:    &model.CodeDependencySetting{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			wantErr: false,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(regexp.QuoteMeta(upsertDependencySetting)).WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `code_dependency_setting` WHERE project_id = ? AND code_github_setting_id = ?")).WillReturnRows(sqlmock.NewRows([]string{
					"code_github_setting_id", "code_data_source_id", "project_id", "status", "scan_at", "created_at", "updated_at"}).
					AddRow(uint32(1), uint32(1), uint32(1), "OK", now, now, now))
			},
		},
		{
			name: "NG DB error",
			args: args{
				data: &code.DependencySettingForUpsert{GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, RepositoryPattern: "repo", Status: code.Status_OK, StatusDetail: "detail", ScanAt: now.Unix()},
			},
			want:    nil,
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(regexp.QuoteMeta(upsertDependencySetting)).WillReturnError(errors.New("DB error"))
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			db, mock, err := newDBMock()
			if err != nil {
				t.Fatalf("An error '%s' was not expected when opening a stub database connection", err)
			}
			c.mockClosure(mock)
			got, err := db.UpsertDependencySetting(ctx, c.args.data)
			if err != nil && !c.wantErr {
				t.Fatalf("Unexpected error: %+v", err)
			}
			// 自動生成されるタイムスタンプをwantで指定できないのでそれ以外の値を比較
			if c.want != nil && ((got.CodeGitHubSettingID != c.want.CodeGitHubSettingID) || (got.CodeDataSourceID != c.want.CodeDataSourceID) || (got.ProjectID != c.want.ProjectID) || (got.Status != c.want.Status) || (got.StatusDetail != c.want.StatusDetail)) {
				t.Fatalf("Unexpected mapping: want=%+v, got=%+v", c.want, got)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
		})
	}
}

func TestInitializeGitleaksAndDependencyRepositories(t *testing.T) {
	scanAt := time.Now()

	cases := []struct {
		name            string
		repositoryQuery string
		parentQuery     string
		statusDetail    string
		initialize      func(*Client) error
	}{
		{
			name:            "Gitleaks",
			repositoryQuery: initializeGitleaksRepository,
			parentQuery:     updateGitleaksSettingStatusByRepo,
			statusDetail:    codeScanStatusDetailInProgress,
			initialize: func(db *Client) error {
				return db.InitializeGitleaksRepositories(context.Background(), 1, 2, []string{"owner/repo-1", "owner/repo-2"}, scanAt)
			},
		},
		{
			name:            "Dependency",
			repositoryQuery: initializeDependencyRepository,
			parentQuery:     updateDependencySettingStatusByRepo,
			statusDetail:    codeScanStatusDetailInProgress,
			initialize: func(db *Client) error {
				return db.InitializeDependencyRepositories(context.Background(), 1, 2, []string{"owner/repo-1", "owner/repo-2"}, scanAt)
			},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db, mock, err := newDBMock()
			if err != nil {
				t.Fatalf("Unexpected DB mock error: %+v", err)
			}
			mock.ExpectBegin()
			mock.ExpectQuery(regexp.QuoteMeta(selectExistsGitHubSetting)).
				WithArgs(uint32(1), uint32(2)).
				WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
			for _, repositoryName := range []string{"owner/repo-1", "owner/repo-2"} {
				mock.ExpectExec(regexp.QuoteMeta(c.repositoryQuery)).
					WithArgs(repositoryName, "IN_PROGRESS", c.statusDetail, scanAt, uint32(1), uint32(2)).
					WillReturnResult(sqlmock.NewResult(1, 1))
			}
			mock.ExpectExec(regexp.QuoteMeta(c.parentQuery)).
				WithArgs("IN_PROGRESS", c.statusDetail, scanAt, uint32(1), uint32(2)).
				WillReturnResult(sqlmock.NewResult(0, 1))
			mock.ExpectCommit()

			if err := c.initialize(db); err != nil {
				t.Fatalf("Unexpected error: %+v", err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
		})
	}
}

func TestInitializeCodeScanRepositories(t *testing.T) {
	scanAt := time.Now()

	type args struct {
		projectID          uint32
		githubSettingID    uint32
		repositoryFullName []string
	}
	cases := []struct {
		name        string
		args        args
		wantErr     bool
		mockClosure func(mock sqlmock.Sqlmock)
	}{
		{
			name: "OK",
			args: args{
				projectID:          1,
				githubSettingID:    2,
				repositoryFullName: []string{"owner/repo-1", "owner/repo-2"},
			},
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectQuery(regexp.QuoteMeta(selectExistsGitHubSetting)).
					WithArgs(uint32(1), uint32(2)).
					WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
				mock.ExpectExec(regexp.QuoteMeta(upsertCodeScanRepository)).
					WithArgs("owner/repo-1", "IN_PROGRESS", codeScanStatusDetailInProgress, scanAt, uint32(1), uint32(2)).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectExec(regexp.QuoteMeta(upsertCodeScanRepository)).
					WithArgs("owner/repo-2", "IN_PROGRESS", codeScanStatusDetailInProgress, scanAt, uint32(1), uint32(2)).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectExec(regexp.QuoteMeta(updateCodeScanSettingStatusByRepo)).
					WithArgs("IN_PROGRESS", codeScanStatusDetailInProgress, scanAt, uint32(1), uint32(2)).
					WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectCommit()
			},
		},
		{
			name: "OK empty repositories",
			args: args{
				projectID:          1,
				githubSettingID:    2,
				repositoryFullName: nil,
			},
			mockClosure: func(mock sqlmock.Sqlmock) {},
		},
		{
			name: "NG repository upsert error rolls back",
			args: args{
				projectID:          1,
				githubSettingID:    2,
				repositoryFullName: []string{"owner/repo"},
			},
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectQuery(regexp.QuoteMeta(selectExistsGitHubSetting)).
					WithArgs(uint32(1), uint32(2)).
					WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
				mock.ExpectExec(regexp.QuoteMeta(upsertCodeScanRepository)).
					WithArgs("owner/repo", "IN_PROGRESS", codeScanStatusDetailInProgress, scanAt, uint32(1), uint32(2)).
					WillReturnError(errors.New("DB error"))
				mock.ExpectRollback()
			},
		},
		{
			name: "NG github setting does not belong to project",
			args: args{
				projectID:          1,
				githubSettingID:    2,
				repositoryFullName: []string{"owner/repo"},
			},
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectQuery(regexp.QuoteMeta(selectExistsGitHubSetting)).
					WithArgs(uint32(1), uint32(2)).
					WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
				mock.ExpectRollback()
			},
		},
		{
			name: "OK parent update affects no rows",
			args: args{
				projectID:          1,
				githubSettingID:    2,
				repositoryFullName: []string{"owner/repo"},
			},
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectQuery(regexp.QuoteMeta(selectExistsGitHubSetting)).
					WithArgs(uint32(1), uint32(2)).
					WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
				mock.ExpectExec(regexp.QuoteMeta(upsertCodeScanRepository)).
					WithArgs("owner/repo", "IN_PROGRESS", codeScanStatusDetailInProgress, scanAt, uint32(1), uint32(2)).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectExec(regexp.QuoteMeta(updateCodeScanSettingStatusByRepo)).
					WithArgs("IN_PROGRESS", codeScanStatusDetailInProgress, scanAt, uint32(1), uint32(2)).
					WillReturnResult(sqlmock.NewResult(0, 0))
				mock.ExpectCommit()
			},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			db, mock, err := newDBMock()
			if err != nil {
				t.Fatalf("Unexpected DB mock error: %+v", err)
			}
			c.mockClosure(mock)

			err = db.InitializeCodeScanRepositories(ctx, c.args.projectID, c.args.githubSettingID, c.args.repositoryFullName, scanAt)
			if c.wantErr && err == nil {
				t.Fatal("Expected error but got nil")
			}
			if !c.wantErr && err != nil {
				t.Fatalf("Unexpected error: %+v", err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
		})
	}
}

func TestDetermineRepositoryAggregatedStatus(t *testing.T) {
	cases := []struct {
		name       string
		total      int64
		ok         int64
		inProgress int64
		errors     int64
		want       code.Status
	}{
		{name: "IN_PROGRESS takes priority", total: 2, inProgress: 1, errors: 1, want: code.Status_IN_PROGRESS},
		{name: "ERROR when no repository is running", total: 1, errors: 1, want: code.Status_ERROR},
		{name: "OK when all repositories completed", total: 1, ok: 1, want: code.Status_OK},
		{name: "ERROR when no repository exists", want: code.Status_ERROR},
		{name: "ERROR when an unexpected status exists", total: 2, ok: 1, want: code.Status_ERROR},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := determineGitleaksSettingStatus(&gitleaksRepoStatusSummary{Total: c.total, OkCount: c.ok, InProgressCount: c.inProgress, ErrorCount: c.errors}); got != c.want {
				t.Errorf("Unexpected gitleaks status: want=%s, got=%s", c.want, got)
			}
			if got := determineDependencySettingStatus(&dependencyRepoStatusSummary{Total: c.total, OkCount: c.ok, InProgressCount: c.inProgress, ErrorCount: c.errors}); got != c.want {
				t.Errorf("Unexpected dependency status: want=%s, got=%s", c.want, got)
			}
			if got := determineCodeScanSettingStatus(&codeScanRepoStatusSummary{Total: c.total, OkCount: c.ok, InProgressCount: c.inProgress, ErrorCount: c.errors}); got != c.want {
				t.Errorf("Unexpected code scan status: want=%s, got=%s", c.want, got)
			}
		})
	}
}

func TestBuildRepositoryInProgressStatusDetail(t *testing.T) {
	cases := []struct {
		name  string
		build func() (string, error)
	}{
		{
			name: "Gitleaks",
			build: func() (string, error) {
				return buildGitleaksStatusDetail(&gitleaksRepoStatusSummary{}, code.Status_IN_PROGRESS, "")
			},
		},
		{
			name: "Dependency",
			build: func() (string, error) {
				return buildDependencyStatusDetail(&dependencyRepoStatusSummary{}, code.Status_IN_PROGRESS, "")
			},
		},
		{
			name: "CodeScan",
			build: func() (string, error) {
				return buildCodeScanStatusDetail(&codeScanRepoStatusSummary{}, code.Status_IN_PROGRESS, "")
			},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := c.build()
			if err != nil {
				t.Fatalf("Unexpected error: %+v", err)
			}
			if got != codeScanStatusDetailInProgress {
				t.Errorf("Unexpected status detail: want=%q, got=%q", codeScanStatusDetailInProgress, got)
			}
		})
	}
}

func TestUpsertCodeScanRepository(t *testing.T) {
	now := time.Now()
	summaryColumns := []string{"total", "ok_count", "in_progress_count", "error_count"}

	type args struct {
		projectID uint32
		data      *code.CodeScanRepositoryForUpsert
	}

	cases := []struct {
		name        string
		args        args
		want        *model.CodeCodeScanRepository
		wantErr     bool
		mockClosure func(mock sqlmock.Sqlmock)
	}{
		{
			name: "OK",
			args: args{
				projectID: 1,
				data: &code.CodeScanRepositoryForUpsert{
					GithubSettingId:    1,
					RepositoryFullName: "owner/repo",
					Status:             code.Status_OK,
					StatusDetail:       "done",
					ScanAt:             now.Unix(),
				},
			},
			want: &model.CodeCodeScanRepository{
				CodeCodeScanRepositoryID: 1,
				CodeGitHubSettingID:      1,
				RepositoryFullName:       "owner/repo",
				Status:                   "OK",
				StatusDetail:             "done",
				ScanAt:                   now,
				CreatedAt:                now,
				UpdatedAt:                now,
			},
			wantErr: false,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(regexp.QuoteMeta(upsertCodeScanRepository)).
					WithArgs("owner/repo", "OK", "done", time.Unix(now.Unix(), 0), uint32(1), uint32(1)).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectQuery(regexp.QuoteMeta(selectCodeScanRepositoryStatusSummary)).
					WillReturnRows(sqlmock.NewRows(summaryColumns).
						AddRow(int64(1), int64(1), int64(0), int64(0)))
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `code_codescan_setting` WHERE project_id = ? AND code_github_setting_id = ? ORDER BY `code_codescan_setting`.`code_github_setting_id` LIMIT 1")).
					WillReturnRows(sqlmock.NewRows([]string{
						"code_github_setting_id", "code_data_source_id", "project_id", "repository_pattern",
						"scan_public", "scan_internal", "scan_private",
						"status", "status_detail", "scan_at", "error_notified_at", "created_at", "updated_at",
					}).AddRow(uint32(1), uint32(1), uint32(1), "pattern", true, true, true, "CONFIGURED", "old", now, now, now, now))
				mock.ExpectExec(regexp.QuoteMeta(updateCodeScanSettingStatusByRepo)).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectQuery(regexp.QuoteMeta(selectGetCodeScanRepository)).
					WillReturnRows(sqlmock.NewRows(codeCodeScanRepositoryTableColumn).
						AddRow(uint32(1), uint32(1), "owner/repo", "OK", "done", now, now, now))
			},
		},
		{
			name: "NG summary query error after IN_PROGRESS detail update",
			args: args{
				projectID: 1,
				data: &code.CodeScanRepositoryForUpsert{
					GithubSettingId:    1,
					RepositoryFullName: "owner/repo",
					Status:             code.Status_IN_PROGRESS,
					ScanAt:             now.Unix(),
				},
			},
			want:    nil,
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(regexp.QuoteMeta(upsertCodeScanRepository)).
					WithArgs("owner/repo", "IN_PROGRESS", codeScanStatusDetailInProgress, time.Unix(now.Unix(), 0), uint32(1), uint32(1)).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectQuery(regexp.QuoteMeta(selectCodeScanRepositoryStatusSummary)).
					WillReturnError(errors.New("DB error"))
			},
		},
		{
			name: "NG parent table update error",
			args: args{
				projectID: 1,
				data: &code.CodeScanRepositoryForUpsert{
					GithubSettingId:    1,
					RepositoryFullName: "owner/repo",
					Status:             code.Status_OK,
					StatusDetail:       "done",
					ScanAt:             now.Unix(),
				},
			},
			want:    nil,
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(regexp.QuoteMeta(upsertCodeScanRepository)).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectQuery(regexp.QuoteMeta(selectCodeScanRepositoryStatusSummary)).
					WillReturnRows(sqlmock.NewRows(summaryColumns).
						AddRow(int64(1), int64(1), int64(0), int64(0)))
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `code_codescan_setting` WHERE project_id = ? AND code_github_setting_id = ? ORDER BY `code_codescan_setting`.`code_github_setting_id` LIMIT 1")).
					WillReturnRows(sqlmock.NewRows([]string{
						"code_github_setting_id", "code_data_source_id", "project_id", "repository_pattern",
						"scan_public", "scan_internal", "scan_private",
						"status", "status_detail", "scan_at", "error_notified_at", "created_at", "updated_at",
					}).AddRow(uint32(1), uint32(1), uint32(1), "pattern", true, true, true, "CONFIGURED", "old", now, now, now, now))
				mock.ExpectExec(regexp.QuoteMeta(updateCodeScanSettingStatusByRepo)).
					WillReturnError(errors.New("DB error"))
			},
		},
		{
			name: "OK skip parent update when status and status_detail are same",
			args: args{
				projectID: 1,
				data: &code.CodeScanRepositoryForUpsert{
					GithubSettingId:    1,
					RepositoryFullName: "owner/repo",
					Status:             code.Status_OK,
					StatusDetail:       "done",
					ScanAt:             now.Unix(),
				},
			},
			want: &model.CodeCodeScanRepository{
				CodeCodeScanRepositoryID: 1,
				CodeGitHubSettingID:      1,
				RepositoryFullName:       "owner/repo",
				Status:                   "OK",
				StatusDetail:             "done",
				ScanAt:                   now,
				CreatedAt:                now,
				UpdatedAt:                now,
			},
			wantErr: false,
			mockClosure: func(mock sqlmock.Sqlmock) {
				// Step 1: Upsert repository
				mock.ExpectExec(regexp.QuoteMeta(upsertCodeScanRepository)).
					WillReturnResult(sqlmock.NewResult(1, 1))
					// Step 2: Calculate summary
				mock.ExpectQuery(regexp.QuoteMeta(selectCodeScanRepositoryStatusSummary)).
					WillReturnRows(sqlmock.NewRows(summaryColumns).
						AddRow(int64(1), int64(1), int64(0), int64(0)))
				// Step 3: Check current parent - status and status_detail are same, so skip full UPDATE but refresh scan_at
				parentScanAt := time.Unix(now.Unix(), 0)
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `code_codescan_setting` WHERE project_id = ? AND code_github_setting_id = ? ORDER BY `code_codescan_setting`.`code_github_setting_id` LIMIT 1")).
					WillReturnRows(sqlmock.NewRows([]string{
						"code_github_setting_id", "code_data_source_id", "project_id", "repository_pattern",
						"scan_public", "scan_internal", "scan_private",
						"status", "status_detail", "scan_at", "error_notified_at", "created_at", "updated_at",
					}).AddRow(uint32(1), uint32(1), uint32(1), "pattern", true, true, true,
						"OK",
						"Repository summary: total=1, ok=1, in_progress=0, error=0",
						parentScanAt, nil, now, now))
				// Step 4: Get repository
				mock.ExpectQuery(regexp.QuoteMeta(selectGetCodeScanRepository)).
					WillReturnRows(sqlmock.NewRows(codeCodeScanRepositoryTableColumn).
						AddRow(uint32(1), uint32(1), "owner/repo", "OK", "done", now, now, now))
			},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			db, mock, err := newDBMock()
			if err != nil {
				t.Fatalf("An error '%+v' was not expected when opening a stub database connection", err)
			}
			c.mockClosure(mock)
			got, err := db.UpsertCodeScanRepository(ctx, c.args.projectID, c.args.data)
			if err != nil && !c.wantErr {
				t.Fatalf("Unexpected error: %+v", err)
			}
			if err == nil && c.wantErr {
				t.Fatal("Expected error but got nil")
			}
			if !c.wantErr && !reflect.DeepEqual(got, c.want) {
				t.Fatalf("Unexpected mapping: want=%+v, got=%+v", c.want, got)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
		})
	}
}

func TestDeleteDependencySetting(t *testing.T) {
	type args struct {
		ProjectID           uint32
		CodeGitHubSettingID uint32
	}

	cases := []struct {
		name        string
		args        args
		wantErr     bool
		mockClosure func(mock sqlmock.Sqlmock)
	}{
		{
			name:    "OK",
			args:    args{ProjectID: 1, CodeGitHubSettingID: 1},
			wantErr: false,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("DELETE FROM `code_dependency_setting` WHERE project_id = ? AND code_github_setting_id = ?")).WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
		},
		{
			name:    "NG DB error",
			args:    args{ProjectID: 1, CodeGitHubSettingID: 1},
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("DELETE FROM `code_dependency_setting` WHERE project_id = ? AND code_github_setting_id = ?")).WillReturnError(errors.New("DB error"))
				mock.ExpectRollback()
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			db, mock, err := newDBMock()
			if err != nil {
				t.Fatalf("An error '%s' was not expected when opening a stub database connection", err)
			}
			c.mockClosure(mock)
			err = db.DeleteDependencySetting(ctx, c.args.ProjectID, c.args.CodeGitHubSettingID)
			if err != nil && !c.wantErr {
				t.Fatalf("Unexpected error: %+v", err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
		})
	}
}

func TestListCodeGitleaksScanErrorForNotify(t *testing.T) {
	db, mock, err := newDBMock()
	if err != nil {
		t.Fatalf("An error '%s' was not expected when opening a stub database connection", err)
	}
	cases := []struct {
		name        string
		want        []*GitHubScanError
		wantErr     bool
		mockClosure func(mock sqlmock.Sqlmock)
	}{
		{
			name: "OK",
			want: []*GitHubScanError{
				{CodeGithubSettingID: 1, ProjectID: 1, DataSource: "code:gitleaks", StatusDetail: "detail"},
			},
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(selectListCodeGitHubScanError)).WillReturnRows(
					sqlmock.NewRows([]string{"code_github_setting_id", "project_id", "data_source", "status_detail"}).
						AddRow(1, 1, "code:gitleaks", "detail"))
			},
		},
		{
			name:    "NG DB error",
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(selectListCodeGitHubScanError)).WillReturnError(errors.New("DB error"))
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			c.mockClosure(mock)
			got, err := db.ListCodeGitHubScanErrorForNotify(ctx)
			if err != nil && !c.wantErr {
				t.Fatalf("Unexpected error: %+v", err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("Unexpected mapping: want=%+v, got=%+v", c.want, got)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("There were unfulfilled expectations: %s", err)
			}
		})
	}
}

func TestUpdateCodeGitleaksErrorNotifiedAt(t *testing.T) {
	now := time.Now()
	db, mock, err := newDBMock()
	if err != nil {
		t.Fatalf("An error '%s' was not expected when opening a stub database connection", err)
	}

	type args struct {
		errNotifiedAt       interface{}
		codeGithubSettingID uint32
		projectID           uint32
	}
	cases := []struct {
		name        string
		args        args
		wantErr     bool
		mockClosure func(mock sqlmock.Sqlmock)
	}{
		{
			name: "OK",
			args: args{errNotifiedAt: now, projectID: 1, codeGithubSettingID: 1},
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(regexp.QuoteMeta(updateCodeGitleaksErrorNotifiedAt)).WillReturnResult(sqlmock.NewResult(1, 1))
			},
		},
		{
			name:    "NG DB error",
			args:    args{errNotifiedAt: now, projectID: 1, codeGithubSettingID: 1},
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(regexp.QuoteMeta(updateCodeGitleaksErrorNotifiedAt)).WillReturnError(errors.New("DB error"))
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			c.mockClosure(mock)
			err = db.UpdateCodeGitleaksErrorNotifiedAt(ctx, c.args.errNotifiedAt, c.args.codeGithubSettingID, c.args.projectID)
			if err != nil && !c.wantErr {
				t.Fatalf("Unexpected error: %+v", err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("There were unfulfilled expectations: %s", err)
			}
		})
	}
}

func TestUpdateCodeDependencyErrorNotifiedAt(t *testing.T) {
	now := time.Now()
	db, mock, err := newDBMock()
	if err != nil {
		t.Fatalf("An error '%s' was not expected when opening a stub database connection", err)
	}

	type args struct {
		errNotifiedAt       interface{}
		codeGithubSettingID uint32
		projectID           uint32
	}
	cases := []struct {
		name        string
		args        args
		wantErr     bool
		mockClosure func(mock sqlmock.Sqlmock)
	}{
		{
			name: "OK",
			args: args{errNotifiedAt: now, projectID: 1, codeGithubSettingID: 1},
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(regexp.QuoteMeta(updateCodeDependencyErrorNotifiedAt)).WillReturnResult(sqlmock.NewResult(1, 1))
			},
		},
		{
			name:    "NG DB error",
			args:    args{errNotifiedAt: now, projectID: 1, codeGithubSettingID: 1},
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(regexp.QuoteMeta(updateCodeDependencyErrorNotifiedAt)).WillReturnError(errors.New("DB error"))
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			c.mockClosure(mock)
			err = db.UpdateCodeDependencyErrorNotifiedAt(ctx, c.args.errNotifiedAt, c.args.codeGithubSettingID, c.args.projectID)
			if err != nil && !c.wantErr {
				t.Fatalf("Unexpected error: %+v", err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("There were unfulfilled expectations: %s", err)
			}
		})
	}
}
