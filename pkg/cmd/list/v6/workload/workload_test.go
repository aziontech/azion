package workload

import (
	"fmt"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/list/workloads"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap/zapcore"
)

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
				mock.Register(
					httpmock.REST("GET", "workspace/workloads"),
					httpmock.JSONFromFile("./fixtures/response.json"),
				)
				return &mock
			},
			contains: []string{"ID", "NAME", "WORKLOAD DOMAIN", "1337", "SUUPA_WORKLOAD", "a1b2c3d4e5.map.azionedge.net", "1338", "VERSION", "VERSION STATE", "W7A2B9C1", "ready"},
			absent:   []string{"INFRASTRUCTURE", "LAST EDITOR", "someone@azion.com"},
		},
		{
			name: "listing with details",
			args: []string{"--details"},
			mock: func() *httpmock.Registry {
				mock := httpmock.Registry{}
				mock.Register(
					httpmock.REST("GET", "workspace/workloads"),
					httpmock.JSONFromFile("./fixtures/response.json"),
				)
				return &mock
			},
			contains: []string{"INFRASTRUCTURE", "BINDINGS", "VERSION STATE", "LAST EDITOR", "W7A2B9C1", "ready", "someone@azion.com", "2026-11-23T15:00:39Z"},
		},
		{
			name: "no items",
			mock: func() *httpmock.Registry {
				mock := httpmock.Registry{}
				mock.Register(
					httpmock.REST("GET", "workspace/workloads"),
					httpmock.JSONFromFile("./fixtures/no_items.json"),
				)
				return &mock
			},
			contains: []string{"ID", "NAME"},
		},
		{
			name: "negative page is refused before calling the API",
			args: []string{"--page", "-1"},
			mock: func() *httpmock.Registry {
				return &httpmock.Registry{}
			},
			err: fmt.Sprintf(msg.ErrorGetWorkloads.Error(), "the page must not be negative"),
		},
		{
			name: "json invalid",
			mock: func() *httpmock.Registry {
				mock := httpmock.Registry{}
				mock.Register(
					httpmock.REST("GET", "workspace/workloads"),
					httpmock.JSONFromString("{'name': 'some name',}"),
				)
				return &mock
			},
			err: fmt.Sprintf(msg.ErrorGetWorkloads.Error(), "invalid character '\\'' looking for beginning of object key string"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, out, _ := testutils.NewFactory(tt.mock())

			cmd := NewCmd(f)
			cmd.SetArgs(tt.args)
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

// The details table counts each Workload's Environment bindings.
func TestDetailsCountBindings(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	mock := &httpmock.Registry{}
	mock.Register(
		httpmock.REST("GET", "workspace/workloads"),
		httpmock.JSONFromFile("./fixtures/response.json"),
	)
	f, out, _ := testutils.NewFactory(mock)
	cmd := NewCmd(f)
	cmd.SetArgs([]string{"--details"})

	assert.NoError(t, cmd.Execute())
	assert.Regexp(t, `1337\s+SUUPA_WORKLOAD\s+\S+\s+W7A2B9C1\s+ready\s+1\s+2\s+`, out.String())
	assert.Regexp(t, `1338\s+staging-workload\s+\S+\s+A1B2C3D4\s+draft\s+2\s+0\s+`, out.String())
}

func TestNameIsTruncatedOnlyInTheTable(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	const name = "a-workload-name-longer-than-thirty-bytes"

	tests := []struct {
		name   string
		format string
		args   []string
		want   string
		absent string
	}{
		{name: "table", want: "a-workload-name-longer-than-th...", absent: name},
		{name: "table with details", args: []string{"--details"}, want: "a-workload-name-longer-than-th...", absent: name},
		{name: "json", format: "json", want: name, absent: "..."},
		{name: "json with details", format: "json", args: []string{"--details"}, want: name, absent: "..."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			mock.Register(
				httpmock.REST("GET", "workspace/workloads"),
				httpmock.JSONFromFile("./fixtures/long_name.json"),
			)

			f, out, _ := testutils.NewFactory(mock)
			f.Flags.Format = tt.format

			cmd := NewCmd(f)
			cmd.SetArgs(tt.args)

			assert.NoError(t, cmd.Execute())
			assert.Contains(t, out.String(), tt.want)
			assert.NotContains(t, out.String(), tt.absent)
		})
	}
}
