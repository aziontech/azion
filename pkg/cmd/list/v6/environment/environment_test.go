package environment

import (
	"fmt"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/list/environment"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap/zapcore"
)

func listMock(fixture string) func() *httpmock.Registry {
	return func() *httpmock.Registry {
		mock := httpmock.Registry{}
		mock.Register(httpmock.REST("GET", "environments"), httpmock.JSONFromFile(fixture))
		return &mock
	}
}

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
			name:     "listing with success",
			mock:     listMock("./fixtures/response.json"),
			contains: []string{"ID", "NAME", "DEPLOYMENT POLICY", "1337", "Production", "single_version", "1338", "preview", "versioned_urls", "VERSION", "VERSION STATE", "E7A2B9C1", "ready"},
			absent:   []string{"LOG VERBOSITY", "LAST EDITOR", "someone@azion.com"},
		},
		{
			name:     "listing with details",
			args:     []string{"--details"},
			mock:     listMock("./fixtures/response.json"),
			contains: []string{"LOG VERBOSITY", "ROBOTS POLICY", "VERSION", "VERSION STATE", "LAST EDITOR", "LAST MODIFIED", "verbose", "noindex", "E7A2B9C1", "ready", "someone@azion.com", "2026-11-23T15:00:39Z"},
		},
		{
			name:     "no items",
			mock:     listMock("./fixtures/no_items.json"),
			contains: []string{"ID", "NAME"},
		},
		{
			name: "negative page is refused before calling the API",
			args: []string{"--page", "-1"},
			mock: func() *httpmock.Registry { return &httpmock.Registry{} },
			err:  fmt.Sprintf(msg.ErrorGetEnvironments.Error(), "the page must not be negative"),
		},
		{
			name: "json invalid",
			mock: func() *httpmock.Registry {
				mock := httpmock.Registry{}
				mock.Register(httpmock.REST("GET", "environments"), httpmock.JSONFromString("{'name': 'some name',}"))
				return &mock
			},
			err: fmt.Sprintf(msg.ErrorGetEnvironments.Error(), "invalid character '\\'' looking for beginning of object key string"),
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

// A null editor and modification time leave their cells empty.
func TestDetailsWithNullFields(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	f, out, _ := testutils.NewFactory(listMock("./fixtures/response.json")())
	cmd := NewCmd(f)
	cmd.SetArgs([]string{"--details"})

	assert.NoError(t, cmd.Execute())
	assert.Regexp(t, `1337\s+Production\s+single_version\s+E7A2B9C1\s+ready\s+verbose\s+respect_origin\s+someone@azion.com\s+2026-11-23T15:00:39Z`, out.String())
	assert.Regexp(t, `1338\s+preview\s+versioned_urls\s+A1B2C3D4\s+draft\s+normal\s+noindex\s*\n`, out.String())
}

func TestNameIsTruncatedOnlyInTheTable(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	const name = "an-environment-name-longer-than-thirty-bytes"

	tests := []struct {
		name   string
		format string
		args   []string
		want   string
		absent string
	}{
		{name: "table", want: "an-environment-name-longer-tha...", absent: name},
		{name: "table with details", args: []string{"--details"}, want: "an-environment-name-longer-tha...", absent: name},
		{name: "json", format: "json", want: name, absent: "..."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, out, _ := testutils.NewFactory(listMock("./fixtures/long_name.json")())
			f.Flags.Format = tt.format

			cmd := NewCmd(f)
			cmd.SetArgs(tt.args)

			assert.NoError(t, cmd.Execute())
			assert.Contains(t, out.String(), tt.want)
			assert.NotContains(t, out.String(), tt.absent)
		})
	}
}
