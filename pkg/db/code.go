package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ca-risken/datasource-api/pkg/model"
	"github.com/ca-risken/datasource-api/proto/code"
	"github.com/vikyd/zero"
	"gorm.io/gorm"
)

type CodeRepoInterface interface {
	TryStartCodeScan(ctx context.Context, projectID, githubSettingID uint32, scanType string) (bool, error)
	// code_data_source
	ListCodeDataSource(ctx context.Context, codeDataSourceID uint32, name string) (*[]model.CodeDataSource, error)

	// code_github_setting
	ListGitHubSetting(ctx context.Context, projectID, githubSettingID uint32) (*[]model.CodeGitHubSetting, error)
	GetGitHubSetting(ctx context.Context, projectID, GitHubSettingID uint32) (*model.CodeGitHubSetting, error)
	GetGitHubSettingByID(ctx context.Context, githubSettingID uint32) (*model.CodeGitHubSetting, error)
	CreateGitHubSetting(ctx context.Context, data *code.GitHubSettingForUpsert) (*model.CodeGitHubSetting, error)
	UpdateGitHubSetting(ctx context.Context, data *code.GitHubSettingForUpsert) (*model.CodeGitHubSetting, error)
	UpdateGitHubAppVerification(ctx context.Context, projectID, githubSettingID uint32, verificationStatus, verifiedGitHubUser string, verifiedAt time.Time) (*model.CodeGitHubSetting, error)
	UpdateGitHubAppInstallationVerification(ctx context.Context, projectID, githubSettingID uint32, installationID uint64, verificationStatus, verifiedGitHubUser string, verifiedAt time.Time) (*model.CodeGitHubSetting, error)
	CompleteGitHubAppVerification(ctx context.Context, projectID, githubSettingID uint32, installationID uint64, repositories []*code.GitHubAppSettingRepositoryForUpsert, verifiedGitHubUser string, verifiedAt time.Time) (*model.CodeGitHubSetting, *[]model.GitHubAppSettingRepository, error)
	ListGitHubAppSettingRepository(ctx context.Context, projectID, githubSettingID uint32) (*[]model.GitHubAppSettingRepository, error)
	ListGitHubAppSettingRepositoryImmediately(ctx context.Context, projectID, githubSettingID uint32) (*[]model.GitHubAppSettingRepository, error)
	DeleteGitHubAppSettingRepository(ctx context.Context, githubSettingID uint32) error
	DeleteGitHubSetting(ctx context.Context, projectID uint32, GitHubSettingID uint32) error

	// code_gitleaks_setting
	ListGitleaksSetting(ctx context.Context, projectID uint32) (*[]model.CodeGitleaksSetting, error)
	GetGitleaksSetting(ctx context.Context, projectID, githubSettingID uint32) (*model.CodeGitleaksSetting, error)
	UpsertGitleaksSetting(ctx context.Context, data *code.GitleaksSettingForUpsert) (*model.CodeGitleaksSetting, error)
	DeleteGitleaksSetting(ctx context.Context, projectID uint32, GitHubSettingID uint32) error

	// code_gitleaks_cache
	ListGitleaksCache(ctx context.Context, projectID, githubSettingID uint32) (*[]model.CodeGitleaksCache, error)
	GetGitleaksCache(ctx context.Context, projectID, githubSettingID uint32, repositoryFullName string, immediately bool) (*model.CodeGitleaksCache, error)
	UpsertGitleaksCache(ctx context.Context, projectID uint32, data *code.GitleaksCacheForUpsert) (*model.CodeGitleaksCache, error)
	DeleteGitleaksCache(ctx context.Context, githubSettingID uint32) error

	// code_gitleaks_repository
	ListGitleaksRepository(ctx context.Context, projectID, githubSettingID uint32) (*[]model.CodeGitleaksRepository, error)
	GetGitleaksRepository(ctx context.Context, projectID, githubSettingID uint32, repositoryFullName string, immediately bool) (*model.CodeGitleaksRepository, error)
	InitializeGitleaksRepositories(ctx context.Context, projectID, githubSettingID uint32, repositoryFullNames []string, scanAt time.Time) error
	UpsertGitleaksRepository(ctx context.Context, projectID uint32, data *code.GitleaksRepositoryForUpsert) (*model.CodeGitleaksRepository, error)
	RefreshGitleaksSettingStatus(ctx context.Context, projectID, githubSettingID uint32, scanAt *time.Time) error
	DeleteGitleaksRepository(ctx context.Context, projectID uint32, githubSettingID uint32) error

	// code_dependency_setting
	ListDependencySetting(ctx context.Context, projectID uint32) (*[]model.CodeDependencySetting, error)
	GetDependencySetting(ctx context.Context, projectID, githubSettingID uint32) (*model.CodeDependencySetting, error)
	UpsertDependencySetting(ctx context.Context, data *code.DependencySettingForUpsert) (*model.CodeDependencySetting, error)
	DeleteDependencySetting(ctx context.Context, projectID uint32, GitHubSettingID uint32) error

	// code_dependency_repository
	ListDependencyRepository(ctx context.Context, projectID, githubSettingID uint32) (*[]model.CodeDependencyRepository, error)
	GetDependencyRepository(ctx context.Context, projectID, githubSettingID uint32, repositoryFullName string, immediately bool) (*model.CodeDependencyRepository, error)
	InitializeDependencyRepositories(ctx context.Context, projectID, githubSettingID uint32, repositoryFullNames []string, scanAt time.Time) error
	UpsertDependencyRepository(ctx context.Context, projectID uint32, data *code.DependencyRepositoryForUpsert) (*model.CodeDependencyRepository, error)
	RefreshDependencySettingStatus(ctx context.Context, projectID, githubSettingID uint32, scanAt *time.Time) error
	DeleteDependencyRepository(ctx context.Context, projectID uint32, githubSettingID uint32) error

	// code_code_scan_setting
	ListCodeScanSetting(ctx context.Context, projectID uint32) (*[]model.CodeCodeScanSetting, error)
	GetCodeScanSetting(ctx context.Context, projectID, githubSettingID uint32) (*model.CodeCodeScanSetting, error)
	UpsertCodeScanSetting(ctx context.Context, data *code.CodeScanSettingForUpsert) (*model.CodeCodeScanSetting, error)
	DeleteCodeScanSetting(ctx context.Context, projectID uint32, GitHubSettingID uint32) error

	// code_codescan_repository
	ListCodeScanRepository(ctx context.Context, projectID, githubSettingID uint32) (*[]model.CodeCodeScanRepository, error)
	GetCodeScanRepository(ctx context.Context, projectID, githubSettingID uint32, repositoryFullName string, immediately bool) (*model.CodeCodeScanRepository, error)
	InitializeCodeScanRepositories(ctx context.Context, projectID, githubSettingID uint32, repositoryFullNames []string, scanAt time.Time) error
	UpsertCodeScanRepository(ctx context.Context, projectID uint32, data *code.CodeScanRepositoryForUpsert) (*model.CodeCodeScanRepository, error)
	RefreshCodeScanSettingStatus(ctx context.Context, projectID, githubSettingID uint32, scanAt *time.Time) error
	DeleteCodeScanRepository(ctx context.Context, projectID uint32, githubSettingID uint32) error
	// scan error
	ListCodeGitHubScanErrorForNotify(ctx context.Context) ([]*GitHubScanError, error)
	UpdateCodeGitleaksErrorNotifiedAt(ctx context.Context, errNotifiedAt interface{}, codeGithubSettingID, projectID uint32) error
	UpdateCodeDependencyErrorNotifiedAt(ctx context.Context, errNotifiedAt interface{}, codeGithubSettingID, projectID uint32) error
	UpdateCodeCodeScanErrorNotifiedAt(ctx context.Context, errNotifiedAt interface{}, codeGithubSettingID, projectID uint32) error
}

var _ CodeRepoInterface = (*Client)(nil) // verify interface compliance

func (c *Client) ListCodeDataSource(ctx context.Context, codeDataSourceID uint32, name string) (*[]model.CodeDataSource, error) {
	query := `select * from code_data_source where 1=1`
	var params []interface{}
	if !zero.IsZeroVal(codeDataSourceID) {
		query += " and code_data_source_id = ?"
		params = append(params, codeDataSourceID)
	}
	if !zero.IsZeroVal(name) {
		query += " and name = ?"
		params = append(params, name)
	}
	data := []model.CodeDataSource{}
	if err := c.SlaveDB.WithContext(ctx).Raw(query, params...).Scan(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil
}

func (c *Client) ListGitHubSetting(ctx context.Context, projectID, githubSettingID uint32) (*[]model.CodeGitHubSetting, error) {
	query := `select * from code_github_setting where 1=1`
	var params []interface{}
	if !zero.IsZeroVal(projectID) {
		query += " and project_id = ?"
		params = append(params, projectID)
	}
	if !zero.IsZeroVal(githubSettingID) {
		query += " and code_github_setting_id = ?"
		params = append(params, githubSettingID)
	}
	data := []model.CodeGitHubSetting{}
	if err := c.SlaveDB.WithContext(ctx).Raw(query, params...).Scan(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil
}

func (c *Client) GetGitHubSetting(ctx context.Context, projectID uint32, githubSettingID uint32) (*model.CodeGitHubSetting, error) {
	var data model.CodeGitHubSetting
	if err := c.SlaveDB.WithContext(ctx).Where("project_id = ? AND code_github_setting_id = ?", projectID, githubSettingID).First(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil
}

func (c *Client) GetGitHubSettingByID(ctx context.Context, githubSettingID uint32) (*model.CodeGitHubSetting, error) {
	var data model.CodeGitHubSetting
	if err := c.MasterDB.WithContext(ctx).Where("code_github_setting_id = ?", githubSettingID).First(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil
}

func (c *Client) CreateGitHubSetting(ctx context.Context, data *code.GitHubSettingForUpsert) (*model.CodeGitHubSetting, error) {
	if data.AuthMode == code.GitHubAuthModeGitHubApp {
		return c.CreateGitHubAppSetting(ctx, data)
	}
	if data.AuthMode == code.GitHubAuthModePersonalAccessToken {
		return c.CreateGitHubPATSetting(ctx, data)
	}
	if data.PersonalAccessToken != "" {
		return c.CreateGitHubSettingWithToken(ctx, data)
	}
	return c.CreateGitHubSettingWithoutToken(ctx, data)
}

const updateGitHubWithToken = `
UPDATE code_github_setting
SET
  name = ?,
  type = ?,
  base_url = ?,
  target_resource = ?,
  github_user = ?,
  personal_access_token = COALESCE(?, personal_access_token),
  auth_mode = ?
WHERE project_id = ?
  AND code_github_setting_id = ?
`

const updateGitHubAppAuth = `
UPDATE code_github_setting
SET
  name = ?,
  type = ?,
  base_url = ?,
  target_resource = ?,
  github_user = ?,
  personal_access_token = NULL,
  installation_id = ?,
  auth_mode = ?
WHERE project_id = ?
  AND code_github_setting_id = ?
`

const updateGitHubSettingWithoutToken = `
UPDATE code_github_setting
SET
  name = ?,
  type = ?,
  base_url = ?,
  target_resource = ?,
  github_user = ?
WHERE project_id = ?
  AND code_github_setting_id = ?
`

func (c *Client) UpdateGitHubSetting(ctx context.Context, data *code.GitHubSettingForUpsert) (*model.CodeGitHubSetting, error) {
	var updated *model.CodeGitHubSetting
	err := c.MasterDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var saved model.CodeGitHubSetting
		if err := tx.Raw("SELECT * FROM code_github_setting WHERE project_id = ? AND code_github_setting_id = ? FOR UPDATE", data.ProjectId, data.GithubSettingId).First(&saved).Error; err != nil {
			return err
		}
		if saved.PersonalAccessToken != "" && data.PersonalAccessToken == "" && data.AuthMode != code.GitHubAuthModeGitHubApp && saved.BaseURL != data.BaseUrl {
			return errors.New("changing the GitHub API destination requires a new PAT")
		}
		scoped := *c
		scoped.MasterDB = tx
		var err error
		updated, err = scoped.updateGitHubSetting(ctx, data)
		return err
	})
	return updated, err
}

func (c *Client) updateGitHubSetting(ctx context.Context, data *code.GitHubSettingForUpsert) (*model.CodeGitHubSetting, error) {
	if data.AuthMode == code.GitHubAuthModeGitHubApp {
		return c.updateGitHubAppSetting(ctx, data)
	}
	if data.AuthMode == code.GitHubAuthModePersonalAccessToken || data.PersonalAccessToken != "" {
		return c.updateGitHubSettingWithToken(ctx, data)
	}
	return c.updateGitHubSettingWithoutToken(ctx, data)
}

func (c *Client) updateGitHubAppSetting(ctx context.Context, data *code.GitHubSettingForUpsert) (*model.CodeGitHubSetting, error) {
	args := []interface{}{
		data.Name,
		data.Type.String(),
		data.BaseUrl,
		data.TargetResource,
		convertZeroValueToNull(data.GithubUser),
		convertZeroValueToNull(data.InstallationId),
		data.AuthMode,
		data.ProjectId,
		data.GithubSettingId,
	}
	return c.executeGitHubSettingUpdate(ctx, data, updateGitHubAppAuth, args...)
}

func (c *Client) updateGitHubSettingWithToken(ctx context.Context, data *code.GitHubSettingForUpsert) (*model.CodeGitHubSetting, error) {
	args := []interface{}{
		data.Name,
		data.Type.String(),
		data.BaseUrl,
		data.TargetResource,
		convertZeroValueToNull(data.GithubUser),
		convertZeroValueToNull(data.PersonalAccessToken),
		data.AuthMode,
		data.ProjectId,
		data.GithubSettingId,
	}
	return c.executeGitHubSettingUpdate(ctx, data, updateGitHubWithToken, args...)
}

func (c *Client) updateGitHubSettingWithoutToken(ctx context.Context, data *code.GitHubSettingForUpsert) (*model.CodeGitHubSetting, error) {
	args := []interface{}{
		data.Name,
		data.Type.String(),
		data.BaseUrl,
		data.TargetResource,
		convertZeroValueToNull(data.GithubUser),
		data.ProjectId,
		data.GithubSettingId,
	}
	return c.executeGitHubSettingUpdate(ctx, data, updateGitHubSettingWithoutToken, args...)
}

func (c *Client) executeGitHubSettingUpdate(ctx context.Context, data *code.GitHubSettingForUpsert, query string, args ...interface{}) (*model.CodeGitHubSetting, error) {
	result := c.MasterDB.WithContext(ctx).Exec(query, args...)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected > 1 {
		return nil, fmt.Errorf("github setting update affected %d rows: project_id=%d, github_setting_id=%d", result.RowsAffected, data.ProjectId, data.GithubSettingId)
	}
	updated, err := c.GetGitHubSettingByID(ctx, data.GithubSettingId)
	if err != nil {
		return nil, err
	}
	if updated.ProjectID != data.ProjectId {
		return nil, fmt.Errorf("github setting does not belong to project: project_id=%d, github_setting_id=%d", data.ProjectId, data.GithubSettingId)
	}
	return updated, nil
}

const createGitHubWithToken = `
INSERT INTO code_github_setting (
  code_github_setting_id,
  name,
  project_id,
  type,
  base_url,
  target_resource,
  github_user,
  personal_access_token
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
`

func (c *Client) CreateGitHubSettingWithToken(ctx context.Context, data *code.GitHubSettingForUpsert) (*model.CodeGitHubSetting, error) {
	if err := c.MasterDB.WithContext(ctx).Exec(createGitHubWithToken,
		data.GithubSettingId,
		convertZeroValueToNull(data.Name),
		data.ProjectId,
		data.Type.String(),
		data.BaseUrl,
		data.TargetResource,
		convertZeroValueToNull(data.GithubUser),
		convertZeroValueToNull(data.PersonalAccessToken)).Error; err != nil {
		return nil, err
	}
	return c.GetGitHubSettingByUniqueIndex(ctx, data.ProjectId, data.Name)
}

const createGitHubAppAuth = `
INSERT INTO code_github_setting (
  code_github_setting_id,
  name,
  project_id,
  type,
  base_url,
  target_resource,
  github_user,
  personal_access_token,
  installation_id,
  auth_mode
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
`

func (c *Client) CreateGitHubAppSetting(ctx context.Context, data *code.GitHubSettingForUpsert) (*model.CodeGitHubSetting, error) {
	if err := c.MasterDB.WithContext(ctx).Exec(createGitHubAppAuth,
		data.GithubSettingId,
		convertZeroValueToNull(data.Name),
		data.ProjectId,
		data.Type.String(),
		data.BaseUrl,
		data.TargetResource,
		convertZeroValueToNull(data.GithubUser),
		nil,
		convertZeroValueToNull(data.InstallationId),
		data.AuthMode).Error; err != nil {
		return nil, err
	}
	return c.GetGitHubSettingByUniqueIndex(ctx, data.ProjectId, data.Name)
}

const createGitHubSettingWithoutToken = `
INSERT INTO code_github_setting (
  code_github_setting_id,
  name,
  project_id,
  type,
  base_url,
  target_resource,
  github_user
)
VALUES (?, ?, ?, ?, ?, ?, ?)
`

func (c *Client) CreateGitHubSettingWithoutToken(ctx context.Context, data *code.GitHubSettingForUpsert) (*model.CodeGitHubSetting, error) {
	if err := c.MasterDB.WithContext(ctx).Exec(createGitHubSettingWithoutToken,
		data.GithubSettingId,
		convertZeroValueToNull(data.Name),
		data.ProjectId,
		data.Type.String(),
		data.BaseUrl,
		data.TargetResource,
		convertZeroValueToNull(data.GithubUser)).Error; err != nil {
		return nil, err
	}
	return c.GetGitHubSettingByUniqueIndex(ctx, data.ProjectId, data.Name)
}

const createGitHubPATAuth = `
INSERT INTO code_github_setting (
  code_github_setting_id,
  name,
  project_id,
  type,
  base_url,
  target_resource,
  github_user,
  personal_access_token,
  installation_id,
  auth_mode
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
`

func (c *Client) CreateGitHubPATSetting(ctx context.Context, data *code.GitHubSettingForUpsert) (*model.CodeGitHubSetting, error) {
	if err := c.MasterDB.WithContext(ctx).Exec(createGitHubPATAuth,
		data.GithubSettingId,
		convertZeroValueToNull(data.Name),
		data.ProjectId,
		data.Type.String(),
		data.BaseUrl,
		data.TargetResource,
		convertZeroValueToNull(data.GithubUser),
		convertZeroValueToNull(data.PersonalAccessToken),
		nil,
		data.AuthMode).Error; err != nil {
		return nil, err
	}
	return c.GetGitHubSettingByUniqueIndex(ctx, data.ProjectId, data.Name)
}

const updateGitHubAppVerification = `
UPDATE code_github_setting
SET
	verification_status = ?,
	verified_github_user = CASE WHEN ? = ? THEN ? ELSE verified_github_user END,
	verified_at = ?
WHERE project_id = ?
	AND code_github_setting_id = ?
	AND auth_mode = ?
`

const updateGitHubAppInstallationVerification = `
UPDATE code_github_setting
SET
	installation_id = ?,
	verification_status = ?,
	verified_github_user = CASE WHEN ? = ? THEN ? ELSE verified_github_user END,
	verified_at = ?
WHERE project_id = ?
	AND code_github_setting_id = ?
	AND auth_mode = ?
`

const deleteGitHubAppSettingRepository = `
DELETE FROM ghapp_setting_repository
WHERE code_github_setting_id = ?
`

const insertGitHubAppSettingRepository = `
INSERT INTO ghapp_setting_repository (
  code_github_setting_id,
  github_repository_id,
  github_repository_full_name
)
VALUES (?, ?, ?)
`

const selectListGitHubAppSettingRepository = `
select
  repo.*
from
  ghapp_setting_repository repo
  inner join code_github_setting github using(code_github_setting_id)
where
  github.project_id = ?
`

func (c *Client) UpdateGitHubAppVerification(ctx context.Context, projectID, githubSettingID uint32, verificationStatus, verifiedGitHubUser string, verifiedAt time.Time) (*model.CodeGitHubSetting, error) {
	result := c.MasterDB.WithContext(ctx).Exec(updateGitHubAppVerification,
		verificationStatus,
		verificationStatus,
		code.GitHubVerificationStatusSuccess,
		convertZeroValueToNull(verifiedGitHubUser),
		verifiedAt,
		projectID,
		githubSettingID,
		code.GitHubAuthModeGitHubApp)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, fmt.Errorf("github app verification was not updated: project_id=%d, github_setting_id=%d", projectID, githubSettingID)
	}
	return c.GetGitHubSetting(ctx, projectID, githubSettingID)
}

func (c *Client) CompleteGitHubAppVerification(ctx context.Context, projectID, githubSettingID uint32, installationID uint64, repositories []*code.GitHubAppSettingRepositoryForUpsert, verifiedGitHubUser string, verifiedAt time.Time) (*model.CodeGitHubSetting, *[]model.GitHubAppSettingRepository, error) {
	if installationID == 0 {
		return nil, nil, errors.New("installation_id is required")
	}
	for _, repo := range repositories {
		if repo == nil {
			return nil, nil, errors.New("github app setting repository is required")
		}
		if repo.GithubSettingId != githubSettingID {
			return nil, nil, fmt.Errorf("github setting id does not match: github_setting_id=%d, repository_github_setting_id=%d", githubSettingID, repo.GithubSettingId)
		}
		if err := repo.Validate(); err != nil {
			return nil, nil, err
		}
	}

	var gitHubSetting model.CodeGitHubSetting
	var gitHubAppRepositories []model.GitHubAppSettingRepository
	err := c.MasterDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Exec(updateGitHubAppInstallationVerification,
			installationID,
			code.GitHubVerificationStatusPendingUserVerification,
			code.GitHubVerificationStatusPendingUserVerification,
			code.GitHubVerificationStatusSuccess,
			convertZeroValueToNull(verifiedGitHubUser),
			verifiedAt,
			projectID,
			githubSettingID,
			code.GitHubAuthModeGitHubApp)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("github app installation verification was not updated: project_id=%d, github_setting_id=%d", projectID, githubSettingID)
		}
		if err := tx.Exec(deleteGitHubAppSettingRepository, githubSettingID).Error; err != nil {
			return err
		}
		for _, repo := range repositories {
			if err := tx.Exec(insertGitHubAppSettingRepository,
				repo.GithubSettingId,
				repo.GithubRepositoryId,
				repo.GithubRepositoryFullName).Error; err != nil {
				return err
			}
		}
		if err := tx.Where("project_id = ? AND code_github_setting_id = ?", projectID, githubSettingID).First(&gitHubSetting).Error; err != nil {
			return err
		}
		query := selectListGitHubAppSettingRepository + " and repo.code_github_setting_id = ?"
		if err := tx.Raw(query, projectID, githubSettingID).Scan(&gitHubAppRepositories).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return &gitHubSetting, &gitHubAppRepositories, nil
}

func (c *Client) ListGitHubAppSettingRepository(ctx context.Context, projectID, githubSettingID uint32) (*[]model.GitHubAppSettingRepository, error) {
	return c.listGitHubAppSettingRepository(ctx, projectID, githubSettingID, c.SlaveDB)
}

func (c *Client) ListGitHubAppSettingRepositoryImmediately(ctx context.Context, projectID, githubSettingID uint32) (*[]model.GitHubAppSettingRepository, error) {
	return c.listGitHubAppSettingRepository(ctx, projectID, githubSettingID, c.MasterDB)
}

func (c *Client) listGitHubAppSettingRepository(ctx context.Context, projectID, githubSettingID uint32, db *gorm.DB) (*[]model.GitHubAppSettingRepository, error) {
	query := selectListGitHubAppSettingRepository
	params := []any{projectID}
	if githubSettingID != 0 {
		query += " and repo.code_github_setting_id = ?"
		params = append(params, githubSettingID)
	}
	data := []model.GitHubAppSettingRepository{}
	if err := db.WithContext(ctx).Raw(query, params...).Scan(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil
}

func (c *Client) DeleteGitHubAppSettingRepository(ctx context.Context, githubSettingID uint32) error {
	if err := c.MasterDB.WithContext(ctx).Where("code_github_setting_id = ?", githubSettingID).Delete(&model.GitHubAppSettingRepository{}).Error; err != nil {
		return err
	}
	return nil
}

func (c *Client) UpdateGitHubAppInstallationVerification(ctx context.Context, projectID, githubSettingID uint32, installationID uint64, verificationStatus, verifiedGitHubUser string, verifiedAt time.Time) (*model.CodeGitHubSetting, error) {
	if installationID == 0 {
		return nil, errors.New("installation_id is required")
	}
	result := c.MasterDB.WithContext(ctx).Exec(updateGitHubAppInstallationVerification,
		installationID,
		verificationStatus,
		verificationStatus,
		code.GitHubVerificationStatusSuccess,
		convertZeroValueToNull(verifiedGitHubUser),
		verifiedAt,
		projectID,
		githubSettingID,
		code.GitHubAuthModeGitHubApp)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, fmt.Errorf("github app installation verification was not updated: project_id=%d, github_setting_id=%d", projectID, githubSettingID)
	}
	return c.GetGitHubSetting(ctx, projectID, githubSettingID)
}

func (c *Client) DeleteGitHubSetting(ctx context.Context, projectID uint32, githubSettingID uint32) error {
	if err := c.MasterDB.WithContext(ctx).Where("project_id = ? AND code_github_setting_id = ?", projectID, githubSettingID).Delete(&model.CodeGitHubSetting{}).Error; err != nil {
		return err
	}
	return nil
}

func (c *Client) ListGitleaksSetting(ctx context.Context, projectID uint32) (*[]model.CodeGitleaksSetting, error) {
	query := `select * from code_gitleaks_setting`
	var params []interface{}
	if projectID != 0 {
		query += " where project_id = ?"
		params = append(params, projectID)
	}
	data := []model.CodeGitleaksSetting{}
	if err := c.SlaveDB.WithContext(ctx).Raw(query, params...).Scan(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil
}

func (c *Client) GetGitleaksSetting(ctx context.Context, projectID uint32, githubSettingID uint32) (*model.CodeGitleaksSetting, error) {
	var data model.CodeGitleaksSetting
	if err := c.MasterDB.WithContext(ctx).Where("project_id = ? AND code_github_setting_id = ?", projectID, githubSettingID).First(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil
}

const upsertGitleaksWithToken = `
INSERT INTO code_gitleaks_setting (
  code_github_setting_id,
  code_data_source_id,
  project_id,
  repository_pattern,
  scan_public,
  scan_internal,
  scan_private,
  ai_scan,
  status,
  status_detail,
  scan_at
)
VALUES (?, ?, ?, ?, ?, ?, ?, COALESCE(?, FALSE), ?, ?, ?)
ON DUPLICATE KEY UPDATE
	code_data_source_id=VALUES(code_data_source_id),
	project_id=VALUES(project_id),
	repository_pattern=VALUES(repository_pattern),
	scan_public=VALUES(scan_public),
	scan_internal=VALUES(scan_internal),
	scan_private=VALUES(scan_private),
	ai_scan=COALESCE(?, ai_scan),
	status=VALUES(status),
	status_detail=VALUES(status_detail),
	scan_at=VALUES(scan_at)
`

func (c *Client) UpsertGitleaksSetting(ctx context.Context, data *code.GitleaksSettingForUpsert) (*model.CodeGitleaksSetting, error) {
	// Scheduled invocations call this only to record a preparation failure.
	if scheduled, _ := ctx.Value(scheduledCodeScanKey{}).(bool); scheduled && data.Status == code.Status_ERROR {
		if err := c.recordScheduledCodeScanFailure(ctx, "code_gitleaks_setting", data.ProjectId, data.GithubSettingId, data.ScanAt, data.StatusDetail); err != nil {
			return nil, err
		}
		return c.GetGitleaksSetting(ctx, data.ProjectId, data.GithubSettingId)
	}
	if err := c.MasterDB.WithContext(ctx).Exec(upsertGitleaksWithToken,
		data.GithubSettingId,
		data.CodeDataSourceId,
		data.ProjectId,
		convertZeroValueToNull(data.RepositoryPattern),
		fmt.Sprintf("%t", data.ScanPublic),
		fmt.Sprintf("%t", data.ScanInternal),
		fmt.Sprintf("%t", data.ScanPrivate),
		data.AiScan,
		data.Status.String(),
		convertZeroValueToNull(data.StatusDetail),
		time.Unix(data.ScanAt, 0),
		data.AiScan).Error; err != nil {
		return nil, err
	}
	return c.GetGitleaksSetting(ctx, data.ProjectId, data.GithubSettingId)
}

func (c *Client) DeleteGitleaksSetting(ctx context.Context, projectID uint32, githubSettingID uint32) error {
	if err := c.MasterDB.WithContext(ctx).Where("project_id = ? AND code_github_setting_id = ?", projectID, githubSettingID).Delete(&model.CodeGitleaksSetting{}).Error; err != nil {
		return err
	}
	return nil
}

const selectListGitleaksCache = `
select
  cache.*
from 
  code_gitleaks_cache cache
  inner join code_github_setting github using(code_github_setting_id)
where 
  github.project_id = ?
  and cache.code_github_setting_id = ?
`

func (c *Client) ListGitleaksCache(ctx context.Context, projectID, githubSettingID uint32) (*[]model.CodeGitleaksCache, error) {
	var data []model.CodeGitleaksCache
	if err := c.SlaveDB.WithContext(ctx).Raw(selectListGitleaksCache, projectID, githubSettingID).First(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil
}

const selectGetGitleaksCache = `
select
  cache.*
from 
  code_gitleaks_cache cache
  inner join code_github_setting github using(code_github_setting_id)
where 
  github.project_id = ?
  and cache.code_github_setting_id = ? 
  and cache.repository_full_name = ?
`

func (c *Client) GetGitleaksCache(ctx context.Context, projectID, githubSettingID uint32, repositoryFullName string, immediately bool) (*model.CodeGitleaksCache, error) {
	db := c.SlaveDB
	if immediately {
		db = c.MasterDB
	}
	var data model.CodeGitleaksCache
	if err := db.WithContext(ctx).Raw(selectGetGitleaksCache, projectID, githubSettingID, repositoryFullName).First(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil
}

const upsertGitleaksCache = `
INSERT INTO code_gitleaks_cache (
  code_github_setting_id,
  repository_full_name,
  scan_at
)
VALUES (?, ?, ?)
ON DUPLICATE KEY UPDATE
	scan_at=VALUES(scan_at)
`

func (c *Client) UpsertGitleaksCache(ctx context.Context, projectID uint32, data *code.GitleaksCacheForUpsert) (*model.CodeGitleaksCache, error) {
	if err := c.MasterDB.WithContext(ctx).Exec(
		upsertGitleaksCache,
		data.GithubSettingId,
		data.RepositoryFullName,
		time.Unix(data.ScanAt, 0)).Error; err != nil {
		return nil, err
	}
	return c.GetGitleaksCache(ctx, projectID, data.GithubSettingId, data.RepositoryFullName, true)
}

func (c *Client) DeleteGitleaksCache(ctx context.Context, githubSettingID uint32) error {
	if err := c.MasterDB.WithContext(ctx).
		Where("code_github_setting_id = ?", githubSettingID).
		Delete(&model.CodeGitleaksCache{}).
		Error; err != nil {
		return err
	}
	return nil
}

// code_gitleaks_repository
const selectListGitleaksRepository = `
select
  repo.*
from 
  code_gitleaks_repository repo
  inner join code_github_setting github using(code_github_setting_id)
where 
  github.project_id = ?
  and repo.code_github_setting_id = ?
`

func (c *Client) ListGitleaksRepository(ctx context.Context, projectID, githubSettingID uint32) (*[]model.CodeGitleaksRepository, error) {
	var data []model.CodeGitleaksRepository
	if err := c.SlaveDB.WithContext(ctx).Raw(selectListGitleaksRepository, projectID, githubSettingID).Scan(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil
}

const selectGetGitleaksRepository = `
select
  repo.*
from 
  code_gitleaks_repository repo
  inner join code_github_setting github using(code_github_setting_id)
where 
  github.project_id = ?
  and repo.code_github_setting_id = ? 
  and repo.repository_full_name = ?
`

func (c *Client) GetGitleaksRepository(ctx context.Context, projectID, githubSettingID uint32, repositoryFullName string, immediately bool) (*model.CodeGitleaksRepository, error) {
	db := c.SlaveDB
	if immediately {
		db = c.MasterDB
	}
	var data model.CodeGitleaksRepository
	if err := db.WithContext(ctx).Raw(selectGetGitleaksRepository, projectID, githubSettingID, repositoryFullName).First(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil
}

const upsertGitleaksRepository = `
INSERT INTO code_gitleaks_repository (
  code_github_setting_id,
  repository_full_name,
  status,
  status_detail,
  scan_at
)
SELECT
  code_github_setting_id,
  ?,
  ?,
  ?,
  ?
FROM code_github_setting
WHERE project_id = ? AND code_github_setting_id = ?
ON DUPLICATE KEY UPDATE
  status=VALUES(status),
  status_detail=VALUES(status_detail),
  scan_at=VALUES(scan_at)
`

const initializeGitleaksRepository = `
INSERT INTO code_gitleaks_repository (
  code_github_setting_id,
  repository_full_name,
  status,
  status_detail,
  scan_at
)
SELECT
  code_github_setting_id,
  ?,
  ?,
  ?,
  ?
FROM code_github_setting
WHERE project_id = ? AND code_github_setting_id = ?
ON DUPLICATE KEY UPDATE
  status=VALUES(status),
  status_detail=VALUES(status_detail),
  scan_at=VALUES(scan_at)
`

const selectGitleaksRepositoryStatusSummary = `
SELECT
  COUNT(*) AS total,
  COALESCE(SUM(CASE WHEN repo.status = 'OK' THEN 1 ELSE 0 END), 0) AS ok_count,
  COALESCE(SUM(CASE WHEN repo.status = 'IN_PROGRESS' THEN 1 ELSE 0 END), 0) AS in_progress_count,
  COALESCE(SUM(CASE WHEN repo.status = 'ERROR' THEN 1 ELSE 0 END), 0) AS error_count
FROM code_gitleaks_repository repo
INNER JOIN code_github_setting github USING(code_github_setting_id)
WHERE github.project_id = ? AND repo.code_github_setting_id = ?
`

const updateGitleaksSettingStatusByRepo = `
UPDATE code_gitleaks_setting
SET status = ?, status_detail = ?, scan_at = COALESCE(?, scan_at), updated_at = NOW()
WHERE project_id = ? AND code_github_setting_id = ?
`

type gitleaksRepoStatusSummary struct {
	Total           int64 `gorm:"column:total"`
	OkCount         int64 `gorm:"column:ok_count"`
	InProgressCount int64 `gorm:"column:in_progress_count"`
	ErrorCount      int64 `gorm:"column:error_count"`
}

func (c *Client) InitializeGitleaksRepositories(ctx context.Context, projectID, githubSettingID uint32, repositoryFullNames []string, scanAt time.Time) error {
	if len(repositoryFullNames) == 0 {
		return nil
	}

	return c.MasterDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var exists bool
		if err := tx.Raw(selectExistsGitHubSetting, projectID, githubSettingID).Scan(&exists).Error; err != nil {
			return fmt.Errorf("failed to verify github setting: %w", err)
		}
		if !exists {
			return fmt.Errorf("github setting not found: project_id=%d, github_setting_id=%d", projectID, githubSettingID)
		}

		if err := checkScheduledCodeScan(ctx, tx, "code_gitleaks_setting", projectID, githubSettingID); err != nil {
			return err
		}

		for _, repositoryFullName := range repositoryFullNames {
			if err := tx.Exec(
				initializeGitleaksRepository,
				repositoryFullName,
				code.Status_IN_PROGRESS.String(),
				codeScanStatusDetailInProgress,
				scanAt,
				projectID,
				githubSettingID,
			).Error; err != nil {
				return fmt.Errorf("failed to initialize gitleaks repository %s: %w", repositoryFullName, err)
			}
		}

		result := tx.Exec(
			updateGitleaksSettingStatusByRepo,
			code.Status_IN_PROGRESS.String(),
			codeScanStatusDetailInProgress,
			scanAt,
			projectID,
			githubSettingID,
		)
		if result.Error != nil {
			return fmt.Errorf("failed to initialize gitleaks setting status: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			c.logger.Warnf(ctx, "InitializeGitleaksRepositories: parent table status update affected 0 rows (project_id=%d, github_setting_id=%d).",
				projectID, githubSettingID)
		}
		return nil
	})
}

func (c *Client) UpsertGitleaksRepository(ctx context.Context, projectID uint32, data *code.GitleaksRepositoryForUpsert) (*model.CodeGitleaksRepository, error) {
	scanAt := time.Unix(data.ScanAt, 0)
	if data.ScanAt == 0 {
		scanAt = time.Now()
	}
	statusDetail := data.StatusDetail
	if data.Status == code.Status_IN_PROGRESS {
		statusDetail = codeScanStatusDetailInProgress
	}

	if err := c.MasterDB.WithContext(ctx).Exec(
		upsertGitleaksRepository,
		data.RepositoryFullName,
		data.Status.String(),
		convertZeroValueToNull(statusDetail),
		scanAt,
		projectID,
		data.GithubSettingId,
	).Error; err != nil {
		return nil, err
	}

	if err := c.RefreshGitleaksSettingStatus(ctx, projectID, data.GithubSettingId, &scanAt); err != nil {
		return nil, err
	}

	return c.GetGitleaksRepository(ctx, projectID, data.GithubSettingId, data.RepositoryFullName, true)
}

func (c *Client) RefreshGitleaksSettingStatus(ctx context.Context, projectID, githubSettingID uint32, scanAt *time.Time) error {
	var summary gitleaksRepoStatusSummary
	if err := c.MasterDB.WithContext(ctx).Raw(selectGitleaksRepositoryStatusSummary, projectID, githubSettingID).
		Scan(&summary).Error; err != nil {
		c.logger.Errorf(ctx, "RefreshGitleaksSettingStatus: failed to calculate repository status summary (project_id=%d, github_setting_id=%d, err=%+v).",
			projectID, githubSettingID, err)
		return fmt.Errorf("failed to calculate gitleaks repository status summary: %w", err)
	}

	currentParentStatus := determineGitleaksSettingStatus(&summary)

	var currentParent model.CodeGitleaksSetting
	if err := c.MasterDB.WithContext(ctx).
		Where("project_id = ? AND code_github_setting_id = ?", projectID, githubSettingID).
		First(&currentParent).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("parent code_gitleaks_setting not found (project_id=%d, github_setting_id=%d): %w", projectID, githubSettingID, err)
		}
		c.logger.Errorf(ctx, "RefreshGitleaksSettingStatus: failed to get parent setting (project_id=%d, github_setting_id=%d, err=%+v).",
			projectID, githubSettingID, err)
		return fmt.Errorf("failed to get gitleaks parent setting: %w", err)
	}

	statusDetail, err := buildGitleaksStatusDetail(&summary, currentParentStatus, currentParent.StatusDetail)
	if err != nil {
		return err
	}

	if currentParent.Status == currentParentStatus.String() &&
		currentParent.StatusDetail == statusDetail {
		return nil
	}

	var scanAtArg interface{}
	if scanAt != nil {
		scanAtArg = *scanAt
	}

	result := c.MasterDB.WithContext(ctx).Exec(
		updateGitleaksSettingStatusByRepo,
		currentParentStatus.String(),
		convertZeroValueToNull(statusDetail),
		scanAtArg,
		projectID,
		githubSettingID,
	)
	if result.Error != nil {
		c.logger.Errorf(ctx, "RefreshGitleaksSettingStatus: failed to update parent table status (project_id=%d, github_setting_id=%d, status=%s, err=%+v).",
			projectID, githubSettingID, currentParentStatus.String(), result.Error)
		return fmt.Errorf("failed to update gitleaks parent table status: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		c.logger.Warnf(ctx, "RefreshGitleaksSettingStatus: parent table status update affected 0 rows (project_id=%d, github_setting_id=%d, status=%s). Parent setting may not exist.",
			projectID, githubSettingID, currentParentStatus.String())
	}
	return nil
}

func determineGitleaksSettingStatus(summary *gitleaksRepoStatusSummary) code.Status {
	switch {
	case summary == nil || summary.Total == 0:
		return code.Status_ERROR
	case summary != nil && summary.InProgressCount > 0:
		return code.Status_IN_PROGRESS
	case summary != nil && summary.ErrorCount > 0:
		return code.Status_ERROR
	case summary.OkCount != summary.Total:
		return code.Status_ERROR
	default:
		return code.Status_OK
	}
}

func buildGitleaksStatusDetail(summary *gitleaksRepoStatusSummary, currentParentStatus code.Status, existingStatusDetail string) (string, error) {
	if summary == nil {
		return "", nil
	}
	switch currentParentStatus {
	case code.Status_IN_PROGRESS:
		if existingStatusDetail == "" {
			return codeScanStatusDetailInProgress, nil
		}
		return existingStatusDetail, nil
	case code.Status_OK, code.Status_ERROR:
		return fmt.Sprintf(
			"Repository summary: total=%d, ok=%d, in_progress=%d, error=%d",
			summary.Total,
			summary.OkCount,
			summary.InProgressCount,
			summary.ErrorCount,
		), nil
	default:
		return "", nil
	}
}

const deleteGitleaksRepository = `
DELETE repo FROM code_gitleaks_repository repo
INNER JOIN code_github_setting github USING(code_github_setting_id)
WHERE github.project_id = ? AND repo.code_github_setting_id = ?
`

func (c *Client) DeleteGitleaksRepository(ctx context.Context, projectID uint32, githubSettingID uint32) error {
	if err := c.MasterDB.WithContext(ctx).Exec(deleteGitleaksRepository, projectID, githubSettingID).Error; err != nil {
		return err
	}
	return nil
}

func (c *Client) ListDependencySetting(ctx context.Context, projectID uint32) (*[]model.CodeDependencySetting, error) {
	query := `select * from code_dependency_setting`
	var params []interface{}
	if projectID != 0 {
		query += " where project_id = ?"
		params = append(params, projectID)
	}
	data := []model.CodeDependencySetting{}
	if err := c.SlaveDB.WithContext(ctx).Raw(query, params...).Scan(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil
}

func (c *Client) GetDependencySetting(ctx context.Context, projectID uint32, githubSettingID uint32) (*model.CodeDependencySetting, error) {
	var data model.CodeDependencySetting
	if err := c.MasterDB.WithContext(ctx).Where("project_id = ? AND code_github_setting_id = ?", projectID, githubSettingID).First(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil
}

const upsertDependencySetting = `
INSERT INTO code_dependency_setting (
  code_github_setting_id,
  code_data_source_id,
  project_id,
  repository_pattern,
  status,
  status_detail,
  scan_at
)
VALUES (?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
	code_data_source_id=VALUES(code_data_source_id),
	project_id=VALUES(project_id),
	repository_pattern=VALUES(repository_pattern),
	status=VALUES(status),
	status_detail=VALUES(status_detail),
	scan_at=VALUES(scan_at)
`

func (c *Client) UpsertDependencySetting(ctx context.Context, data *code.DependencySettingForUpsert) (*model.CodeDependencySetting, error) {
	// Scheduled invocations call this only to record a preparation failure.
	if scheduled, _ := ctx.Value(scheduledCodeScanKey{}).(bool); scheduled && data.Status == code.Status_ERROR {
		if err := c.recordScheduledCodeScanFailure(ctx, "code_dependency_setting", data.ProjectId, data.GithubSettingId, data.ScanAt, data.StatusDetail); err != nil {
			return nil, err
		}
		return c.GetDependencySetting(ctx, data.ProjectId, data.GithubSettingId)
	}
	if err := c.MasterDB.WithContext(ctx).Exec(upsertDependencySetting,
		data.GithubSettingId,
		data.CodeDataSourceId,
		data.ProjectId,
		convertZeroValueToNull(data.RepositoryPattern),
		data.Status.String(),
		convertZeroValueToNull(data.StatusDetail),
		time.Unix(data.ScanAt, 0)).Error; err != nil {
		return nil, err
	}
	return c.GetDependencySetting(ctx, data.ProjectId, data.GithubSettingId)
}

func (c *Client) DeleteDependencySetting(ctx context.Context, projectID uint32, githubSettingID uint32) error {
	if err := c.MasterDB.WithContext(ctx).Where("project_id = ? AND code_github_setting_id = ?", projectID, githubSettingID).Delete(&model.CodeDependencySetting{}).Error; err != nil {
		return err
	}
	return nil
}

// code_dependency_repository
const selectListDependencyRepository = `
select
  repo.*
from 
  code_dependency_repository repo
  inner join code_github_setting github using(code_github_setting_id)
where 
  github.project_id = ?
  and repo.code_github_setting_id = ?
`

func (c *Client) ListDependencyRepository(ctx context.Context, projectID, githubSettingID uint32) (*[]model.CodeDependencyRepository, error) {
	var data []model.CodeDependencyRepository
	if err := c.SlaveDB.WithContext(ctx).Raw(selectListDependencyRepository, projectID, githubSettingID).Scan(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil
}

const selectGetDependencyRepository = `
select
  repo.*
from 
  code_dependency_repository repo
  inner join code_github_setting github using(code_github_setting_id)
where 
  github.project_id = ?
  and repo.code_github_setting_id = ? 
  and repo.repository_full_name = ?
`

func (c *Client) GetDependencyRepository(ctx context.Context, projectID, githubSettingID uint32, repositoryFullName string, immediately bool) (*model.CodeDependencyRepository, error) {
	db := c.SlaveDB
	if immediately {
		db = c.MasterDB
	}
	var data model.CodeDependencyRepository
	if err := db.WithContext(ctx).Raw(selectGetDependencyRepository, projectID, githubSettingID, repositoryFullName).First(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil
}

const upsertDependencyRepository = `
INSERT INTO code_dependency_repository (
  code_github_setting_id,
  repository_full_name,
  status,
  status_detail,
  scan_at
)
SELECT
  code_github_setting_id,
  ?,
  ?,
  ?,
  ?
FROM code_github_setting
WHERE project_id = ? AND code_github_setting_id = ?
ON DUPLICATE KEY UPDATE
  status=VALUES(status),
  status_detail=VALUES(status_detail),
  scan_at=VALUES(scan_at)
`

const initializeDependencyRepository = `
INSERT INTO code_dependency_repository (
  code_github_setting_id,
  repository_full_name,
  status,
  status_detail,
  scan_at
)
SELECT
  code_github_setting_id,
  ?,
  ?,
  ?,
  ?
FROM code_github_setting
WHERE project_id = ? AND code_github_setting_id = ?
ON DUPLICATE KEY UPDATE
  status=VALUES(status),
  status_detail=VALUES(status_detail),
  scan_at=VALUES(scan_at)
`

const selectDependencyRepositoryStatusSummary = `
SELECT
  COUNT(*) AS total,
  COALESCE(SUM(CASE WHEN repo.status = 'OK' THEN 1 ELSE 0 END), 0) AS ok_count,
  COALESCE(SUM(CASE WHEN repo.status = 'IN_PROGRESS' THEN 1 ELSE 0 END), 0) AS in_progress_count,
  COALESCE(SUM(CASE WHEN repo.status = 'ERROR' THEN 1 ELSE 0 END), 0) AS error_count
FROM code_dependency_repository repo
INNER JOIN code_github_setting github USING(code_github_setting_id)
WHERE github.project_id = ? AND repo.code_github_setting_id = ?
`

const updateDependencySettingStatusByRepo = `
UPDATE code_dependency_setting
SET status = ?, status_detail = ?, scan_at = COALESCE(?, scan_at), updated_at = NOW()
WHERE project_id = ? AND code_github_setting_id = ?
`

type dependencyRepoStatusSummary struct {
	Total           int64 `gorm:"column:total"`
	OkCount         int64 `gorm:"column:ok_count"`
	InProgressCount int64 `gorm:"column:in_progress_count"`
	ErrorCount      int64 `gorm:"column:error_count"`
}

func (c *Client) InitializeDependencyRepositories(ctx context.Context, projectID, githubSettingID uint32, repositoryFullNames []string, scanAt time.Time) error {
	if len(repositoryFullNames) == 0 {
		return nil
	}

	return c.MasterDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var exists bool
		if err := tx.Raw(selectExistsGitHubSetting, projectID, githubSettingID).Scan(&exists).Error; err != nil {
			return fmt.Errorf("failed to verify github setting: %w", err)
		}
		if !exists {
			return fmt.Errorf("github setting not found: project_id=%d, github_setting_id=%d", projectID, githubSettingID)
		}

		if err := checkScheduledCodeScan(ctx, tx, "code_dependency_setting", projectID, githubSettingID); err != nil {
			return err
		}

		for _, repositoryFullName := range repositoryFullNames {
			if err := tx.Exec(
				initializeDependencyRepository,
				repositoryFullName,
				code.Status_IN_PROGRESS.String(),
				codeScanStatusDetailInProgress,
				scanAt,
				projectID,
				githubSettingID,
			).Error; err != nil {
				return fmt.Errorf("failed to initialize dependency repository %s: %w", repositoryFullName, err)
			}
		}

		result := tx.Exec(
			updateDependencySettingStatusByRepo,
			code.Status_IN_PROGRESS.String(),
			codeScanStatusDetailInProgress,
			scanAt,
			projectID,
			githubSettingID,
		)
		if result.Error != nil {
			return fmt.Errorf("failed to initialize dependency setting status: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			c.logger.Warnf(ctx, "InitializeDependencyRepositories: parent table status update affected 0 rows (project_id=%d, github_setting_id=%d).",
				projectID, githubSettingID)
		}
		return nil
	})
}

func (c *Client) UpsertDependencyRepository(ctx context.Context, projectID uint32, data *code.DependencyRepositoryForUpsert) (*model.CodeDependencyRepository, error) {
	scanAt := time.Unix(data.ScanAt, 0)
	if data.ScanAt == 0 {
		scanAt = time.Now()
	}
	statusDetail := data.StatusDetail
	if data.Status == code.Status_IN_PROGRESS {
		statusDetail = codeScanStatusDetailInProgress
	}

	if err := c.MasterDB.WithContext(ctx).Exec(
		upsertDependencyRepository,
		data.RepositoryFullName,
		data.Status.String(),
		convertZeroValueToNull(statusDetail),
		scanAt,
		projectID,
		data.GithubSettingId,
	).Error; err != nil {
		return nil, err
	}

	if err := c.RefreshDependencySettingStatus(ctx, projectID, data.GithubSettingId, &scanAt); err != nil {
		return nil, err
	}

	return c.GetDependencyRepository(ctx, projectID, data.GithubSettingId, data.RepositoryFullName, true)
}

func (c *Client) RefreshDependencySettingStatus(ctx context.Context, projectID, githubSettingID uint32, scanAt *time.Time) error {
	var summary dependencyRepoStatusSummary
	if err := c.MasterDB.WithContext(ctx).Raw(selectDependencyRepositoryStatusSummary, projectID, githubSettingID).
		Scan(&summary).Error; err != nil {
		c.logger.Errorf(ctx, "RefreshDependencySettingStatus: failed to calculate repository status summary (project_id=%d, github_setting_id=%d, err=%+v).",
			projectID, githubSettingID, err)
		return fmt.Errorf("failed to calculate dependency repository status summary: %w", err)
	}

	currentParentStatus := determineDependencySettingStatus(&summary)

	var currentParent model.CodeDependencySetting
	if err := c.MasterDB.WithContext(ctx).
		Where("project_id = ? AND code_github_setting_id = ?", projectID, githubSettingID).
		First(&currentParent).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("parent code_dependency_setting not found (project_id=%d, github_setting_id=%d): %w", projectID, githubSettingID, err)
		}
		c.logger.Errorf(ctx, "RefreshDependencySettingStatus: failed to get parent setting (project_id=%d, github_setting_id=%d, err=%+v).",
			projectID, githubSettingID, err)
		return fmt.Errorf("failed to get dependency parent setting: %w", err)
	}

	statusDetail, err := buildDependencyStatusDetail(&summary, currentParentStatus, currentParent.StatusDetail)
	if err != nil {
		return err
	}

	if currentParent.Status == currentParentStatus.String() &&
		currentParent.StatusDetail == statusDetail {
		return nil
	}

	var scanAtArg interface{}
	if scanAt != nil {
		scanAtArg = *scanAt
	}

	result := c.MasterDB.WithContext(ctx).Exec(
		updateDependencySettingStatusByRepo,
		currentParentStatus.String(),
		convertZeroValueToNull(statusDetail),
		scanAtArg,
		projectID,
		githubSettingID,
	)
	if result.Error != nil {
		c.logger.Errorf(ctx, "RefreshDependencySettingStatus: failed to update parent table status (project_id=%d, github_setting_id=%d, status=%s, err=%+v).",
			projectID, githubSettingID, currentParentStatus.String(), result.Error)
		return fmt.Errorf("failed to update dependency parent table status: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		c.logger.Warnf(ctx, "RefreshDependencySettingStatus: parent table status update affected 0 rows (project_id=%d, github_setting_id=%d, status=%s). Parent setting may not exist.",
			projectID, githubSettingID, currentParentStatus.String())
	}
	return nil
}

func determineDependencySettingStatus(summary *dependencyRepoStatusSummary) code.Status {
	switch {
	case summary == nil || summary.Total == 0:
		return code.Status_ERROR
	case summary != nil && summary.InProgressCount > 0:
		return code.Status_IN_PROGRESS
	case summary != nil && summary.ErrorCount > 0:
		return code.Status_ERROR
	case summary.OkCount != summary.Total:
		return code.Status_ERROR
	default:
		return code.Status_OK
	}
}

func buildDependencyStatusDetail(summary *dependencyRepoStatusSummary, currentParentStatus code.Status, existingStatusDetail string) (string, error) {
	if summary == nil {
		return "", nil
	}
	switch currentParentStatus {
	case code.Status_IN_PROGRESS:
		if existingStatusDetail == "" {
			return codeScanStatusDetailInProgress, nil
		}
		return existingStatusDetail, nil
	case code.Status_OK, code.Status_ERROR:
		return fmt.Sprintf(
			"Repository summary: total=%d, ok=%d, in_progress=%d, error=%d",
			summary.Total,
			summary.OkCount,
			summary.InProgressCount,
			summary.ErrorCount,
		), nil
	default:
		return "", nil
	}
}

const deleteDependencyRepository = `
DELETE repo FROM code_dependency_repository repo
INNER JOIN code_github_setting github USING(code_github_setting_id)
WHERE github.project_id = ? AND repo.code_github_setting_id = ?
`

func (c *Client) DeleteDependencyRepository(ctx context.Context, projectID uint32, githubSettingID uint32) error {
	if err := c.MasterDB.WithContext(ctx).Exec(deleteDependencyRepository, projectID, githubSettingID).Error; err != nil {
		return err
	}
	return nil
}

func (c *Client) ListCodeScanSetting(ctx context.Context, projectID uint32) (*[]model.CodeCodeScanSetting, error) {
	query := `select * from code_codescan_setting`
	var params []interface{}
	if projectID != 0 {
		query += " where project_id = ?"
		params = append(params, projectID)
	}
	data := []model.CodeCodeScanSetting{}
	if err := c.SlaveDB.WithContext(ctx).Raw(query, params...).Scan(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil
}

func (c *Client) GetCodeScanSetting(ctx context.Context, projectID uint32, githubSettingID uint32) (*model.CodeCodeScanSetting, error) {
	var data model.CodeCodeScanSetting
	if err := c.MasterDB.WithContext(ctx).Where("project_id = ? AND code_github_setting_id = ?", projectID, githubSettingID).First(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil
}

const upsertCodeScanSetting = `
INSERT INTO code_codescan_setting (
  code_github_setting_id,
  code_data_source_id,
  project_id,
  repository_pattern,
  scan_public,
  scan_internal,
  scan_private,
  status,
  status_detail,
  scan_at
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
	code_data_source_id=VALUES(code_data_source_id),
	project_id=VALUES(project_id),
	repository_pattern=VALUES(repository_pattern),
	scan_public=VALUES(scan_public),
	scan_internal=VALUES(scan_internal),
	scan_private=VALUES(scan_private),
	status=VALUES(status),
	status_detail=VALUES(status_detail),
	scan_at=VALUES(scan_at)
`

func (c *Client) UpsertCodeScanSetting(ctx context.Context, data *code.CodeScanSettingForUpsert) (*model.CodeCodeScanSetting, error) {
	// Scheduled invocations call this only to record a preparation failure.
	if scheduled, _ := ctx.Value(scheduledCodeScanKey{}).(bool); scheduled && data.Status == code.Status_ERROR {
		if err := c.recordScheduledCodeScanFailure(ctx, "code_codescan_setting", data.ProjectId, data.GithubSettingId, data.ScanAt, data.StatusDetail); err != nil {
			return nil, err
		}
		return c.GetCodeScanSetting(ctx, data.ProjectId, data.GithubSettingId)
	}
	if err := c.MasterDB.WithContext(ctx).Exec(upsertCodeScanSetting,
		data.GithubSettingId,
		data.CodeDataSourceId,
		data.ProjectId,
		convertZeroValueToNull(data.RepositoryPattern),
		fmt.Sprintf("%t", data.ScanPublic),
		fmt.Sprintf("%t", data.ScanInternal),
		fmt.Sprintf("%t", data.ScanPrivate),
		data.Status.String(),
		convertZeroValueToNull(data.StatusDetail),
		time.Unix(data.ScanAt, 0)).Error; err != nil {
		return nil, err
	}
	return c.GetCodeScanSetting(ctx, data.ProjectId, data.GithubSettingId)
}

func (c *Client) DeleteCodeScanSetting(ctx context.Context, projectID uint32, githubSettingID uint32) error {
	if err := c.MasterDB.WithContext(ctx).Where("project_id = ? AND code_github_setting_id = ?", projectID, githubSettingID).Delete(&model.CodeCodeScanSetting{}).Error; err != nil {
		return err
	}
	return nil
}

const selectGetCodeGitHubSettingByUniqueIndex = `select * from code_github_setting where project_id=? and name=?`

func (c *Client) GetGitHubSettingByUniqueIndex(ctx context.Context, projectID uint32, name string) (*model.CodeGitHubSetting, error) {
	data := model.CodeGitHubSetting{}
	if err := c.MasterDB.WithContext(ctx).Raw(selectGetCodeGitHubSettingByUniqueIndex, projectID, name).First(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil
}

type GitHubScanError struct {
	CodeGithubSettingID uint32
	ProjectID           uint32
	DataSource          string
	StatusDetail        string
}

const selectListCodeGitHubScanError = `
select
  gitleaks.code_github_setting_id, cds.name as data_source, gitleaks.project_id, gitleaks.status_detail
from
  code_gitleaks_setting gitleaks
  inner join code_data_source cds using(code_data_source_id) 
where
  gitleaks.status = 'ERROR'
  and gitleaks.error_notified_at is null 
union 
select 
  dependency.code_github_setting_id, cds.name as data_source, dependency.project_id, dependency.status_detail
from
  code_dependency_setting dependency
  inner join code_data_source cds using(code_data_source_id) 
where
  dependency.status = 'ERROR'
  and dependency.error_notified_at is null 
union 
  select 
  codescan.code_github_setting_id, cds.name as data_source, codescan.project_id, codescan.status_detail
from
  code_codescan_setting codescan
  inner join code_data_source cds using(code_data_source_id) 
where
  codescan.status = 'ERROR'
  and codescan.error_notified_at is null 
`

func (c *Client) ListCodeGitHubScanErrorForNotify(ctx context.Context) ([]*GitHubScanError, error) {
	data := []*GitHubScanError{}
	if err := c.SlaveDB.WithContext(ctx).Raw(selectListCodeGitHubScanError).Scan(&data).Error; err != nil {
		return nil, err
	}
	return data, nil
}

const updateCodeGitleaksErrorNotifiedAt = `update code_gitleaks_setting set error_notified_at = ? where code_github_setting_id = ? and project_id = ?`

func (c *Client) UpdateCodeGitleaksErrorNotifiedAt(ctx context.Context, errNotifiedAt interface{}, codeGithubSettingID, projectID uint32) error {
	if err := c.MasterDB.WithContext(ctx).Exec(updateCodeGitleaksErrorNotifiedAt, errNotifiedAt, codeGithubSettingID, projectID).Error; err != nil {
		return err
	}
	return nil
}

const updateCodeDependencyErrorNotifiedAt = `update code_dependency_setting set error_notified_at = ? where code_github_setting_id = ? and project_id = ?`

func (c *Client) UpdateCodeDependencyErrorNotifiedAt(ctx context.Context, errNotifiedAt interface{}, codeGithubSettingID, projectID uint32) error {
	if err := c.MasterDB.WithContext(ctx).Exec(updateCodeDependencyErrorNotifiedAt, errNotifiedAt, codeGithubSettingID, projectID).Error; err != nil {
		return err
	}
	return nil
}

const updateCodeCodeScanErrorNotifiedAt = `update code_codescan_setting set error_notified_at = ? where code_github_setting_id = ? and project_id = ?`

func (c *Client) UpdateCodeCodeScanErrorNotifiedAt(ctx context.Context, errNotifiedAt interface{}, codeGithubSettingID, projectID uint32) error {
	if err := c.MasterDB.WithContext(ctx).Exec(updateCodeCodeScanErrorNotifiedAt, errNotifiedAt, codeGithubSettingID, projectID).Error; err != nil {
		return err
	}
	return nil
}

// code_codescan_repository
const selectListCodeScanRepository = `
select
  repo.*
from 
  code_codescan_repository repo
  inner join code_github_setting github using(code_github_setting_id)
where 
  github.project_id = ?
  and repo.code_github_setting_id = ?
`

func (c *Client) ListCodeScanRepository(ctx context.Context, projectID, githubSettingID uint32) (*[]model.CodeCodeScanRepository, error) {
	var data []model.CodeCodeScanRepository
	if err := c.SlaveDB.WithContext(ctx).Raw(selectListCodeScanRepository, projectID, githubSettingID).Scan(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil
}

const selectGetCodeScanRepository = `
select
  repo.*
from 
  code_codescan_repository repo
  inner join code_github_setting github using(code_github_setting_id)
where 
  github.project_id = ?
  and repo.code_github_setting_id = ? 
  and repo.repository_full_name = ?
`

func (c *Client) GetCodeScanRepository(ctx context.Context, projectID, githubSettingID uint32, repositoryFullName string, immediately bool) (*model.CodeCodeScanRepository, error) {
	db := c.SlaveDB
	if immediately {
		db = c.MasterDB
	}
	var data model.CodeCodeScanRepository
	if err := db.WithContext(ctx).Raw(selectGetCodeScanRepository, projectID, githubSettingID, repositoryFullName).First(&data).Error; err != nil {
		return nil, err
	}
	return &data, nil
}

const upsertCodeScanRepository = `
INSERT INTO code_codescan_repository (
  code_github_setting_id,
  repository_full_name,
  status,
  status_detail,
  scan_at
)
SELECT
  code_github_setting_id,
  ?,
  ?,
  ?,
  ?
FROM code_github_setting
WHERE project_id = ? AND code_github_setting_id = ?
ON DUPLICATE KEY UPDATE
  status=VALUES(status),
  status_detail=VALUES(status_detail),
  scan_at=VALUES(scan_at)
`

const selectExistsGitHubSetting = `
SELECT EXISTS(
  SELECT 1
  FROM code_github_setting
  WHERE project_id = ? AND code_github_setting_id = ?
)
`

const codeScanStatusDetailInProgress = "Scanning in progress..."

const selectCodeScanRepositoryStatusSummary = `
SELECT
  COUNT(*) AS total,
  COALESCE(SUM(CASE WHEN repo.status = 'OK' THEN 1 ELSE 0 END), 0) AS ok_count,
  COALESCE(SUM(CASE WHEN repo.status = 'IN_PROGRESS' THEN 1 ELSE 0 END), 0) AS in_progress_count,
  COALESCE(SUM(CASE WHEN repo.status = 'ERROR' THEN 1 ELSE 0 END), 0) AS error_count
FROM code_codescan_repository repo
INNER JOIN code_github_setting github USING(code_github_setting_id)
WHERE github.project_id = ? AND repo.code_github_setting_id = ?
`

const updateCodeScanSettingStatusByRepo = `
UPDATE code_codescan_setting
SET status = ?, status_detail = ?, scan_at = COALESCE(?, scan_at), updated_at = NOW()
WHERE project_id = ? AND code_github_setting_id = ?
`

func (c *Client) InitializeCodeScanRepositories(ctx context.Context, projectID, githubSettingID uint32, repositoryFullNames []string, scanAt time.Time) error {
	if len(repositoryFullNames) == 0 {
		return nil
	}

	return c.MasterDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var exists bool
		if err := tx.Raw(selectExistsGitHubSetting, projectID, githubSettingID).Scan(&exists).Error; err != nil {
			return fmt.Errorf("failed to verify github setting: %w", err)
		}
		if !exists {
			return fmt.Errorf("github setting not found: project_id=%d, github_setting_id=%d", projectID, githubSettingID)
		}

		if err := checkScheduledCodeScan(ctx, tx, "code_codescan_setting", projectID, githubSettingID); err != nil {
			return err
		}

		for _, repositoryFullName := range repositoryFullNames {
			if err := tx.Exec(
				upsertCodeScanRepository,
				repositoryFullName,
				code.Status_IN_PROGRESS.String(),
				codeScanStatusDetailInProgress,
				scanAt,
				projectID,
				githubSettingID,
			).Error; err != nil {
				return fmt.Errorf("failed to initialize code scan repository %s: %w", repositoryFullName, err)
			}
		}

		result := tx.Exec(
			updateCodeScanSettingStatusByRepo,
			code.Status_IN_PROGRESS.String(),
			codeScanStatusDetailInProgress,
			scanAt,
			projectID,
			githubSettingID,
		)
		if result.Error != nil {
			return fmt.Errorf("failed to initialize code scan setting status: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			c.logger.Warnf(ctx, "InitializeCodeScanRepositories: parent table status update affected 0 rows (project_id=%d, github_setting_id=%d).",
				projectID, githubSettingID)
		}
		return nil
	})
}

type codeScanRepoStatusSummary struct {
	Total           int64 `gorm:"column:total"`
	OkCount         int64 `gorm:"column:ok_count"`
	InProgressCount int64 `gorm:"column:in_progress_count"`
	ErrorCount      int64 `gorm:"column:error_count"`
}

func (c *Client) UpsertCodeScanRepository(ctx context.Context, projectID uint32, data *code.CodeScanRepositoryForUpsert) (*model.CodeCodeScanRepository, error) {
	scanAt := time.Unix(data.ScanAt, 0)
	if data.ScanAt == 0 {
		scanAt = time.Now()
	}
	statusDetail := data.StatusDetail
	if data.Status == code.Status_IN_PROGRESS {
		statusDetail = codeScanStatusDetailInProgress
	}

	if err := c.MasterDB.WithContext(ctx).Exec(
		upsertCodeScanRepository,
		data.RepositoryFullName,
		data.Status.String(),
		convertZeroValueToNull(statusDetail),
		scanAt,
		projectID,
		data.GithubSettingId,
	).Error; err != nil {
		return nil, err
	}

	if err := c.RefreshCodeScanSettingStatus(ctx, projectID, data.GithubSettingId, &scanAt); err != nil {
		return nil, err
	}

	return c.GetCodeScanRepository(ctx, projectID, data.GithubSettingId, data.RepositoryFullName, true)
}

func (c *Client) RefreshCodeScanSettingStatus(ctx context.Context, projectID, githubSettingID uint32, scanAt *time.Time) error {
	var summary codeScanRepoStatusSummary
	if err := c.MasterDB.WithContext(ctx).Raw(selectCodeScanRepositoryStatusSummary, projectID, githubSettingID).
		Scan(&summary).Error; err != nil {
		c.logger.Errorf(ctx, "RefreshCodeScanSettingStatus: failed to calculate repository status summary (project_id=%d, github_setting_id=%d, err=%+v).",
			projectID, githubSettingID, err)
		return fmt.Errorf("failed to calculate repository status summary: %w", err)
	}

	currentParentStatus := determineCodeScanSettingStatus(&summary)

	var currentParent model.CodeCodeScanSetting
	if err := c.MasterDB.WithContext(ctx).
		Where("project_id = ? AND code_github_setting_id = ?", projectID, githubSettingID).
		First(&currentParent).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("parent code_codescan_setting not found (project_id=%d, github_setting_id=%d): %w", projectID, githubSettingID, err)
		}
		c.logger.Errorf(ctx, "RefreshCodeScanSettingStatus: failed to get parent setting (project_id=%d, github_setting_id=%d, err=%+v).",
			projectID, githubSettingID, err)
		return fmt.Errorf("failed to get parent setting: %w", err)
	}

	statusDetail, err := buildCodeScanStatusDetail(&summary, currentParentStatus, currentParent.StatusDetail)
	if err != nil {
		return err
	}

	if currentParent.Status == currentParentStatus.String() &&
		currentParent.StatusDetail == statusDetail {
		return nil
	}

	var scanAtArg interface{}
	if scanAt != nil {
		scanAtArg = *scanAt
	}

	result := c.MasterDB.WithContext(ctx).Exec(
		updateCodeScanSettingStatusByRepo,
		currentParentStatus.String(),
		convertZeroValueToNull(statusDetail),
		scanAtArg,
		projectID,
		githubSettingID,
	)
	if result.Error != nil {
		c.logger.Errorf(ctx, "RefreshCodeScanSettingStatus: failed to update parent table status (project_id=%d, github_setting_id=%d, status=%s, err=%+v).",
			projectID, githubSettingID, currentParentStatus.String(), result.Error)
		return fmt.Errorf("failed to update parent table status: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		c.logger.Warnf(ctx, "RefreshCodeScanSettingStatus: parent table status update affected 0 rows (project_id=%d, github_setting_id=%d, status=%s). Parent setting may not exist.",
			projectID, githubSettingID, currentParentStatus.String())
	}
	return nil
}

func determineCodeScanSettingStatus(summary *codeScanRepoStatusSummary) code.Status {
	switch {
	case summary == nil || summary.Total == 0:
		return code.Status_ERROR
	// IN_PROGRESS has highest priority - if any repository is in progress, show IN_PROGRESS even if there are errors
	case summary != nil && summary.InProgressCount > 0:
		return code.Status_IN_PROGRESS
	case summary != nil && summary.ErrorCount > 0:
		return code.Status_ERROR
	case summary.OkCount != summary.Total:
		return code.Status_ERROR
	default:
		return code.Status_OK
	}
}

func buildCodeScanStatusDetail(summary *codeScanRepoStatusSummary, currentParentStatus code.Status, existingStatusDetail string) (string, error) {
	if summary == nil {
		return "", nil
	}

	switch currentParentStatus {
	case code.Status_IN_PROGRESS:
		if existingStatusDetail == "" {
			return codeScanStatusDetailInProgress, nil
		}
		return existingStatusDetail, nil
	case code.Status_OK:
		return fmt.Sprintf(
			"Repository summary: total=%d, ok=%d, in_progress=%d, error=%d",
			summary.Total,
			summary.OkCount,
			summary.InProgressCount,
			summary.ErrorCount,
		), nil
	case code.Status_ERROR:
		return fmt.Sprintf(
			"Repository summary: total=%d, ok=%d, in_progress=%d, error=%d",
			summary.Total,
			summary.OkCount,
			summary.InProgressCount,
			summary.ErrorCount,
		), nil
	default:
		return "", nil
	}
}

const deleteCodeScanRepository = `
DELETE repo FROM code_codescan_repository repo
INNER JOIN code_github_setting github USING(code_github_setting_id)
WHERE github.project_id = ? AND repo.code_github_setting_id = ?
`

func (c *Client) DeleteCodeScanRepository(ctx context.Context, projectID uint32, githubSettingID uint32) error {
	if err := c.MasterDB.WithContext(ctx).Exec(deleteCodeScanRepository, projectID, githubSettingID).Error; err != nil {
		return err
	}
	return nil
}

type scheduledCodeScanKey struct{}

func WithScheduledCodeScan(ctx context.Context) context.Context {
	return context.WithValue(ctx, scheduledCodeScanKey{}, true)
}
func (c *Client) TryStartCodeScan(ctx context.Context, projectID, githubSettingID uint32, scanType string) (bool, error) {
	tables := map[string]string{"gitleaks": "code_gitleaks_setting", "dependency": "code_dependency_setting", "codescan": "code_codescan_setting"}
	table, ok := tables[scanType]
	if !ok {
		return false, errors.New("invalid scan type")
	}
	if scheduled, _ := ctx.Value(scheduledCodeScanKey{}).(bool); scheduled {
		return scheduledCodeScanAvailable(c.MasterDB.WithContext(ctx), table, projectID, githubSettingID, false)
	}
	keys := []uint32{0, githubSettingID}
	started := false
	err := c.MasterDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, key := range keys {
			if err := tx.Exec("INSERT INTO code_scan_admission (project_id, github_setting_id, scan_type, started_at) VALUES (?, ?, ?, '1970-01-01 00:00:01') ON DUPLICATE KEY UPDATE project_id = VALUES(project_id)", projectID, key, scanType).Error; err != nil {
				return err
			}
			var admission struct{ Limited bool }
			if err := tx.Raw("SELECT started_at > CURRENT_TIMESTAMP - INTERVAL 1 HOUR AS limited FROM code_scan_admission WHERE project_id = ? AND github_setting_id = ? AND scan_type = ? FOR UPDATE", projectID, key, scanType).Scan(&admission).Error; err != nil {
				return err
			}
			if admission.Limited {
				return nil
			}
		}
		var setting struct{ Running bool }
		if err := tx.Raw("SELECT COALESCE(status = 'IN_PROGRESS' AND scan_at > CURRENT_TIMESTAMP - INTERVAL 24 HOUR, FALSE) AS running FROM "+table+" WHERE project_id = ? AND code_github_setting_id = ? FOR UPDATE", projectID, githubSettingID).First(&setting).Error; err != nil {
			return err
		}
		if setting.Running {
			return nil
		}
		for _, key := range keys {
			if err := tx.Exec("UPDATE code_scan_admission SET started_at = CURRENT_TIMESTAMP WHERE project_id = ? AND github_setting_id = ? AND scan_type = ?", projectID, key, scanType).Error; err != nil {
				return err
			}
		}
		started = true
		return nil
	})
	return started, err
}

var errScheduledCodeScanAlreadyStarted = errors.New("code scan is running or started within the last hour")

func checkScheduledCodeScan(ctx context.Context, tx *gorm.DB, table string, projectID, githubSettingID uint32) error {
	if scheduled, _ := ctx.Value(scheduledCodeScanKey{}).(bool); !scheduled {
		return nil
	}
	available, err := scheduledCodeScanAvailable(tx, table, projectID, githubSettingID, true)
	if err != nil {
		return err
	}
	if !available {
		return errScheduledCodeScanAlreadyStarted
	}
	return nil
}

// The scheduled preflight uses the existing setting's dispatch time.
// Initialization repeats the check under a row lock before committing work for SQS.
func scheduledCodeScanAvailable(db *gorm.DB, table string, projectID, githubSettingID uint32, lock bool) (bool, error) {
	query := `
SELECT COALESCE(
	scan_at > CURRENT_TIMESTAMP - INTERVAL 1 HOUR
	OR (status = 'IN_PROGRESS' AND scan_at > CURRENT_TIMESTAMP - INTERVAL 24 HOUR),
	FALSE
) AS limited
FROM ` + table + ` WHERE project_id = ? AND code_github_setting_id = ?`
	if lock {
		query += " FOR UPDATE"
	}
	var setting struct{ Limited bool }
	err := db.Raw(query, projectID, githubSettingID).First(&setting).Error
	return err == nil && !setting.Limited, err
}

// Recording a preparation failure must not overwrite a more recent dispatch.
// Update only status fields so that scan_at and any edited settings are preserved.
func (c *Client) recordScheduledCodeScanFailure(ctx context.Context, table string, projectID, githubSettingID uint32, observedScanAt int64, detail string) error {
	var scanAt any
	if observed := time.Unix(observedScanAt, 0); !observed.IsZero() {
		scanAt = observed
	}
	return c.MasterDB.WithContext(ctx).Exec(`
UPDATE `+table+`
SET status = ?, status_detail = ?, updated_at = NOW()
WHERE project_id = ? AND code_github_setting_id = ?
  AND scan_at <=> ?
  AND NOT COALESCE(status = 'IN_PROGRESS' AND scan_at > CURRENT_TIMESTAMP - INTERVAL 24 HOUR, FALSE)
`, code.Status_ERROR.String(), convertZeroValueToNull(detail), projectID, githubSettingID, scanAt).Error
}
