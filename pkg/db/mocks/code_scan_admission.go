package mocks

import "context"

func (m *CodeRepoInterface) TryStartCodeScan(ctx context.Context, projectID, githubSettingID uint32, scanType string) (bool, error) {
	ret := m.Called(ctx, projectID, githubSettingID, scanType)
	return ret.Bool(0), ret.Error(1)
}
