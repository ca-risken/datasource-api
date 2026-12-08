package db

import (
	"context"
	"errors"
	"reflect"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/ca-risken/datasource-api/proto/google"
	"gorm.io/gorm"
)

func TestUpsertGCP(t *testing.T) {
	cases := []struct {
		name         string
		settingName  string
		affectedRows int64
	}{
		{name: "create new setting", settingName: "initial name", affectedRows: 1},
		{name: "update existing setting", settingName: "updated name", affectedRows: 2},
	}
	insert := `INSERT INTO gcp ( name, project_id, gcp_project_id, verification_code ) VALUES (?, ?, ?, ?) ON DUPLICATE KEY UPDATE name=VALUES(name), gcp_project_id=VALUES(gcp_project_id), verification_code=VALUES(verification_code)`
	selectByProject := `select * from gcp where project_id=? and gcp_project_id=?`
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client, mock, err := newDBMock()
			if err != nil {
				t.Fatal(err)
			}
			mock.ExpectExec("^"+regexp.QuoteMeta(insert)+"$").
				WithArgs(c.settingName, 1, "cloud-project", "valid-code").
				WillReturnResult(sqlmock.NewResult(1001, c.affectedRows))
			mock.ExpectQuery(regexp.QuoteMeta(selectByProject)).
				WithArgs(1, "cloud-project").
				WillReturnRows(sqlmock.NewRows([]string{"gcp_id", "project_id", "gcp_project_id", "name"}).
					AddRow(1001, 1, "cloud-project", c.settingName))

			got, err := client.UpsertGCP(context.Background(), 1, &google.GCPForUpsert{
				GcpProjectId: "cloud-project", Name: c.settingName, VerificationCode: "valid-code",
			})
			if err != nil {
				t.Fatal(err)
			}
			if got.GCPID != 1001 || got.ProjectID != 1 || got.Name != c.settingName {
				t.Fatalf("unexpected saved setting: %+v", got)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestUpdateGCPByID(t *testing.T) {
	cases := []struct {
		name        string
		hasOwner    bool
		changedRows int64
		wantErr     error
	}{
		{name: "owner update", hasOwner: true, changedRows: 1},
		{name: "same values", hasOwner: true},
		{name: "other project or missing ID", wantErr: gorm.ErrRecordNotFound},
	}
	selectByID := `select * from gcp where project_id=? and gcp_id=?`
	update := `UPDATE gcp SET name = ?, gcp_project_id = ?, verification_code = ? WHERE project_id = ? AND gcp_id = ?`
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client, mock, err := newDBMock()
			if err != nil {
				t.Fatal(err)
			}
			mock.ExpectExec("^"+regexp.QuoteMeta(update)+"$").
				WithArgs("updated name", "cloud-project", "valid-code", 1, 1001).
				WillReturnResult(sqlmock.NewResult(0, c.changedRows))
			rows := sqlmock.NewRows([]string{"gcp_id", "project_id", "name"})
			if c.hasOwner {
				rows.AddRow(1001, 1, "updated name")
			}
			mock.ExpectQuery("^"+regexp.QuoteMeta(selectByID)+"$").
				WithArgs(1, 1001).WillReturnRows(rows)

			got, err := client.UpdateGCPByID(context.Background(), 1, &google.GCPForUpsert{
				GcpId: 1001, GcpProjectId: "cloud-project", Name: "updated name", VerificationCode: "valid-code",
			})
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("want error %v, got %v", c.wantErr, err)
			}
			if c.wantErr == nil && (got.GCPID != 1001 || got.ProjectID != 1 || got.Name != "updated name") {
				t.Fatalf("unexpected saved setting: %+v", got)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestListGCPScanErrorForNotify(t *testing.T) {
	cases := []struct {
		name        string
		want        []*GCPScanError
		wantErr     bool
		mockClosure func(mock sqlmock.Sqlmock)
	}{
		{
			name: "OK",
			want: []*GCPScanError{
				{GCPID: 1, GoogleDataSourceID: 1, DataSource: "google:portscan", ProjectID: 1, StatusDetail: "error detail"},
				{GCPID: 1, GoogleDataSourceID: 2, DataSource: "google:scc", ProjectID: 1, StatusDetail: "error detail"},
			},
			wantErr: false,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(selectListGCPScanError)).WillReturnRows(sqlmock.NewRows([]string{
					"gcp_id", "google_data_source_id", "data_source", "project_id", "status_detail"}).
					AddRow(uint32(1), uint32(1), "google:portscan", uint32(1), "error detail").
					AddRow(uint32(1), uint32(2), "google:scc", uint32(1), "error detail"))
			},
		},
		{
			name:    "NG DB error",
			want:    nil,
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(selectListGCPScanError)).WillReturnError(errors.New("DB error"))
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			db, mock, err := newDBMock()
			if err != nil {
				t.Fatal(err)
			}
			c.mockClosure(mock)
			got, err := db.ListGCPScanErrorForNotify(ctx)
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

func TestUpdateGCPErrorNotifiedAt(t *testing.T) {
	now := time.Now()
	type args struct {
		errNotifiedAt      time.Time
		gcpID              uint32
		googleDataSourceID uint32
		projectID          uint32
	}

	cases := []struct {
		name        string
		args        args
		wantErr     bool
		mockClosure func(mock sqlmock.Sqlmock)
	}{
		{
			name:    "OK",
			args:    args{errNotifiedAt: now, gcpID: 1, googleDataSourceID: 1, projectID: 1},
			wantErr: false,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(regexp.QuoteMeta(updateGCPErrorNotifiedAt)).WillReturnResult(sqlmock.NewResult(1, 1))
			},
		},
		{
			name:    "NG DB error",
			args:    args{errNotifiedAt: now, gcpID: 1, googleDataSourceID: 1, projectID: 1},
			wantErr: true,
			mockClosure: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(regexp.QuoteMeta(updateGCPErrorNotifiedAt)).WillReturnError(errors.New("DB error"))
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ctx := context.Background()
			db, mock, err := newDBMock()
			if err != nil {
				t.Fatal(err)
			}
			c.mockClosure(mock)
			err = db.UpdateGCPErrorNotifiedAt(ctx, c.args.errNotifiedAt, c.args.gcpID, c.args.googleDataSourceID, c.args.projectID)
			if err != nil && !c.wantErr {
				t.Fatalf("Unexpected error: %+v", err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
		})
	}
}
