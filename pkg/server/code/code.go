package code

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/ca-risken/core/proto/project"
	"github.com/ca-risken/datasource-api/pkg/db"
	"github.com/ca-risken/datasource-api/pkg/github"
	"github.com/ca-risken/datasource-api/pkg/message"
	"github.com/ca-risken/datasource-api/pkg/model"
	"github.com/ca-risken/datasource-api/proto/code"
	"github.com/golang/protobuf/ptypes/empty"
	ghub "github.com/google/go-github/v44/github"
	"github.com/vikyd/zero"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

// sanitizeErrorMessage removes potentially sensitive information from error messages
// Returns a user-friendly message without internal details
func sanitizeErrorMessage(err error) string {
	if err == nil {
		return ""
	}
	// Return a generic message without internal details
	return "An error occurred during the operation"
}

func boolValue(v *bool) bool {
	if v == nil {
		return false
	}
	return *v
}

func int64ValueFromInt(v *int) int64 {
	if v == nil {
		return 0
	}
	return int64(*v)
}

func stringValue(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

func buildCodeQueueMessage(githubSettingID, projectID uint32, scanOnly, fullScan bool, repo *ghub.Repository) (*message.CodeQueueMessage, error) {
	msg := &message.CodeQueueMessage{
		GitHubSettingID: githubSettingID,
		ProjectID:       projectID,
		ScanOnly:        scanOnly,
		FullScan:        fullScan,
	}
	if repo == nil {
		return msg, nil
	}
	repository := &message.RepositoryMetadata{
		ID:            repo.GetID(),
		Name:          stringValue(repo.Name),
		FullName:      stringValue(repo.FullName),
		CloneURL:      stringValue(repo.CloneURL),
		DefaultBranch: stringValue(repo.DefaultBranch),
		Visibility:    stringValue(repo.Visibility),
		Archived:      boolValue(repo.Archived),
		Fork:          boolValue(repo.Fork),
		Disabled:      boolValue(repo.Disabled),
		Size:          int64ValueFromInt(repo.Size),
		HTMLURL:       stringValue(repo.HTMLURL),
	}
	if repository.FullName == "" {
		return nil, fmt.Errorf("repository full name is empty: repo_id=%d", repo.GetID())
	}
	if repo.CreatedAt != nil {
		repository.CreatedAt = repo.CreatedAt.Unix()
	}
	if repo.PushedAt != nil {
		repository.PushedAt = repo.PushedAt.Unix()
	}
	msg.Repository = repository
	// Keep legacy field until all handlers migrate to full_name.
	msg.RepositoryName = repository.FullName
	return msg, nil
}

func convertDataSource(data *model.CodeDataSource) *code.CodeDataSource {
	if data == nil {
		return &code.CodeDataSource{}
	}
	return &code.CodeDataSource{
		CodeDataSourceId: data.CodeDataSourceID,
		Name:             data.Name,
		Description:      data.Description,
		MaxScore:         data.MaxScore,
		CreatedAt:        data.CreatedAt.Unix(),
		UpdatedAt:        data.UpdatedAt.Unix(),
	}
}

func (c *CodeService) ListDataSource(ctx context.Context, req *code.ListDataSourceRequest) (*code.ListDataSourceResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	list, err := c.repository.ListCodeDataSource(ctx, req.CodeDataSourceId, req.Name)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &code.ListDataSourceResponse{}, nil
		}
		return nil, err
	}
	data := code.ListDataSourceResponse{}
	for _, d := range *list {
		data.CodeDataSource = append(data.CodeDataSource, convertDataSource(&d))
	}
	return &data, nil
}

const maskData = "xxxxxxxxxx"

func convertGitHubSetting(
	gitHubSetting *model.CodeGitHubSetting,
	gitHubAppRepositories *[]model.GitHubAppSettingRepository,
	gitleaksSetting *model.CodeGitleaksSetting,
	dependencySetting *model.CodeDependencySetting,
	codeScanSetting *model.CodeCodeScanSetting,
	maskKey bool,
) *code.GitHubSetting {
	var convertedGithubSetting code.GitHubSetting
	if gitHubSetting == nil {
		return &convertedGithubSetting
	}
	convertedGithubSetting = code.GitHubSetting{
		GithubSettingId:     gitHubSetting.CodeGitHubSettingID,
		Name:                gitHubSetting.Name,
		ProjectId:           gitHubSetting.ProjectID,
		Type:                getType(gitHubSetting.Type),
		BaseUrl:             gitHubSetting.BaseURL,
		TargetResource:      gitHubSetting.TargetResource,
		GithubUser:          gitHubSetting.GitHubUser,
		PersonalAccessToken: gitHubSetting.PersonalAccessToken,
		AuthMode:            gitHubSetting.AuthMode,
		VerificationStatus:  gitHubSetting.VerificationStatus,
		VerifiedGithubUser:  gitHubSetting.VerifiedGitHubUser,
		CreatedAt:           gitHubSetting.CreatedAt.Unix(),
		UpdatedAt:           gitHubSetting.UpdatedAt.Unix(),
	}
	if gitHubSetting.InstallationID != nil {
		convertedGithubSetting.InstallationId = *gitHubSetting.InstallationID
	}
	if !gitHubSetting.VerifiedAt.IsZero() {
		convertedGithubSetting.VerifiedAt = gitHubSetting.VerifiedAt.Unix()
	}
	if convertedGithubSetting.PersonalAccessToken != "" && maskKey {
		convertedGithubSetting.PersonalAccessToken = maskData // Masking sensitive data.
	}
	if gitleaksSetting != nil {
		convertedGithubSetting.GitleaksSetting = convertGitleaksSetting(gitleaksSetting)
	}
	if dependencySetting != nil {
		convertedGithubSetting.DependencySetting = convertDependencySetting(dependencySetting)
	}
	if codeScanSetting != nil {
		convertedGithubSetting.CodeScanSetting = convertCodeScanSetting(codeScanSetting)
	}
	if gitHubAppRepositories != nil {
		for _, repo := range *gitHubAppRepositories {
			convertedGithubSetting.GithubAppSettingRepository = append(convertedGithubSetting.GithubAppSettingRepository, convertGitHubAppSettingRepository(&repo))
		}
	}
	return &convertedGithubSetting
}

func convertGitHubAppSettingRepository(data *model.GitHubAppSettingRepository) *code.GitHubAppSettingRepository {
	var converted code.GitHubAppSettingRepository
	if data == nil {
		return &converted
	}
	return &code.GitHubAppSettingRepository{
		GithubSettingId:          data.CodeGitHubSettingID,
		GithubRepositoryId:       data.GitHubRepositoryID,
		GithubRepositoryFullName: data.GitHubRepositoryFullName,
		CreatedAt:                data.CreatedAt.Unix(),
		UpdatedAt:                data.UpdatedAt.Unix(),
	}
}

func convertGitleaksSetting(data *model.CodeGitleaksSetting) *code.GitleaksSetting {
	var gitleaksSetting code.GitleaksSetting
	if data == nil {
		return &gitleaksSetting
	}
	gitleaksSetting = code.GitleaksSetting{
		GithubSettingId:   data.CodeGitHubSettingID,
		CodeDataSourceId:  data.CodeDataSourceID,
		ProjectId:         data.ProjectID,
		RepositoryPattern: data.RepositoryPattern,
		ScanPublic:        data.ScanPublic,
		ScanInternal:      data.ScanInternal,
		ScanPrivate:       data.ScanPrivate,
		AiScan:            &data.AIScan,
		Status:            getStatus(data.Status),
		StatusDetail:      data.StatusDetail,
		CreatedAt:         data.CreatedAt.Unix(),
		UpdatedAt:         data.UpdatedAt.Unix(),
	}
	if !zero.IsZeroVal(data.ScanAt) {
		gitleaksSetting.ScanAt = data.ScanAt.Unix()
	}
	return &gitleaksSetting
}

func convertDependencySetting(data *model.CodeDependencySetting) *code.DependencySetting {
	var dependencySetting code.DependencySetting
	if data == nil {
		return &dependencySetting
	}
	dependencySetting = code.DependencySetting{
		GithubSettingId:   data.CodeGitHubSettingID,
		CodeDataSourceId:  data.CodeDataSourceID,
		ProjectId:         data.ProjectID,
		RepositoryPattern: data.RepositoryPattern,
		Status:            getStatus(data.Status),
		StatusDetail:      data.StatusDetail,
		CreatedAt:         data.CreatedAt.Unix(),
		UpdatedAt:         data.UpdatedAt.Unix(),
	}
	if !zero.IsZeroVal(data.ScanAt) {
		dependencySetting.ScanAt = data.ScanAt.Unix()
	}
	return &dependencySetting
}

func convertCodeScanSetting(data *model.CodeCodeScanSetting) *code.CodeScanSetting {
	var converted code.CodeScanSetting
	if data == nil {
		return &converted
	}
	converted = code.CodeScanSetting{
		GithubSettingId:   data.CodeGitHubSettingID,
		CodeDataSourceId:  data.CodeDataSourceID,
		ProjectId:         data.ProjectID,
		RepositoryPattern: data.RepositoryPattern,
		ScanPublic:        data.ScanPublic,
		ScanInternal:      data.ScanInternal,
		ScanPrivate:       data.ScanPrivate,
		Status:            getStatus(data.Status),
		StatusDetail:      data.StatusDetail,
		CreatedAt:         data.CreatedAt.Unix(),
		UpdatedAt:         data.UpdatedAt.Unix(),
	}
	if !zero.IsZeroVal(data.ScanAt) {
		converted.ScanAt = data.ScanAt.Unix()
	}
	return &converted
}

func (c *CodeService) ListGitHubSetting(ctx context.Context, req *code.ListGitHubSettingRequest) (*code.ListGitHubSettingResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	gitHubSettings, err := c.repository.ListGitHubSetting(ctx, req.ProjectId, req.GithubSettingId)
	if err != nil {
		return nil, err
	}
	data := code.ListGitHubSettingResponse{}
	if len(*gitHubSettings) == 0 {
		return &data, nil
	}
	gitleaksSettings, err := c.repository.ListGitleaksSetting(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	dependencySettings, err := c.repository.ListDependencySetting(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	codeScanSettings, err := c.repository.ListCodeScanSetting(ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	gitHubAppRepositories, err := c.repository.ListGitHubAppSettingRepository(ctx, req.ProjectId, req.GithubSettingId)
	if err != nil {
		return nil, err
	}
	mapGitleaksSetting := map[uint32]model.CodeGitleaksSetting{}
	for _, gitleaksSetting := range *gitleaksSettings {
		mapGitleaksSetting[gitleaksSetting.CodeGitHubSettingID] = gitleaksSetting
	}
	mapDependencySetting := map[uint32]model.CodeDependencySetting{}
	for _, dependencySetting := range *dependencySettings {
		mapDependencySetting[dependencySetting.CodeGitHubSettingID] = dependencySetting
	}
	mapCodeScanSetting := map[uint32]model.CodeCodeScanSetting{}
	for _, codeScanSetting := range *codeScanSettings {
		mapCodeScanSetting[codeScanSetting.CodeGitHubSettingID] = codeScanSetting
	}
	mapGitHubAppRepositories := map[uint32][]model.GitHubAppSettingRepository{}
	for _, repo := range *gitHubAppRepositories {
		mapGitHubAppRepositories[repo.CodeGitHubSettingID] = append(mapGitHubAppRepositories[repo.CodeGitHubSettingID], repo)
	}

	for _, gitHubSetting := range *gitHubSettings {
		var gitleaks *model.CodeGitleaksSetting
		var dependency *model.CodeDependencySetting
		var codescan *model.CodeCodeScanSetting
		var ghappRepositories *[]model.GitHubAppSettingRepository
		valGitleaks, ok := mapGitleaksSetting[gitHubSetting.CodeGitHubSettingID]
		if ok {
			gitleaks = &valGitleaks
		}
		valDependency, ok := mapDependencySetting[gitHubSetting.CodeGitHubSettingID]
		if ok {
			dependency = &valDependency
		}
		valCodeScan, ok := mapCodeScanSetting[gitHubSetting.CodeGitHubSettingID]
		if ok {
			codescan = &valCodeScan
		}
		valGitHubAppRepositories, ok := mapGitHubAppRepositories[gitHubSetting.CodeGitHubSettingID]
		if ok {
			ghappRepositories = &valGitHubAppRepositories
		}
		data.GithubSetting = append(data.GithubSetting, convertGitHubSetting(&gitHubSetting, ghappRepositories, gitleaks, dependency, codescan, true))
	}
	return &data, nil
}

func (c *CodeService) GetGitHubSetting(ctx context.Context, req *code.GetGitHubSettingRequest) (*code.GetGitHubSettingResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	githubSetting, err := c.repository.GetGitHubSetting(ctx, req.ProjectId, req.GithubSettingId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &code.GetGitHubSettingResponse{}, nil
		}
		return nil, err
	}
	gitleaksSetting, err := c.repository.GetGitleaksSetting(ctx, githubSetting.ProjectID, githubSetting.CodeGitHubSettingID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	dependencySetting, err := c.repository.GetDependencySetting(ctx, githubSetting.ProjectID, githubSetting.CodeGitHubSettingID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	codeScanSetting, err := c.repository.GetCodeScanSetting(ctx, githubSetting.ProjectID, githubSetting.CodeGitHubSettingID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	gitHubAppRepositories, err := c.repository.ListGitHubAppSettingRepository(ctx, githubSetting.ProjectID, githubSetting.CodeGitHubSettingID)
	if err != nil {
		return nil, err
	}
	return &code.GetGitHubSettingResponse{GithubSetting: convertGitHubSetting(githubSetting, gitHubAppRepositories, gitleaksSetting, dependencySetting, codeScanSetting, false)}, nil
}

func (c *CodeService) PutGitHubSetting(ctx context.Context, req *code.PutGitHubSettingRequest) (*code.PutGitHubSettingResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if req.GithubSetting.GithubSettingId != 0 {
		setting, err := c.repository.GetGitHubSettingByID(ctx, req.GithubSetting.GithubSettingId)
		if err != nil {
			return nil, err
		}
		if setting.ProjectID != req.ProjectId {
			return nil, fmt.Errorf("github setting does not belong to project: project_id=%d, github_setting_id=%d", req.ProjectId, req.GithubSetting.GithubSettingId)
		}
	}
	if req.GithubSetting.PersonalAccessToken != "" && req.GithubSetting.PersonalAccessToken != maskData {
		encrypted, err := encryptWithBase64(&c.cipherBlock, req.GithubSetting.PersonalAccessToken)
		if err != nil {
			c.logger.Errorf(ctx, "Failed to encrypt PAT: err=%+v", err)
			return nil, err
		}
		req.GithubSetting.PersonalAccessToken = encrypted
	} else {
		req.GithubSetting.PersonalAccessToken = "" // for not update token.
	}
	var registeredGitHubSetting *model.CodeGitHubSetting
	var err error
	if req.GithubSetting.GithubSettingId == 0 {
		registeredGitHubSetting, err = c.repository.CreateGitHubSetting(ctx, req.GithubSetting)
	} else {
		registeredGitHubSetting, err = c.repository.UpdateGitHubSetting(ctx, req.GithubSetting)
	}
	if err != nil {
		return nil, err
	}
	var gitHubAppRepositories *[]model.GitHubAppSettingRepository
	if registeredGitHubSetting.AuthMode == code.GitHubAuthModeGitHubApp {
		registeredGitHubSetting, gitHubAppRepositories, err = c.updateGitHubAppInstallationVerification(ctx, registeredGitHubSetting)
		if err != nil {
			return nil, err
		}
	}
	return &code.PutGitHubSettingResponse{GithubSetting: convertGitHubSetting(registeredGitHubSetting, gitHubAppRepositories, nil, nil, nil, true)}, nil
}

func (c *CodeService) GetGitHubAppInstallationStatus(ctx context.Context, req *code.GetGitHubAppInstallationStatusRequest) (*code.GetGitHubAppInstallationStatusResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	githubSetting, err := c.repository.GetGitHubSetting(ctx, req.ProjectId, req.GithubSettingId)
	if err != nil {
		return nil, err
	}
	if githubSetting.AuthMode != code.GitHubAuthModeGitHubApp {
		return nil, fmt.Errorf("github setting is not github app auth mode: project_id=%d, github_setting_id=%d", req.ProjectId, req.GithubSettingId)
	}
	config := &code.GitHubSetting{
		ProjectId:       githubSetting.ProjectID,
		GithubSettingId: githubSetting.CodeGitHubSettingID,
		Type:            getType(githubSetting.Type),
		BaseUrl:         githubSetting.BaseURL,
		TargetResource:  githubSetting.TargetResource,
		AuthMode:        code.GitHubAuthModeGitHubApp,
	}
	status, err := c.githubClient.GetGitHubAppInstallationStatus(ctx, config)
	if err != nil {
		reason := code.GitHubAppInstallationReasonCheckFailed
		if isGitHubAppInstallationNotFound(err) {
			reason = code.GitHubAppInstallationReasonNotInstalled
			if _, updateErr := c.repository.UpdateGitHubAppVerification(ctx, githubSetting.ProjectID, githubSetting.CodeGitHubSettingID, code.GitHubVerificationStatusFailed, "", time.Now()); updateErr != nil {
				return nil, updateErr
			}
			if deleteErr := c.repository.DeleteGitHubAppSettingRepository(ctx, githubSetting.CodeGitHubSettingID); deleteErr != nil {
				return nil, deleteErr
			}
		}
		c.logger.Warnf(ctx, "Failed to get github app installation status: project_id=%d, github_setting_id=%d, target_resource=%q, reason=%s", githubSetting.ProjectID, githubSetting.CodeGitHubSettingID, githubSetting.TargetResource, reason)
		return &code.GetGitHubAppInstallationStatusResponse{
			GithubAppInstallationStatus: &code.GitHubAppInstallationStatus{
				TargetResource: githubSetting.TargetResource,
				Installed:      false,
				Reason:         reason,
			},
		}, nil
	}
	if githubSetting.VerificationStatus == code.GitHubVerificationStatusFailed {
		if _, err := c.repository.UpdateGitHubAppInstallationVerification(ctx, githubSetting.ProjectID, githubSetting.CodeGitHubSettingID, config.InstallationId, code.GitHubVerificationStatusPendingUserVerification, "", time.Now()); err != nil {
			return nil, err
		}
	}
	status.Reason = code.GitHubAppInstallationReasonInstalled
	return &code.GetGitHubAppInstallationStatusResponse{GithubAppInstallationStatus: status}, nil
}

func isGitHubAppInstallationNotFound(err error) bool {
	if err == nil || !strings.Contains(err.Error(), "find installation:") {
		return false
	}
	var ghErr *ghub.ErrorResponse
	return errors.As(err, &ghErr) && ghErr.Response != nil && ghErr.Response.StatusCode == http.StatusNotFound
}

func (c *CodeService) updateGitHubAppInstallationVerification(ctx context.Context, githubSetting *model.CodeGitHubSetting) (*model.CodeGitHubSetting, *[]model.GitHubAppSettingRepository, error) {
	verifiedGitHubSetting, gitHubAppRepositories, err := c.completeGitHubAppInstallationVerification(ctx, githubSetting)
	if err != nil {
		c.logger.Warnf(ctx, "Failed to verify github app installation: project_id=%d, github_setting_id=%d, err=%+v", githubSetting.ProjectID, githubSetting.CodeGitHubSettingID, err)
		failedGitHubSetting, updateErr := c.repository.UpdateGitHubAppVerification(ctx, githubSetting.ProjectID, githubSetting.CodeGitHubSettingID, code.GitHubVerificationStatusFailed, "", time.Now())
		if updateErr != nil {
			c.logger.Errorf(ctx, "Failed to update github app verification failure: project_id=%d, github_setting_id=%d, err=%+v", githubSetting.ProjectID, githubSetting.CodeGitHubSettingID, updateErr)
			return nil, nil, updateErr
		}
		if deleteErr := c.repository.DeleteGitHubAppSettingRepository(ctx, githubSetting.CodeGitHubSettingID); deleteErr != nil {
			c.logger.Errorf(ctx, "Failed to delete github app setting repositories after verification failure: project_id=%d, github_setting_id=%d, err=%+v", githubSetting.ProjectID, githubSetting.CodeGitHubSettingID, deleteErr)
			return nil, nil, deleteErr
		}
		return failedGitHubSetting, nil, nil
	}
	return verifiedGitHubSetting, gitHubAppRepositories, nil
}

func (c *CodeService) completeGitHubAppInstallationVerification(ctx context.Context, githubSetting *model.CodeGitHubSetting) (*model.CodeGitHubSetting, *[]model.GitHubAppSettingRepository, error) {
	protoGitHubSetting := convertGitHubSetting(githubSetting, nil, nil, nil, nil, false)
	installationID, err := c.githubClient.VerifyInstallation(ctx, protoGitHubSetting)
	if err != nil {
		return nil, nil, err
	}
	protoGitHubSetting.InstallationId = installationID
	repositories, err := c.githubClient.ListRepository(ctx, protoGitHubSetting, "")
	if err != nil {
		return nil, nil, fmt.Errorf("list github app repositories: %w", err)
	}
	repositoriesForUpsert, err := buildGitHubAppSettingRepositoryForUpsert(githubSetting.CodeGitHubSettingID, repositories)
	if err != nil {
		return nil, nil, err
	}
	return c.repository.CompleteGitHubAppVerification(ctx, githubSetting.ProjectID, githubSetting.CodeGitHubSettingID, installationID, repositoriesForUpsert, "", time.Now())
}

func buildGitHubAppSettingRepositoryForUpsert(githubSettingID uint32, repositories []*ghub.Repository) ([]*code.GitHubAppSettingRepositoryForUpsert, error) {
	repositoriesForUpsert := []*code.GitHubAppSettingRepositoryForUpsert{}
	for _, repo := range repositories {
		if repo == nil {
			continue
		}
		if repo.GetID() == 0 {
			return nil, fmt.Errorf("github repository id is empty: github_setting_id=%d", githubSettingID)
		}
		if repo.GetFullName() == "" {
			return nil, fmt.Errorf("github repository full name is empty: github_setting_id=%d, github_repository_id=%d", githubSettingID, repo.GetID())
		}
		repositoriesForUpsert = append(repositoriesForUpsert, &code.GitHubAppSettingRepositoryForUpsert{
			GithubSettingId:          githubSettingID,
			GithubRepositoryId:       uint64(repo.GetID()),
			GithubRepositoryFullName: repo.GetFullName(),
		})
	}
	return repositoriesForUpsert, nil
}

func (c *CodeService) VerifyGitHubAppInstallation(ctx context.Context, req *code.VerifyGitHubAppInstallationRequest) (*code.VerifyGitHubAppInstallationResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	githubSetting, err := c.repository.GetGitHubSetting(ctx, req.ProjectId, req.GithubSettingId)
	if err != nil {
		return nil, err
	}
	if githubSetting.AuthMode != code.GitHubAuthModeGitHubApp {
		return nil, fmt.Errorf("github setting is not github app auth mode: project_id=%d, github_setting_id=%d", req.ProjectId, req.GithubSettingId)
	}

	verifiedGitHubSetting, gitHubAppRepositories, err := c.completeGitHubAppInstallationVerification(ctx, githubSetting)
	if err != nil {
		c.logger.Warnf(ctx, "Failed to verify github app installation: project_id=%d, github_setting_id=%d, err=%+v", req.ProjectId, req.GithubSettingId, err)
		_, updateErr := c.repository.UpdateGitHubAppVerification(ctx, req.ProjectId, req.GithubSettingId, code.GitHubVerificationStatusFailed, "", time.Now())
		if updateErr != nil {
			c.logger.Errorf(ctx, "Failed to update github app verification failure: project_id=%d, github_setting_id=%d, err=%+v", req.ProjectId, req.GithubSettingId, updateErr)
		}
		return nil, errors.New("github app installation verification failed")
	}

	return &code.VerifyGitHubAppInstallationResponse{GithubSetting: convertGitHubSetting(verifiedGitHubSetting, gitHubAppRepositories, nil, nil, nil, true)}, nil
}

func (c *CodeService) VerifyGitHubAppUser(ctx context.Context, req *code.VerifyGitHubAppUserRequest) (*code.VerifyGitHubAppUserResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	githubSetting, err := c.repository.GetGitHubSetting(ctx, req.ProjectId, req.GithubSettingId)
	if err != nil {
		return nil, err
	}
	if githubSetting.AuthMode != code.GitHubAuthModeGitHubApp {
		return nil, fmt.Errorf("github setting is not github app auth mode: project_id=%d, github_setting_id=%d", req.ProjectId, req.GithubSettingId)
	}
	if githubSetting.InstallationID == nil || *githubSetting.InstallationID == 0 {
		return nil, fmt.Errorf("installation_id is required: project_id=%d, github_setting_id=%d", req.ProjectId, req.GithubSettingId)
	}

	gitHubAppRepositories, err := c.repository.ListGitHubAppSettingRepositoryImmediately(ctx, req.ProjectId, req.GithubSettingId)
	if err != nil {
		return nil, err
	}
	protoGitHubSetting := convertGitHubSetting(githubSetting, gitHubAppRepositories, nil, nil, nil, false)
	verifiedUser, err := c.githubClient.VerifyUserToServer(ctx, protoGitHubSetting, req.Code)
	if err != nil {
		c.logger.Warnf(ctx, "Failed to verify github app user: project_id=%d, github_setting_id=%d, err=%+v", req.ProjectId, req.GithubSettingId, err)
		if verifiedUser == "" {
			c.logger.Warnf(ctx, "GitHub App user verification failed before resolving authenticated github user: project_id=%d, github_setting_id=%d", req.ProjectId, req.GithubSettingId)
		} else {
			c.logger.Warnf(ctx, "GitHub App user verification failed after resolving authenticated github user: project_id=%d, github_setting_id=%d, github_user=%s", req.ProjectId, req.GithubSettingId, verifiedUser)
		}
		_, updateErr := c.repository.UpdateGitHubAppVerification(ctx, req.ProjectId, req.GithubSettingId, code.GitHubVerificationStatusFailed, "", time.Now())
		if updateErr != nil {
			c.logger.Errorf(ctx, "Failed to update github app user verification failure: project_id=%d, github_setting_id=%d, err=%+v", req.ProjectId, req.GithubSettingId, updateErr)
		}
		return nil, errors.New("github app user verification failed")
	}

	verifiedGitHubSetting, err := c.repository.UpdateGitHubAppVerification(ctx, req.ProjectId, req.GithubSettingId, code.GitHubVerificationStatusSuccess, verifiedUser, time.Now())
	if err != nil {
		return nil, err
	}
	return &code.VerifyGitHubAppUserResponse{GithubSetting: convertGitHubSetting(verifiedGitHubSetting, gitHubAppRepositories, nil, nil, nil, true)}, nil
}

func (c *CodeService) DeleteGitHubSetting(ctx context.Context, req *code.DeleteGitHubSettingRequest) (*empty.Empty, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if err := c.repository.DeleteGitleaksCache(ctx, req.GithubSettingId); err != nil {
		return nil, err
	}
	if err := c.repository.DeleteGitleaksSetting(ctx, req.ProjectId, req.GithubSettingId); err != nil {
		return nil, err
	}
	if err := c.repository.DeleteDependencySetting(ctx, req.ProjectId, req.GithubSettingId); err != nil {
		return nil, err
	}
	if err := c.repository.DeleteCodeScanSetting(ctx, req.ProjectId, req.GithubSettingId); err != nil {
		return nil, err
	}
	if err := c.repository.DeleteGitHubAppSettingRepository(ctx, req.GithubSettingId); err != nil {
		return nil, err
	}
	if err := c.repository.DeleteGitHubSetting(ctx, req.ProjectId, req.GithubSettingId); err != nil {
		return nil, err
	}
	return &empty.Empty{}, nil
}

func (c *CodeService) PutGitleaksSetting(ctx context.Context, req *code.PutGitleaksSettingRequest) (*code.PutGitleaksSettingResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	setting, err := c.repository.GetGitHubSettingByID(ctx, req.GitleaksSetting.GithubSettingId)
	if err != nil {
		return nil, err
	}
	if setting.ProjectID != req.ProjectId {
		return nil, fmt.Errorf("github setting does not belong to project: project_id=%d, github_setting_id=%d", req.ProjectId, req.GitleaksSetting.GithubSettingId)
	}
	registered, err := c.repository.UpsertGitleaksSetting(ctx, req.GitleaksSetting)
	if err != nil {
		return nil, err
	}
	if !registered.ErrorNotifiedAt.IsZero() && registered.Status != code.Status_ERROR.String() {
		if err := c.repository.UpdateCodeGitleaksErrorNotifiedAt(ctx, gorm.Expr("NULL"), registered.CodeGitHubSettingID, registered.ProjectID); err != nil {
			return nil, err
		}
	}
	return &code.PutGitleaksSettingResponse{GitleaksSetting: convertGitleaksSetting(registered)}, nil
}

func (c *CodeService) DeleteGitleaksSetting(ctx context.Context, req *code.DeleteGitleaksSettingRequest) (*empty.Empty, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	// Delete all associated repositories (bulk delete)
	if err := c.repository.DeleteGitleaksRepository(ctx, req.ProjectId, req.GithubSettingId); err != nil {
		return nil, err
	}
	if err := c.repository.DeleteGitleaksCache(ctx, req.GithubSettingId); err != nil {
		return nil, err
	}
	if err := c.repository.DeleteGitleaksSetting(ctx, req.ProjectId, req.GithubSettingId); err != nil {
		return nil, err
	}
	return &empty.Empty{}, nil
}

func convertGitleaksCache(data *model.CodeGitleaksCache) *code.GitleaksCache {
	var converted code.GitleaksCache
	if data == nil {
		return &converted
	}
	converted = code.GitleaksCache{
		GithubSettingId:    data.CodeGitHubSettingID,
		RepositoryFullName: data.RepositoryFullName,
		CreatedAt:          data.CreatedAt.Unix(),
		UpdatedAt:          data.UpdatedAt.Unix(),
	}
	if !data.ScanAt.IsZero() {
		converted.ScanAt = data.ScanAt.Unix()
	}
	return &converted
}

func (c *CodeService) ListGitleaksCache(ctx context.Context, req *code.ListGitleaksCacheRequest) (*code.ListGitleaksCacheResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	data, err := c.repository.ListGitleaksCache(ctx, req.ProjectId, req.GithubSettingId)
	if err != nil {
		return nil, err
	}
	gitleaksCache := code.ListGitleaksCacheResponse{}
	for _, d := range *data {
		gitleaksCache.GitleaksCache = append(gitleaksCache.GitleaksCache, convertGitleaksCache(&d))
	}

	return &gitleaksCache, nil
}

func (c *CodeService) GetGitleaksCache(ctx context.Context, req *code.GetGitleaksCacheRequest) (*code.GetGitleaksCacheResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	data, err := c.repository.GetGitleaksCache(ctx, req.ProjectId, req.GithubSettingId, req.RepositoryFullName, false)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &code.GetGitleaksCacheResponse{}, nil
		}
		return nil, err
	}
	return &code.GetGitleaksCacheResponse{GitleaksCache: convertGitleaksCache(data)}, nil
}

func (c *CodeService) PutGitleaksCache(ctx context.Context, req *code.PutGitleaksCacheRequest) (*code.PutGitleaksCacheResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	// gitleaks setting data in project must be exists
	if _, err := c.repository.GetGitleaksSetting(ctx, req.ProjectId, req.GitleaksCache.GithubSettingId); err != nil {
		return nil, err
	}
	data, err := c.repository.UpsertGitleaksCache(ctx, req.ProjectId, req.GitleaksCache)
	if err != nil {
		return nil, err
	}
	return &code.PutGitleaksCacheResponse{GitleaksCache: convertGitleaksCache(data)}, nil
}

func (c *CodeService) PutDependencySetting(ctx context.Context, req *code.PutDependencySettingRequest) (*code.PutDependencySettingResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	registered, err := c.repository.UpsertDependencySetting(ctx, req.DependencySetting)
	if err != nil {
		return nil, err
	}
	if !registered.ErrorNotifiedAt.IsZero() && registered.Status != code.Status_ERROR.String() {
		if err := c.repository.UpdateCodeDependencyErrorNotifiedAt(ctx, gorm.Expr("NULL"), registered.CodeGitHubSettingID, registered.ProjectID); err != nil {
			return nil, err
		}
	}
	return &code.PutDependencySettingResponse{DependencySetting: convertDependencySetting(registered)}, nil
}

func (c *CodeService) DeleteDependencySetting(ctx context.Context, req *code.DeleteDependencySettingRequest) (*empty.Empty, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	// Delete all associated repositories (bulk delete)
	if err := c.repository.DeleteDependencyRepository(ctx, req.ProjectId, req.GithubSettingId); err != nil {
		return nil, err
	}
	// Delete DependencySetting
	if err := c.repository.DeleteDependencySetting(ctx, req.ProjectId, req.GithubSettingId); err != nil {
		return nil, err
	}
	return &empty.Empty{}, nil
}

func (c *CodeService) PutCodeScanSetting(ctx context.Context, req *code.PutCodeScanSettingRequest) (*code.PutCodeScanSettingResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	registered, err := c.repository.UpsertCodeScanSetting(ctx, req.CodeScanSetting)
	if err != nil {
		return nil, err
	}
	if !registered.ErrorNotifiedAt.IsZero() && registered.Status != code.Status_ERROR.String() {
		if err := c.repository.UpdateCodeCodeScanErrorNotifiedAt(ctx, gorm.Expr("NULL"), registered.CodeGitHubSettingID, registered.ProjectID); err != nil {
			return nil, err
		}
	}
	return &code.PutCodeScanSettingResponse{CodeScanSetting: convertCodeScanSetting(registered)}, nil
}

func (c *CodeService) DeleteCodeScanSetting(ctx context.Context, req *code.DeleteCodeScanSettingRequest) (*empty.Empty, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	// Delete all associated repositories (bulk delete)
	if err := c.repository.DeleteCodeScanRepository(ctx, req.ProjectId, req.GithubSettingId); err != nil {
		return nil, err
	}
	// Delete CodeScanSetting
	err := c.repository.DeleteCodeScanSetting(ctx, req.ProjectId, req.GithubSettingId)
	if err != nil {
		return nil, err
	}
	return &empty.Empty{}, nil
}

func getType(s string) code.Type {
	typeKey := strings.ToUpper(s)
	if _, ok := code.Type_value[typeKey]; !ok {
		return code.Type_UNKNOWN_TYPE
	}
	switch typeKey {
	case code.Type_ORGANIZATION.String():
		return code.Type_ORGANIZATION
	case code.Type_USER.String():
		return code.Type_USER
	default:
		return code.Type_UNKNOWN_TYPE
	}
}

func getStatus(s string) code.Status {
	statusKey := strings.ToUpper(s)
	if _, ok := code.Status_value[statusKey]; !ok {
		return code.Status_UNKNOWN
	}
	switch statusKey {
	case code.Status_OK.String():
		return code.Status_OK
	case code.Status_CONFIGURED.String():
		return code.Status_CONFIGURED
	case code.Status_IN_PROGRESS.String():
		return code.Status_IN_PROGRESS
	case code.Status_ERROR.String():
		return code.Status_ERROR
	default:
		return code.Status_UNKNOWN
	}
}

func (c *CodeService) InvokeScanGitleaks(ctx context.Context, req *code.InvokeScanGitleaksRequest) (*empty.Empty, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	data, err := c.repository.GetGitleaksSetting(ctx, req.ProjectId, req.GithubSettingId)
	if err != nil {
		return nil, err
	}

	started, err := c.repository.TryStartCodeScan(ctx, req.ProjectId, req.GithubSettingId, "gitleaks")
	if err != nil {
		return nil, err
	}
	if !started {
		return nil, status.Error(codes.ResourceExhausted, "code scan is already running or the project scan budget is exhausted")
	}

	ctx = github.WithRepositoryBudget(db.WithCodeScanPreparation(ctx))

	// Get list of repositories filtered by GitleaksSetting (RepositoryPattern, ScanPublic/Internal/Private, etc.)
	repos, err := c.listGitleaksTargetRepository(ctx, req.ProjectId, req.GithubSettingId)
	if err == nil && len(repos) > 100 {
		err = status.Error(codes.ResourceExhausted, "too many repositories for one code scan (maximum 100)")
	}
	if err != nil {
		c.logger.Errorf(ctx, "Error listing repositories for gitleaks: project_id=%d, github_setting_id=%d, err=%+v", req.ProjectId, req.GithubSettingId, err)
		if _, updateErr := c.repository.UpsertGitleaksSetting(ctx, &code.GitleaksSettingForUpsert{
			GithubSettingId:   data.CodeGitHubSettingID,
			CodeDataSourceId:  data.CodeDataSourceID,
			ProjectId:         data.ProjectID,
			RepositoryPattern: data.RepositoryPattern,
			ScanPublic:        data.ScanPublic,
			ScanInternal:      data.ScanInternal,
			ScanPrivate:       data.ScanPrivate,
			Status:            code.Status_ERROR,
			StatusDetail:      sanitizeErrorMessage(err),
			ScanAt:            data.ScanAt.Unix(),
		}); updateErr != nil {
			c.logger.Errorf(ctx, "Failed to update status to ERROR: project_id=%d, github_setting_id=%d, err=%+v", req.ProjectId, req.GithubSettingId, updateErr)
			return nil, fmt.Errorf("failed to update status: %w", updateErr)
		}
		return nil, fmt.Errorf("listing repositories: %w", err)
	}

	if len(repos) == 0 {
		c.logger.Warnf(ctx, "No repositories found for gitleaks scan: project_id=%d, github_setting_id=%d (this may be expected if filter criteria exclude all repositories)",
			req.ProjectId, req.GithubSettingId)
		return &empty.Empty{}, nil
	}

	messages := make([]*message.CodeQueueMessage, 0, len(repos))
	repositoryNames := make([]string, 0, len(repos))
	for _, repo := range repos {
		if repo == nil || repo.FullName == nil || repo.GetFullName() == "" {
			return nil, fmt.Errorf("repository full name is required")
		}
		msg, err := buildCodeQueueMessage(data.CodeGitHubSettingID, data.ProjectID, req.ScanOnly, req.FullScan, repo)
		if err != nil {
			c.logger.Errorf(ctx, "Failed to build gitleaks message: project_id=%d, github_setting_id=%d, repo_id=%v, err=%+v",
				req.ProjectId, req.GithubSettingId, repo.GetID(), err)
			return nil, err
		}
		messages = append(messages, msg)
		repositoryNames = append(repositoryNames, repo.GetFullName())
	}

	scanAt := time.Now()
	if err := c.repository.InitializeGitleaksRepositories(ctx, req.ProjectId, req.GithubSettingId, repositoryNames, scanAt); err != nil {
		if errors.Is(err, db.ErrCodeScanAlreadyStarted) {
			return nil, status.Error(codes.ResourceExhausted, err.Error())
		}
		c.logger.Errorf(ctx, "Failed to initialize gitleaks repository statuses: project_id=%d, github_setting_id=%d, err=%+v",
			req.ProjectId, req.GithubSettingId, err)
		return nil, fmt.Errorf("failed to initialize gitleaks repository statuses")
	}

	var messageIDs []string
	var sentRepositoryNames []string
	var sendErrors []error
	for i, msg := range messages {
		repositoryName := repositoryNames[i]
		resp, err := c.sqs.Send(ctx, c.codeGitleaksQueueURL, msg)
		if err != nil {
			c.logger.Errorf(ctx, "Failed to send message for repository %s: project_id=%d, github_setting_id=%d, succeeded=%d before failure, err=%+v",
				repositoryName, req.ProjectId, req.GithubSettingId, len(sentRepositoryNames), err)
			sendErrors = append(sendErrors, errors.New("failed to send gitleaks message"))
			if _, updateErr := c.repository.UpsertGitleaksRepository(ctx, req.ProjectId, &code.GitleaksRepositoryForUpsert{
				GithubSettingId:    req.GithubSettingId,
				RepositoryFullName: repositoryName,
				Status:             code.Status_ERROR,
				StatusDetail:       sanitizeErrorMessage(err),
				ScanAt:             scanAt.Unix(),
			}); updateErr != nil {
				c.logger.Errorf(ctx, "Failed to update gitleaks repository status after send failure: project_id=%d, github_setting_id=%d, repository=%s, err=%+v",
					req.ProjectId, req.GithubSettingId, repositoryName, updateErr)
				sendErrors = append(sendErrors, errors.New("failed to update gitleaks repository status after send failure"))
			}
			continue
		}
		sentRepositoryNames = append(sentRepositoryNames, repositoryName)
		if resp == nil || resp.MessageId == nil {
			c.logger.Warnf(ctx, "SQS send succeeded without message ID: repository=%s, project_id=%d, github_setting_id=%d",
				repositoryName, req.ProjectId, req.GithubSettingId)
		} else {
			messageIDs = append(messageIDs, *resp.MessageId)
			c.logger.Debugf(ctx, "Sent gitleaks message for repository %s: project_id=%d, github_setting_id=%d, messageId=%s",
				repositoryName, req.ProjectId, req.GithubSettingId, *resp.MessageId)
		}
	}

	if err := c.repository.RefreshGitleaksSettingStatus(ctx, req.ProjectId, req.GithubSettingId, nil); err != nil {
		return nil, err
	}

	c.logger.Infof(ctx, "Invoke gitleaks scan: project_id=%d, github_setting_id=%d, attempted=%d, succeeded=%d, messageIds: %v, repositories: %v",
		req.ProjectId, req.GithubSettingId, len(repos), len(sentRepositoryNames), messageIDs, sentRepositoryNames)
	if len(sendErrors) > 0 && len(sentRepositoryNames) == 0 {
		return nil, errors.Join(sendErrors...)
	}
	return &empty.Empty{}, nil
}

func (c *CodeService) InvokeScanDependency(ctx context.Context, req *code.InvokeScanDependencyRequest) (*empty.Empty, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	data, err := c.repository.GetDependencySetting(ctx, req.ProjectId, req.GithubSettingId)
	if err != nil {
		return nil, err
	}

	started, err := c.repository.TryStartCodeScan(ctx, req.ProjectId, req.GithubSettingId, "dependency")
	if err != nil {
		return nil, err
	}
	if !started {
		return nil, status.Error(codes.ResourceExhausted, "code scan is already running or the project scan budget is exhausted")
	}

	ctx = github.WithRepositoryBudget(db.WithCodeScanPreparation(ctx))

	// Get list of repositories filtered by DependencySetting (RepositoryPattern)
	repos, err := c.listDependencyTargetRepository(ctx, req.ProjectId, req.GithubSettingId)
	if err == nil && len(repos) > 100 {
		err = status.Error(codes.ResourceExhausted, "too many repositories for one code scan (maximum 100)")
	}
	if err != nil {
		c.logger.Errorf(ctx, "Error listing repositories for dependency: project_id=%d, github_setting_id=%d, err=%+v", req.ProjectId, req.GithubSettingId, err)
		if _, updateErr := c.repository.UpsertDependencySetting(ctx, &code.DependencySettingForUpsert{
			GithubSettingId:   data.CodeGitHubSettingID,
			CodeDataSourceId:  data.CodeDataSourceID,
			ProjectId:         data.ProjectID,
			RepositoryPattern: data.RepositoryPattern,
			Status:            code.Status_ERROR,
			StatusDetail:      sanitizeErrorMessage(err),
			ScanAt:            data.ScanAt.Unix(),
		}); updateErr != nil {
			c.logger.Errorf(ctx, "Failed to update status to ERROR: project_id=%d, github_setting_id=%d, err=%+v", req.ProjectId, req.GithubSettingId, updateErr)
			return nil, fmt.Errorf("failed to update status: %w", updateErr)
		}
		return nil, fmt.Errorf("listing repositories: %w", err)
	}

	if len(repos) == 0 {
		c.logger.Warnf(ctx, "No repositories found for dependency scan: project_id=%d, github_setting_id=%d (filter may exclude all repositories)", req.ProjectId, req.GithubSettingId)
		return &empty.Empty{}, nil
	}

	messages := make([]*message.CodeQueueMessage, 0, len(repos))
	repositoryNames := make([]string, 0, len(repos))
	for _, repo := range repos {
		if repo == nil || repo.FullName == nil || repo.GetFullName() == "" {
			return nil, fmt.Errorf("repository full name is required")
		}
		msg, err := buildCodeQueueMessage(data.CodeGitHubSettingID, data.ProjectID, req.ScanOnly, false, repo)
		if err != nil {
			c.logger.Errorf(ctx, "Failed to build dependency message: project_id=%d, github_setting_id=%d, repo_id=%v, err=%+v",
				req.ProjectId, req.GithubSettingId, repo.GetID(), err)
			return nil, err
		}
		messages = append(messages, msg)
		repositoryNames = append(repositoryNames, repo.GetFullName())
	}

	scanAt := time.Now()
	if err := c.repository.InitializeDependencyRepositories(ctx, req.ProjectId, req.GithubSettingId, repositoryNames, scanAt); err != nil {
		if errors.Is(err, db.ErrCodeScanAlreadyStarted) {
			return nil, status.Error(codes.ResourceExhausted, err.Error())
		}
		c.logger.Errorf(ctx, "Failed to initialize dependency repository statuses: project_id=%d, github_setting_id=%d, err=%+v",
			req.ProjectId, req.GithubSettingId, err)
		return nil, fmt.Errorf("failed to initialize dependency repository statuses")
	}

	var messageIDs []string
	var sentRepositoryNames []string
	var sendErrors []error
	for i, msg := range messages {
		repositoryName := repositoryNames[i]
		resp, err := c.sqs.Send(ctx, c.codeDependencyQueueURL, msg)
		if err != nil {
			c.logger.Errorf(ctx, "Failed to send message for repository %s: project_id=%d, github_setting_id=%d, succeeded=%d before failure, err=%+v",
				repositoryName, req.ProjectId, req.GithubSettingId, len(sentRepositoryNames), err)
			sendErrors = append(sendErrors, errors.New("failed to send dependency message"))
			if _, updateErr := c.repository.UpsertDependencyRepository(ctx, req.ProjectId, &code.DependencyRepositoryForUpsert{
				GithubSettingId:    req.GithubSettingId,
				RepositoryFullName: repositoryName,
				Status:             code.Status_ERROR,
				StatusDetail:       sanitizeErrorMessage(err),
				ScanAt:             scanAt.Unix(),
			}); updateErr != nil {
				c.logger.Errorf(ctx, "Failed to update dependency repository status after send failure: project_id=%d, github_setting_id=%d, repository=%s, err=%+v",
					req.ProjectId, req.GithubSettingId, repositoryName, updateErr)
				sendErrors = append(sendErrors, errors.New("failed to update dependency repository status after send failure"))
			}
			continue
		}
		sentRepositoryNames = append(sentRepositoryNames, repositoryName)
		if resp == nil || resp.MessageId == nil {
			c.logger.Warnf(ctx, "SQS send succeeded without message ID: repository=%s, project_id=%d, github_setting_id=%d",
				repositoryName, req.ProjectId, req.GithubSettingId)
		} else {
			messageIDs = append(messageIDs, *resp.MessageId)
			c.logger.Debugf(ctx, "Sent dependency message for repository %s: project_id=%d, github_setting_id=%d, messageId=%s",
				repositoryName, req.ProjectId, req.GithubSettingId, *resp.MessageId)
		}
	}

	if err := c.repository.RefreshDependencySettingStatus(ctx, req.ProjectId, req.GithubSettingId, nil); err != nil {
		return nil, err
	}

	c.logger.Infof(ctx, "Invoke dependency scan: project_id=%d, github_setting_id=%d, attempted=%d, succeeded=%d, messageIds: %v, repositories: %v",
		req.ProjectId, req.GithubSettingId, len(repos), len(sentRepositoryNames), messageIDs, sentRepositoryNames)
	if len(sendErrors) > 0 && len(sentRepositoryNames) == 0 {
		return nil, errors.Join(sendErrors...)
	}
	return &empty.Empty{}, nil
}

func (c *CodeService) InvokeScanCodeScan(ctx context.Context, req *code.InvokeScanCodeScanRequest) (*empty.Empty, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	data, err := c.repository.GetCodeScanSetting(ctx, req.ProjectId, req.GithubSettingId)
	if err != nil {
		return nil, err
	}

	started, err := c.repository.TryStartCodeScan(ctx, req.ProjectId, req.GithubSettingId, "codescan")
	if err != nil {
		return nil, err
	}
	if !started {
		return nil, status.Error(codes.ResourceExhausted, "code scan is already running or the project scan budget is exhausted")
	}

	ctx = github.WithRepositoryBudget(db.WithCodeScanPreparation(ctx))

	// Get list of repositories filtered by CodeScanSetting (RepositoryPattern, ScanPublic/Internal/Private, etc.)
	repos, err := c.listCodescanTargetRepository(ctx, req.ProjectId, req.GithubSettingId)
	if err == nil && len(repos) > 100 {
		err = status.Error(codes.ResourceExhausted, "too many repositories for one code scan (maximum 100)")
	}
	if err != nil {
		c.logger.Errorf(ctx, "Error listing repositories for codescan: project_id=%d, github_setting_id=%d, err=%+v", req.ProjectId, req.GithubSettingId, err)
		if _, updateErr := c.repository.UpsertCodeScanSetting(ctx, &code.CodeScanSettingForUpsert{
			GithubSettingId:   data.CodeGitHubSettingID,
			CodeDataSourceId:  data.CodeDataSourceID,
			ProjectId:         data.ProjectID,
			RepositoryPattern: data.RepositoryPattern,
			ScanPublic:        data.ScanPublic,
			ScanInternal:      data.ScanInternal,
			ScanPrivate:       data.ScanPrivate,
			Status:            code.Status_ERROR,
			StatusDetail:      sanitizeErrorMessage(err),
			ScanAt:            data.ScanAt.Unix(),
		}); updateErr != nil {
			c.logger.Errorf(ctx, "Failed to update status to ERROR: project_id=%d, github_setting_id=%d, err=%+v", req.ProjectId, req.GithubSettingId, updateErr)
			return nil, fmt.Errorf("failed to update status: %w", updateErr)
		}
		return nil, fmt.Errorf("listing repositories: %w", err)
	}

	if len(repos) == 0 {
		c.logger.Warnf(ctx, "No repositories found for scanning: project_id=%d, github_setting_id=%d (this may be expected if filter criteria exclude all repositories)",
			req.ProjectId, req.GithubSettingId)
		return &empty.Empty{}, nil
	}

	messages := make([]*message.CodeQueueMessage, 0, len(repos))
	repositoryNames := make([]string, 0, len(repos))
	for _, repo := range repos {
		if repo == nil || repo.FullName == nil || repo.GetFullName() == "" {
			return nil, fmt.Errorf("repository full name is required")
		}
		msg, err := buildCodeQueueMessage(data.CodeGitHubSettingID, data.ProjectID, req.ScanOnly, false, repo)
		if err != nil {
			c.logger.Errorf(ctx, "Failed to build codescan message: project_id=%d, github_setting_id=%d, repo_id=%v, err=%+v",
				req.ProjectId, req.GithubSettingId, repo.GetID(), err)
			return nil, err
		}
		messages = append(messages, msg)
		repositoryNames = append(repositoryNames, repo.GetFullName())
	}

	scanAt := time.Now()
	if err := c.repository.InitializeCodeScanRepositories(ctx, req.ProjectId, req.GithubSettingId, repositoryNames, scanAt); err != nil {
		if errors.Is(err, db.ErrCodeScanAlreadyStarted) {
			return nil, status.Error(codes.ResourceExhausted, err.Error())
		}
		c.logger.Errorf(ctx, "Failed to initialize codescan repository statuses: project_id=%d, github_setting_id=%d, err=%+v",
			req.ProjectId, req.GithubSettingId, err)
		return nil, fmt.Errorf("failed to initialize codescan repository statuses")
	}

	var messageIDs []string
	var sentRepositoryNames []string
	var sendErrors []error
	for i, msg := range messages {
		repositoryName := repositoryNames[i]
		resp, err := c.sqs.Send(ctx, c.codeCodeScanQueueURL, msg)
		if err != nil {
			c.logger.Errorf(ctx, "Failed to send message for repository %s: project_id=%d, github_setting_id=%d, succeeded=%d before failure, err=%+v",
				repositoryName, req.ProjectId, req.GithubSettingId, len(sentRepositoryNames), err)
			sendErrors = append(sendErrors, errors.New("failed to send code scan message"))
			if _, updateErr := c.repository.UpsertCodeScanRepository(ctx, req.ProjectId, &code.CodeScanRepositoryForUpsert{
				GithubSettingId:    req.GithubSettingId,
				RepositoryFullName: repositoryName,
				Status:             code.Status_ERROR,
				StatusDetail:       sanitizeErrorMessage(err),
				ScanAt:             scanAt.Unix(),
			}); updateErr != nil {
				c.logger.Errorf(ctx, "Failed to update repository status after send failure: project_id=%d, github_setting_id=%d, repository=%s, err=%+v",
					req.ProjectId, req.GithubSettingId, repositoryName, updateErr)
				sendErrors = append(sendErrors, errors.New("failed to update code scan repository status after send failure"))
			}
			continue
		}
		sentRepositoryNames = append(sentRepositoryNames, repositoryName)
		if resp == nil || resp.MessageId == nil {
			c.logger.Warnf(ctx, "SQS send succeeded without message ID: repository=%s, project_id=%d, github_setting_id=%d",
				repositoryName, req.ProjectId, req.GithubSettingId)
		} else {
			messageIDs = append(messageIDs, *resp.MessageId)
			c.logger.Debugf(ctx, "Sent message for repository %s: project_id=%d, github_setting_id=%d, messageId=%s",
				repositoryName, req.ProjectId, req.GithubSettingId, *resp.MessageId)
		}
	}

	if err := c.repository.RefreshCodeScanSettingStatus(ctx, req.ProjectId, req.GithubSettingId, nil); err != nil {
		return nil, err
	}

	c.logger.Infof(ctx, "Invoke scanned: project_id=%d, github_setting_id=%d, attempted=%d, succeeded=%d, messageIds: %v, repositories: %v", req.ProjectId, req.GithubSettingId, len(repos), len(sentRepositoryNames), messageIDs, sentRepositoryNames)
	if len(sendErrors) > 0 && len(sentRepositoryNames) == 0 {
		return nil, errors.Join(sendErrors...)
	}
	return &empty.Empty{}, nil
}

func (c *CodeService) InvokeScanAll(ctx context.Context, _ *empty.Empty) (*empty.Empty, error) {
	ctx = db.WithScheduledCodeScan(ctx)
	listGitleaks, err := c.repository.ListGitleaksSetting(ctx, 0)
	if err != nil {
		return nil, err
	}
	for _, g := range *listGitleaks {
		if zero.IsZeroVal(g.ProjectID) || zero.IsZeroVal(g.CodeDataSourceID) {
			continue
		}
		if resp, err := c.projectClient.IsActive(ctx, &project.IsActiveRequest{ProjectId: g.ProjectID}); err != nil {
			c.logger.Errorf(ctx, "Failed to project.IsActive API, err=%+v", err)
			return nil, err
		} else if !resp.Active {
			c.logger.Infof(ctx, "Skip deactive project, project_id=%d", g.ProjectID)
			continue
		}
		if _, err := c.InvokeScanGitleaks(ctx, &code.InvokeScanGitleaksRequest{
			GithubSettingId: g.CodeGitHubSettingID,
			ProjectId:       g.ProjectID,
			ScanOnly:        true,
		}); err != nil {
			c.logger.Errorf(ctx, "InvokeScanGitleaks error: project_id=%d, code_github_setting_id=%d, err=%+v (skipping this setting)", g.ProjectID, g.CodeGitHubSettingID, err)
			continue
		}
	}
	listDependency, err := c.repository.ListDependencySetting(ctx, 0)
	if err != nil {
		return nil, err
	}
	for _, g := range *listDependency {
		if zero.IsZeroVal(g.ProjectID) || zero.IsZeroVal(g.CodeDataSourceID) {
			continue
		}
		if resp, err := c.projectClient.IsActive(ctx, &project.IsActiveRequest{ProjectId: g.ProjectID}); err != nil {
			c.logger.Errorf(ctx, "Failed to project.IsActive API, err=%+v", err)
			return nil, err
		} else if !resp.Active {
			c.logger.Infof(ctx, "Skip deactive project, project_id=%d", g.ProjectID)
			continue
		}
		if _, err := c.InvokeScanDependency(ctx, &code.InvokeScanDependencyRequest{
			GithubSettingId: g.CodeGitHubSettingID,
			ProjectId:       g.ProjectID,
			ScanOnly:        true,
		}); err != nil {
			c.logger.Errorf(ctx, "InvokeScanDependency error: project_id=%d, code_github_setting_id=%d, err=%+v (skipping this setting)", g.ProjectID, g.CodeGitHubSettingID, err)
			continue
		}
	}
	listCodeScan, err := c.repository.ListCodeScanSetting(ctx, 0)
	if err != nil {
		return nil, err
	}
	for _, codescan := range *listCodeScan {
		if codescan.ProjectID == 0 || codescan.CodeDataSourceID == 0 {
			continue
		}
		if resp, err := c.projectClient.IsActive(ctx, &project.IsActiveRequest{ProjectId: codescan.ProjectID}); err != nil {
			c.logger.Errorf(ctx, "Failed to project.IsActive API, err=%+v", err)
			return nil, err
		} else if !resp.Active {
			c.logger.Infof(ctx, "Skip deactive project, project_id=%d", codescan.ProjectID)
			continue
		}
		if _, err := c.InvokeScanCodeScan(ctx, &code.InvokeScanCodeScanRequest{
			GithubSettingId: codescan.CodeGitHubSettingID,
			ProjectId:       codescan.ProjectID,
			ScanOnly:        true,
		}); err != nil {
			c.logger.Errorf(ctx, "InvokeScanCodeScan error: project_id=%d, code_github_setting_id=%d, err=%+v (skipping this setting)", codescan.ProjectID, codescan.CodeGitHubSettingID, err)
			continue
		}
	}
	return &empty.Empty{}, nil
}

func (c *CodeService) PutCodeScanRepository(ctx context.Context, req *code.PutCodeScanRepositoryRequest) (*empty.Empty, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	// Upsert repository status
	_, err := c.repository.UpsertCodeScanRepository(ctx, req.ProjectId, req.CodeScanRepository)
	if err != nil {
		c.logger.Errorf(ctx, "PutCodeScanRepository: failed to upsert repository status (repository=%s, project_id=%d, github_setting_id=%d, status=%s, err=%+v)",
			req.CodeScanRepository.RepositoryFullName, req.ProjectId, req.CodeScanRepository.GithubSettingId, req.CodeScanRepository.Status.String(), err)
		return nil, err
	}
	c.logger.Infof(ctx, "PutCodeScanRepository: project_id=%d, github_setting_id=%d, repository=%s, status=%s",
		req.ProjectId, req.CodeScanRepository.GithubSettingId, req.CodeScanRepository.RepositoryFullName, req.CodeScanRepository.Status.String())
	c.logger.Debugf(ctx, "PutCodeScanRepository: status_detail=%s", req.CodeScanRepository.StatusDetail)
	return &empty.Empty{}, nil
}

func (c *CodeService) PutGitleaksRepository(ctx context.Context, req *code.PutGitleaksRepositoryRequest) (*empty.Empty, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	if _, err := c.repository.UpsertGitleaksRepository(ctx, req.ProjectId, req.GitleaksRepository); err != nil {
		c.logger.Errorf(ctx, "PutGitleaksRepository: failed to upsert repository status (repository=%s, project_id=%d, github_setting_id=%d, status=%s, err=%+v)",
			req.GitleaksRepository.RepositoryFullName, req.ProjectId, req.GitleaksRepository.GithubSettingId, req.GitleaksRepository.Status.String(), err)
		return nil, err
	}
	c.logger.Infof(ctx, "PutGitleaksRepository: project_id=%d, github_setting_id=%d, repository=%s, status=%s",
		req.ProjectId, req.GitleaksRepository.GithubSettingId, req.GitleaksRepository.RepositoryFullName, req.GitleaksRepository.Status.String())
	c.logger.Debugf(ctx, "PutGitleaksRepository: status_detail=%s", req.GitleaksRepository.StatusDetail)
	return &empty.Empty{}, nil
}

func (c *CodeService) PutDependencyRepository(ctx context.Context, req *code.PutDependencyRepositoryRequest) (*empty.Empty, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	if _, err := c.repository.UpsertDependencyRepository(ctx, req.ProjectId, req.DependencyRepository); err != nil {
		c.logger.Errorf(ctx, "PutDependencyRepository: failed to upsert repository status (repository=%s, project_id=%d, github_setting_id=%d, status=%s, err=%+v)",
			req.DependencyRepository.RepositoryFullName, req.ProjectId, req.DependencyRepository.GithubSettingId, req.DependencyRepository.Status.String(), err)
		return nil, err
	}
	c.logger.Infof(ctx, "PutDependencyRepository: project_id=%d, github_setting_id=%d, repository=%s, status=%s",
		req.ProjectId, req.DependencyRepository.GithubSettingId, req.DependencyRepository.RepositoryFullName, req.DependencyRepository.Status.String())
	c.logger.Debugf(ctx, "PutDependencyRepository: status_detail=%s", req.DependencyRepository.StatusDetail)
	return &empty.Empty{}, nil
}

func (c *CodeService) buildGitHubSettingForRepositoryList(ctx context.Context, gitHubSetting *model.CodeGitHubSetting, projectID, githubSettingID uint32) (*code.GitHubSetting, error) {
	protoGitHubSetting := convertGitHubSetting(gitHubSetting, nil, nil, nil, nil, false)
	if gitHubSetting.AuthMode == code.GitHubAuthModeGitHubApp {
		if gitHubSetting.VerificationStatus != code.GitHubVerificationStatusSuccess {
			return nil, fmt.Errorf("github app installation is not verified: project_id=%d, github_setting_id=%d", projectID, githubSettingID)
		}
		if !c.githubClient.SupportsGitHubApp() {
			return nil, fmt.Errorf("github app auth is not configured")
		}
		protoGitHubSetting.PersonalAccessToken = ""
		return protoGitHubSetting, nil
	}

	if gitHubSetting.PersonalAccessToken == "" {
		c.logger.Warnf(ctx, "PersonalAccessToken is empty for github_setting_id=%d", githubSettingID)
		return protoGitHubSetting, nil
	}
	decryptedPAT, err := decryptWithBase64(&c.cipherBlock, gitHubSetting.PersonalAccessToken)
	if err != nil {
		c.logger.Errorf(ctx, "Failed to decrypt PAT: err=%+v", err)
		return nil, fmt.Errorf("failed to decrypt PAT: %w", err)
	}
	if decryptedPAT == "" {
		c.logger.Errorf(ctx, "Failed to decrypt PAT: decrypted PAT is empty, project_id=%d, github_setting_id=%d", projectID, githubSettingID)
		return nil, fmt.Errorf("decrypted PAT is empty")
	}
	protoGitHubSetting.PersonalAccessToken = decryptedPAT
	return protoGitHubSetting, nil
}

// listGitleaksTargetRepository lists repositories filtered by GitleaksSetting (internal function)
func (c *CodeService) listGitleaksTargetRepository(ctx context.Context, projectID, githubSettingID uint32) ([]*ghub.Repository, error) {
	// Get GitHub setting to use for API call
	githubSetting, err := c.repository.GetGitHubSetting(ctx, projectID, githubSettingID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return []*ghub.Repository{}, nil
		}
		return nil, err
	}

	// Get GitleaksSetting from database to use saved filter options
	gitleaksSetting, err := c.repository.GetGitleaksSetting(ctx, projectID, githubSettingID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.logger.Errorf(ctx, "GitleaksSetting not found: project_id=%d, github_setting_id=%d", projectID, githubSettingID)
			return nil, fmt.Errorf("gitleaks setting not found: project_id=%d, github_setting_id=%d", projectID, githubSettingID)
		}
		return nil, err
	}

	protoGitHubSetting, err := c.buildGitHubSettingForRepositoryList(ctx, githubSetting, projectID, githubSettingID)
	if err != nil {
		return nil, err
	}

	// Call GitHub API to list repositories
	repos, err := c.githubClient.ListRepository(ctx, protoGitHubSetting, "")
	if err != nil {
		return nil, err
	}

	// Apply size-based and excluded repository filtering
	repos = github.FilterExcludedRepositories(repos, c.limitRepositorySizeKb)

	// Apply filter options based on GitleaksSetting
	if gitleaksSetting != nil {
		filterOpts := &github.FilterOptions{
			RepositoryPattern: gitleaksSetting.RepositoryPattern,
			ScanPublic:        gitleaksSetting.ScanPublic,
			ScanInternal:      gitleaksSetting.ScanInternal,
			ScanPrivate:       gitleaksSetting.ScanPrivate,
		}
		repos = github.ApplyFilters(repos, filterOpts)
	}

	return repos, nil
}

// listDependencyTargetRepository lists repositories filtered by DependencySetting (internal function)
func (c *CodeService) listDependencyTargetRepository(ctx context.Context, projectID, githubSettingID uint32) ([]*ghub.Repository, error) {
	// Get GitHub setting to use for API call
	githubSetting, err := c.repository.GetGitHubSetting(ctx, projectID, githubSettingID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return []*ghub.Repository{}, nil
		}
		return nil, err
	}

	// Get DependencySetting from database to use saved filter options
	dependencySetting, err := c.repository.GetDependencySetting(ctx, projectID, githubSettingID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.logger.Errorf(ctx, "DependencySetting not found: project_id=%d, github_setting_id=%d", projectID, githubSettingID)
			return nil, fmt.Errorf("dependency setting not found: project_id=%d, github_setting_id=%d", projectID, githubSettingID)
		}
		return nil, err
	}

	protoGitHubSetting, err := c.buildGitHubSettingForRepositoryList(ctx, githubSetting, projectID, githubSettingID)
	if err != nil {
		return nil, err
	}

	// Call GitHub API to list repositories
	repos, err := c.githubClient.ListRepository(ctx, protoGitHubSetting, "")
	if err != nil {
		return nil, err
	}

	// Apply name pattern filter based on DependencySetting
	if dependencySetting != nil {
		repos = github.FilterByNamePattern(repos, dependencySetting.RepositoryPattern)
	}

	return repos, nil
}

// ListCodescanTargetRepository lists repositories filtered by CodeScanSetting (RPC handler)
func (c *CodeService) ListCodescanTargetRepository(ctx context.Context, req *code.ListCodescanTargetRepositoryRequest) (*code.ListCodescanTargetRepositoryResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	repos, err := c.listCodescanTargetRepository(ctx, req.ProjectId, req.GithubSettingId)
	if err != nil {
		return nil, err
	}
	// Convert GitHub repositories to response format
	repositoryList := code.ListCodescanTargetRepositoryResponse{}
	for _, repo := range repos {
		repositoryList.Repository = append(repositoryList.Repository, convertGitHubRepository(repo))
	}
	return &repositoryList, nil
}

// listCodescanTargetRepository lists repositories filtered by CodeScanSetting (internal function)
func (c *CodeService) listCodescanTargetRepository(ctx context.Context, projectID, githubSettingID uint32) ([]*ghub.Repository, error) {
	// Get GitHub setting to use for API call
	githubSetting, err := c.repository.GetGitHubSetting(ctx, projectID, githubSettingID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return []*ghub.Repository{}, nil
		}
		return nil, err
	}
	// Get CodeScanSetting from database to use saved filter options
	codeScanSetting, err := c.repository.GetCodeScanSetting(ctx, projectID, githubSettingID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.logger.Errorf(ctx, "CodeScanSetting not found: project_id=%d, github_setting_id=%d", projectID, githubSettingID)
			return nil, fmt.Errorf("code scan setting not found: project_id=%d, github_setting_id=%d", projectID, githubSettingID)
		}
		return nil, err
	}

	protoGitHubSetting, err := c.buildGitHubSettingForRepositoryList(ctx, githubSetting, projectID, githubSettingID)
	if err != nil {
		return nil, err
	}

	// Call GitHub API to list repositories
	repos, err := c.githubClient.ListRepository(ctx, protoGitHubSetting, "")
	if err != nil {
		return nil, err
	}

	// Apply size-based filtering
	repos = github.FilterExcludedRepositories(repos, c.limitRepositorySizeKb)

	// Apply filter options based on CodeScanSetting
	if codeScanSetting != nil {
		filterOpts := &github.FilterOptions{
			RepositoryPattern: codeScanSetting.RepositoryPattern,
			ScanPublic:        codeScanSetting.ScanPublic,
			ScanInternal:      codeScanSetting.ScanInternal,
			ScanPrivate:       codeScanSetting.ScanPrivate,
		}
		repos = github.ApplyFilters(repos, filterOpts)
	}

	return repos, nil
}

func convertGitHubRepository(repo *ghub.Repository) *code.GitHubRepository {
	if repo == nil {
		return &code.GitHubRepository{}
	}
	converted := code.GitHubRepository{
		Private: false,
	}
	if repo.ID != nil {
		converted.Id = *repo.ID
	}
	if repo.FullName != nil {
		converted.FullName = *repo.FullName
	}
	if repo.CloneURL != nil {
		converted.CloneUrl = *repo.CloneURL
	}
	if repo.Private != nil {
		converted.Private = *repo.Private
	}
	if repo.DefaultBranch != nil {
		converted.DefaultBranch = *repo.DefaultBranch
	}
	return &converted
}
