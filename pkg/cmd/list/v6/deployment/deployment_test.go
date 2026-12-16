package deployment

import (
	"fmt"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/list/deployment"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap/zapcore"
)

func TestNewCmd(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	fromFile := func(file string) func() *httpmock.Registry {
		return func() *httpmock.Registry {
			mock := httpmock.Registry{}
			mock.Register(httpmock.REST("GET", "deployments"), httpmock.JSONFromFile(file))
			return &mock
		}
	}

	tests := []struct {
		name     string
		args     []string
		mock     func() *httpmock.Registry
		contains []string
		absent   []string
		err      string
	}{
		{
			name:     "listing with success",
			mock:     fromFile("./fixtures/response.json"),
			contains: []string{"ID", "NAME", "BINDING POLICY", "1337", "SUUPA_DEPLOYMENT", "FLEXIBLE", "1338", "STRICT", "versioned_urls"},
			absent:   []string{"VERSION STATE", "someone@azion.com"},
		},
		{
			name:     "listing with details",
			args:     []string{"--details"},
			mock:     fromFile("./fixtures/response.json"),
			contains: []string{"VERSION STATE", "LAST EDITOR", "D7A2B9C1", "ready", "someone@azion.com", "2026-11-23T15:00:39Z"},
		},
		{
			name:     "no items",
			mock:     fromFile("./fixtures/no_items.json"),
			contains: []string{"ID", "NAME"},
		},
		{
			name: "negative page is refused before calling the API",
			args: []string{"--page", "-1"},
			mock: func() *httpmock.Registry { return &httpmock.Registry{} },
			err:  fmt.Sprintf(msg.ErrorGetDeployments.Error(), "the page must not be negative"),
		},
		{
			name: "json invalid",
			mock: func() *httpmock.Registry {
				mock := httpmock.Registry{}
				mock.Register(httpmock.REST("GET", "deployments"), httpmock.JSONFromString("{'name': 'some name',}"))
				return &mock
			},
			err: fmt.Sprintf(msg.ErrorGetDeployments.Error(), "invalid character '\\'' looking for beginning of object key string"),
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
			mock.Register(httpmock.REST("GET", "deployments"), httpmock.JSONFromFile("./fixtures/long_name.json"))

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
