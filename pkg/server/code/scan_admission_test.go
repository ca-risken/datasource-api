package code

import (
	"context"
	"github.com/ca-risken/datasource-api/pkg/db/mocks"
	"github.com/ca-risken/datasource-api/pkg/model"
	"github.com/ca-risken/datasource-api/proto/code"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"testing"
)

func TestDuplicateCodeScanRejectedBeforeExternalCalls(t *testing.T) {
	cases := []struct {
		name, get string
		setting   interface{}
		invoke    func(*CodeService) error
	}{
		{"gitleaks", "GetGitleaksSetting", &model.CodeGitleaksSetting{}, func(c *CodeService) error {
			_, e := c.InvokeScanGitleaks(context.Background(), &code.InvokeScanGitleaksRequest{ProjectId: 1, GithubSettingId: 2})
			return e
		}},
		{"dependency", "GetDependencySetting", &model.CodeDependencySetting{}, func(c *CodeService) error {
			_, e := c.InvokeScanDependency(context.Background(), &code.InvokeScanDependencyRequest{ProjectId: 1, GithubSettingId: 2})
			return e
		}},
		{"codescan", "GetCodeScanSetting", &model.CodeCodeScanSetting{}, func(c *CodeService) error {
			_, e := c.InvokeScanCodeScan(context.Background(), &code.InvokeScanCodeScanRequest{ProjectId: 1, GithubSettingId: 2})
			return e
		}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			repo := mocks.NewCodeRepoInterface(t)
			repo.On(tt.get, mock.Anything, uint32(1), uint32(2)).Return(tt.setting, nil).Once()
			repo.On("TryStartCodeScan", mock.Anything, uint32(1), uint32(2), tt.name).Return(false, nil).Once()
			c := &CodeService{repository: repo}
			require.Equal(t, codes.ResourceExhausted, status.Code(tt.invoke(c)))
			repo.AssertNotCalled(t, "GetGitHubSetting", mock.Anything, mock.Anything, mock.Anything)
		})
	}
}
