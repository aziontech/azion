package delete

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"testing"

	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"

	msg "github.com/aziontech/azion-cli/messages/config/delete"
)

func init() {
	logger.New(zapcore.DebugLevel)
}

func mockConfirmYes(string) (string, error) {
	return "y", nil
}

func mockConfirmNo(string) (string, error) {
	return "n", nil
}

func mockGetAzionJson(confPath string) (*contracts.AzionApplicationOptions, error) {
	return &contracts.AzionApplicationOptions{
		Application: contracts.AzionJsonDataApplication{
			ID:   1234,
			Name: "test-application",
		},
		Function: []contracts.AzionJsonDataFunction{
			{
				ID:           5678,
				Name:         "test-function",
				InstanceID:   9012,
				InstanceName: "test-instance",
			},
		},
		RulesEngine: contracts.AzionJsonDataRulesEngine{
			Created: true,
			Rules: []contracts.AzionJsonDataRules{
				{
					Id:    3456,
					Name:  "test-rule",
					Phase: "request",
				},
			},
		},
		CacheSettings: []contracts.AzionJsonDataCacheSettings{
			{
				Id:   7890,
				Name: "test-cache-setting",
			},
		},
		Workloads: contracts.AzionJsonDataWorkload{
			Id:   1111,
			Name: "test-workload",
		},
		Bucket: "test-bucket",
		Firewalls: []contracts.AzionJsonDataFirewall{
			{
				Id:   2222,
				Name: "test-firewall",
				Rules: []contracts.AzionJsonDataFirewallRule{
					{
						Id:   3333,
						Name: "test-fw-rule",
					},
				},
			},
		},
		Connectors: []contracts.AzionJsonDataConnectors{
			{
				Id:   4444,
				Name: "test-connector",
			},
		},
	}, nil
}

// Mock without bucket for tests that don't need storage
func mockGetAzionJsonWithoutBucket(confPath string) (*contracts.AzionApplicationOptions, error) {
	return &contracts.AzionApplicationOptions{
		Application: contracts.AzionJsonDataApplication{
			ID:   1234,
			Name: "test-application",
		},
		Function: []contracts.AzionJsonDataFunction{
			{
				ID:           5678,
				Name:         "test-function",
				InstanceID:   9012,
				InstanceName: "test-instance",
			},
		},
		RulesEngine: contracts.AzionJsonDataRulesEngine{
			Created: true,
			Rules: []contracts.AzionJsonDataRules{
				{
					Id:    3456,
					Name:  "test-rule",
					Phase: "request",
				},
			},
		},
		CacheSettings: []contracts.AzionJsonDataCacheSettings{
			{
				Id:   7890,
				Name: "test-cache-setting",
			},
		},
		Workloads: contracts.AzionJsonDataWorkload{
			Id:   1111,
			Name: "test-workload",
		},
		Bucket: "", // No bucket
		Firewalls: []contracts.AzionJsonDataFirewall{
			{
				Id:   2222,
				Name: "test-firewall",
				Rules: []contracts.AzionJsonDataFirewallRule{
					{
						Id:   3333,
						Name: "test-fw-rule",
					},
				},
			},
		},
		Connectors: []contracts.AzionJsonDataConnectors{
			{
				Id:   4444,
				Name: "test-connector",
			},
		},
	}, nil
}

func mockGetEmptyAzionJson(confPath string) (*contracts.AzionApplicationOptions, error) {
	return &contracts.AzionApplicationOptions{}, nil
}

func mockGetAzionJsonError(confPath string) (*contracts.AzionApplicationOptions, error) {
	return nil, errors.New("error reading azion.json")
}

func mockGetAzionJsonNotFound(confPath string) (*contracts.AzionApplicationOptions, error) {
	return nil, errors.New("open azion/azion.json: no such file or directory")
}

func mockWriteFileSuccess(filename string, data []byte, perm fs.FileMode) error {
	return nil
}

func mockWriteFileError(filename string, data []byte, perm fs.FileMode) error {
	return errors.New("error writing file")
}

func mockGetWorkDirSuccess() (string, error) {
	return "/tmp", nil
}

func mockGetWorkDirError() (string, error) {
	return "", errors.New("error getting working directory")
}

func TestConfigDelete(t *testing.T) {
	tests := []struct {
		name           string
		force          bool
		mockAzion      func(confPath string) (*contracts.AzionApplicationOptions, error)
		mockAskInput   func(string) (string, error)
		mockWriteFile  func(filename string, data []byte, perm fs.FileMode) error
		mockWorkDir    func() (string, error)
		statusCode     int
		expectError    bool
		expectedOutput string
	}{
		{
			name:           "delete all resources with force flag",
			force:          true,
			mockAzion:      mockGetAzionJsonWithoutBucket,
			mockAskInput:   nil, // not needed with force
			mockWriteFile:  mockWriteFileSuccess,
			mockWorkDir:    mockGetWorkDirSuccess,
			statusCode:     204,
			expectError:    false,
			expectedOutput: msg.DeleteSuccess,
		},
		{
			name:           "delete with user confirmation",
			force:          false,
			mockAzion:      mockGetAzionJsonWithoutBucket,
			mockAskInput:   mockConfirmYes,
			mockWriteFile:  mockWriteFileSuccess,
			mockWorkDir:    mockGetWorkDirSuccess,
			statusCode:     204,
			expectError:    false,
			expectedOutput: msg.DeleteSuccess,
		},
		{
			name:           "user aborts deletion",
			force:          false,
			mockAzion:      mockGetAzionJson,
			mockAskInput:   mockConfirmNo,
			mockWriteFile:  mockWriteFileSuccess,
			mockWorkDir:    mockGetWorkDirSuccess,
			statusCode:     0,
			expectError:    false,
			expectedOutput: msg.DeletionAborted,
		},
		{
			name:           "no resources to delete",
			force:          true,
			mockAzion:      mockGetEmptyAzionJson,
			mockAskInput:   nil,
			mockWriteFile:  mockWriteFileSuccess,
			mockWorkDir:    mockGetWorkDirSuccess,
			statusCode:     0,
			expectError:    false,
			expectedOutput: "No resources found in azion.json to delete\n",
		},
		{
			name:           "azion.json not found",
			force:          true,
			mockAzion:      mockGetAzionJsonNotFound,
			mockAskInput:   nil,
			mockWriteFile:  mockWriteFileSuccess,
			mockWorkDir:    mockGetWorkDirSuccess,
			statusCode:     0,
			expectError:    true,
			expectedOutput: "",
		},
		{
			name:           "error reading azion.json",
			force:          true,
			mockAzion:      mockGetAzionJsonError,
			mockAskInput:   nil,
			mockWriteFile:  mockWriteFileSuccess,
			mockWorkDir:    mockGetWorkDirSuccess,
			statusCode:     0,
			expectError:    true,
			expectedOutput: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}

			// Register mock responses for various API calls
			if tt.statusCode == 204 {
				// List request phase rules - return the rule that needs to be deleted
				mock.Register(
					httpmock.REST("GET", "workspace/applications/1234/request_rules"),
					httpmock.StatusStringResponse(200, `{"count":1,"results":[{"id":3456,"name":"test-rule","active":true}]}`),
				)
				// List response phase rules - return empty
				mock.Register(
					httpmock.REST("GET", "workspace/applications/1234/response_rules"),
					httpmock.StatusStringResponse(200, `{"count":0,"results":[]}`),
				)
				// Rules Engine delete
				mock.Register(
					httpmock.REST("DELETE", "workspace/applications/1234/request_rules/3456"),
					httpmock.StatusStringResponse(tt.statusCode, ""),
				)
				// List firewall rules
				mock.Register(
					httpmock.REST("GET", "workspace/firewalls/2222/request_rules"),
					httpmock.StatusStringResponse(200, `{"count":1,"results":[{"id":3333,"name":"test-fw-rule","active":true}]}`),
				)
				// Firewall rule delete
				mock.Register(
					httpmock.REST("DELETE", "workspace/firewalls/2222/request_rules/3333"),
					httpmock.StatusStringResponse(tt.statusCode, ""),
				)
				// List function instances
				mock.Register(
					httpmock.REST("GET", "workspace/applications/1234/functions"),
					httpmock.StatusStringResponse(200, `{"count":1,"results":[{"id":9012,"name":"test-instance","function":5678}]}`),
				)
				// Function Instance delete
				mock.Register(
					httpmock.REST("DELETE", "workspace/applications/1234/functions/9012"),
					httpmock.StatusStringResponse(tt.statusCode, ""),
				)
				// List cache settings
				mock.Register(
					httpmock.REST("GET", "workspace/applications/1234/cache_settings"),
					httpmock.StatusStringResponse(200, `{"count":1,"results":[{"id":7890,"name":"test-cache-setting"}]}`),
				)
				// Cache Setting delete
				mock.Register(
					httpmock.REST("DELETE", "workspace/applications/1234/cache_settings/7890"),
					httpmock.StatusStringResponse(tt.statusCode, ""),
				)
				// Application delete
				mock.Register(
					httpmock.REST("DELETE", "workspace/applications/1234"),
					httpmock.StatusStringResponse(tt.statusCode, ""),
				)
				// Function delete
				mock.Register(
					httpmock.REST("DELETE", "workspace/functions/5678"),
					httpmock.StatusStringResponse(tt.statusCode, ""),
				)
				// Workload delete
				mock.Register(
					httpmock.REST("DELETE", "workspace/workloads/1111"),
					httpmock.StatusStringResponse(tt.statusCode, ""),
				)
				// Firewall delete
				mock.Register(
					httpmock.REST("DELETE", "workspace/firewalls/2222"),
					httpmock.StatusStringResponse(tt.statusCode, ""),
				)
				// Connector delete
				mock.Register(
					httpmock.REST("DELETE", "workspace/connectors/4444"),
					httpmock.StatusStringResponse(tt.statusCode, ""),
				)
				// Storage bucket delete - this is more complex, skip for now
			}

			f, stdout, _ := testutils.NewFactory(mock)

			deleteCmd := NewDeleteCmd(f)
			deleteCmd.GetAzion = tt.mockAzion
			if tt.mockAskInput != nil {
				deleteCmd.AskInput = tt.mockAskInput
			}
			deleteCmd.WriteFile = tt.mockWriteFile
			deleteCmd.GetWorkDir = tt.mockWorkDir

			cobraCmd := NewCobraCmd(deleteCmd)

			if tt.force {
				cobraCmd.SetArgs([]string{"--force"})
			}

			_, err := cobraCmd.ExecuteC()
			if tt.expectError {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Contains(t, stdout.String(), tt.expectedOutput)
			}
		})
	}
}

func TestResetAzionJson(t *testing.T) {
	tests := []struct {
		name          string
		mockWriteFile func(filename string, data []byte, perm fs.FileMode) error
		mockWorkDir   func() (string, error)
		expectError   bool
	}{
		{
			name:          "reset azion.json success",
			mockWriteFile: mockWriteFileSuccess,
			mockWorkDir:   mockGetWorkDirSuccess,
			expectError:   false,
		},
		{
			name:          "reset azion.json write error",
			mockWriteFile: mockWriteFileError,
			mockWorkDir:   mockGetWorkDirSuccess,
			expectError:   true,
		},
		{
			name:          "reset azion.json workdir error",
			mockWriteFile: mockWriteFileSuccess,
			mockWorkDir:   mockGetWorkDirError,
			expectError:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, _, _ := testutils.NewFactory(nil)

			deleteCmd := NewDeleteCmd(f)
			deleteCmd.WriteFile = tt.mockWriteFile
			deleteCmd.GetWorkDir = tt.mockWorkDir

			err := deleteCmd.resetAzionJson("azion", &contracts.AzionApplicationOptions{})
			if tt.expectError {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

// A project whose azion.json tracks nothing but a WAF still has something to
// delete, and a WAF that is already gone does not fail the command.
func TestConfigDelete_WAFs(t *testing.T) {
	for _, status := range []int{204, 404} {
		t.Run(fmt.Sprintf("WAF delete answers %d", status), func(t *testing.T) {
			mock := &httpmock.Registry{}
			deleted := false
			mock.Register(
				httpmock.REST("DELETE", "workspace/wafs/7"),
				func(req *http.Request) (*http.Response, error) {
					deleted = true
					return httpmock.StatusStringResponse(status, "")(req)
				},
			)

			f, stdout, _ := testutils.NewFactory(mock)
			deleteCmd := NewDeleteCmd(f)
			deleteCmd.GetAzion = func(string) (*contracts.AzionApplicationOptions, error) {
				return &contracts.AzionApplicationOptions{
					WAFs: []contracts.AzionJsonDataWAF{{Id: 7, Name: "storefront-waf"}},
				}, nil
			}
			deleteCmd.WriteFile = mockWriteFileSuccess
			deleteCmd.GetWorkDir = mockGetWorkDirSuccess

			cobraCmd := NewCobraCmd(deleteCmd)
			cobraCmd.SetArgs([]string{"--force"})

			_, err := cobraCmd.ExecuteC()
			require.NoError(t, err)
			assert.True(t, deleted, "the WAF delete endpoint was not called")
			assert.Contains(t, stdout.String(), msg.DeleteSuccess)
		})
	}
}

// A WAF whose deletion fails is still in the workspace, so azion.json keeps
// its id for the next run; the one that was deleted is dropped.
func TestConfigDelete_KeepsWAFThatFailedToDelete(t *testing.T) {
	mock := &httpmock.Registry{}
	mock.Register(httpmock.REST("DELETE", "workspace/wafs/7"), httpmock.StatusStringResponse(204, ""))
	mock.Register(httpmock.REST("DELETE", "workspace/wafs/8"), httpmock.StatusStringResponse(503, ""))

	f, _, _ := testutils.NewFactory(mock)
	deleteCmd := NewDeleteCmd(f)
	deleteCmd.GetAzion = func(string) (*contracts.AzionApplicationOptions, error) {
		return &contracts.AzionApplicationOptions{
			WAFs: []contracts.AzionJsonDataWAF{{Id: 7, Name: "gone"}, {Id: 8, Name: "stuck"}},
		}, nil
	}
	var written contracts.AzionApplicationOptions
	deleteCmd.WriteFile = func(_ string, data []byte, _ fs.FileMode) error {
		return json.Unmarshal(data, &written)
	}
	deleteCmd.GetWorkDir = mockGetWorkDirSuccess

	cobraCmd := NewCobraCmd(deleteCmd)
	cobraCmd.SetArgs([]string{"--force"})

	_, err := cobraCmd.ExecuteC()
	require.Error(t, err)
	assert.Equal(t, []contracts.AzionJsonDataWAF{{Id: 8, Name: "stuck"}}, written.WAFs)
}

// registerProjectMocks answers every call config delete makes for
// mockGetAzionJsonWithoutBucket, recording the order of the deletions.
// overrides replaces the status of the DELETE on the given path.
func registerProjectMocks(mock *httpmock.Registry, order *[]string, overrides map[string]int) {
	lists := map[string]string{
		"workspace/applications/1234/request_rules":  `{"count":1,"results":[{"id":3456,"name":"test-rule","active":true}]}`,
		"workspace/applications/1234/response_rules": `{"count":0,"results":[]}`,
		"workspace/firewalls/2222/request_rules":     `{"count":1,"results":[{"id":3333,"name":"test-fw-rule","active":true}]}`,
		"workspace/applications/1234/functions":      `{"count":1,"results":[{"id":9012,"name":"test-instance","function":5678}]}`,
		"workspace/applications/1234/cache_settings": `{"count":1,"results":[{"id":7890,"name":"test-cache-setting"}]}`,
	}
	for p, body := range lists {
		mock.Register(httpmock.REST("GET", p), httpmock.StatusStringResponse(200, body))
	}
	for _, p := range []string{
		"workspace/applications/1234/request_rules/3456",
		"workspace/firewalls/2222/request_rules/3333",
		"workspace/applications/1234/functions/9012",
		"workspace/applications/1234/cache_settings/7890",
		"workspace/applications/1234",
		"workspace/functions/5678",
		"workspace/workloads/1111",
		"workspace/firewalls/2222",
		"workspace/connectors/4444",
	} {
		status := 204
		if s, ok := overrides[p]; ok {
			status = s
		}
		mock.Register(httpmock.REST("DELETE", p), func(req *http.Request) (*http.Response, error) {
			*order = append(*order, p)
			return httpmock.StatusStringResponse(status, "")(req)
		})
	}
}

func runDelete(t *testing.T, mock *httpmock.Registry) (written contracts.AzionApplicationOptions, out string, err error) {
	t.Helper()
	f, stdout, _ := testutils.NewFactory(mock)
	deleteCmd := NewDeleteCmd(f)
	deleteCmd.GetAzion = mockGetAzionJsonWithoutBucket
	deleteCmd.WriteFile = func(_ string, data []byte, _ fs.FileMode) error {
		return json.Unmarshal(data, &written)
	}
	deleteCmd.GetWorkDir = mockGetWorkDirSuccess

	cobraCmd := NewCobraCmd(deleteCmd)
	cobraCmd.SetArgs([]string{"--force"})
	_, err = cobraCmd.ExecuteC()
	return written, stdout.String(), err
}

// The Workload points at the Application and the Firewall, so it has to be
// deleted before either of them, and before their rules are taken apart.
func TestConfigDelete_DeletesWorkloadFirst(t *testing.T) {
	mock := &httpmock.Registry{}
	var order []string
	registerProjectMocks(mock, &order, nil)

	written, out, err := runDelete(t, mock)
	require.NoError(t, err)
	require.NotEmpty(t, order)
	assert.Equal(t, "workspace/workloads/1111", order[0])
	assert.Contains(t, out, msg.DeleteSuccess)
	assert.Equal(t, contracts.AzionApplicationOptions{}, written)
}

// A resource whose deletion fails is still in the account, so azion.json
// keeps it for the next run; what was deleted is dropped.
func TestConfigDelete_KeepsResourcesThatFailedToDelete(t *testing.T) {
	mock := &httpmock.Registry{}
	var order []string
	registerProjectMocks(mock, &order, map[string]int{
		"workspace/applications/1234": 503,
		"workspace/functions/5678":    503,
		"workspace/connectors/4444":   404, // already gone: nothing to keep
	})

	written, out, err := runDelete(t, mock)
	require.Error(t, err)
	assert.Equal(t, int64(1234), written.Application.ID)
	require.Len(t, written.Function, 1)
	assert.Equal(t, int64(5678), written.Function[0].ID)
	assert.Zero(t, written.Workloads.Id)
	assert.Empty(t, written.Firewalls)
	assert.Empty(t, written.Connectors)
	assert.Contains(t, out, msg.ConfigResetKeptFailed)
}

// While the Workload is still there, the Application and the Firewall it
// serves from are left untouched and stay in azion.json with it.
func TestConfigDelete_WorkloadFailureKeepsApplicationAndFirewalls(t *testing.T) {
	mock := &httpmock.Registry{}
	var order []string
	registerProjectMocks(mock, &order, map[string]int{"workspace/workloads/1111": 503})

	written, _, err := runDelete(t, mock)
	require.Error(t, err)
	assert.Equal(t, []string{"workspace/workloads/1111", "workspace/functions/5678", "workspace/connectors/4444"}, order)
	assert.Equal(t, int64(1111), written.Workloads.Id)
	assert.Equal(t, int64(1234), written.Application.ID)
	require.Len(t, written.Firewalls, 1)
	assert.Equal(t, int64(2222), written.Firewalls[0].Id)
	assert.Empty(t, written.Function)
}

// What a failed run leaves in azion.json is enough for the next run to act
// on, even when it is only a bucket or a connector.
func TestConfigDelete_RetriesConnectorLeftByFailedRun(t *testing.T) {
	mock := &httpmock.Registry{}
	deleted := false
	mock.Register(httpmock.REST("DELETE", "workspace/connectors/4444"), func(req *http.Request) (*http.Response, error) {
		deleted = true
		return httpmock.StatusStringResponse(204, "")(req)
	})

	f, _, _ := testutils.NewFactory(mock)
	deleteCmd := NewDeleteCmd(f)
	deleteCmd.GetAzion = func(string) (*contracts.AzionApplicationOptions, error) {
		return &contracts.AzionApplicationOptions{
			Connectors: []contracts.AzionJsonDataConnectors{{Id: 4444, Name: "test-connector"}},
		}, nil
	}
	deleteCmd.WriteFile = mockWriteFileSuccess
	deleteCmd.GetWorkDir = mockGetWorkDirSuccess

	cobraCmd := NewCobraCmd(deleteCmd)
	cobraCmd.SetArgs([]string{"--force"})
	_, err := cobraCmd.ExecuteC()
	require.NoError(t, err)
	assert.True(t, deleted, "the connector delete endpoint was not called")
}

// A Storage Connector points at the bucket, so the bucket can only be deleted
// after it.
func TestConfigDelete_DeletesConnectorBeforeBucket(t *testing.T) {
	mock := &httpmock.Registry{}
	var order []string
	for _, p := range []string{"workspace/storage/buckets/test-bucket", "workspace/connectors/4444"} {
		mock.Register(httpmock.REST("DELETE", p), func(req *http.Request) (*http.Response, error) {
			order = append(order, p)
			return httpmock.StatusStringResponse(204, "")(req)
		})
	}

	f, stdout, _ := testutils.NewFactory(mock)
	deleteCmd := NewDeleteCmd(f)
	deleteCmd.GetAzion = func(string) (*contracts.AzionApplicationOptions, error) {
		return &contracts.AzionApplicationOptions{
			Bucket:     "test-bucket",
			Connectors: []contracts.AzionJsonDataConnectors{{Id: 4444, Name: "test-connector"}},
		}, nil
	}
	deleteCmd.WriteFile = mockWriteFileSuccess
	deleteCmd.GetWorkDir = mockGetWorkDirSuccess

	cobraCmd := NewCobraCmd(deleteCmd)
	cobraCmd.SetArgs([]string{"--force"})
	_, err := cobraCmd.ExecuteC()
	require.NoError(t, err)
	assert.Equal(t, []string{"workspace/connectors/4444", "workspace/storage/buckets/test-bucket"}, order)
	assert.Contains(t, stdout.String(), msg.DeleteSuccess)
}

// azion.json lists a Function once per instance. It is deleted once, and when
// that fails every entry is kept, without the instance that went with the
// Application.
func TestConfigDelete_FunctionListedTwice(t *testing.T) {
	for _, tt := range []struct {
		name   string
		status int
		want   []contracts.AzionJsonDataFunction
	}{
		{name: "deleted", status: 204, want: nil},
		{name: "failed", status: 503, want: []contracts.AzionJsonDataFunction{
			{ID: 5678, Name: "first"},
			{ID: 5678, Name: "second"},
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			for _, p := range []string{"request_rules", "response_rules", "cache_settings"} {
				mock.Register(httpmock.REST("GET", "workspace/applications/1234/"+p), httpmock.StatusStringResponse(200, `{"count":0,"results":[]}`))
			}
			mock.Register(httpmock.REST("GET", "workspace/applications/1234/functions"),
				httpmock.StatusStringResponse(200, `{"count":2,"results":[{"id":9012,"name":"first","function":5678},{"id":9013,"name":"second","function":5678}]}`))
			mock.Register(httpmock.REST("DELETE", "workspace/applications/1234/functions/9012"), httpmock.StatusStringResponse(204, ""))
			mock.Register(httpmock.REST("DELETE", "workspace/applications/1234/functions/9013"), httpmock.StatusStringResponse(204, ""))
			mock.Register(httpmock.REST("DELETE", "workspace/applications/1234"), httpmock.StatusStringResponse(204, ""))
			functionDeletes := 0
			mock.Register(httpmock.REST("DELETE", "workspace/functions/5678"), func(req *http.Request) (*http.Response, error) {
				functionDeletes++
				return httpmock.StatusStringResponse(tt.status, "")(req)
			})

			f, _, _ := testutils.NewFactory(mock)
			deleteCmd := NewDeleteCmd(f)
			deleteCmd.GetAzion = func(string) (*contracts.AzionApplicationOptions, error) {
				return &contracts.AzionApplicationOptions{
					Application: contracts.AzionJsonDataApplication{ID: 1234, Name: "test-application"},
					Function: []contracts.AzionJsonDataFunction{
						{ID: 5678, Name: "first", InstanceID: 9012, InstanceName: "first"},
						{ID: 5678, Name: "second", InstanceID: 9013, InstanceName: "second"},
					},
				}, nil
			}
			var written contracts.AzionApplicationOptions
			deleteCmd.WriteFile = func(_ string, data []byte, _ fs.FileMode) error {
				return json.Unmarshal(data, &written)
			}
			deleteCmd.GetWorkDir = mockGetWorkDirSuccess

			cobraCmd := NewCobraCmd(deleteCmd)
			cobraCmd.SetArgs([]string{"--force"})
			_, err := cobraCmd.ExecuteC()

			assert.Equal(t, tt.status != 204, err != nil)
			assert.Equal(t, 1, functionDeletes, "the Function is deleted once")
			assert.Equal(t, tt.want, written.Function)
			assert.Zero(t, written.Application.ID)
		})
	}
}
