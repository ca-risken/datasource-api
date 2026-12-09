package datasource

import (
	"context"
	"github.com/ca-risken/datasource-api/pkg/attackflow"
	"github.com/ca-risken/datasource-api/pkg/db"
	gcpmock "github.com/ca-risken/datasource-api/pkg/gcp/mocks"
	"github.com/ca-risken/datasource-api/pkg/model"
	"github.com/ca-risken/datasource-api/proto/datasource"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"testing"
)

type attackFlowRegistrationDB struct {
	dsDBClient
	records []model.GCP
}

func (d *attackFlowRegistrationDB) ListGCP(context.Context, uint32, uint32, string) (*[]model.GCP, error) {
	return &d.records, nil
}

var _ db.GoogleRepoInterface = (*attackFlowRegistrationDB)(nil)

func TestAttackFlowRejectsUnverifiedGCP(t *testing.T) {
	cases := []struct {
		name    string
		records []model.GCP
		verify  bool
	}{
		{name: "unregistered"}, {name: "foreign", records: []model.GCP{{ProjectID: 2, GCPProjectID: "cloud", VerificationCode: "code"}}},
		{name: "missing code", records: []model.GCP{{ProjectID: 1, GCPProjectID: "cloud"}}},
		{name: "verification mismatch", records: []model.GCP{{ProjectID: 1, GCPProjectID: "cloud", VerificationCode: "code"}}, verify: true},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			client := new(gcpmock.GcpServiceClient)
			if tt.verify {
				client.On("VerifyCode", mock.Anything, "cloud", "code").Return(false, nil).Once()
			}
			service := &DataSourceService{dbClient: &attackFlowRegistrationDB{records: tt.records}, gcpClient: client}
			_, err := service.AnalyzeAttackFlow(context.Background(), &datasource.AnalyzeAttackFlowRequest{ProjectId: 1, CloudType: attackflow.CLOUD_TYPE_GCP, CloudId: "cloud", ResourceName: "resource"})
			require.Equal(t, codes.PermissionDenied, status.Code(err))
			client.AssertNotCalled(t, "GetAsset", mock.Anything, mock.Anything, mock.Anything)
			client.AssertExpectations(t)
		})
	}
}
