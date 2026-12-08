package code

import (
	"context"
	"crypto/aes"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/ca-risken/common/pkg/logging"
	"github.com/ca-risken/core/proto/project"
	projectmock "github.com/ca-risken/core/proto/project/mocks"
	"github.com/ca-risken/datasource-api/pkg/db/mocks"
	"github.com/ca-risken/datasource-api/pkg/model"
	"github.com/ca-risken/datasource-api/pkg/test"
	"github.com/ca-risken/datasource-api/proto/code"
	"github.com/golang/protobuf/ptypes/empty"
	ghub "github.com/google/go-github/v44/github"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

const (
	length65string = "12345678901234567890123456789012345678901234567890123456789012345"
)

func TestListDataSource(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name         string
		input        *code.ListDataSourceRequest
		want         *code.ListDataSourceResponse
		mockResponse *[]model.CodeDataSource
		mockError    error
		wantErr      bool
	}{
		{
			name:  "OK",
			input: &code.ListDataSourceRequest{CodeDataSourceId: 1},
			want: &code.ListDataSourceResponse{CodeDataSource: []*code.CodeDataSource{
				{Name: "one", Description: "desc", MaxScore: 1.0, CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
				{CodeDataSourceId: 2, Name: "two", Description: "desc", MaxScore: 1.0, CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
			}},
			mockResponse: &[]model.CodeDataSource{
				{Name: "one", Description: "desc", MaxScore: 1.0, CreatedAt: now, UpdatedAt: now},
				{CodeDataSourceID: 2, Name: "two", Description: "desc", MaxScore: 1.0, CreatedAt: now, UpdatedAt: now},
			},
		},
		{
			name:      "OK empty",
			input:     &code.ListDataSourceRequest{Name: "not exists name"},
			want:      &code.ListDataSourceResponse{},
			mockError: gorm.ErrRecordNotFound,
		},
		{
			name:    "NG invalid param",
			input:   &code.ListDataSourceRequest{Name: length65string},
			wantErr: true,
		},
		{
			name:      "Invalid DB error",
			input:     &code.ListDataSourceRequest{CodeDataSourceId: 1},
			mockError: gorm.ErrInvalidDB,
			wantErr:   true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var ctx context.Context
			mockDB := mocks.NewCodeRepoInterface(t)
			svc := CodeService{repository: mockDB, logger: logging.NewLogger()}

			if c.mockResponse != nil || c.mockError != nil {
				mockDB.On("ListCodeDataSource", test.RepeatMockAnything(3)...).Return(c.mockResponse, c.mockError).Once()
			}
			got, err := svc.ListDataSource(ctx, c.input)
			if !c.wantErr && err != nil {
				t.Fatalf("Unexpected error occured: %+v", err)
			}
			if c.wantErr && err == nil {
				t.Fatalf("Unexpected no error")
			}
			if !reflect.DeepEqual(c.want, got) {
				t.Fatalf("Unexpected mapping: want=%+v, got=%+v", c.want, got)
			}
		})
	}
}

func TestListGitHubSetting(t *testing.T) {
	now := time.Now()
	aiScanDisabled := false
	cases := []struct {
		name                   string
		input                  *code.ListGitHubSettingRequest
		want                   *code.ListGitHubSettingResponse
		mockResponse           *[]model.CodeGitHubSetting
		mockGitleaksResponse   *[]model.CodeGitleaksSetting
		mockDependencyResponse *[]model.CodeDependencySetting
		mockCodeScanResponse   *[]model.CodeCodeScanSetting
		mockError              error
		mockGitleaksError      error
		mockDependencyError    error
		mockCodeScanError      error
		wantErr                bool
	}{
		{
			name:  "OK",
			input: &code.ListGitHubSettingRequest{ProjectId: 1},
			want: &code.ListGitHubSettingResponse{GithubSetting: []*code.GitHubSetting{
				{GithubSettingId: 1, Name: "one", ProjectId: 1, Type: code.Type_ORGANIZATION, TargetResource: "target", GithubUser: "user", PersonalAccessToken: maskData, CreatedAt: now.Unix(), UpdatedAt: now.Unix(),
					GitleaksSetting:   &code.GitleaksSetting{AiScan: &aiScanDisabled, GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, RepositoryPattern: "repo", ScanPublic: false, ScanInternal: false, ScanPrivate: false, Status: code.Status_OK, StatusDetail: "", ScanAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
					DependencySetting: &code.DependencySetting{GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, Status: code.Status_OK, StatusDetail: "", ScanAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
					CodeScanSetting:   &code.CodeScanSetting{GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, Status: code.Status_OK, StatusDetail: "", ScanAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
				},
				{GithubSettingId: 2, Name: "two", ProjectId: 1, Type: code.Type_ORGANIZATION, TargetResource: "target", GithubUser: "user", PersonalAccessToken: maskData, CreatedAt: now.Unix(), UpdatedAt: now.Unix(),
					GitleaksSetting:   &code.GitleaksSetting{AiScan: &aiScanDisabled, GithubSettingId: 2, CodeDataSourceId: 1, ProjectId: 1, RepositoryPattern: "repo2", ScanPublic: false, ScanInternal: false, ScanPrivate: false, Status: code.Status_OK, StatusDetail: "", ScanAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
					DependencySetting: &code.DependencySetting{GithubSettingId: 2, CodeDataSourceId: 1, ProjectId: 1, Status: code.Status_OK, StatusDetail: "", ScanAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
					CodeScanSetting:   &code.CodeScanSetting{GithubSettingId: 2, CodeDataSourceId: 1, ProjectId: 1, Status: code.Status_OK, StatusDetail: "", ScanAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
				},
			}},
			mockResponse: &[]model.CodeGitHubSetting{
				{CodeGitHubSettingID: 1, Name: "one", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "user", PersonalAccessToken: "token", CreatedAt: now, UpdatedAt: now},
				{CodeGitHubSettingID: 2, Name: "two", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "user", PersonalAccessToken: "token", CreatedAt: now, UpdatedAt: now},
			},
			mockGitleaksResponse: &[]model.CodeGitleaksSetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, RepositoryPattern: "repo", ScanPublic: false, ScanInternal: false, ScanPrivate: false, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
				{CodeGitHubSettingID: 2, CodeDataSourceID: 1, ProjectID: 1, RepositoryPattern: "repo2", ScanPublic: false, ScanInternal: false, ScanPrivate: false, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			mockDependencyResponse: &[]model.CodeDependencySetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
				{CodeGitHubSettingID: 2, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			mockCodeScanResponse: &[]model.CodeCodeScanSetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
				{CodeGitHubSettingID: 2, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
		},
		{
			name:         "OK empty",
			input:        &code.ListGitHubSettingRequest{ProjectId: 1},
			want:         &code.ListGitHubSettingResponse{},
			mockResponse: &[]model.CodeGitHubSetting{},
		},
		{
			name:  "OK gitleaks setting empty",
			input: &code.ListGitHubSettingRequest{ProjectId: 1},
			want: &code.ListGitHubSettingResponse{GithubSetting: []*code.GitHubSetting{
				{GithubSettingId: 1, Name: "one", ProjectId: 1, Type: code.Type_ORGANIZATION, TargetResource: "target", GithubUser: "user", PersonalAccessToken: maskData, CreatedAt: now.Unix(), UpdatedAt: now.Unix(),
					DependencySetting: &code.DependencySetting{GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, Status: code.Status_OK, StatusDetail: "", ScanAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
					CodeScanSetting:   &code.CodeScanSetting{GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, Status: code.Status_OK, StatusDetail: "", ScanAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
				}}},
			mockResponse: &[]model.CodeGitHubSetting{
				{CodeGitHubSettingID: 1, Name: "one", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "user", PersonalAccessToken: "token", CreatedAt: now, UpdatedAt: now}},
			mockGitleaksResponse: &[]model.CodeGitleaksSetting{},
			mockDependencyResponse: &[]model.CodeDependencySetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			mockCodeScanResponse: &[]model.CodeCodeScanSetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
		},
		{
			name:  "OK dependency setting empty",
			input: &code.ListGitHubSettingRequest{ProjectId: 1},
			want: &code.ListGitHubSettingResponse{GithubSetting: []*code.GitHubSetting{
				{GithubSettingId: 1, Name: "one", ProjectId: 1, Type: code.Type_ORGANIZATION, TargetResource: "target", GithubUser: "user", PersonalAccessToken: maskData, CreatedAt: now.Unix(), UpdatedAt: now.Unix(),
					GitleaksSetting: &code.GitleaksSetting{AiScan: &aiScanDisabled, GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, RepositoryPattern: "repo", ScanPublic: false, ScanInternal: false, ScanPrivate: false, Status: code.Status_OK, StatusDetail: "", ScanAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
					CodeScanSetting: &code.CodeScanSetting{GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, Status: code.Status_OK, StatusDetail: "", ScanAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
				}}},
			mockResponse: &[]model.CodeGitHubSetting{
				{CodeGitHubSettingID: 1, Name: "one", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "user", PersonalAccessToken: "token", CreatedAt: now, UpdatedAt: now}},
			mockGitleaksResponse: &[]model.CodeGitleaksSetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, RepositoryPattern: "repo", ScanPublic: false, ScanInternal: false, ScanPrivate: false, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			mockDependencyResponse: &[]model.CodeDependencySetting{},
			mockCodeScanResponse: &[]model.CodeCodeScanSetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
		},
		{
			name:  "OK code scan setting empty",
			input: &code.ListGitHubSettingRequest{ProjectId: 1},
			want: &code.ListGitHubSettingResponse{GithubSetting: []*code.GitHubSetting{
				{GithubSettingId: 1, Name: "one", ProjectId: 1, Type: code.Type_ORGANIZATION, TargetResource: "target", GithubUser: "user", PersonalAccessToken: maskData, CreatedAt: now.Unix(), UpdatedAt: now.Unix(),
					GitleaksSetting:   &code.GitleaksSetting{AiScan: &aiScanDisabled, GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, RepositoryPattern: "repo", ScanPublic: false, ScanInternal: false, ScanPrivate: false, Status: code.Status_OK, StatusDetail: "", ScanAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
					DependencySetting: &code.DependencySetting{GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, Status: code.Status_OK, StatusDetail: "", ScanAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
				}}},
			mockResponse: &[]model.CodeGitHubSetting{
				{CodeGitHubSettingID: 1, Name: "one", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "user", PersonalAccessToken: "token", CreatedAt: now, UpdatedAt: now}},
			mockGitleaksResponse: &[]model.CodeGitleaksSetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, RepositoryPattern: "repo", ScanPublic: false, ScanInternal: false, ScanPrivate: false, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			mockDependencyResponse: &[]model.CodeDependencySetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			mockCodeScanResponse: &[]model.CodeCodeScanSetting{},
		},
		{
			name:    "NG invalid param",
			input:   &code.ListGitHubSettingRequest{},
			wantErr: true,
		},
		{
			name:      "Invalid DB error when listGitHubSetting",
			input:     &code.ListGitHubSettingRequest{ProjectId: 1},
			mockError: gorm.ErrInvalidDB,
			wantErr:   true,
		},
		{
			name:  "Invalid DB error when getGitleaksSetting",
			input: &code.ListGitHubSettingRequest{ProjectId: 1},
			mockResponse: &[]model.CodeGitHubSetting{
				{CodeGitHubSettingID: 1, Name: "one", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "user", PersonalAccessToken: "token", CreatedAt: now, UpdatedAt: now},
			},
			mockGitleaksResponse: nil,
			mockGitleaksError:    gorm.ErrInvalidDB,
			wantErr:              true,
		},
		{
			name:  "Invalid DB error when getDependencySetting",
			input: &code.ListGitHubSettingRequest{ProjectId: 1},
			mockResponse: &[]model.CodeGitHubSetting{
				{CodeGitHubSettingID: 1, Name: "one", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "user", PersonalAccessToken: "token", CreatedAt: now, UpdatedAt: now},
			},
			mockGitleaksResponse: &[]model.CodeGitleaksSetting{},
			mockDependencyError:  gorm.ErrInvalidDB,
			wantErr:              true,
		},
		{
			name:  "Invalid DB error when getCodeScanSetting",
			input: &code.ListGitHubSettingRequest{ProjectId: 1},
			mockResponse: &[]model.CodeGitHubSetting{
				{CodeGitHubSettingID: 1, Name: "one", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "user", PersonalAccessToken: "token", CreatedAt: now, UpdatedAt: now},
			},
			mockGitleaksResponse:   &[]model.CodeGitleaksSetting{},
			mockDependencyResponse: &[]model.CodeDependencySetting{},
			mockCodeScanError:      gorm.ErrInvalidDB,
			wantErr:                true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var ctx context.Context
			mockDB := mocks.NewCodeRepoInterface(t)
			svc := CodeService{repository: mockDB, logger: logging.NewLogger()}

			if c.mockResponse != nil || c.mockError != nil {
				mockDB.On("ListGitHubSetting", test.RepeatMockAnything(3)...).Return(c.mockResponse, c.mockError).Once()
			}
			if c.mockGitleaksResponse != nil || c.mockGitleaksError != nil {
				mockDB.On("ListGitleaksSetting", test.RepeatMockAnything(3)...).Return(c.mockGitleaksResponse, c.mockGitleaksError).Once()
			}
			if c.mockDependencyResponse != nil || c.mockDependencyError != nil {
				mockDB.On("ListDependencySetting", test.RepeatMockAnything(3)...).Return(c.mockDependencyResponse, c.mockDependencyError).Once()
			}
			if c.mockCodeScanResponse != nil || c.mockCodeScanError != nil {
				mockDB.On("ListCodeScanSetting", test.RepeatMockAnything(3)...).Return(c.mockCodeScanResponse, c.mockCodeScanError).Once()
			}
			if c.mockResponse != nil && len(*c.mockResponse) > 0 && c.mockGitleaksError == nil && c.mockDependencyError == nil && c.mockCodeScanError == nil {
				mockDB.On("ListGitHubAppSettingRepository", test.RepeatMockAnything(3)...).Return(&[]model.GitHubAppSettingRepository{}, nil).Once()
			}

			got, err := svc.ListGitHubSetting(ctx, c.input)
			if !c.wantErr && err != nil {
				t.Fatalf("Unexpected error occured: %+v", err)
			}
			if c.wantErr && err == nil {
				t.Fatalf("Unexpected no error")
			}
			if !reflect.DeepEqual(c.want, got) {
				t.Fatalf("Unexpected mapping: want=%+v, got=%+v", c.want, got)
			}
		})
	}
}

func TestGetGitHubSetting(t *testing.T) {
	now := time.Now()
	aiScanDisabled := false
	cases := []struct {
		name                   string
		input                  *code.GetGitHubSettingRequest
		want                   *code.GetGitHubSettingResponse
		mockResponse           *model.CodeGitHubSetting
		mockError              error
		mockGitleaksResponse   *model.CodeGitleaksSetting
		mockGitleaksError      error
		mockDependencyResponse *model.CodeDependencySetting
		mockDependencyError    error
		mockCodeScanResponse   *model.CodeCodeScanSetting
		mockCodeScanError      error
		wantErr                bool
	}{
		{
			name:  "OK",
			input: &code.GetGitHubSettingRequest{ProjectId: 1, GithubSettingId: 1},
			want: &code.GetGitHubSettingResponse{GithubSetting: &code.GitHubSetting{GithubSettingId: 1, Name: "one", ProjectId: 1, Type: code.Type_ORGANIZATION, TargetResource: "target", GithubUser: "user", PersonalAccessToken: "token", CreatedAt: now.Unix(), UpdatedAt: now.Unix(),
				GitleaksSetting:   &code.GitleaksSetting{AiScan: &aiScanDisabled, GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, RepositoryPattern: "repo", ScanPublic: false, ScanInternal: false, ScanPrivate: false, Status: code.Status_OK, StatusDetail: "", ScanAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
				DependencySetting: &code.DependencySetting{GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, Status: code.Status_OK, StatusDetail: "", ScanAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
				CodeScanSetting:   &code.CodeScanSetting{GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, Status: code.Status_OK, StatusDetail: "", ScanAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
			}},
			mockResponse: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, Name: "one", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "user", PersonalAccessToken: "token", CreatedAt: now, UpdatedAt: now,
			},
			mockGitleaksResponse: &model.CodeGitleaksSetting{
				CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, RepositoryPattern: "repo", ScanPublic: false, ScanInternal: false, ScanPrivate: false, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now,
			},
			mockDependencyResponse: &model.CodeDependencySetting{
				CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now,
			},
			mockCodeScanResponse: &model.CodeCodeScanSetting{
				CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now,
			},
		},
		{
			name:      "OK empty",
			input:     &code.GetGitHubSettingRequest{ProjectId: 1, GithubSettingId: 1},
			want:      &code.GetGitHubSettingResponse{},
			mockError: gorm.ErrRecordNotFound,
		},
		{
			name:  "OK gitleaks setting empty",
			input: &code.GetGitHubSettingRequest{ProjectId: 1, GithubSettingId: 1},
			want: &code.GetGitHubSettingResponse{GithubSetting: &code.GitHubSetting{GithubSettingId: 1, Name: "one", ProjectId: 1, Type: code.Type_ORGANIZATION, TargetResource: "target", GithubUser: "user", PersonalAccessToken: "token", CreatedAt: now.Unix(), UpdatedAt: now.Unix(),
				DependencySetting: &code.DependencySetting{GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, Status: code.Status_OK, StatusDetail: "", ScanAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
				CodeScanSetting:   &code.CodeScanSetting{GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, Status: code.Status_OK, StatusDetail: "", ScanAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
			}},
			mockResponse: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, Name: "one", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "user", PersonalAccessToken: "token", CreatedAt: now, UpdatedAt: now},
			mockGitleaksError: gorm.ErrRecordNotFound,
			mockDependencyResponse: &model.CodeDependencySetting{
				CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now,
			},
			mockCodeScanResponse: &model.CodeCodeScanSetting{
				CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now,
			},
		},
		{
			name:  "OK dependency setting empty",
			input: &code.GetGitHubSettingRequest{ProjectId: 1, GithubSettingId: 1},
			want: &code.GetGitHubSettingResponse{GithubSetting: &code.GitHubSetting{GithubSettingId: 1, Name: "one", ProjectId: 1, Type: code.Type_ORGANIZATION, TargetResource: "target", GithubUser: "user", PersonalAccessToken: "token", CreatedAt: now.Unix(), UpdatedAt: now.Unix(),
				GitleaksSetting: &code.GitleaksSetting{AiScan: &aiScanDisabled, GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, RepositoryPattern: "repo", ScanPublic: false, ScanInternal: false, ScanPrivate: false, Status: code.Status_OK, StatusDetail: "", ScanAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
				CodeScanSetting: &code.CodeScanSetting{GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, Status: code.Status_OK, StatusDetail: "", ScanAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
			}},
			mockResponse: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, Name: "one", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "user", PersonalAccessToken: "token", CreatedAt: now, UpdatedAt: now},
			mockGitleaksResponse: &model.CodeGitleaksSetting{
				CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, RepositoryPattern: "repo", ScanPublic: false, ScanInternal: false, ScanPrivate: false, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now,
			},
			mockDependencyError: gorm.ErrRecordNotFound,
			mockCodeScanResponse: &model.CodeCodeScanSetting{
				CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now,
			},
		},
		{
			name:  "OK code scan setting empty",
			input: &code.GetGitHubSettingRequest{ProjectId: 1, GithubSettingId: 1},
			want: &code.GetGitHubSettingResponse{GithubSetting: &code.GitHubSetting{GithubSettingId: 1, Name: "one", ProjectId: 1, Type: code.Type_ORGANIZATION, TargetResource: "target", GithubUser: "user", PersonalAccessToken: "token", CreatedAt: now.Unix(), UpdatedAt: now.Unix(),
				GitleaksSetting:   &code.GitleaksSetting{AiScan: &aiScanDisabled, GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, RepositoryPattern: "repo", ScanPublic: false, ScanInternal: false, ScanPrivate: false, Status: code.Status_OK, StatusDetail: "", ScanAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
				DependencySetting: &code.DependencySetting{GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, Status: code.Status_OK, StatusDetail: "", ScanAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
			}},
			mockResponse: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, Name: "one", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "user", PersonalAccessToken: "token", CreatedAt: now, UpdatedAt: now},
			mockGitleaksResponse: &model.CodeGitleaksSetting{
				CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, RepositoryPattern: "repo", ScanPublic: false, ScanInternal: false, ScanPrivate: false, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now,
			},
			mockDependencyResponse: &model.CodeDependencySetting{
				CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now,
			},
			mockCodeScanError: gorm.ErrRecordNotFound,
		},
		{
			name:    "NG invalid param",
			input:   &code.GetGitHubSettingRequest{ProjectId: 1},
			wantErr: true,
		},
		{
			name:      "Invalid DB error",
			input:     &code.GetGitHubSettingRequest{ProjectId: 1, GithubSettingId: 1},
			mockError: gorm.ErrInvalidDB,
			wantErr:   true,
		},
		{
			name:  "Invalid DB error when GetGitleaksSetting",
			input: &code.GetGitHubSettingRequest{ProjectId: 1, GithubSettingId: 1},
			mockResponse: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, Name: "one", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "user", PersonalAccessToken: "token", CreatedAt: now, UpdatedAt: now,
			},
			mockGitleaksError: gorm.ErrInvalidDB,
			wantErr:           true,
		},
		{
			name:  "Invalid DB error when GetDependencySetting",
			input: &code.GetGitHubSettingRequest{ProjectId: 1, GithubSettingId: 1},
			mockResponse: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, Name: "one", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "user", PersonalAccessToken: "token", CreatedAt: now, UpdatedAt: now,
			},
			mockGitleaksResponse: &model.CodeGitleaksSetting{
				CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, RepositoryPattern: "repo", ScanPublic: false, ScanInternal: false, ScanPrivate: false, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now,
			},
			mockDependencyError: gorm.ErrInvalidDB,
			wantErr:             true,
		},
		{
			name:  "Invalid DB error when GetCodeScanSetting",
			input: &code.GetGitHubSettingRequest{ProjectId: 1, GithubSettingId: 1},
			mockResponse: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, Name: "one", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "user", PersonalAccessToken: "token", CreatedAt: now, UpdatedAt: now,
			},
			mockGitleaksResponse: &model.CodeGitleaksSetting{
				CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, RepositoryPattern: "repo", ScanPublic: false, ScanInternal: false, ScanPrivate: false, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now,
			},
			mockDependencyResponse: &model.CodeDependencySetting{
				CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now,
			},
			mockCodeScanError: gorm.ErrInvalidDB,
			wantErr:           true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var ctx context.Context
			mockDB := mocks.NewCodeRepoInterface(t)
			svc := CodeService{repository: mockDB, logger: logging.NewLogger()}

			if c.mockResponse != nil || c.mockError != nil {
				mockDB.On("GetGitHubSetting", test.RepeatMockAnything(3)...).Return(c.mockResponse, c.mockError).Once()
			}
			if c.mockGitleaksResponse != nil || c.mockGitleaksError != nil {
				mockDB.On("GetGitleaksSetting", test.RepeatMockAnything(3)...).Return(c.mockGitleaksResponse, c.mockGitleaksError).Once()
			}
			if c.mockDependencyResponse != nil || c.mockDependencyError != nil {
				mockDB.On("GetDependencySetting", test.RepeatMockAnything(3)...).Return(c.mockDependencyResponse, c.mockDependencyError).Once()
			}
			if c.mockCodeScanResponse != nil || c.mockCodeScanError != nil {
				mockDB.On("GetCodeScanSetting", test.RepeatMockAnything(3)...).Return(c.mockCodeScanResponse, c.mockCodeScanError).Once()
			}
			if c.mockResponse != nil &&
				(c.mockGitleaksError == nil || errors.Is(c.mockGitleaksError, gorm.ErrRecordNotFound)) &&
				(c.mockDependencyError == nil || errors.Is(c.mockDependencyError, gorm.ErrRecordNotFound)) &&
				(c.mockCodeScanError == nil || errors.Is(c.mockCodeScanError, gorm.ErrRecordNotFound)) {
				mockDB.On("ListGitHubAppSettingRepository", test.RepeatMockAnything(3)...).Return(&[]model.GitHubAppSettingRepository{}, nil).Once()
			}

			got, err := svc.GetGitHubSetting(ctx, c.input)
			if !c.wantErr && err != nil {
				t.Fatalf("Unexpected error occured: %+v", err)
			}
			if c.wantErr && err == nil {
				t.Fatalf("Unexpected no error")
			}
			if !reflect.DeepEqual(c.want, got) {
				t.Fatalf("Unexpected mapping: want=%+v, got=%+v", c.want, got)
			}
		})
	}
}

func TestPutGitHubSetting(t *testing.T) {
	now := time.Now()
	verifiedAt := now.Add(-time.Hour)
	installationID := uint64(12345)
	key := []byte("1234567890123456")
	block, err := aes.NewCipher(key)
	assert.NoError(t, err)
	cases := []struct {
		name                   string
		input                  *code.PutGitHubSettingRequest
		want                   *code.PutGitHubSettingResponse
		mockResponse           *model.CodeGitHubSetting
		mockError              error
		githubClientError      error
		resolvedInstallationID uint64
		mockUpdateResponse     *model.CodeGitHubSetting
		mockRepositoryResponse *[]model.GitHubAppSettingRepository
		mockUpdateError        error
		wantStatus             string
		wantVerifiedUser       string
		wantErr                bool
	}{
		{
			name: "OK",
			input: &code.PutGitHubSettingRequest{ProjectId: 1, GithubSetting: &code.GitHubSettingForUpsert{
				GithubSettingId: 1, Name: "one", ProjectId: 1, Type: code.Type_ORGANIZATION, TargetResource: "target", GithubUser: "user", PersonalAccessToken: maskData},
			},
			want: &code.PutGitHubSettingResponse{GithubSetting: &code.GitHubSetting{
				GithubSettingId: 1, Name: "one", ProjectId: 1, Type: code.Type_ORGANIZATION, TargetResource: "target", GithubUser: "user", PersonalAccessToken: maskData, CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
			},
			mockResponse: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, Name: "one", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "user", PersonalAccessToken: "token", CreatedAt: now, UpdatedAt: now,
			},
		},
		{
			name: "OK github app",
			input: &code.PutGitHubSettingRequest{ProjectId: 1, GithubSetting: &code.GitHubSettingForUpsert{
				GithubSettingId: 1, Name: "one", ProjectId: 1, Type: code.Type_ORGANIZATION, TargetResource: "target", AuthMode: code.GitHubAuthModeGitHubApp, InstallationId: installationID},
			},
			want: &code.PutGitHubSettingResponse{GithubSetting: &code.GitHubSetting{
				GithubSettingId: 1, Name: "one", ProjectId: 1, Type: code.Type_ORGANIZATION, TargetResource: "target", AuthMode: code.GitHubAuthModeGitHubApp, InstallationId: installationID, VerificationStatus: code.GitHubVerificationStatusPendingUserVerification, VerifiedAt: verifiedAt.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
			},
			mockResponse: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, Name: "one", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", InstallationID: &installationID, AuthMode: code.GitHubAuthModeGitHubApp, VerificationStatus: "SUCCESS", VerifiedGitHubUser: "octocat", VerifiedAt: verifiedAt, CreatedAt: now, UpdatedAt: now,
			},
			mockUpdateResponse: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, Name: "one", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", InstallationID: &installationID, AuthMode: code.GitHubAuthModeGitHubApp, VerificationStatus: code.GitHubVerificationStatusPendingUserVerification, VerifiedAt: verifiedAt, CreatedAt: now, UpdatedAt: now,
			},
			resolvedInstallationID: installationID,
			wantStatus:             code.GitHubVerificationStatusPendingUserVerification,
		},
		{
			name: "OK github app without installation id",
			input: &code.PutGitHubSettingRequest{ProjectId: 1, GithubSetting: &code.GitHubSettingForUpsert{
				GithubSettingId: 1, Name: "one", ProjectId: 1, Type: code.Type_ORGANIZATION, TargetResource: "target", AuthMode: code.GitHubAuthModeGitHubApp},
			},
			want: &code.PutGitHubSettingResponse{GithubSetting: &code.GitHubSetting{
				GithubSettingId: 1, Name: "one", ProjectId: 1, Type: code.Type_ORGANIZATION, TargetResource: "target", AuthMode: code.GitHubAuthModeGitHubApp, InstallationId: installationID, VerificationStatus: code.GitHubVerificationStatusPendingUserVerification, VerifiedAt: verifiedAt.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
			},
			mockResponse: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, Name: "one", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", AuthMode: code.GitHubAuthModeGitHubApp, CreatedAt: now, UpdatedAt: now,
			},
			mockUpdateResponse: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, Name: "one", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", InstallationID: &installationID, AuthMode: code.GitHubAuthModeGitHubApp, VerificationStatus: code.GitHubVerificationStatusPendingUserVerification, VerifiedAt: verifiedAt, CreatedAt: now, UpdatedAt: now,
			},
			resolvedInstallationID: installationID,
			wantStatus:             code.GitHubVerificationStatusPendingUserVerification,
		},
		{
			name: "OK github app verification failed",
			input: &code.PutGitHubSettingRequest{ProjectId: 1, GithubSetting: &code.GitHubSettingForUpsert{
				GithubSettingId: 1, Name: "one", ProjectId: 1, Type: code.Type_ORGANIZATION, TargetResource: "target", AuthMode: code.GitHubAuthModeGitHubApp},
			},
			want: &code.PutGitHubSettingResponse{GithubSetting: &code.GitHubSetting{
				GithubSettingId: 1, Name: "one", ProjectId: 1, Type: code.Type_ORGANIZATION, TargetResource: "target", AuthMode: code.GitHubAuthModeGitHubApp, VerificationStatus: "FAILED", CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
			},
			mockResponse: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, Name: "one", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", AuthMode: code.GitHubAuthModeGitHubApp, CreatedAt: now, UpdatedAt: now,
			},
			githubClientError: errors.New("find installation: 404 Not Found"),
			mockUpdateResponse: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, Name: "one", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", AuthMode: code.GitHubAuthModeGitHubApp, VerificationStatus: code.GitHubVerificationStatusFailed, CreatedAt: now, UpdatedAt: now,
			},
			wantStatus: code.GitHubVerificationStatusFailed,
		},
		{
			name: "OK(empty)",
			input: &code.PutGitHubSettingRequest{ProjectId: 1, GithubSetting: &code.GitHubSettingForUpsert{
				GithubSettingId: 1, Name: "one", ProjectId: 1, Type: code.Type_ORGANIZATION, TargetResource: "target", GithubUser: "user", PersonalAccessToken: maskData},
			},
			want: &code.PutGitHubSettingResponse{GithubSetting: &code.GitHubSetting{
				GithubSettingId: 1, Name: "one", ProjectId: 1, Type: code.Type_ORGANIZATION, TargetResource: "target", GithubUser: "user", PersonalAccessToken: maskData, CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
			},
			mockResponse: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, Name: "one", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "user", PersonalAccessToken: "token", CreatedAt: now, UpdatedAt: now,
			},
		},
		{
			name:    "NG invalid param",
			input:   &code.PutGitHubSettingRequest{ProjectId: 1},
			wantErr: true,
		},
		{
			name: "Invalid DB error",
			input: &code.PutGitHubSettingRequest{ProjectId: 1, GithubSetting: &code.GitHubSettingForUpsert{
				GithubSettingId: 1, Name: "one", ProjectId: 1, Type: code.Type_ORGANIZATION, TargetResource: "target", GithubUser: "user", PersonalAccessToken: maskData},
			},
			mockError: gorm.ErrInvalidDB,
			wantErr:   true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var ctx context.Context
			mockDB := mocks.NewCodeRepoInterface(t)
			svc := CodeService{repository: mockDB, githubClient: &FakeGithubClient{err: c.githubClientError, installationID: c.resolvedInstallationID}, cipherBlock: block, logger: logging.NewLogger()}

			if c.input.GithubSetting != nil && c.input.GithubSetting.GithubSettingId != 0 {
				mockDB.On("GetGitHubSettingByID", test.RepeatMockAnything(2)...).Return(&model.CodeGitHubSetting{ProjectID: c.input.ProjectId}, nil).Once()
				if c.mockResponse != nil || c.mockError != nil {
					mockDB.On("UpdateGitHubSetting", test.RepeatMockAnything(2)...).Return(c.mockResponse, c.mockError).Once()
				}
			} else if c.mockResponse != nil || c.mockError != nil {
				mockDB.On("CreateGitHubSetting", test.RepeatMockAnything(2)...).Return(c.mockResponse, c.mockError).Once()
			}
			if c.wantStatus != "" {
				if c.wantStatus == code.GitHubVerificationStatusSuccess || c.wantStatus == code.GitHubVerificationStatusPendingUserVerification {
					repositories := c.mockRepositoryResponse
					if repositories == nil {
						repositories = &[]model.GitHubAppSettingRepository{}
					}
					mockDB.On("CompleteGitHubAppVerification", mock.Anything, uint32(1), uint32(1), c.resolvedInstallationID, mock.Anything, c.wantVerifiedUser, mock.AnythingOfType("time.Time")).Return(c.mockUpdateResponse, repositories, c.mockUpdateError).Once()
				} else {
					mockDB.On("UpdateGitHubAppVerification", mock.Anything, uint32(1), uint32(1), c.wantStatus, c.wantVerifiedUser, mock.AnythingOfType("time.Time")).Return(c.mockUpdateResponse, c.mockUpdateError).Once()
					if c.mockUpdateError == nil {
						mockDB.On("DeleteGitHubAppSettingRepository", mock.Anything, uint32(1)).Return(nil).Once()
					}
				}
			}
			got, err := svc.PutGitHubSetting(ctx, c.input)
			if !c.wantErr && err != nil {
				t.Fatalf("Unexpected error occured: %+v", err)
			}
			if c.wantErr && err == nil {
				t.Fatalf("Unexpected no error")
			}
			if !reflect.DeepEqual(c.want, got) {
				t.Fatalf("Unexpected mapping: want=%+v, got=%+v", c.want, got)
			}
		})
	}
}

func TestPutGitHubSettingRejectsOtherProject(t *testing.T) {
	mockDB := mocks.NewCodeRepoInterface(t)
	mockDB.On("GetGitHubSettingByID", mock.Anything, uint32(1)).Return(&model.CodeGitHubSetting{CodeGitHubSettingID: 1, ProjectID: 2}, nil).Once()
	block, err := aes.NewCipher([]byte("1234567890123456"))
	if err != nil {
		t.Fatalf("failed to create cipher: %v", err)
	}

	svc := CodeService{repository: mockDB, cipherBlock: block, logger: logging.NewLogger()}
	_, err = svc.PutGitHubSetting(context.Background(), &code.PutGitHubSettingRequest{
		ProjectId: 1,
		GithubSetting: &code.GitHubSettingForUpsert{
			GithubSettingId: 1,
			ProjectId:       1,
			Name:            "attacker-update",
			Type:            code.Type_ORGANIZATION,
			TargetResource:  "target",
		},
	})
	if err == nil {
		t.Fatal("expected project ownership error")
	}
}

func TestVerifyGitHubAppInstallation(t *testing.T) {
	now := time.Now()
	installationID := uint64(12345)
	cases := []struct {
		name                   string
		input                  *code.VerifyGitHubAppInstallationRequest
		githubClientError      error
		mockGitHubSetting      *model.CodeGitHubSetting
		mockGetError           error
		mockUpdateResponse     *model.CodeGitHubSetting
		mockRepositoryResponse *[]model.GitHubAppSettingRepository
		mockUpdateError        error
		resolvedInstallationID uint64
		want                   *code.VerifyGitHubAppInstallationResponse
		wantErr                bool
		wantErrMsg             string
		wantStatus             string
		wantVerifiedUser       string
	}{
		{
			name:  "OK",
			input: &code.VerifyGitHubAppInstallationRequest{ProjectId: 1, GithubSettingId: 1},
			mockGitHubSetting: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, Name: "one", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "octocat", InstallationID: &installationID, AuthMode: code.GitHubAuthModeGitHubApp, CreatedAt: now, UpdatedAt: now,
			},
			mockUpdateResponse: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, Name: "one", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "octocat", InstallationID: &installationID, AuthMode: code.GitHubAuthModeGitHubApp, VerificationStatus: code.GitHubVerificationStatusPendingUserVerification, VerifiedAt: now, CreatedAt: now, UpdatedAt: now,
			},
			resolvedInstallationID: installationID,
			wantStatus:             code.GitHubVerificationStatusPendingUserVerification,
			want: &code.VerifyGitHubAppInstallationResponse{GithubSetting: &code.GitHubSetting{
				GithubSettingId: 1, Name: "one", ProjectId: 1, Type: code.Type_ORGANIZATION, TargetResource: "target", GithubUser: "octocat", AuthMode: code.GitHubAuthModeGitHubApp, InstallationId: installationID, VerificationStatus: code.GitHubVerificationStatusPendingUserVerification, VerifiedAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix(),
			}},
		},
		{
			name:  "OK missing installation_id",
			input: &code.VerifyGitHubAppInstallationRequest{ProjectId: 1, GithubSettingId: 1},
			mockGitHubSetting: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, Name: "one", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "octocat", AuthMode: code.GitHubAuthModeGitHubApp, CreatedAt: now, UpdatedAt: now,
			},
			mockUpdateResponse: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, Name: "one", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "octocat", InstallationID: &installationID, AuthMode: code.GitHubAuthModeGitHubApp, VerificationStatus: code.GitHubVerificationStatusPendingUserVerification, VerifiedAt: now, CreatedAt: now, UpdatedAt: now,
			},
			resolvedInstallationID: installationID,
			wantStatus:             code.GitHubVerificationStatusPendingUserVerification,
			want: &code.VerifyGitHubAppInstallationResponse{GithubSetting: &code.GitHubSetting{
				GithubSettingId: 1, Name: "one", ProjectId: 1, Type: code.Type_ORGANIZATION, TargetResource: "target", GithubUser: "octocat", AuthMode: code.GitHubAuthModeGitHubApp, InstallationId: installationID, VerificationStatus: code.GitHubVerificationStatusPendingUserVerification, VerifiedAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix(),
			}},
		},
		{
			name:              "NG invalid param",
			input:             &code.VerifyGitHubAppInstallationRequest{ProjectId: 1},
			wantErr:           true,
			githubClientError: errors.New("should not be called"),
		},
		{
			name:  "NG not github app auth mode",
			input: &code.VerifyGitHubAppInstallationRequest{ProjectId: 1, GithubSettingId: 1},
			mockGitHubSetting: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, ProjectID: 1, AuthMode: code.GitHubAuthModePersonalAccessToken,
			},
			wantErr: true,
		},
		{
			name:  "NG verification failed",
			input: &code.VerifyGitHubAppInstallationRequest{ProjectId: 1, GithubSettingId: 1},
			mockGitHubSetting: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "octocat", InstallationID: &installationID, AuthMode: code.GitHubAuthModeGitHubApp,
			},
			githubClientError: errors.New("find installation: GET /orgs/target/installation: 404 Not Found"),
			mockUpdateResponse: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, ProjectID: 1, AuthMode: code.GitHubAuthModeGitHubApp, VerificationStatus: code.GitHubVerificationStatusFailed, VerifiedGitHubUser: "octocat", VerifiedAt: now,
			},
			wantStatus: code.GitHubVerificationStatusFailed,
			wantErr:    true,
			wantErrMsg: "github app installation verification failed",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockDB := mocks.NewCodeRepoInterface(t)
			svc := CodeService{repository: mockDB, githubClient: &FakeGithubClient{err: c.githubClientError, installationID: c.resolvedInstallationID}, logger: logging.NewLogger()}

			if c.mockGitHubSetting != nil || c.mockGetError != nil {
				mockDB.On("GetGitHubSetting", test.RepeatMockAnything(3)...).Return(c.mockGitHubSetting, c.mockGetError).Once()
			}
			if c.wantStatus != "" {
				if c.wantStatus == code.GitHubVerificationStatusSuccess || c.wantStatus == code.GitHubVerificationStatusPendingUserVerification {
					repositories := c.mockRepositoryResponse
					if repositories == nil {
						repositories = &[]model.GitHubAppSettingRepository{}
					}
					mockDB.On("CompleteGitHubAppVerification", mock.Anything, uint32(1), uint32(1), c.resolvedInstallationID, mock.Anything, c.wantVerifiedUser, mock.AnythingOfType("time.Time")).Return(c.mockUpdateResponse, repositories, c.mockUpdateError).Once()
				} else {
					mockDB.On("UpdateGitHubAppVerification", mock.Anything, uint32(1), uint32(1), c.wantStatus, c.wantVerifiedUser, mock.AnythingOfType("time.Time")).Return(c.mockUpdateResponse, c.mockUpdateError).Once()
				}
			}
			got, err := svc.VerifyGitHubAppInstallation(context.Background(), c.input)
			if !c.wantErr && err != nil {
				t.Fatalf("Unexpected error occured: %+v", err)
			}
			if c.wantErr && err == nil {
				t.Fatalf("Unexpected no error")
			}
			if c.wantErrMsg != "" {
				if err.Error() != c.wantErrMsg {
					t.Fatalf("Unexpected error: want=%s, got=%v", c.wantErrMsg, err)
				}
				if strings.Contains(err.Error(), "/orgs/target/installation") {
					t.Fatalf("Error exposes GitHub API details: %v", err)
				}
			}
			if !reflect.DeepEqual(c.want, got) {
				t.Fatalf("Unexpected mapping: want=%+v, got=%+v", c.want, got)
			}
		})
	}
}

func TestGetGitHubAppInstallationStatus(t *testing.T) {
	cases := []struct {
		name              string
		input             *code.GetGitHubAppInstallationStatusRequest
		mockGitHubSetting *model.CodeGitHubSetting
		mockGetError      error
		clientStatus      *code.GitHubAppInstallationStatus
		clientErr         error
		mockUpdateError   error
		mockDeleteError   error
		wantStatus        string
		wantDelete        bool
		installationID    uint64
		wantInstallStatus string
		want              *code.GetGitHubAppInstallationStatusResponse
		wantConfig        *code.GitHubSetting
		wantErr           bool
	}{
		{
			name: "OK installed",
			input: &code.GetGitHubAppInstallationStatusRequest{
				ProjectId:       1,
				GithubSettingId: 10,
			},
			mockGitHubSetting: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 10,
				ProjectID:           1,
				Type:                code.Type_ORGANIZATION.String(),
				BaseURL:             "https://api.github.com/",
				TargetResource:      "target",
				AuthMode:            code.GitHubAuthModeGitHubApp,
			},
			clientStatus: &code.GitHubAppInstallationStatus{
				TargetResource:      "target",
				Installed:           true,
				RepositorySelection: "selected",
			},
			want: &code.GetGitHubAppInstallationStatusResponse{
				GithubAppInstallationStatus: &code.GitHubAppInstallationStatus{
					TargetResource:      "target",
					Installed:           true,
					RepositorySelection: "selected",
					Reason:              code.GitHubAppInstallationReasonInstalled,
				},
			},
			wantConfig: &code.GitHubSetting{
				ProjectId:       1,
				GithubSettingId: 10,
				Type:            code.Type_ORGANIZATION,
				BaseUrl:         "https://api.github.com/",
				TargetResource:  "target",
				AuthMode:        code.GitHubAuthModeGitHubApp,
			},
		},
		{
			name: "OK installed after verification failure",
			input: &code.GetGitHubAppInstallationStatusRequest{
				ProjectId:       1,
				GithubSettingId: 10,
			},
			mockGitHubSetting: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 10,
				ProjectID:           1,
				Type:                code.Type_ORGANIZATION.String(),
				BaseURL:             "https://api.github.com/",
				TargetResource:      "target",
				AuthMode:            code.GitHubAuthModeGitHubApp,
				VerificationStatus:  code.GitHubVerificationStatusFailed,
			},
			clientStatus: &code.GitHubAppInstallationStatus{
				TargetResource:      "target",
				Installed:           true,
				RepositorySelection: "selected",
			},
			installationID:    123,
			wantInstallStatus: code.GitHubVerificationStatusPendingUserVerification,
			want: &code.GetGitHubAppInstallationStatusResponse{
				GithubAppInstallationStatus: &code.GitHubAppInstallationStatus{
					TargetResource:      "target",
					Installed:           true,
					RepositorySelection: "selected",
					Reason:              code.GitHubAppInstallationReasonInstalled,
				},
			},
		},
		{
			name:    "NG invalid param",
			input:   &code.GetGitHubAppInstallationStatusRequest{ProjectId: 1},
			wantErr: true,
		},
		{
			name: "NG db error",
			input: &code.GetGitHubAppInstallationStatusRequest{
				ProjectId:       1,
				GithubSettingId: 10,
			},
			mockGetError: errors.New("db error"),
			wantErr:      true,
		},
		{
			name: "OK not installed",
			input: &code.GetGitHubAppInstallationStatusRequest{
				ProjectId:       1,
				GithubSettingId: 10,
			},
			mockGitHubSetting: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 10,
				ProjectID:           1,
				Type:                code.Type_ORGANIZATION.String(),
				BaseURL:             "https://api.github.com/",
				TargetResource:      "target",
				AuthMode:            code.GitHubAuthModeGitHubApp,
			},
			clientErr:  fmt.Errorf("find installation: %w", &ghub.ErrorResponse{Response: &http.Response{StatusCode: http.StatusNotFound}}),
			wantStatus: code.GitHubVerificationStatusFailed,
			wantDelete: true,
			want: &code.GetGitHubAppInstallationStatusResponse{
				GithubAppInstallationStatus: &code.GitHubAppInstallationStatus{
					TargetResource: "target",
					Installed:      false,
					Reason:         code.GitHubAppInstallationReasonNotInstalled,
				},
			},
		},
		{
			name: "NG persist not installed status",
			input: &code.GetGitHubAppInstallationStatusRequest{
				ProjectId:       1,
				GithubSettingId: 10,
			},
			mockGitHubSetting: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 10,
				ProjectID:           1,
				Type:                code.Type_ORGANIZATION.String(),
				BaseURL:             "https://api.github.com/",
				TargetResource:      "target",
				AuthMode:            code.GitHubAuthModeGitHubApp,
			},
			clientErr:       fmt.Errorf("find installation: %w", &ghub.ErrorResponse{Response: &http.Response{StatusCode: http.StatusNotFound}}),
			mockUpdateError: errors.New("db error"),
			wantStatus:      code.GitHubVerificationStatusFailed,
			wantErr:         true,
		},
		{
			name: "NG delete repositories after not installed",
			input: &code.GetGitHubAppInstallationStatusRequest{
				ProjectId:       1,
				GithubSettingId: 10,
			},
			mockGitHubSetting: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 10,
				ProjectID:           1,
				Type:                code.Type_ORGANIZATION.String(),
				BaseURL:             "https://api.github.com/",
				TargetResource:      "target",
				AuthMode:            code.GitHubAuthModeGitHubApp,
			},
			clientErr:       fmt.Errorf("find installation: %w", &ghub.ErrorResponse{Response: &http.Response{StatusCode: http.StatusNotFound}}),
			mockDeleteError: errors.New("db error"),
			wantStatus:      code.GitHubVerificationStatusFailed,
			wantDelete:      true,
			wantErr:         true,
		},
		{
			name: "OK repository check not found is check failed",
			input: &code.GetGitHubAppInstallationStatusRequest{
				ProjectId:       1,
				GithubSettingId: 10,
			},
			mockGitHubSetting: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 10,
				ProjectID:           1,
				Type:                code.Type_ORGANIZATION.String(),
				BaseURL:             "https://api.github.com/",
				TargetResource:      "target",
				AuthMode:            code.GitHubAuthModeGitHubApp,
			},
			clientErr: fmt.Errorf("list github app repositories: %w", &ghub.ErrorResponse{Response: &http.Response{StatusCode: http.StatusNotFound}}),
			want: &code.GetGitHubAppInstallationStatusResponse{
				GithubAppInstallationStatus: &code.GitHubAppInstallationStatus{
					TargetResource: "target",
					Installed:      false,
					Reason:         code.GitHubAppInstallationReasonCheckFailed,
				},
			},
		},
		{
			name: "OK check failed",
			input: &code.GetGitHubAppInstallationStatusRequest{
				ProjectId:       1,
				GithubSettingId: 10,
			},
			mockGitHubSetting: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 10,
				ProjectID:           1,
				Type:                code.Type_ORGANIZATION.String(),
				BaseURL:             "https://api.github.com/",
				TargetResource:      "target",
				AuthMode:            code.GitHubAuthModeGitHubApp,
			},
			clientErr: errors.New("github api failed"),
			want: &code.GetGitHubAppInstallationStatusResponse{
				GithubAppInstallationStatus: &code.GitHubAppInstallationStatus{
					TargetResource: "target",
					Installed:      false,
					Reason:         code.GitHubAppInstallationReasonCheckFailed,
				},
			},
		},
		{
			name: "NG personal access token auth mode",
			input: &code.GetGitHubAppInstallationStatusRequest{
				ProjectId:       1,
				GithubSettingId: 10,
			},
			mockGitHubSetting: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 10,
				ProjectID:           1,
				AuthMode:            code.GitHubAuthModePersonalAccessToken,
			},
			wantErr: true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockDB := mocks.NewCodeRepoInterface(t)
			if c.input.GetProjectId() != 0 && c.input.GetGithubSettingId() != 0 {
				mockDB.On("GetGitHubSetting", context.Background(), c.input.GetProjectId(), c.input.GetGithubSettingId()).Return(c.mockGitHubSetting, c.mockGetError).Once()
			}
			if c.wantStatus != "" {
				mockDB.On("UpdateGitHubAppVerification", mock.Anything, uint32(1), uint32(10), c.wantStatus, "", mock.AnythingOfType("time.Time")).Return(c.mockGitHubSetting, c.mockUpdateError).Once()
			}
			if c.wantDelete {
				mockDB.On("DeleteGitHubAppSettingRepository", mock.Anything, uint32(10)).Return(c.mockDeleteError).Once()
			}
			if c.wantInstallStatus != "" {
				mockDB.On("UpdateGitHubAppInstallationVerification", mock.Anything, uint32(1), uint32(10), c.installationID, c.wantInstallStatus, "", mock.AnythingOfType("time.Time")).Return(c.mockGitHubSetting, c.mockUpdateError).Once()
			}
			fakeGitHubClient := &FakeGithubClient{err: c.clientErr, installationID: c.installationID, installationStatus: c.clientStatus}
			svc := CodeService{repository: mockDB, githubClient: fakeGitHubClient, logger: logging.NewLogger()}
			got, err := svc.GetGitHubAppInstallationStatus(context.Background(), c.input)
			if !c.wantErr && err != nil {
				t.Fatalf("Unexpected error occured: %+v", err)
			}
			if c.wantErr && err == nil {
				t.Fatalf("Unexpected no error")
			}
			if !reflect.DeepEqual(c.want, got) {
				t.Fatalf("Unexpected mapping: want=%+v, got=%+v", c.want, got)
			}
			if c.wantConfig != nil && !reflect.DeepEqual(c.wantConfig, fakeGitHubClient.gotConfig) {
				t.Fatalf("Unexpected github config: want=%+v, got=%+v", c.wantConfig, fakeGitHubClient.gotConfig)
			}
		})
	}
}

func TestBuildGitHubAppSettingRepositoryForUpsert(t *testing.T) {
	cases := []struct {
		name            string
		githubSettingID uint32
		repositories    []*ghub.Repository
		want            []*code.GitHubAppSettingRepositoryForUpsert
		wantErr         bool
	}{
		{
			name:            "OK",
			githubSettingID: 1,
			repositories: []*ghub.Repository{
				{ID: ghub.Int64(12345), FullName: ghub.String("owner/repo")},
				nil,
			},
			want: []*code.GitHubAppSettingRepositoryForUpsert{
				{GithubSettingId: 1, GithubRepositoryId: 12345, GithubRepositoryFullName: "owner/repo"},
			},
		},
		{
			name:            "NG repository id is empty",
			githubSettingID: 1,
			repositories: []*ghub.Repository{
				{FullName: ghub.String("owner/repo")},
			},
			wantErr: true,
		},
		{
			name:            "NG repository full name is empty",
			githubSettingID: 1,
			repositories: []*ghub.Repository{
				{ID: ghub.Int64(12345)},
			},
			wantErr: true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := buildGitHubAppSettingRepositoryForUpsert(c.githubSettingID, c.repositories)
			if !c.wantErr && err != nil {
				t.Fatalf("Unexpected error occured: %+v", err)
			}
			if c.wantErr && err == nil {
				t.Fatalf("Unexpected no error")
			}
			if !reflect.DeepEqual(c.want, got) {
				t.Fatalf("Unexpected mapping: want=%+v, got=%+v", c.want, got)
			}
		})
	}
}

func TestDeleteGitHubSetting(t *testing.T) {
	cases := []struct {
		name    string
		input   *code.DeleteGitHubSettingRequest
		wantErr bool

		callDeleteGitleaksCache     bool
		mockDeleteGitleaksCacheResp error

		callDeleteGitleaks     bool
		mockDeleteGitleaksResp error

		callDeleteDependency     bool
		mockDeleteDependencyResp error

		callDeleteCodeScan     bool
		mockDeleteCodeScanResp error

		callDeleteGitHubAppSettingRepository     bool
		mockDeleteGitHubAppSettingRepositoryResp error

		callDeleteGithubSetting     bool
		mockDeleteGithubSettingResp error
	}{
		{
			name:    "OK",
			input:   &code.DeleteGitHubSettingRequest{ProjectId: 1, GithubSettingId: 1},
			wantErr: false,

			callDeleteGitleaksCache:     true,
			mockDeleteGitleaksCacheResp: nil,

			callDeleteGitleaks:     true,
			mockDeleteGitleaksResp: nil,

			callDeleteDependency:     true,
			mockDeleteDependencyResp: nil,

			callDeleteCodeScan:     true,
			mockDeleteCodeScanResp: nil,

			callDeleteGitHubAppSettingRepository:     true,
			mockDeleteGitHubAppSettingRepositoryResp: nil,

			callDeleteGithubSetting:     true,
			mockDeleteGithubSettingResp: nil,
		},
		{
			name:    "NG invalid param",
			input:   &code.DeleteGitHubSettingRequest{ProjectId: 1},
			wantErr: true,
		},
		{
			name:    "NG DB error (delete gitleaks cache)",
			input:   &code.DeleteGitHubSettingRequest{ProjectId: 1, GithubSettingId: 1},
			wantErr: true,

			callDeleteGitleaksCache:     true,
			mockDeleteGitleaksCacheResp: errors.New("something error"),
		},
		{
			name:    "NG DB error (delete gitleaks)",
			input:   &code.DeleteGitHubSettingRequest{ProjectId: 1, GithubSettingId: 1},
			wantErr: true,

			callDeleteGitleaksCache:     true,
			mockDeleteGitleaksCacheResp: nil,

			callDeleteGitleaks:     true,
			mockDeleteGitleaksResp: errors.New("something error"),
		},
		{
			name:    "NG DB error (delete dependency)",
			input:   &code.DeleteGitHubSettingRequest{ProjectId: 1, GithubSettingId: 1},
			wantErr: true,

			callDeleteGitleaksCache:     true,
			mockDeleteGitleaksCacheResp: nil,

			callDeleteGitleaks:     true,
			mockDeleteGitleaksResp: nil,

			callDeleteDependency:     true,
			mockDeleteDependencyResp: errors.New("something error"),
		},
		{
			name:    "NG DB error (delete code scan setting)",
			input:   &code.DeleteGitHubSettingRequest{ProjectId: 1, GithubSettingId: 1},
			wantErr: true,

			callDeleteGitleaksCache:     true,
			mockDeleteGitleaksCacheResp: nil,

			callDeleteGitleaks:     true,
			mockDeleteGitleaksResp: nil,

			callDeleteDependency:     true,
			mockDeleteDependencyResp: nil,

			callDeleteCodeScan:     true,
			mockDeleteCodeScanResp: errors.New("something error"),
		},
		{
			name:    "NG DB error (delete github setting)",
			input:   &code.DeleteGitHubSettingRequest{ProjectId: 1, GithubSettingId: 1},
			wantErr: true,

			callDeleteGitleaksCache:     true,
			mockDeleteGitleaksCacheResp: nil,

			callDeleteGitleaks:     true,
			mockDeleteGitleaksResp: nil,

			callDeleteDependency:     true,
			mockDeleteDependencyResp: nil,

			callDeleteCodeScan:     true,
			mockDeleteCodeScanResp: nil,

			callDeleteGitHubAppSettingRepository:     true,
			mockDeleteGitHubAppSettingRepositoryResp: nil,

			callDeleteGithubSetting:     true,
			mockDeleteGithubSettingResp: errors.New("something error"),
		},
		{
			name:    "NG DB error (delete github app setting repository)",
			input:   &code.DeleteGitHubSettingRequest{ProjectId: 1, GithubSettingId: 1},
			wantErr: true,

			callDeleteGitleaksCache:     true,
			mockDeleteGitleaksCacheResp: nil,

			callDeleteGitleaks:     true,
			mockDeleteGitleaksResp: nil,

			callDeleteDependency:     true,
			mockDeleteDependencyResp: nil,

			callDeleteCodeScan:     true,
			mockDeleteCodeScanResp: nil,

			callDeleteGitHubAppSettingRepository:     true,
			mockDeleteGitHubAppSettingRepositoryResp: errors.New("something error"),
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var ctx context.Context
			mockDB := mocks.NewCodeRepoInterface(t)
			svc := CodeService{repository: mockDB, logger: logging.NewLogger()}

			if c.callDeleteGitleaksCache {
				mockDB.On("DeleteGitleaksCache", test.RepeatMockAnything(3)...).Return(c.mockDeleteGitleaksCacheResp).Once()
			}
			if c.callDeleteGitleaks {
				mockDB.On("DeleteGitleaksSetting", test.RepeatMockAnything(3)...).Return(c.mockDeleteGitleaksResp).Once()
			}
			if c.callDeleteDependency {
				mockDB.On("DeleteDependencySetting", test.RepeatMockAnything(3)...).Return(c.mockDeleteDependencyResp).Once()
			}
			if c.callDeleteCodeScan {
				mockDB.On("DeleteCodeScanSetting", test.RepeatMockAnything(3)...).Return(c.mockDeleteCodeScanResp).Once()
			}
			if c.callDeleteGitHubAppSettingRepository {
				mockDB.On("DeleteGitHubAppSettingRepository", test.RepeatMockAnything(2)...).Return(c.mockDeleteGitHubAppSettingRepositoryResp).Once()
			}
			if c.callDeleteGithubSetting {
				mockDB.On("DeleteGitHubSetting", test.RepeatMockAnything(3)...).Return(c.mockDeleteGithubSettingResp).Once()
			}
			_, err := svc.DeleteGitHubSetting(ctx, c.input)
			if !c.wantErr && err != nil {
				t.Fatalf("Unexpected error occured: %+v", err)
			}
		})
	}
}

func TestPutGitleaksSetting(t *testing.T) {
	now := time.Now()
	enabled, disabled := true, false
	cases := []struct {
		name         string
		input        *code.PutGitleaksSettingRequest
		want         *code.PutGitleaksSettingResponse
		mockResponse *model.CodeGitleaksSetting
		mockError    error
		ownerProject uint32
		wantErr      bool
	}{
		{
			name: "OK with explicit opt-in",
			input: &code.PutGitleaksSettingRequest{ProjectId: 1, GitleaksSetting: &code.GitleaksSettingForUpsert{
				GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, RepositoryPattern: "repo", Status: code.Status_OK, StatusDetail: "detail", ScanAt: now.Unix(), AiScan: &enabled},
			},
			want: &code.PutGitleaksSettingResponse{GitleaksSetting: &code.GitleaksSetting{
				GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, RepositoryPattern: "repo", Status: code.Status_OK, StatusDetail: "detail", ScanAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix(), AiScan: &enabled},
			},
			mockResponse: &model.CodeGitleaksSetting{
				CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, RepositoryPattern: "repo", Status: "OK", StatusDetail: "detail", ScanAt: now, CreatedAt: now, UpdatedAt: now, AIScan: true,
			},
			ownerProject: 1,
		},
		{
			name: "OK(empty)",
			input: &code.PutGitleaksSettingRequest{ProjectId: 1, GitleaksSetting: &code.GitleaksSettingForUpsert{
				GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, RepositoryPattern: "repo", Status: code.Status_OK, StatusDetail: "detail", ScanAt: now.Unix()},
			},
			want: &code.PutGitleaksSettingResponse{GitleaksSetting: &code.GitleaksSetting{
				GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, RepositoryPattern: "repo", Status: code.Status_OK, StatusDetail: "detail", ScanAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix(), AiScan: &disabled},
			},
			mockResponse: &model.CodeGitleaksSetting{
				CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, RepositoryPattern: "repo", Status: "OK", StatusDetail: "detail", ScanAt: now, CreatedAt: now, UpdatedAt: now,
			},
			ownerProject: 1,
		},
		{
			name: "AI opt-in for another project is rejected",
			input: &code.PutGitleaksSettingRequest{ProjectId: 1, GitleaksSetting: &code.GitleaksSettingForUpsert{
				GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, AiScan: &enabled,
			}},
			ownerProject: 2,
			wantErr:      true,
		},
		{
			name:    "NG invalid param",
			input:   &code.PutGitleaksSettingRequest{ProjectId: 1},
			wantErr: true,
		},
		{
			name: "Invalid DB error",
			input: &code.PutGitleaksSettingRequest{ProjectId: 1, GitleaksSetting: &code.GitleaksSettingForUpsert{
				GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, RepositoryPattern: "repo", Status: code.Status_OK, StatusDetail: "detail", ScanAt: now.Unix()},
			},
			mockError:    gorm.ErrInvalidDB,
			ownerProject: 1,
			wantErr:      true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var ctx context.Context
			mockDB := mocks.NewCodeRepoInterface(t)
			svc := CodeService{repository: mockDB, logger: logging.NewLogger()}

			if c.ownerProject != 0 {
				mockDB.On("GetGitHubSettingByID", ctx, uint32(1)).Return(&model.CodeGitHubSetting{ProjectID: c.ownerProject}, nil).Once()
			}
			if c.mockResponse != nil || c.mockError != nil {
				mockDB.On("UpsertGitleaksSetting", test.RepeatMockAnything(3)...).Return(c.mockResponse, c.mockError).Once()
			}
			got, err := svc.PutGitleaksSetting(ctx, c.input)
			if !c.wantErr && err != nil {
				t.Fatalf("Unexpected error occured: %+v", err)
			}
			if c.wantErr && err == nil {
				t.Fatalf("Unexpected no error")
			}
			if !reflect.DeepEqual(c.want, got) {
				t.Fatalf("Unexpected mapping: want=%+v, got=%+v", c.want, got)
			}
		})
	}
}

func TestDeleteGitleaksSetting(t *testing.T) {
	cases := []struct {
		name    string
		input   *code.DeleteGitleaksSettingRequest
		wantErr bool

		callDeleteGitleaksRepository     bool
		mockDeleteGitleaksRepositoryResp error

		callDeleteGitleaksCache     bool
		mockDeleteGitleaksCacheResp error

		callDeleteGitleaksSetting     bool
		mockDeleteGitleaksSettingResp error
	}{
		{
			name:                         "OK",
			input:                        &code.DeleteGitleaksSettingRequest{ProjectId: 1, GithubSettingId: 1},
			callDeleteGitleaksRepository: true,
			callDeleteGitleaksCache:      true,
			callDeleteGitleaksSetting:    true,
		},
		{
			name:    "NG invalid param",
			input:   &code.DeleteGitleaksSettingRequest{ProjectId: 1},
			wantErr: true,
		},
		{
			name:                         "NG(DeleteGitleaksCache error)",
			input:                        &code.DeleteGitleaksSettingRequest{ProjectId: 1, GithubSettingId: 1},
			wantErr:                      true,
			callDeleteGitleaksRepository: true,
			callDeleteGitleaksCache:      true,
			mockDeleteGitleaksCacheResp:  gorm.ErrInvalidDB,
		},
		{
			name:                          "NG(DeleteGitleaksSetting error)",
			input:                         &code.DeleteGitleaksSettingRequest{ProjectId: 1, GithubSettingId: 1},
			wantErr:                       true,
			callDeleteGitleaksRepository:  true,
			callDeleteGitleaksCache:       true,
			callDeleteGitleaksSetting:     true,
			mockDeleteGitleaksSettingResp: gorm.ErrInvalidDB,
		},
		{
			name:                             "NG(DeleteGitleaksRepository error)",
			input:                            &code.DeleteGitleaksSettingRequest{ProjectId: 1, GithubSettingId: 1},
			wantErr:                          true,
			callDeleteGitleaksRepository:     true,
			mockDeleteGitleaksRepositoryResp: gorm.ErrInvalidDB,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var ctx context.Context
			mockDB := mocks.NewCodeRepoInterface(t)
			svc := CodeService{repository: mockDB, logger: logging.NewLogger()}

			if c.callDeleteGitleaksRepository {
				mockDB.On("DeleteGitleaksRepository", test.RepeatMockAnything(3)...).Return(c.mockDeleteGitleaksRepositoryResp).Once()
			}
			if c.callDeleteGitleaksCache {
				mockDB.On("DeleteGitleaksCache", test.RepeatMockAnything(2)...).Return(c.mockDeleteGitleaksCacheResp).Once()
			}
			if c.callDeleteGitleaksSetting {
				mockDB.On("DeleteGitleaksSetting", test.RepeatMockAnything(3)...).Return(c.mockDeleteGitleaksSettingResp).Once()
			}
			_, err := svc.DeleteGitleaksSetting(ctx, c.input)
			if !c.wantErr && err != nil {
				t.Fatalf("Unexpected error occured: %+v", err)
			}
		})
	}
}

func TestPutGitleaksRepository(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name      string
		input     *code.PutGitleaksRepositoryRequest
		mockCall  bool
		mockError error
		wantErr   bool
	}{
		{
			name: "OK",
			input: &code.PutGitleaksRepositoryRequest{
				ProjectId: 1,
				GitleaksRepository: &code.GitleaksRepositoryForUpsert{
					GithubSettingId:    1,
					RepositoryFullName: "owner/repo",
					Status:             code.Status_OK,
					StatusDetail:       "ok",
					ScanAt:             now.Unix(),
				},
			},
			mockCall: true,
		},
		{
			name: "NG invalid param",
			input: &code.PutGitleaksRepositoryRequest{
				ProjectId: 0, // missing project id triggers validation error
			},
			wantErr: true,
		},
		{
			name: "NG repository error",
			input: &code.PutGitleaksRepositoryRequest{
				ProjectId: 1,
				GitleaksRepository: &code.GitleaksRepositoryForUpsert{
					GithubSettingId:    1,
					RepositoryFullName: "owner/repo",
					Status:             code.Status_OK,
				},
			},
			mockCall:  true,
			mockError: gorm.ErrInvalidDB,
			wantErr:   true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var ctx context.Context
			mockDB := mocks.NewCodeRepoInterface(t)
			svc := CodeService{repository: mockDB, logger: logging.NewLogger()}

			if c.mockCall {
				mockDB.On("UpsertGitleaksRepository", test.RepeatMockAnything(3)...).Return(&model.CodeGitleaksRepository{}, c.mockError).Once()
			}
			_, err := svc.PutGitleaksRepository(ctx, c.input)
			if !c.wantErr && err != nil {
				t.Fatalf("Unexpected error occured: %+v", err)
			}
			if c.wantErr && err == nil {
				t.Fatalf("Unexpected no error")
			}
		})
	}
}

func TestListGitleaksCache(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name    string
		input   *code.ListGitleaksCacheRequest
		want    *code.ListGitleaksCacheResponse
		wantErr bool

		mockResp *[]model.CodeGitleaksCache
		mockErr  error
	}{
		{
			name: "OK",
			input: &code.ListGitleaksCacheRequest{
				ProjectId: 1, GithubSettingId: 1,
			},
			want: &code.ListGitleaksCacheResponse{
				GitleaksCache: []*code.GitleaksCache{
					{GithubSettingId: 1, RepositoryFullName: "owner/repo", ScanAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
					{GithubSettingId: 2, RepositoryFullName: "owner/repo2", ScanAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
				},
			},
			mockResp: &[]model.CodeGitleaksCache{
				{CodeGitHubSettingID: 1, RepositoryFullName: "owner/repo", ScanAt: now, CreatedAt: now, UpdatedAt: now},
				{CodeGitHubSettingID: 2, RepositoryFullName: "owner/repo2", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			wantErr: false,
		},
		{
			name: "NG(invalid param)",
			input: &code.ListGitleaksCacheRequest{
				GithubSettingId: 1,
			},
			wantErr: true,
		},
		{
			name: "NG(DB error)",
			input: &code.ListGitleaksCacheRequest{
				ProjectId: 1, GithubSettingId: 1,
			},
			mockErr: gorm.ErrInvalidDB,
			wantErr: true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockDB := mocks.NewCodeRepoInterface(t)
			svc := CodeService{repository: mockDB, logger: logging.NewLogger()}
			if c.mockResp != nil || c.mockErr != nil {
				mockDB.On("ListGitleaksCache", test.RepeatMockAnything(3)...).Return(c.mockResp, c.mockErr).Once()
			}
			got, err := svc.ListGitleaksCache(context.TODO(), c.input)
			if !c.wantErr && err != nil {
				t.Fatalf("Unexpected error occured: %+v", err)
			}
			if c.wantErr && err == nil {
				t.Fatalf("Unexpected no error")
			}
			if !reflect.DeepEqual(c.want, got) {
				t.Fatalf("Unexpected mapping: want=%+v, got=%+v", c.want, got)
			}
		})
	}
}

func TestGetGitleaksCache(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name    string
		input   *code.GetGitleaksCacheRequest
		want    *code.GetGitleaksCacheResponse
		wantErr bool

		mockResp *model.CodeGitleaksCache
		mockErr  error
	}{
		{
			name: "OK",
			input: &code.GetGitleaksCacheRequest{
				ProjectId: 1, GithubSettingId: 1, RepositoryFullName: "owner/repo",
			},
			want: &code.GetGitleaksCacheResponse{
				GitleaksCache: &code.GitleaksCache{GithubSettingId: 1, RepositoryFullName: "owner/repo", ScanAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
			},
			mockResp: &model.CodeGitleaksCache{CodeGitHubSettingID: 1, RepositoryFullName: "owner/repo", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			wantErr:  false,
		},
		{
			name: "OK(RecordNotFound)",
			input: &code.GetGitleaksCacheRequest{
				ProjectId: 1, GithubSettingId: 1, RepositoryFullName: "owner/repo",
			},
			want:    &code.GetGitleaksCacheResponse{},
			mockErr: gorm.ErrRecordNotFound,
			wantErr: false,
		},
		{
			name: "NG(invalid param)",
			input: &code.GetGitleaksCacheRequest{
				GithubSettingId: 1, RepositoryFullName: "owner/repo",
			},
			wantErr: true,
		},
		{
			name: "NG(DB error)",
			input: &code.GetGitleaksCacheRequest{
				ProjectId: 1, GithubSettingId: 1, RepositoryFullName: "owner/repo",
			},
			mockErr: gorm.ErrInvalidDB,
			wantErr: true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockDB := mocks.NewCodeRepoInterface(t)
			svc := CodeService{repository: mockDB, logger: logging.NewLogger()}
			if c.mockResp != nil || c.mockErr != nil {
				mockDB.On("GetGitleaksCache", test.RepeatMockAnything(5)...).Return(c.mockResp, c.mockErr).Once()
			}
			got, err := svc.GetGitleaksCache(context.TODO(), c.input)
			if !c.wantErr && err != nil {
				t.Fatalf("Unexpected error occured: %+v", err)
			}
			if c.wantErr && err == nil {
				t.Fatalf("Unexpected no error")
			}
			if !reflect.DeepEqual(c.want, got) {
				t.Fatalf("Unexpected mapping: want=%+v, got=%+v", c.want, got)
			}
		})
	}
}

func TestPutGitleaksCache(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name    string
		input   *code.PutGitleaksCacheRequest
		want    *code.PutGitleaksCacheResponse
		wantErr bool

		mockGetGitleaksSettingResp *model.CodeGitleaksSetting
		mockGetGitleaksSettingErr  error

		mockUpsertGitleaksCacheResp *model.CodeGitleaksCache
		mockUpsertGitleaksCacheErr  error
	}{
		{
			name: "OK",
			input: &code.PutGitleaksCacheRequest{
				ProjectId: 1,
				GitleaksCache: &code.GitleaksCacheForUpsert{
					GithubSettingId: 1, RepositoryFullName: "owner/repo", ScanAt: now.Unix(),
				},
			},
			want: &code.PutGitleaksCacheResponse{
				GitleaksCache: &code.GitleaksCache{GithubSettingId: 1, RepositoryFullName: "owner/repo", ScanAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
			},
			wantErr:                     false,
			mockGetGitleaksSettingResp:  &model.CodeGitleaksSetting{CodeGitHubSettingID: 1},
			mockUpsertGitleaksCacheResp: &model.CodeGitleaksCache{CodeGitHubSettingID: 1, RepositoryFullName: "owner/repo", ScanAt: now, CreatedAt: now, UpdatedAt: now},
		},
		{
			name: "NG(invalid param)",
			input: &code.PutGitleaksCacheRequest{
				// ProjectId: 1, // required param
				GitleaksCache: &code.GitleaksCacheForUpsert{
					GithubSettingId: 1, RepositoryFullName: "owner/repo", ScanAt: now.Unix(),
				},
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "NG(No GitHub setting)",
			input: &code.PutGitleaksCacheRequest{
				ProjectId: 1,
				GitleaksCache: &code.GitleaksCacheForUpsert{
					GithubSettingId: 1, RepositoryFullName: "owner/repo", ScanAt: now.Unix(),
				},
			},
			want:                      nil,
			wantErr:                   true,
			mockGetGitleaksSettingErr: gorm.ErrRecordNotFound,
		},
		{
			name: "NG(PutGitleaksCache error)",
			input: &code.PutGitleaksCacheRequest{
				ProjectId: 1,
				GitleaksCache: &code.GitleaksCacheForUpsert{
					GithubSettingId: 1, RepositoryFullName: "owner/repo", ScanAt: now.Unix(),
				},
			},
			want:                       nil,
			wantErr:                    true,
			mockGetGitleaksSettingResp: &model.CodeGitleaksSetting{CodeGitHubSettingID: 1},
			mockUpsertGitleaksCacheErr: errors.New("something error"),
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockDB := mocks.NewCodeRepoInterface(t)
			svc := CodeService{repository: mockDB, logger: logging.NewLogger()}
			if c.mockGetGitleaksSettingResp != nil || c.mockGetGitleaksSettingErr != nil {
				mockDB.On("GetGitleaksSetting", test.RepeatMockAnything(3)...).Return(c.mockGetGitleaksSettingResp, c.mockGetGitleaksSettingErr).Once()
			}
			if c.mockUpsertGitleaksCacheResp != nil || c.mockUpsertGitleaksCacheErr != nil {
				mockDB.On("UpsertGitleaksCache", test.RepeatMockAnything(3)...).Return(c.mockUpsertGitleaksCacheResp, c.mockUpsertGitleaksCacheErr).Once()
			}
			got, err := svc.PutGitleaksCache(context.TODO(), c.input)
			if !c.wantErr && err != nil {
				t.Fatalf("Unexpected error occured: %+v", err)
			}
			if c.wantErr && err == nil {
				t.Fatalf("Unexpected no error")
			}
			if !reflect.DeepEqual(c.want, got) {
				t.Fatalf("Unexpected mapping: want=%+v, got=%+v", c.want, got)
			}
		})
	}
}

func TestPutDependencySetting(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name         string
		input        *code.PutDependencySettingRequest
		want         *code.PutDependencySettingResponse
		mockResponse *model.CodeDependencySetting
		mockError    error
		wantErr      bool
	}{
		{
			name: "OK",
			input: &code.PutDependencySettingRequest{ProjectId: 1, DependencySetting: &code.DependencySettingForUpsert{
				GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, Status: code.Status_OK, StatusDetail: "detail", ScanAt: now.Unix()},
			},
			want: &code.PutDependencySettingResponse{DependencySetting: &code.DependencySetting{
				GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, Status: code.Status_OK, StatusDetail: "detail", ScanAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
			},
			mockResponse: &model.CodeDependencySetting{
				CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "detail", ScanAt: now, CreatedAt: now, UpdatedAt: now,
			},
		},
		{
			name: "OK(empty)",
			input: &code.PutDependencySettingRequest{ProjectId: 1, DependencySetting: &code.DependencySettingForUpsert{
				GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, Status: code.Status_OK, StatusDetail: "detail", ScanAt: now.Unix()},
			},
			want: &code.PutDependencySettingResponse{DependencySetting: &code.DependencySetting{
				GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, Status: code.Status_OK, StatusDetail: "detail", ScanAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix()},
			},
			mockResponse: &model.CodeDependencySetting{
				CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "detail", ScanAt: now, CreatedAt: now, UpdatedAt: now,
			},
		},
		{
			name:    "NG invalid param",
			input:   &code.PutDependencySettingRequest{ProjectId: 1},
			wantErr: true,
		},
		{
			name: "Invalid DB error",
			input: &code.PutDependencySettingRequest{ProjectId: 1, DependencySetting: &code.DependencySettingForUpsert{
				GithubSettingId: 1, CodeDataSourceId: 1, ProjectId: 1, Status: code.Status_OK, StatusDetail: "detail", ScanAt: now.Unix()},
			},
			mockError: gorm.ErrInvalidDB,
			wantErr:   true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var ctx context.Context
			mockDB := mocks.NewCodeRepoInterface(t)
			svc := CodeService{repository: mockDB, logger: logging.NewLogger()}

			if c.mockResponse != nil || c.mockError != nil {
				mockDB.On("UpsertDependencySetting", test.RepeatMockAnything(2)...).Return(c.mockResponse, c.mockError).Once()
			}
			got, err := svc.PutDependencySetting(ctx, c.input)
			if !c.wantErr && err != nil {
				t.Fatalf("Unexpected error occured: %+v", err)
			}
			if c.wantErr && err == nil {
				t.Fatalf("Unexpected no error")
			}
			if !reflect.DeepEqual(c.want, got) {
				t.Fatalf("Unexpected mapping: want=%+v, got=%+v", c.want, got)
			}
		})
	}
}

func TestDeleteDependencySetting(t *testing.T) {
	cases := []struct {
		name    string
		input   *code.DeleteDependencySettingRequest
		wantErr bool

		mockCall  bool
		mockError error
	}{
		{
			name:     "OK",
			input:    &code.DeleteDependencySettingRequest{ProjectId: 1, GithubSettingId: 1},
			mockCall: true,
		},
		{
			name:     "NG invalid param",
			input:    &code.DeleteDependencySettingRequest{ProjectId: 1},
			wantErr:  true,
			mockCall: false,
		},
		{
			name:      "Invalid DB error",
			input:     &code.DeleteDependencySettingRequest{ProjectId: 1, GithubSettingId: 1},
			wantErr:   true,
			mockCall:  true,
			mockError: gorm.ErrInvalidDB,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var ctx context.Context
			mockDB := mocks.NewCodeRepoInterface(t)
			svc := CodeService{repository: mockDB, logger: logging.NewLogger()}

			if c.mockCall {
				// First, repositories are deleted in bulk
				mockDB.On("DeleteDependencyRepository", test.RepeatMockAnything(3)...).Return(c.mockError).Once()
				// If the first call errors, the second should not be invoked; set it only when no error expected
				if c.mockError == nil {
					mockDB.On("DeleteDependencySetting", test.RepeatMockAnything(3)...).Return(c.mockError).Once()
				}
			}
			_, err := svc.DeleteDependencySetting(ctx, c.input)
			if !c.wantErr && err != nil {
				t.Fatalf("Unexpected error occured: %+v", err)
			}
		})
	}
}

func TestPutDependencyRepository(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name      string
		input     *code.PutDependencyRepositoryRequest
		mockCall  bool
		mockError error
		wantErr   bool
	}{
		{
			name: "OK",
			input: &code.PutDependencyRepositoryRequest{
				ProjectId: 1,
				DependencyRepository: &code.DependencyRepositoryForUpsert{
					GithubSettingId:    1,
					RepositoryFullName: "owner/repo",
					Status:             code.Status_OK,
					StatusDetail:       "ok",
					ScanAt:             now.Unix(),
				},
			},
			mockCall: true,
		},
		{
			name: "NG invalid param",
			input: &code.PutDependencyRepositoryRequest{
				ProjectId: 1,
				// missing repository payload
			},
			wantErr: true,
		},
		{
			name: "NG repository error",
			input: &code.PutDependencyRepositoryRequest{
				ProjectId: 1,
				DependencyRepository: &code.DependencyRepositoryForUpsert{
					GithubSettingId:    1,
					RepositoryFullName: "owner/repo",
					Status:             code.Status_OK,
					ScanAt:             now.Unix(),
				},
			},
			mockCall:  true,
			mockError: gorm.ErrInvalidDB,
			wantErr:   true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var ctx context.Context
			mockDB := mocks.NewCodeRepoInterface(t)
			svc := CodeService{repository: mockDB, logger: logging.NewLogger()}

			if c.mockCall {
				mockDB.On("UpsertDependencyRepository", test.RepeatMockAnything(3)...).Return(&model.CodeDependencyRepository{}, c.mockError).Once()
			}
			_, err := svc.PutDependencyRepository(ctx, c.input)
			if !c.wantErr && err != nil {
				t.Fatalf("Unexpected error occured: %+v", err)
			}
			if c.wantErr && err == nil {
				t.Fatalf("Unexpected no error")
			}
		})
	}
}

func TestInvokeScan(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name                         string
		input                        *code.InvokeScanGitleaksRequest
		mockGetGitleaksResponse      *model.CodeGitleaksSetting
		mockGetGitleaksError         error
		mockQueue                    CodeQueue
		mockGetGitHubSettingResponse *model.CodeGitHubSetting
		mockGetGitHubSettingError    error
		mockGithubClient             *FakeGithubClient
		mockRefreshGitleaksError     error
		wantErr                      bool
	}{
		{
			name:  "OK",
			input: &code.InvokeScanGitleaksRequest{ProjectId: 1, GithubSettingId: 1},
			mockGetGitleaksResponse: &model.CodeGitleaksSetting{
				CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, RepositoryPattern: "", ScanPublic: true, ScanInternal: false, ScanPrivate: false, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now,
			},
			mockGetGitHubSettingResponse: &model.CodeGitHubSetting{CodeGitHubSettingID: 1, ProjectID: 1, Type: "ORGANIZATION", TargetResource: "ca-risken", GitHubUser: "user", PersonalAccessToken: "", CreatedAt: now, UpdatedAt: now},
			mockGithubClient:             newFakeGithubClient([]*ghub.Repository{{Name: ghub.String("repo"), FullName: ghub.String("owner/repo"), ID: ghub.Int64(1), Visibility: ghub.String("public")}}, nil),
			mockQueue:                    newFakeCodeQueue("succeed", nil),
		},
		{
			name:  "OK missing message ID",
			input: &code.InvokeScanGitleaksRequest{ProjectId: 1, GithubSettingId: 1},
			mockGetGitleaksResponse: &model.CodeGitleaksSetting{
				CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, RepositoryPattern: "", ScanPublic: true, ScanInternal: false, ScanPrivate: false, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now,
			},
			mockGetGitHubSettingResponse: &model.CodeGitHubSetting{CodeGitHubSettingID: 1, ProjectID: 1, Type: "ORGANIZATION", TargetResource: "ca-risken", GitHubUser: "user", PersonalAccessToken: "", CreatedAt: now, UpdatedAt: now},
			mockGithubClient:             newFakeGithubClient([]*ghub.Repository{{Name: ghub.String("repo"), FullName: ghub.String("owner/repo"), ID: ghub.Int64(1), Visibility: ghub.String("public")}}, nil),
			mockQueue:                    &FakeCodeQueue{resp: &sqs.SendMessageOutput{}},
		},
		{
			name:    "NG invalid param",
			input:   &code.InvokeScanGitleaksRequest{ProjectId: 1},
			wantErr: true,
		},
		{
			name:                 "NG db error when GetGitHubSetting",
			input:                &code.InvokeScanGitleaksRequest{ProjectId: 1, GithubSettingId: 1},
			mockGetGitleaksError: gorm.ErrRecordNotFound,
			wantErr:              true,
		},
		{
			name:  "NG fail sending queue",
			input: &code.InvokeScanGitleaksRequest{ProjectId: 1, GithubSettingId: 1},
			mockGetGitleaksResponse: &model.CodeGitleaksSetting{
				CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, RepositoryPattern: "", ScanPublic: true, ScanInternal: false, ScanPrivate: false, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now,
			},
			mockGetGitHubSettingResponse: &model.CodeGitHubSetting{CodeGitHubSettingID: 1, ProjectID: 1, Type: "ORGANIZATION", TargetResource: "ca-risken", GitHubUser: "user", PersonalAccessToken: "", CreatedAt: now, UpdatedAt: now},
			mockGithubClient:             newFakeGithubClient([]*ghub.Repository{{Name: ghub.String("repo"), FullName: ghub.String("owner/repo"), ID: ghub.Int64(1), Visibility: ghub.String("public")}}, nil),
			mockQueue:                    newFakeCodeQueue("failure", errors.New("something error")),
			wantErr:                      true,
		},
		{
			name:  "NG db error when RefreshGitleaksSettingStatus",
			input: &code.InvokeScanGitleaksRequest{ProjectId: 1, GithubSettingId: 1},
			mockGetGitleaksResponse: &model.CodeGitleaksSetting{
				CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, RepositoryPattern: "", ScanPublic: true, ScanInternal: false, ScanPrivate: false, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now,
			},
			mockGetGitHubSettingResponse: &model.CodeGitHubSetting{CodeGitHubSettingID: 1, ProjectID: 1, Type: "ORGANIZATION", TargetResource: "ca-risken", GitHubUser: "user", PersonalAccessToken: "", CreatedAt: now, UpdatedAt: now},
			mockGithubClient:             newFakeGithubClient([]*ghub.Repository{{Name: ghub.String("repo"), FullName: ghub.String("owner/repo"), ID: ghub.Int64(1), Visibility: ghub.String("public")}}, nil),
			mockQueue:                    newFakeCodeQueue("succeed", nil),
			mockRefreshGitleaksError:     gorm.ErrInvalidDB,
			wantErr:                      true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			mockDB := mocks.NewCodeRepoInterface(t)
			mockDB.On("TryStartCodeScan", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(true, nil).Maybe()
			client := c.mockGithubClient
			if client == nil {
				client = newFakeGithubClient([]*ghub.Repository{
					{Name: ghub.String("repo"), FullName: ghub.String("owner/repo"), ID: ghub.Int64(1), Visibility: ghub.String("public")},
				}, nil)
			}
			block, _ := aes.NewCipher([]byte("1234567890123456"))
			svc := CodeService{repository: mockDB, sqs: c.mockQueue, logger: logging.NewLogger(), githubClient: client, cipherBlock: block}
			if c.mockGetGitleaksResponse != nil || c.mockGetGitleaksError != nil {
				callCount := 1
				if c.mockGetGitleaksError == nil && c.mockGetGitleaksResponse != nil {
					// InvokeScanGitleaks now calls GetGitleaksSetting twice (initial + listGitleaksTargetRepository)
					callCount = 2
				}
				mockDB.On("GetGitleaksSetting", test.RepeatMockAnything(3)...).Return(c.mockGetGitleaksResponse, c.mockGetGitleaksError).Times(callCount)
			}
			if c.mockGetGitHubSettingResponse != nil || c.mockGetGitHubSettingError != nil {
				callCount := 0
				if c.mockGetGitleaksError == nil && c.mockGetGitleaksResponse != nil {
					callCount = 1
				}
				if callCount > 0 {
					mockDB.On("GetGitHubSetting", test.RepeatMockAnything(3)...).Return(c.mockGetGitHubSettingResponse, c.mockGetGitHubSettingError).Times(callCount)
				}
			}
			if c.mockGetGitleaksError == nil && c.mockGetGitleaksResponse != nil && c.mockQueue != nil {
				mockDB.On("InitializeGitleaksRepositories", mock.Anything, uint32(1), uint32(1), []string{"owner/repo"}, mock.AnythingOfType("time.Time")).Return(nil).Once()
			}
			if c.name == "NG fail sending queue" {
				mockDB.On("UpsertGitleaksRepository", mock.Anything, uint32(1), mock.MatchedBy(func(data *code.GitleaksRepositoryForUpsert) bool {
					return data.RepositoryFullName == "owner/repo" && data.Status == code.Status_ERROR
				})).Return(&model.CodeGitleaksRepository{}, nil).Once()
			}
			if c.mockRefreshGitleaksError != nil {
				mockDB.On("RefreshGitleaksSettingStatus", test.RepeatMockAnything(4)...).Return(c.mockRefreshGitleaksError).Once()
			} else if c.mockGetGitleaksError == nil && c.mockGetGitleaksResponse != nil && c.mockQueue != nil {
				mockDB.On("RefreshGitleaksSettingStatus", test.RepeatMockAnything(4)...).Return(nil).Once()
			}
			_, err := svc.InvokeScanGitleaks(ctx, c.input)
			if !c.wantErr && err != nil {
				t.Fatalf("Unexpected error occured: %+v", err)
			}
			if c.wantErr && err == nil {
				t.Fatalf("Unexpected no error")
			}
		})
	}
}

func TestVerifyGitHubAppUser(t *testing.T) {
	now := time.Now()
	installationID := uint64(12345)
	gitHubAppRepositories := &[]model.GitHubAppSettingRepository{{
		CodeGitHubSettingID:      1,
		GitHubRepositoryID:       67890,
		GitHubRepositoryFullName: "owner/repo",
		CreatedAt:                now,
		UpdatedAt:                now,
	}}
	cases := []struct {
		name                         string
		input                        *code.VerifyGitHubAppUserRequest
		githubClientError            error
		verifiedUser                 string
		mockGitHubSetting            *model.CodeGitHubSetting
		mockGetError                 error
		mockGitHubAppRepositories    *[]model.GitHubAppSettingRepository
		mockGitHubAppRepositoryError error
		mockUpdateResponse           *model.CodeGitHubSetting
		mockUpdateError              error
		want                         *code.VerifyGitHubAppUserResponse
		wantErr                      bool
		wantErrMsg                   string
		wantStatus                   string
		wantVerifiedUser             string
		wantConfigRepositoryFullName string
	}{
		{
			name:         "OK",
			input:        &code.VerifyGitHubAppUserRequest{ProjectId: 1, GithubSettingId: 1, Code: "oauth-code"},
			verifiedUser: "octocat",
			mockGitHubSetting: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, Name: "one", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "octocat", InstallationID: &installationID, AuthMode: code.GitHubAuthModeGitHubApp, CreatedAt: now, UpdatedAt: now,
			},
			mockUpdateResponse: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, Name: "one", ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "octocat", InstallationID: &installationID, AuthMode: code.GitHubAuthModeGitHubApp, VerificationStatus: code.GitHubVerificationStatusSuccess, VerifiedGitHubUser: "octocat", VerifiedAt: now, CreatedAt: now, UpdatedAt: now,
			},
			mockGitHubAppRepositories:    gitHubAppRepositories,
			wantStatus:                   code.GitHubVerificationStatusSuccess,
			wantVerifiedUser:             "octocat",
			wantConfigRepositoryFullName: "owner/repo",
			want: &code.VerifyGitHubAppUserResponse{GithubSetting: &code.GitHubSetting{
				GithubSettingId: 1, Name: "one", ProjectId: 1, Type: code.Type_ORGANIZATION, TargetResource: "target", GithubUser: "octocat", AuthMode: code.GitHubAuthModeGitHubApp, InstallationId: installationID, VerificationStatus: code.GitHubVerificationStatusSuccess, VerifiedGithubUser: "octocat", VerifiedAt: now.Unix(), CreatedAt: now.Unix(), UpdatedAt: now.Unix(),
				GithubAppSettingRepository: []*code.GitHubAppSettingRepository{{
					GithubSettingId:          1,
					GithubRepositoryId:       67890,
					GithubRepositoryFullName: "owner/repo",
					CreatedAt:                now.Unix(),
					UpdatedAt:                now.Unix(),
				}},
			}},
		},
		{
			name:              "NG invalid param",
			input:             &code.VerifyGitHubAppUserRequest{ProjectId: 1, GithubSettingId: 1},
			wantErr:           true,
			githubClientError: errors.New("should not be called"),
		},
		{
			name:  "NG not github app auth mode",
			input: &code.VerifyGitHubAppUserRequest{ProjectId: 1, GithubSettingId: 1, Code: "oauth-code"},
			mockGitHubSetting: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, ProjectID: 1, AuthMode: code.GitHubAuthModePersonalAccessToken,
			},
			wantErr: true,
		},
		{
			name:  "NG installation id is required",
			input: &code.VerifyGitHubAppUserRequest{ProjectId: 1, GithubSettingId: 1, Code: "oauth-code"},
			mockGitHubSetting: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, ProjectID: 1, AuthMode: code.GitHubAuthModeGitHubApp,
			},
			wantErr:    true,
			wantErrMsg: "installation_id is required: project_id=1, github_setting_id=1",
		},
		{
			name:         "NG user verification failed",
			input:        &code.VerifyGitHubAppUserRequest{ProjectId: 1, GithubSettingId: 1, Code: "oauth-code"},
			verifiedUser: "octocat",
			mockGitHubSetting: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "octocat", InstallationID: &installationID, AuthMode: code.GitHubAuthModeGitHubApp, VerifiedGitHubUser: "previous-user",
			},
			githubClientError: errors.New("get organization membership: 404 Not Found"),
			mockUpdateResponse: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, ProjectID: 1, AuthMode: code.GitHubAuthModeGitHubApp, VerificationStatus: code.GitHubVerificationStatusFailed, VerifiedGitHubUser: "previous-user", VerifiedAt: now,
			},
			mockGitHubAppRepositories: gitHubAppRepositories,
			wantStatus:                code.GitHubVerificationStatusFailed,
			wantErr:                   true,
			wantErrMsg:                "github app user verification failed",
		},
		{
			name:  "NG user verification failed before resolving authenticated user",
			input: &code.VerifyGitHubAppUserRequest{ProjectId: 1, GithubSettingId: 1, Code: "oauth-code"},
			mockGitHubSetting: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "octocat", InstallationID: &installationID, AuthMode: code.GitHubAuthModeGitHubApp, VerifiedGitHubUser: "previous-user",
			},
			githubClientError: errors.New("exchange oauth code: 400 Bad Request"),
			mockUpdateResponse: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, ProjectID: 1, AuthMode: code.GitHubAuthModeGitHubApp, VerificationStatus: code.GitHubVerificationStatusFailed, VerifiedGitHubUser: "previous-user", VerifiedAt: now,
			},
			mockGitHubAppRepositories: gitHubAppRepositories,
			wantStatus:                code.GitHubVerificationStatusFailed,
			wantErr:                   true,
			wantErrMsg:                "github app user verification failed",
		},
		{
			name:  "NG list github app repositories failed",
			input: &code.VerifyGitHubAppUserRequest{ProjectId: 1, GithubSettingId: 1, Code: "oauth-code"},
			mockGitHubSetting: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, ProjectID: 1, Type: "ORGANIZATION", TargetResource: "target", GitHubUser: "octocat", InstallationID: &installationID, AuthMode: code.GitHubAuthModeGitHubApp,
			},
			mockGitHubAppRepositoryError: errors.New("db error"),
			wantErr:                      true,
			wantErrMsg:                   "db error",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockDB := mocks.NewCodeRepoInterface(t)
			mockDB.On("TryStartCodeScan", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(true, nil).Maybe()
			fakeGithubClient := &FakeGithubClient{err: c.githubClientError, verifiedUser: c.verifiedUser}
			svc := CodeService{repository: mockDB, githubClient: fakeGithubClient, logger: logging.NewLogger()}

			if c.mockGitHubSetting != nil || c.mockGetError != nil {
				mockDB.On("GetGitHubSetting", test.RepeatMockAnything(3)...).Return(c.mockGitHubSetting, c.mockGetError).Once()
			}
			if c.mockGitHubAppRepositories != nil || c.mockGitHubAppRepositoryError != nil {
				mockDB.On("ListGitHubAppSettingRepositoryImmediately", test.RepeatMockAnything(3)...).Return(c.mockGitHubAppRepositories, c.mockGitHubAppRepositoryError).Once()
			}
			if c.wantStatus != "" {
				mockDB.On("UpdateGitHubAppVerification", mock.Anything, uint32(1), uint32(1), c.wantStatus, c.wantVerifiedUser, mock.AnythingOfType("time.Time")).Return(c.mockUpdateResponse, c.mockUpdateError).Once()
			}
			got, err := svc.VerifyGitHubAppUser(context.Background(), c.input)
			if !c.wantErr && err != nil {
				t.Fatalf("Unexpected error occured: %+v", err)
			}
			if c.wantErr && err == nil {
				t.Fatalf("Unexpected no error")
			}
			if c.wantErrMsg != "" && err.Error() != c.wantErrMsg {
				t.Fatalf("Unexpected error: want=%s, got=%v", c.wantErrMsg, err)
			}
			if !reflect.DeepEqual(c.want, got) {
				t.Fatalf("Unexpected mapping: want=%+v, got=%+v", c.want, got)
			}
			if c.wantConfigRepositoryFullName != "" {
				if fakeGithubClient.gotConfig == nil || len(fakeGithubClient.gotConfig.GithubAppSettingRepository) != 1 {
					t.Fatalf("Expected github app repositories in config: %+v", fakeGithubClient.gotConfig)
				}
				if fakeGithubClient.gotConfig.GithubAppSettingRepository[0].GithubRepositoryFullName != c.wantConfigRepositoryFullName {
					t.Fatalf("Unexpected repository full name: want=%s, got=%s", c.wantConfigRepositoryFullName, fakeGithubClient.gotConfig.GithubAppSettingRepository[0].GithubRepositoryFullName)
				}
			}
		})
	}
}

func TestBuildGitHubSettingForRepositoryList(t *testing.T) {
	now := time.Now()
	installationID := uint64(12345)
	block, err := aes.NewCipher([]byte("1234567890123456"))
	if err != nil {
		t.Fatalf("failed to create cipher: %+v", err)
	}
	encryptedPAT, err := encryptWithBase64(&block, "plain-token")
	if err != nil {
		t.Fatalf("failed to encrypt token: %+v", err)
	}

	cases := []struct {
		name              string
		input             *model.CodeGitHubSetting
		supportsGitHubApp bool
		wantPAT           string
		wantErr           bool
	}{
		{
			name: "OK PAT decrypts token",
			input: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1,
				ProjectID:           1,
				Type:                "ORGANIZATION",
				TargetResource:      "ca-risken",
				PersonalAccessToken: encryptedPAT,
				AuthMode:            code.GitHubAuthModePersonalAccessToken,
				CreatedAt:           now,
				UpdatedAt:           now,
			},
			wantPAT: "plain-token",
		},
		{
			name: "OK GitHub App clears PAT and keeps installation id",
			input: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1,
				ProjectID:           1,
				Type:                "ORGANIZATION",
				TargetResource:      "ca-risken",
				PersonalAccessToken: "stale-pat",
				InstallationID:      &installationID,
				AuthMode:            code.GitHubAuthModeGitHubApp,
				VerificationStatus:  code.GitHubVerificationStatusSuccess,
				CreatedAt:           now,
				UpdatedAt:           now,
			},
			supportsGitHubApp: true,
			wantPAT:           "",
		},
		{
			name: "NG GitHub App unverified",
			input: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1,
				ProjectID:           1,
				Type:                "ORGANIZATION",
				TargetResource:      "ca-risken",
				InstallationID:      &installationID,
				AuthMode:            code.GitHubAuthModeGitHubApp,
				VerificationStatus:  code.GitHubVerificationStatusFailed,
				CreatedAt:           now,
				UpdatedAt:           now,
			},
			supportsGitHubApp: true,
			wantErr:           true,
		},
		{
			name: "NG GitHub App auth is not configured",
			input: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1,
				ProjectID:           1,
				Type:                "ORGANIZATION",
				TargetResource:      "ca-risken",
				InstallationID:      &installationID,
				AuthMode:            code.GitHubAuthModeGitHubApp,
				VerificationStatus:  code.GitHubVerificationStatusSuccess,
				CreatedAt:           now,
				UpdatedAt:           now,
			},
			wantErr: true,
		},
		{
			name: "OK empty PAT keeps existing default-token path",
			input: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1,
				ProjectID:           1,
				Type:                "ORGANIZATION",
				TargetResource:      "ca-risken",
				AuthMode:            code.GitHubAuthModePersonalAccessToken,
				CreatedAt:           now,
				UpdatedAt:           now,
			},
			wantPAT: "",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client := newFakeGithubClient(nil, nil)
			client.supportsGitHubApp = c.supportsGitHubApp
			svc := CodeService{logger: logging.NewLogger(), githubClient: client, cipherBlock: block}

			got, err := svc.buildGitHubSettingForRepositoryList(context.Background(), c.input, c.input.ProjectID, c.input.CodeGitHubSettingID)
			if c.wantErr {
				if err == nil {
					t.Fatalf("Unexpected no error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Unexpected error occured: %+v", err)
			}
			if got.PersonalAccessToken != c.wantPAT {
				t.Fatalf("unexpected personal access token: want=%q, got=%q", c.wantPAT, got.PersonalAccessToken)
			}
			if c.input.AuthMode == code.GitHubAuthModeGitHubApp && got.InstallationId != installationID {
				t.Fatalf("unexpected installation id: want=%d, got=%d", installationID, got.InstallationId)
			}
		})
	}
}

func TestInvokeScanDependency(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name                         string
		input                        *code.InvokeScanDependencyRequest
		mockGetDependencyResponse    *model.CodeDependencySetting
		mockGetDependencyError       error
		mockQueue                    CodeQueue
		mockGetGitHubSettingResponse *model.CodeGitHubSetting
		mockGetGitHubSettingError    error
		mockGithubClient             *FakeGithubClient
		mockRefreshDependencyError   error
		wantErr                      bool
	}{
		{
			name:  "OK",
			input: &code.InvokeScanDependencyRequest{ProjectId: 1, GithubSettingId: 1},
			mockGetDependencyResponse: &model.CodeDependencySetting{
				CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now,
			},
			mockGetGitHubSettingResponse: &model.CodeGitHubSetting{CodeGitHubSettingID: 1, ProjectID: 1, Type: "ORGANIZATION", TargetResource: "ca-risken", GitHubUser: "user", PersonalAccessToken: "", CreatedAt: now, UpdatedAt: now},
			mockGithubClient:             newFakeGithubClient([]*ghub.Repository{{FullName: ghub.String("owner/repo"), ID: ghub.Int64(1)}}, nil),
			mockQueue:                    newFakeCodeQueue("succeed", nil),
		},
		{
			name:  "OK missing message ID",
			input: &code.InvokeScanDependencyRequest{ProjectId: 1, GithubSettingId: 1},
			mockGetDependencyResponse: &model.CodeDependencySetting{
				CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now,
			},
			mockGetGitHubSettingResponse: &model.CodeGitHubSetting{CodeGitHubSettingID: 1, ProjectID: 1, Type: "ORGANIZATION", TargetResource: "ca-risken", GitHubUser: "user", PersonalAccessToken: "", CreatedAt: now, UpdatedAt: now},
			mockGithubClient:             newFakeGithubClient([]*ghub.Repository{{FullName: ghub.String("owner/repo"), ID: ghub.Int64(1)}}, nil),
			mockQueue:                    &FakeCodeQueue{resp: &sqs.SendMessageOutput{}},
		},
		{
			name:    "NG invalid param",
			input:   &code.InvokeScanDependencyRequest{ProjectId: 1},
			wantErr: true,
		},
		{
			name:                   "NG db error when GetGitHubSetting",
			input:                  &code.InvokeScanDependencyRequest{ProjectId: 1, GithubSettingId: 1},
			mockGetDependencyError: gorm.ErrRecordNotFound,
			wantErr:                true,
		},
		{
			name:  "NG fail sending queue",
			input: &code.InvokeScanDependencyRequest{ProjectId: 1, GithubSettingId: 1},
			mockGetDependencyResponse: &model.CodeDependencySetting{
				CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now,
			},
			mockGetGitHubSettingResponse: &model.CodeGitHubSetting{CodeGitHubSettingID: 1, ProjectID: 1, Type: "ORGANIZATION", TargetResource: "ca-risken", GitHubUser: "user", PersonalAccessToken: "", CreatedAt: now, UpdatedAt: now},
			mockGithubClient:             newFakeGithubClient([]*ghub.Repository{{FullName: ghub.String("owner/repo"), ID: ghub.Int64(1)}}, nil),
			mockQueue:                    newFakeCodeQueue("failure", errors.New("something error")),
			wantErr:                      true,
		},
		{
			name:  "NG db error when RefreshDependencySettingStatus",
			input: &code.InvokeScanDependencyRequest{ProjectId: 1, GithubSettingId: 1},
			mockGetDependencyResponse: &model.CodeDependencySetting{
				CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now,
			},
			mockGetGitHubSettingResponse: &model.CodeGitHubSetting{CodeGitHubSettingID: 1, ProjectID: 1, Type: "ORGANIZATION", TargetResource: "ca-risken", GitHubUser: "user", PersonalAccessToken: "", CreatedAt: now, UpdatedAt: now},
			mockGithubClient:             newFakeGithubClient([]*ghub.Repository{{FullName: ghub.String("owner/repo"), ID: ghub.Int64(1)}}, nil),
			mockQueue:                    newFakeCodeQueue("succeed", nil),
			mockRefreshDependencyError:   gorm.ErrInvalidDB,
			wantErr:                      true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			mockDB := mocks.NewCodeRepoInterface(t)
			mockDB.On("TryStartCodeScan", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(true, nil).Maybe()
			client := c.mockGithubClient
			if client == nil {
				client = newFakeGithubClient([]*ghub.Repository{
					{FullName: ghub.String("owner/repo"), ID: ghub.Int64(1)},
				}, nil)
			}
			block, _ := aes.NewCipher([]byte("1234567890123456"))
			svc := CodeService{repository: mockDB, sqs: c.mockQueue, logger: logging.NewLogger(), githubClient: client, cipherBlock: block}
			if c.mockGetDependencyResponse != nil || c.mockGetDependencyError != nil {
				callCount := 1
				if c.mockGetDependencyError == nil && c.mockGetDependencyResponse != nil {
					// InvokeScanDependency now calls GetDependencySetting twice (initial + listDependencyTargetRepository)
					callCount = 2
				}
				mockDB.On("GetDependencySetting", test.RepeatMockAnything(3)...).Return(c.mockGetDependencyResponse, c.mockGetDependencyError).Times(callCount)
			}
			if c.mockGetGitHubSettingResponse != nil || c.mockGetGitHubSettingError != nil {
				// In InvokeScanDependency, GetGitHubSetting is called once when GetDependencySetting succeeds.
				callCount := 0
				if c.mockGetDependencyError == nil && c.mockGetDependencyResponse != nil {
					callCount = 1
				}
				if callCount > 0 {
					mockDB.On("GetGitHubSetting", test.RepeatMockAnything(3)...).Return(c.mockGetGitHubSettingResponse, c.mockGetGitHubSettingError).Times(callCount)
				}
			}
			if c.mockGetDependencyError == nil && c.mockGetDependencyResponse != nil && c.mockQueue != nil {
				mockDB.On("InitializeDependencyRepositories", mock.Anything, uint32(1), uint32(1), []string{"owner/repo"}, mock.AnythingOfType("time.Time")).Return(nil).Once()
			}
			if c.name == "NG fail sending queue" {
				mockDB.On("UpsertDependencyRepository", mock.Anything, uint32(1), mock.MatchedBy(func(data *code.DependencyRepositoryForUpsert) bool {
					return data.RepositoryFullName == "owner/repo" && data.Status == code.Status_ERROR
				})).Return(&model.CodeDependencyRepository{}, nil).Once()
			}
			if c.mockRefreshDependencyError != nil {
				mockDB.On("RefreshDependencySettingStatus", test.RepeatMockAnything(4)...).Return(c.mockRefreshDependencyError).Once()
			} else if c.mockGetDependencyError == nil && c.mockGetDependencyResponse != nil && c.mockQueue != nil {
				mockDB.On("RefreshDependencySettingStatus", test.RepeatMockAnything(4)...).Return(nil).Once()
			}
			_, err := svc.InvokeScanDependency(ctx, c.input)
			if !c.wantErr && err != nil {
				t.Fatalf("Unexpected error occured: %+v", err)
			}
			if c.wantErr && err == nil {
				t.Fatalf("Unexpected no error")
			}
		})
	}
}

func TestInvokeScanAll(t *testing.T) {
	now := time.Now()
	authErr := &ghub.ErrorResponse{Response: &http.Response{StatusCode: http.StatusUnauthorized}}
	notFoundErr := &ghub.ErrorResponse{Response: &http.Response{StatusCode: http.StatusNotFound}}
	badRequestErr := &ghub.ErrorResponse{Response: &http.Response{StatusCode: http.StatusBadRequest}}
	serverErr := &ghub.ErrorResponse{Response: &http.Response{StatusCode: http.StatusInternalServerError}}
	cases := []struct {
		name                         string
		ProjectID                    uint32
		mockListGitleaksResponse     *[]model.CodeGitleaksSetting
		mockListGitleaksError        error
		mockListDependencyResponse   *[]model.CodeDependencySetting
		mockListDependencyError      error
		mockListCodeScanResponse     *[]model.CodeCodeScanSetting
		mockListCodeScanError        error
		mockGetGitleaksResponse      *model.CodeGitleaksSetting
		mockGetGitleaksError         error
		mockGetDependencyResponse    *model.CodeDependencySetting
		mockGetDependencyError       error
		mockGetCodeScanResponse      *model.CodeCodeScanSetting
		mockGetCodeScanError         error
		mockGetGitHubSettingResponse *model.CodeGitHubSetting
		mockGetGitHubSettingError    error
		mockGithubClient             *FakeGithubClient
		mockIsActiveResponse         *project.IsActiveResponse
		mockIsActiveError            error
		mockQueue                    CodeQueue
		mockUpsertGitleaksResponse   *model.CodeGitleaksSetting
		mockUpsertGitleaksError      error
		mockUpsertDependencyResponse *model.CodeDependencySetting
		mockUpsertDependencyError    error
		mockUpsertCodeScanResponse   *model.CodeCodeScanSetting
		mockUpsertCodeScanError      error
		wantErr                      bool
	}{
		{
			name:                       "OK no data",
			ProjectID:                  1,
			mockListGitleaksResponse:   &[]model.CodeGitleaksSetting{},
			mockListDependencyResponse: &[]model.CodeDependencySetting{},
			mockListCodeScanResponse:   &[]model.CodeCodeScanSetting{},
		},
		{
			name:      "OK scan gitleaks",
			ProjectID: 1,
			mockListGitleaksResponse: &[]model.CodeGitleaksSetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, RepositoryPattern: "", ScanPublic: true, ScanInternal: false, ScanPrivate: false, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			mockListDependencyResponse:   &[]model.CodeDependencySetting{},
			mockListCodeScanResponse:     &[]model.CodeCodeScanSetting{},
			mockIsActiveResponse:         &project.IsActiveResponse{Active: true},
			mockGetGitleaksResponse:      &model.CodeGitleaksSetting{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, RepositoryPattern: "", ScanPublic: true, ScanInternal: false, ScanPrivate: false, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			mockGetGitHubSettingResponse: &model.CodeGitHubSetting{CodeGitHubSettingID: 1, ProjectID: 1, Type: "ORGANIZATION", TargetResource: "ca-risken", GitHubUser: "user", PersonalAccessToken: "", CreatedAt: now, UpdatedAt: now},
			mockQueue:                    newFakeCodeQueue("succeed", nil),
		},
		{
			name:      "OK found gitleaks setting but projectID is zero",
			ProjectID: 1,
			mockListGitleaksResponse: &[]model.CodeGitleaksSetting{
				{CodeGitHubSettingID: 0, CodeDataSourceID: 1, ProjectID: 0, RepositoryPattern: "repo", ScanPublic: false, ScanInternal: false, ScanPrivate: false, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			mockListDependencyResponse: &[]model.CodeDependencySetting{},
			mockListCodeScanResponse:   &[]model.CodeCodeScanSetting{},
		},
		{
			name:      "OK found gitleaks setting but project isn't active",
			ProjectID: 1,
			mockListGitleaksResponse: &[]model.CodeGitleaksSetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, RepositoryPattern: "repo", ScanPublic: false, ScanInternal: false, ScanPrivate: false, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			mockIsActiveResponse:       &project.IsActiveResponse{Active: false},
			mockListDependencyResponse: &[]model.CodeDependencySetting{},
			mockListCodeScanResponse:   &[]model.CodeCodeScanSetting{},
		},
		{
			name:                     "OK scan dependency",
			ProjectID:                1,
			mockListGitleaksResponse: &[]model.CodeGitleaksSetting{},
			mockListDependencyResponse: &[]model.CodeDependencySetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			mockListCodeScanResponse:     &[]model.CodeCodeScanSetting{},
			mockIsActiveResponse:         &project.IsActiveResponse{Active: true},
			mockGetDependencyResponse:    &model.CodeDependencySetting{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			mockGetGitHubSettingResponse: &model.CodeGitHubSetting{CodeGitHubSettingID: 1, ProjectID: 1, Type: "ORGANIZATION", TargetResource: "ca-risken", GitHubUser: "user", PersonalAccessToken: "", CreatedAt: now, UpdatedAt: now},
			mockQueue:                    newFakeCodeQueue("succeed", nil),
		},
		{
			name:                     "OK found dependency setting but projectID is zero",
			ProjectID:                1,
			mockListGitleaksResponse: &[]model.CodeGitleaksSetting{},
			mockListDependencyResponse: &[]model.CodeDependencySetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 0, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			mockListCodeScanResponse: &[]model.CodeCodeScanSetting{},
		},
		{
			name:                     "OK found dependency setting but project isn't active",
			ProjectID:                1,
			mockListGitleaksResponse: &[]model.CodeGitleaksSetting{},
			mockListDependencyResponse: &[]model.CodeDependencySetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			mockListCodeScanResponse: &[]model.CodeCodeScanSetting{},
			mockIsActiveResponse:     &project.IsActiveResponse{Active: false},
		},
		{
			name:                       "OK scan CodeScan",
			ProjectID:                  1,
			mockListGitleaksResponse:   &[]model.CodeGitleaksSetting{},
			mockListDependencyResponse: &[]model.CodeDependencySetting{},
			mockListCodeScanResponse: &[]model.CodeCodeScanSetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, ScanPublic: true, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			mockIsActiveResponse:         &project.IsActiveResponse{Active: true},
			mockGetCodeScanResponse:      &model.CodeCodeScanSetting{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, ScanPublic: true, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			mockGetGitHubSettingResponse: &model.CodeGitHubSetting{CodeGitHubSettingID: 1, ProjectID: 1, Type: "ORGANIZATION", TargetResource: "ca-risken", GitHubUser: "user", PersonalAccessToken: "", CreatedAt: now, UpdatedAt: now},
			mockQueue:                    newFakeCodeQueue("succeed", nil),
		},
		{
			name:                       "OK found CodeScan setting but projectID is zero",
			ProjectID:                  1,
			mockListGitleaksResponse:   &[]model.CodeGitleaksSetting{},
			mockListDependencyResponse: &[]model.CodeDependencySetting{},
			mockListCodeScanResponse: &[]model.CodeCodeScanSetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 0, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
		},
		{
			name:                       "OK found CodeScan setting but project isn't active",
			ProjectID:                  1,
			mockListGitleaksResponse:   &[]model.CodeGitleaksSetting{},
			mockListDependencyResponse: &[]model.CodeDependencySetting{},
			mockListCodeScanResponse: &[]model.CodeCodeScanSetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			mockIsActiveResponse: &project.IsActiveResponse{Active: false},
		},

		{
			name:                  "NG db error when ListGitleaksSetting",
			ProjectID:             1,
			mockListGitleaksError: gorm.ErrRecordNotFound,
			wantErr:               true,
		},
		{
			name:                     "NG db error when ListDependencySetting",
			ProjectID:                1,
			mockListGitleaksResponse: &[]model.CodeGitleaksSetting{},
			mockListDependencyError:  gorm.ErrRecordNotFound,
			wantErr:                  true,
		},
		{
			name:                       "NG db error when ListCodeScanSetting",
			ProjectID:                  1,
			mockListGitleaksResponse:   &[]model.CodeGitleaksSetting{},
			mockListDependencyResponse: &[]model.CodeDependencySetting{},
			mockListCodeScanError:      gorm.ErrRecordNotFound,
			wantErr:                    true,
		},

		{
			name:      "NG project client error when scanning gitleaks",
			ProjectID: 1,
			mockListGitleaksResponse: &[]model.CodeGitleaksSetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			mockIsActiveError: errors.New("something error"),
			wantErr:           true,
		},
		{
			name:                     "NG project client error when scanning dependency",
			ProjectID:                1,
			mockListGitleaksResponse: &[]model.CodeGitleaksSetting{},
			mockListDependencyResponse: &[]model.CodeDependencySetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			mockIsActiveError: errors.New("something error"),
			wantErr:           true,
		},
		{
			name:      "OK skip gitleaks on InvokeScanGitleaks error",
			ProjectID: 1,
			mockListGitleaksResponse: &[]model.CodeGitleaksSetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			mockListDependencyResponse: &[]model.CodeDependencySetting{},
			mockListCodeScanResponse:   &[]model.CodeCodeScanSetting{},
			mockIsActiveResponse:       &project.IsActiveResponse{Active: true},
			mockGetGitleaksError:       gorm.ErrInvalidDB,
			wantErr:                    false,
		},
		{
			name:      "OK skip gitleaks on github auth error",
			ProjectID: 1,
			mockListGitleaksResponse: &[]model.CodeGitleaksSetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			mockListDependencyResponse: &[]model.CodeDependencySetting{},
			mockListCodeScanResponse:   &[]model.CodeCodeScanSetting{},
			mockIsActiveResponse:       &project.IsActiveResponse{Active: true},
			mockGetGitleaksResponse:    &model.CodeGitleaksSetting{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			mockGetGitHubSettingResponse: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, ProjectID: 1, Type: "ORGANIZATION", TargetResource: "ca-risken", GitHubUser: "user", PersonalAccessToken: "", CreatedAt: now, UpdatedAt: now,
			},
			mockGithubClient:           newFakeGithubClient(nil, authErr),
			mockUpsertGitleaksResponse: &model.CodeGitleaksSetting{},
			wantErr:                    false,
		},
		{
			name:      "OK skip gitleaks on github not found error",
			ProjectID: 1,
			mockListGitleaksResponse: &[]model.CodeGitleaksSetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			mockListDependencyResponse: &[]model.CodeDependencySetting{},
			mockListCodeScanResponse:   &[]model.CodeCodeScanSetting{},
			mockIsActiveResponse:       &project.IsActiveResponse{Active: true},
			mockGetGitleaksResponse:    &model.CodeGitleaksSetting{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			mockGetGitHubSettingResponse: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, ProjectID: 1, Type: "ORGANIZATION", TargetResource: "ca-risken", GitHubUser: "user", PersonalAccessToken: "", CreatedAt: now, UpdatedAt: now,
			},
			mockGithubClient:           newFakeGithubClient(nil, notFoundErr),
			mockUpsertGitleaksResponse: &model.CodeGitleaksSetting{},
			wantErr:                    false,
		},
		{
			name:      "OK skip gitleaks on github bad request error",
			ProjectID: 1,
			mockListGitleaksResponse: &[]model.CodeGitleaksSetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			mockListDependencyResponse: &[]model.CodeDependencySetting{},
			mockListCodeScanResponse:   &[]model.CodeCodeScanSetting{},
			mockIsActiveResponse:       &project.IsActiveResponse{Active: true},
			mockGetGitleaksResponse:    &model.CodeGitleaksSetting{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			mockGetGitHubSettingResponse: &model.CodeGitHubSetting{
				CodeGitHubSettingID: 1, ProjectID: 1, Type: "ORGANIZATION", TargetResource: "ca-risken", GitHubUser: "user", PersonalAccessToken: "", CreatedAt: now, UpdatedAt: now,
			},
			mockGithubClient:           newFakeGithubClient(nil, badRequestErr),
			mockUpsertGitleaksResponse: &model.CodeGitleaksSetting{},
			wantErr:                    false,
		},
		{
			name:                     "OK skip dependency on InvokeScanDependency error",
			ProjectID:                1,
			mockListGitleaksResponse: &[]model.CodeGitleaksSetting{},
			mockListDependencyResponse: &[]model.CodeDependencySetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			mockListCodeScanResponse:     &[]model.CodeCodeScanSetting{},
			mockIsActiveResponse:         &project.IsActiveResponse{Active: true},
			mockGetDependencyError:       gorm.ErrInvalidDB,
			mockGetGitHubSettingResponse: &model.CodeGitHubSetting{CodeGitHubSettingID: 1, ProjectID: 1, Type: "ORGANIZATION", TargetResource: "ca-risken", GitHubUser: "user", PersonalAccessToken: "", CreatedAt: now, UpdatedAt: now},
			wantErr:                      false,
		},
		{
			name:                     "OK skip dependency on github auth error",
			ProjectID:                1,
			mockListGitleaksResponse: &[]model.CodeGitleaksSetting{},
			mockListDependencyResponse: &[]model.CodeDependencySetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			mockListCodeScanResponse:     &[]model.CodeCodeScanSetting{},
			mockIsActiveResponse:         &project.IsActiveResponse{Active: true},
			mockGetDependencyResponse:    &model.CodeDependencySetting{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			mockGetGitHubSettingResponse: &model.CodeGitHubSetting{CodeGitHubSettingID: 1, ProjectID: 1, Type: "ORGANIZATION", TargetResource: "ca-risken", GitHubUser: "user", PersonalAccessToken: "", CreatedAt: now, UpdatedAt: now},
			mockGithubClient:             newFakeGithubClient(nil, authErr),
			mockUpsertDependencyResponse: &model.CodeDependencySetting{},
			wantErr:                      false,
		},
		{
			name:                     "OK skip dependency on github not found error",
			ProjectID:                1,
			mockListGitleaksResponse: &[]model.CodeGitleaksSetting{},
			mockListDependencyResponse: &[]model.CodeDependencySetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			mockListCodeScanResponse:     &[]model.CodeCodeScanSetting{},
			mockIsActiveResponse:         &project.IsActiveResponse{Active: true},
			mockGetDependencyResponse:    &model.CodeDependencySetting{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			mockGetGitHubSettingResponse: &model.CodeGitHubSetting{CodeGitHubSettingID: 1, ProjectID: 1, Type: "ORGANIZATION", TargetResource: "ca-risken", GitHubUser: "user", PersonalAccessToken: "", CreatedAt: now, UpdatedAt: now},
			mockGithubClient:             newFakeGithubClient(nil, notFoundErr),
			mockUpsertDependencyResponse: &model.CodeDependencySetting{},
			wantErr:                      false,
		},
		{
			name:                     "OK skip dependency on github bad request error",
			ProjectID:                1,
			mockListGitleaksResponse: &[]model.CodeGitleaksSetting{},
			mockListDependencyResponse: &[]model.CodeDependencySetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			mockListCodeScanResponse:     &[]model.CodeCodeScanSetting{},
			mockIsActiveResponse:         &project.IsActiveResponse{Active: true},
			mockGetDependencyResponse:    &model.CodeDependencySetting{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			mockGetGitHubSettingResponse: &model.CodeGitHubSetting{CodeGitHubSettingID: 1, ProjectID: 1, Type: "ORGANIZATION", TargetResource: "ca-risken", GitHubUser: "user", PersonalAccessToken: "", CreatedAt: now, UpdatedAt: now},
			mockGithubClient:             newFakeGithubClient(nil, badRequestErr),
			mockUpsertDependencyResponse: &model.CodeDependencySetting{},
			wantErr:                      false,
		},
		{
			name:                       "OK skip codescan on github not found error",
			ProjectID:                  1,
			mockListGitleaksResponse:   &[]model.CodeGitleaksSetting{},
			mockListDependencyResponse: &[]model.CodeDependencySetting{},
			mockListCodeScanResponse: &[]model.CodeCodeScanSetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			mockIsActiveResponse:         &project.IsActiveResponse{Active: true},
			mockGetCodeScanResponse:      &model.CodeCodeScanSetting{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			mockGetGitHubSettingResponse: &model.CodeGitHubSetting{CodeGitHubSettingID: 1, ProjectID: 1, Type: "ORGANIZATION", TargetResource: "ca-risken", GitHubUser: "user", PersonalAccessToken: "", CreatedAt: now, UpdatedAt: now},
			mockGithubClient:             newFakeGithubClient(nil, notFoundErr),
			mockUpsertCodeScanResponse:   &model.CodeCodeScanSetting{},
			wantErr:                      false,
		},
		{
			name:                       "OK skip codescan on github bad request error",
			ProjectID:                  1,
			mockListGitleaksResponse:   &[]model.CodeGitleaksSetting{},
			mockListDependencyResponse: &[]model.CodeDependencySetting{},
			mockListCodeScanResponse: &[]model.CodeCodeScanSetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			mockIsActiveResponse:         &project.IsActiveResponse{Active: true},
			mockGetCodeScanResponse:      &model.CodeCodeScanSetting{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			mockGetGitHubSettingResponse: &model.CodeGitHubSetting{CodeGitHubSettingID: 1, ProjectID: 1, Type: "ORGANIZATION", TargetResource: "ca-risken", GitHubUser: "user", PersonalAccessToken: "", CreatedAt: now, UpdatedAt: now},
			mockGithubClient:             newFakeGithubClient(nil, badRequestErr),
			mockUpsertCodeScanResponse:   &model.CodeCodeScanSetting{},
			wantErr:                      false,
		},
		{
			name:                       "OK skip codescan on github server error",
			ProjectID:                  1,
			mockListGitleaksResponse:   &[]model.CodeGitleaksSetting{},
			mockListDependencyResponse: &[]model.CodeDependencySetting{},
			mockListCodeScanResponse: &[]model.CodeCodeScanSetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			mockIsActiveResponse:         &project.IsActiveResponse{Active: true},
			mockGetCodeScanResponse:      &model.CodeCodeScanSetting{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			mockGetGitHubSettingResponse: &model.CodeGitHubSetting{CodeGitHubSettingID: 1, ProjectID: 1, Type: "ORGANIZATION", TargetResource: "ca-risken", GitHubUser: "user", PersonalAccessToken: "", CreatedAt: now, UpdatedAt: now},
			mockGithubClient:             newFakeGithubClient(nil, serverErr),
			mockUpsertCodeScanResponse:   &model.CodeCodeScanSetting{},
			wantErr:                      false,
		},
		{
			name:                       "OK skip codescan on GetCodeScan error",
			ProjectID:                  1,
			mockListGitleaksResponse:   &[]model.CodeGitleaksSetting{},
			mockListDependencyResponse: &[]model.CodeDependencySetting{},
			mockListCodeScanResponse: &[]model.CodeCodeScanSetting{
				{CodeGitHubSettingID: 1, CodeDataSourceID: 1, ProjectID: 1, Status: "OK", StatusDetail: "", ScanAt: now, CreatedAt: now, UpdatedAt: now},
			},
			mockIsActiveResponse: &project.IsActiveResponse{Active: true},
			mockGetCodeScanError: gorm.ErrInvalidDB,
			wantErr:              false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			mockDB := mocks.NewCodeRepoInterface(t)
			mockDB.On("TryStartCodeScan", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(true, nil).Maybe()
			mockProject := projectmock.NewProjectServiceClient(t)
			githubClient := c.mockGithubClient
			if githubClient == nil {
				githubClient = newFakeGithubClient([]*ghub.Repository{
					{
						Name:       ghub.String("sample"),
						FullName:   ghub.String("ca-risken/sample"),
						Visibility: ghub.String("public"),
					},
				}, nil)
			}
			block, _ := aes.NewCipher([]byte("1234567890123456"))
			svc := CodeService{repository: mockDB, sqs: c.mockQueue, projectClient: mockProject, logger: logging.NewLogger(), githubClient: githubClient, cipherBlock: block}
			if c.mockListGitleaksResponse != nil || c.mockListGitleaksError != nil {
				mockDB.On("ListGitleaksSetting", test.RepeatMockAnything(2)...).Return(c.mockListGitleaksResponse, c.mockListGitleaksError).Once()
			}
			if c.mockListDependencyResponse != nil || c.mockListDependencyError != nil {
				mockDB.On("ListDependencySetting", test.RepeatMockAnything(2)...).Return(c.mockListDependencyResponse, c.mockListDependencyError).Once()
			}
			if c.mockListCodeScanResponse != nil || c.mockListCodeScanError != nil {
				mockDB.On("ListCodeScanSetting", test.RepeatMockAnything(2)...).Return(c.mockListCodeScanResponse, c.mockListCodeScanError).Once()
			}
			if c.mockGetGitleaksResponse != nil || c.mockGetGitleaksError != nil {
				callCount := 1
				if c.mockGetGitleaksError == nil && c.mockGetGitleaksResponse != nil {
					// InvokeScanGitleaks (called from InvokeScanAll) calls GetGitleaksSetting twice
					callCount = 2
				}
				mockDB.On("GetGitleaksSetting", test.RepeatMockAnything(3)...).Return(c.mockGetGitleaksResponse, c.mockGetGitleaksError).Times(callCount)
			}
			if c.mockUpsertGitleaksResponse != nil || c.mockUpsertGitleaksError != nil {
				mockDB.On("UpsertGitleaksSetting", test.RepeatMockAnything(2)...).Return(c.mockUpsertGitleaksResponse, c.mockUpsertGitleaksError).Once()
			} else if active := c.mockIsActiveResponse == nil || c.mockIsActiveResponse.Active; active && c.mockGetGitleaksError == nil && c.mockGetGitleaksResponse != nil && c.mockQueue != nil {
				mockDB.On("InitializeGitleaksRepositories", mock.Anything, uint32(1), uint32(1), []string{"ca-risken/sample"}, mock.AnythingOfType("time.Time")).Return(nil).Once()
				mockDB.On("RefreshGitleaksSettingStatus", test.RepeatMockAnything(4)...).Return(nil).Once()
			}
			if c.mockGetDependencyResponse != nil || c.mockGetDependencyError != nil {
				callCount := 1
				if c.mockGetDependencyError == nil && c.mockGetDependencyResponse != nil {
					// InvokeScanDependency (called from InvokeScanAll) calls GetDependencySetting twice
					callCount = 2
				}
				mockDB.On("GetDependencySetting", test.RepeatMockAnything(3)...).Return(c.mockGetDependencyResponse, c.mockGetDependencyError).Times(callCount)
			}
			if c.mockUpsertDependencyResponse != nil || c.mockUpsertDependencyError != nil {
				mockDB.On("UpsertDependencySetting", test.RepeatMockAnything(2)...).Return(c.mockUpsertDependencyResponse, c.mockUpsertDependencyError).Once()
			} else if active := c.mockIsActiveResponse == nil || c.mockIsActiveResponse.Active; active && c.mockGetDependencyError == nil && c.mockGetDependencyResponse != nil && c.mockQueue != nil {
				mockDB.On("InitializeDependencyRepositories", mock.Anything, uint32(1), uint32(1), []string{"ca-risken/sample"}, mock.AnythingOfType("time.Time")).Return(nil).Once()
				mockDB.On("RefreshDependencySettingStatus", test.RepeatMockAnything(4)...).Return(nil).Once()
			}
			if c.mockGetCodeScanResponse != nil || c.mockGetCodeScanError != nil {
				// GetCodeScanSetting is called twice: once in InvokeScanCodeScan and once in listCodescanTargetRepository.
				// If the first call returns an error, the second call never happens.
				callCount := 2
				if c.mockGetCodeScanError != nil {
					callCount = 1
				}
				mockDB.On("GetCodeScanSetting", test.RepeatMockAnything(3)...).Return(c.mockGetCodeScanResponse, c.mockGetCodeScanError).Times(callCount)
			}
			if c.mockGetGitHubSettingResponse != nil || c.mockGetGitHubSettingError != nil {
				callCount := 0
				active := c.mockIsActiveResponse == nil || c.mockIsActiveResponse.Active
				// Gitleaks path (InvokeScanGitleaks -> listGitleaksTargetRepository)
				if active && c.mockGetGitleaksError == nil && c.mockGetGitleaksResponse != nil {
					callCount++
				}
				// Dependency path (InvokeScanDependency -> listDependencyTargetRepository)
				if active && c.mockGetDependencyError == nil && c.mockGetDependencyResponse != nil {
					callCount++
				}
				// CodeScan path (InvokeScanCodeScan -> listCodescanTargetRepository)
				if active && c.mockGetCodeScanError == nil && c.mockGetCodeScanResponse != nil {
					callCount++
				}
				if callCount > 0 {
					mockDB.On("GetGitHubSetting", test.RepeatMockAnything(3)...).Return(c.mockGetGitHubSettingResponse, c.mockGetGitHubSettingError).Times(callCount)
				}
			}
			if c.mockUpsertCodeScanResponse != nil || c.mockUpsertCodeScanError != nil {
				mockDB.On("UpsertCodeScanSetting", test.RepeatMockAnything(2)...).Return(c.mockUpsertCodeScanResponse, c.mockUpsertCodeScanError).Once()
			} else if active := c.mockIsActiveResponse == nil || c.mockIsActiveResponse.Active; active && c.mockGetCodeScanError == nil && c.mockGetCodeScanResponse != nil && c.mockQueue != nil {
				mockDB.On("InitializeCodeScanRepositories", mock.Anything, uint32(1), uint32(1), []string{"ca-risken/sample"}, mock.AnythingOfType("time.Time")).Return(nil).Once()
				mockDB.On("RefreshCodeScanSettingStatus", test.RepeatMockAnything(4)...).Return(nil).Once()
			}

			if c.mockIsActiveResponse != nil || c.mockIsActiveError != nil {
				mockProject.On("IsActive", mock.Anything, &project.IsActiveRequest{ProjectId: c.ProjectID}).Return(c.mockIsActiveResponse, c.mockIsActiveError).Once()
			}
			_, err := svc.InvokeScanAll(ctx, &empty.Empty{})
			if !c.wantErr && err != nil {
				t.Fatalf("Unexpected error occured: %+v", err)
			}
			if c.wantErr && err == nil {
				t.Fatalf("Unexpected no error")
			}
		})
	}
}

func TestInvokeScanCodeScanInitializesRepositoriesBeforeSending(t *testing.T) {
	repositories := []*ghub.Repository{
		{Name: ghub.String("repo-1"), FullName: ghub.String("owner/repo-1"), Visibility: ghub.String("public")},
		{Name: ghub.String("repo-2"), FullName: ghub.String("owner/repo-2"), Visibility: ghub.String("public")},
	}
	setting := &model.CodeCodeScanSetting{
		CodeGitHubSettingID: 1,
		CodeDataSourceID:    1,
		ProjectID:           1,
		ScanPublic:          true,
	}
	githubSetting := &model.CodeGitHubSetting{
		CodeGitHubSettingID: 1,
		ProjectID:           1,
		Type:                "ORGANIZATION",
		TargetResource:      "owner",
	}

	cases := []struct {
		name              string
		initializeErr     error
		sendErrors        map[int]error
		missingMessageIDs map[int]bool
		wantErr           bool
		wantSendCount     int
		wantFailedRepo    string
		wantRefreshCalled bool
		wantErrNotContain string
	}{
		{
			name:              "OK initializes all repositories before sending",
			wantSendCount:     2,
			wantRefreshCalled: true,
		},
		{
			name:              "OK missing message ID is treated as sent",
			missingMessageIDs: map[int]bool{0: true},
			wantSendCount:     2,
			wantRefreshCalled: true,
		},
		{
			name:              "NG initialization failure does not send",
			initializeErr:     errors.New("DB error"),
			wantErr:           true,
			wantErrNotContain: "DB error",
		},
		{
			name:              "OK partial send failure marks repository error without retrying successful sends",
			sendErrors:        map[int]error{0: errors.New("SQS error")},
			wantSendCount:     2,
			wantFailedRepo:    "owner/repo-1",
			wantRefreshCalled: true,
			wantErrNotContain: "SQS error",
		},
		{
			name:              "NG all sends fail",
			sendErrors:        map[int]error{0: errors.New("first SQS error"), 1: errors.New("second SQS error")},
			wantErr:           true,
			wantSendCount:     2,
			wantFailedRepo:    "owner/repo-1",
			wantRefreshCalled: true,
			wantErrNotContain: "owner/repo-1",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mockDB := mocks.NewCodeRepoInterface(t)
			mockDB.On("TryStartCodeScan", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(true, nil).Maybe()
			initialized := false
			queue := &sequencedCodeQueue{sendErrors: c.sendErrors, missingMessageIDs: c.missingMessageIDs, initialized: &initialized}
			svc := CodeService{
				repository:           mockDB,
				sqs:                  queue,
				logger:               logging.NewLogger(),
				githubClient:         newFakeGithubClient(repositories, nil),
				codeCodeScanQueueURL: "codescan",
			}

			mockDB.On("GetCodeScanSetting", mock.Anything, uint32(1), uint32(1)).Return(setting, nil).Twice()
			mockDB.On("GetGitHubSetting", mock.Anything, uint32(1), uint32(1)).Return(githubSetting, nil).Once()
			mockDB.On(
				"InitializeCodeScanRepositories",
				mock.Anything,
				uint32(1),
				uint32(1),
				[]string{"owner/repo-1", "owner/repo-2"},
				mock.AnythingOfType("time.Time"),
			).Run(func(_ mock.Arguments) {
				if c.initializeErr == nil {
					initialized = true
				}
			}).Return(c.initializeErr).Once()

			if c.wantFailedRepo != "" {
				mockDB.On("UpsertCodeScanRepository", mock.Anything, uint32(1), mock.MatchedBy(func(data *code.CodeScanRepositoryForUpsert) bool {
					return data.Status == code.Status_ERROR
				})).Return(&model.CodeCodeScanRepository{}, nil)
			}
			if c.wantRefreshCalled {
				mockDB.On("RefreshCodeScanSettingStatus", mock.Anything, uint32(1), uint32(1), (*time.Time)(nil)).Return(nil).Once()
			}

			_, err := svc.InvokeScanCodeScan(context.Background(), &code.InvokeScanCodeScanRequest{
				ProjectId:       1,
				GithubSettingId: 1,
			})
			if c.wantErr && err == nil {
				t.Fatal("Expected error but got nil")
			}
			if !c.wantErr && err != nil {
				t.Fatalf("Unexpected error: %+v", err)
			}
			if err != nil && c.wantErrNotContain != "" && strings.Contains(err.Error(), c.wantErrNotContain) {
				t.Fatalf("Error contains internal detail %q: %v", c.wantErrNotContain, err)
			}
			if queue.sendCount != c.wantSendCount {
				t.Fatalf("Unexpected send count: want=%d, got=%d", c.wantSendCount, queue.sendCount)
			}
		})
	}
}

func TestInvokeScanCodeScanRejectsEmptyRepositoryFullName(t *testing.T) {
	mockDB := mocks.NewCodeRepoInterface(t)
	mockDB.On("TryStartCodeScan", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(true, nil).Maybe()
	setting := &model.CodeCodeScanSetting{
		CodeGitHubSettingID: 1,
		CodeDataSourceID:    1,
		ProjectID:           1,
		ScanPublic:          true,
	}
	githubSetting := &model.CodeGitHubSetting{
		CodeGitHubSettingID: 1,
		ProjectID:           1,
		Type:                "ORGANIZATION",
		TargetResource:      "owner",
	}
	mockDB.On("GetCodeScanSetting", mock.Anything, uint32(1), uint32(1)).Return(setting, nil).Twice()
	mockDB.On("GetGitHubSetting", mock.Anything, uint32(1), uint32(1)).Return(githubSetting, nil).Once()

	svc := CodeService{
		repository: mockDB,
		sqs:        &sequencedCodeQueue{},
		logger:     logging.NewLogger(),
		githubClient: newFakeGithubClient([]*ghub.Repository{
			{Name: ghub.String("repo"), Visibility: ghub.String("public")},
		}, nil),
	}

	_, err := svc.InvokeScanCodeScan(context.Background(), &code.InvokeScanCodeScanRequest{
		ProjectId:       1,
		GithubSettingId: 1,
	})
	if err == nil {
		t.Fatal("Expected error but got nil")
	}
}

type sequencedCodeQueue struct {
	sendCount         int
	sendErrors        map[int]error
	missingMessageIDs map[int]bool
	initialized       *bool
}

func (q *sequencedCodeQueue) Send(_ context.Context, _ string, _ interface{}) (*sqs.SendMessageOutput, error) {
	index := q.sendCount
	q.sendCount++
	if q.initialized != nil && !*q.initialized {
		return nil, errors.New("repository statuses were not initialized before sending")
	}
	if err := q.sendErrors[index]; err != nil {
		return nil, err
	}
	if q.missingMessageIDs[index] {
		return &sqs.SendMessageOutput{}, nil
	}
	messageID := fmt.Sprintf("message-%d", index)
	return &sqs.SendMessageOutput{MessageId: &messageID}, nil
}

type FakeCodeQueue struct {
	resp *sqs.SendMessageOutput
	err  error
}

func newFakeCodeQueue(msg string, err error) *FakeCodeQueue {
	return &FakeCodeQueue{
		resp: &sqs.SendMessageOutput{MessageId: &msg},
		err:  err,
	}
}

func (c *FakeCodeQueue) Send(ctx context.Context, url string, msg interface{}) (*sqs.SendMessageOutput, error) {
	return c.resp, c.err
}

type FakeGithubClient struct {
	repos              []*ghub.Repository
	err                error
	supportsGitHubApp  bool
	verifiedUser       string
	installationID     uint64
	installationStatus *code.GitHubAppInstallationStatus
	gotConfig          *code.GitHubSetting
	gotRepoName        string
}

func newFakeGithubClient(repos []*ghub.Repository, err error) *FakeGithubClient {
	return &FakeGithubClient{
		repos: repos,
		err:   err,
	}
}

func (g *FakeGithubClient) ListRepository(ctx context.Context, config *code.GitHubSetting, repoName string) ([]*ghub.Repository, error) {
	g.gotConfig = config
	g.gotRepoName = repoName
	return g.repos, g.err
}

func (g *FakeGithubClient) Clone(ctx context.Context, token string, cloneURL string, dstDir string) error {
	return g.err
}

func (g *FakeGithubClient) SupportsGitHubApp() bool {
	return g.supportsGitHubApp
}

func (g *FakeGithubClient) ResolveInstallationToken(ctx context.Context, config *code.GitHubSetting, repoName string) (string, error) {
	return "", g.err
}

func (g *FakeGithubClient) VerifyInstallation(ctx context.Context, config *code.GitHubSetting) (uint64, error) {
	if g.err != nil {
		return 0, g.err
	}
	if g.installationID != 0 {
		return g.installationID, nil
	}
	return config.GetInstallationId(), nil
}

func (g *FakeGithubClient) GetGitHubAppInstallationStatus(ctx context.Context, config *code.GitHubSetting) (*code.GitHubAppInstallationStatus, error) {
	g.gotConfig = config
	config.InstallationId = g.installationID
	return g.installationStatus, g.err
}

func (g *FakeGithubClient) VerifyUserToServer(ctx context.Context, config *code.GitHubSetting, oauthCode string) (string, error) {
	g.gotConfig = config
	return g.verifiedUser, g.err
}

func TestBuildCodeQueueMessage(t *testing.T) {
	repo := &ghub.Repository{
		ID:            ghub.Int64(12345),
		Name:          ghub.String("repo"),
		FullName:      ghub.String("owner/repo"),
		CloneURL:      ghub.String("https://github.com/owner/repo.git"),
		DefaultBranch: ghub.String("main"),
		Visibility:    ghub.String("private"),
		Archived:      ghub.Bool(false),
		Fork:          ghub.Bool(false),
		Disabled:      ghub.Bool(false),
		Size:          ghub.Int(123),
		HTMLURL:       ghub.String("https://github.com/owner/repo"),
		CreatedAt:     &ghub.Timestamp{Time: time.Unix(1700000000, 0)},
		PushedAt:      &ghub.Timestamp{Time: time.Unix(1700003600, 0)},
	}

	msg, err := buildCodeQueueMessage(10, 20, true, false, repo)
	if err != nil {
		t.Fatalf("unexpected error: %+v", err)
	}
	if msg.Repository == nil {
		t.Fatal("repository metadata is nil")
	}
	if msg.Repository.ID != 12345 {
		t.Fatalf("unexpected repository id: %+v", msg.Repository.ID)
	}
	if msg.Repository.DefaultBranch != "main" {
		t.Fatalf("unexpected default branch: %+v", msg.Repository.DefaultBranch)
	}
	if msg.RepositoryName != "owner/repo" {
		t.Fatalf("unexpected repository name: %+v", msg.RepositoryName)
	}
}
