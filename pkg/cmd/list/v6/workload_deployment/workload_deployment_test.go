package workloaddeployment

import (
	"fmt"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/list/workload_deployment"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

const path = "workspace/workloads/1234/deployments"

func TestNewCmd(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	tests := []struct {
		name     string
		args     []string
		mock     func() *httpmock.Registry
		contains []string
		absent   []string
		err      string
	}{
		{
			name: "listing with success",
			mock: func() *httpmock.Registry {
				mock := httpmock.Registry{}
				mock.Register(httpmock.REST("GET", path), httpmock.JSONFromFile("./fixtures/response.json"))
				return &mock
			},
			contains: []string{"ID", "NAME", "CURRENT", "ACTIVE", "5678", "SUUPA_DEPLOYMENT", "5679"},
			absent:   []string{"APPLICATION", "someone@azion.com"},
		},
		{
			name: "listing with details",
			args: []string{"--details"},
			mock: func() *httpmock.Registry {
				mock := httpmock.Registry{}
				mock.Register(httpmock.REST("GET", path), httpmock.JSONFromFile("./fixtures/response.json"))
				return &mock
			},
			contains: []string{"APPLICATION", "FIREWALL", "CUSTOM PAGE", "LAST EDITOR", "someone@azion.com", "2026-11-23T15:00:39Z"},
		},
		{
			name: "no items",
			mock: func() *httpmock.Registry {
				mock := httpmock.Registry{}
				mock.Register(httpmock.REST("GET", path), httpmock.JSONFromFile("./fixtures/no_items.json"))
				return &mock
			},
			contains: []string{"ID", "NAME"},
		},
		{
			name: "negative page is refused before calling the API",
			args: []string{"--page", "-1"},
			mock: func() *httpmock.Registry { return &httpmock.Registry{} },
			err:  fmt.Sprintf(msg.ErrorListWorkloadDeployments.Error(), "the page must not be negative"),
		},
		{
			name: "json invalid",
			mock: func() *httpmock.Registry {
				mock := httpmock.Registry{}
				mock.Register(httpmock.REST("GET", path), httpmock.JSONFromString("{'name': 'some name',}"))
				return &mock
			},
			err: fmt.Sprintf(msg.ErrorListWorkloadDeployments.Error(), "invalid character '\\'' looking for beginning of object key string"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, out, _ := testutils.NewFactory(tt.mock())

			cmd := NewCmd(f)
			cmd.SetArgs(append([]string{"--workload-id", "1234"}, tt.args...))
			_, err := cmd.ExecuteC()

			if tt.err != "" {
				assert.EqualError(t, err, tt.err)
			} else {
				assert.NoError(t, err)
			}

			for _, want := range tt.contains {
				assert.Contains(t, out.String(), want)
			}
			for _, notWant := range tt.absent {
				assert.NotContains(t, out.String(), notWant)
			}
		})
	}
}

// An unset Firewall or Custom Page is printed empty, not as 0.
func TestDetailsOptionalIDs(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	mock := &httpmock.Registry{}
	mock.Register(httpmock.REST("GET", path), httpmock.JSONFromFile("./fixtures/response.json"))
	f, out, _ := testutils.NewFactory(mock)
	cmd := NewCmd(f)
	cmd.SetArgs([]string{"--workload-id", "1234", "--details"})

	require.NoError(t, cmd.Execute())
	assert.Regexp(t, `5678\s+SUUPA_DEPLOYMENT\s+true\s+true\s+56\s+78\s+someone@azion.com`, out.String())
	assert.Regexp(t, `5679\s+staging-deployment\s+false\s+false\s+57\s+90\s+other@azion.com`, out.String())
}

func TestWorkloadIDIsAskedFor(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	tests := []struct {
		name   string
		answer string
		err    error
	}{
		{name: "valid id", answer: "1234"},
		{name: "invalid id", answer: "abc", err: msg.ErrorConvertId},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			mock.Register(httpmock.REST("GET", path), httpmock.JSONFromFile("./fixtures/response.json"))

			f, _, _ := testutils.NewFactory(mock)
			listCmd := NewListCmd(f)
			listCmd.AskInput = func(string) (string, error) { return tt.answer, nil }
			cmd := NewCobraCmd(listCmd, f)
			cmd.SetArgs([]string{})

			err := cmd.Execute()

			if tt.err != nil {
				require.ErrorIs(t, err, tt.err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestNameIsTruncatedOnlyInTheTable(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	const name = "a-deployment-name-longer-than-thirty-bytes"

	tests := []struct {
		name   string
		format string
		args   []string
		want   string
		absent string
	}{
		{name: "table", want: "a-deployment-name-longer-than-...", absent: name},
		{name: "table with details", args: []string{"--details"}, want: "a-deployment-name-longer-than-...", absent: name},
		{name: "json", format: "json", want: name, absent: "..."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			mock.Register(httpmock.REST("GET", path), httpmock.JSONFromFile("./fixtures/long_name.json"))

			f, out, _ := testutils.NewFactory(mock)
			f.Flags.Format = tt.format

			cmd := NewCmd(f)
			cmd.SetArgs(append([]string{"--workload-id", "1234"}, tt.args...))

			assert.NoError(t, cmd.Execute())
			assert.Contains(t, out.String(), tt.want)
			assert.NotContains(t, out.String(), tt.absent)
		})
	}
}
