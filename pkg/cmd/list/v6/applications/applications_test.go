package applications

import (
	"errors"
	"testing"

	"go.uber.org/zap/zapcore"

	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/stretchr/testify/assert"
)

func TestNewCmd(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	tests := []struct {
		name     string
		args     []string
		mock     func() *httpmock.Registry
		contains []string
		err      error
	}{
		{
			name: "listing with success",
			args: []string{},
			mock: func() *httpmock.Registry {
				mock := httpmock.Registry{}
				mock.Register(
					httpmock.REST("GET", "workspace/applications"),
					httpmock.JSONFromFile("./fixtures/response.json"),
				)
				return &mock
			},
			contains: []string{"ID", "NAME", "VERSION", "VERSION STATE", "1694434702", "lulu", "A32XCE2E", "draft"},
		},
		{
			name: "listing with details",
			args: []string{"--details"},
			mock: func() *httpmock.Registry {
				mock := httpmock.Registry{}
				mock.Register(
					httpmock.REST("GET", "workspace/applications"),
					httpmock.JSONFromFile("./fixtures/response.json"),
				)
				return &mock
			},
			contains: []string{"VERSION STATE", "LAST EDITOR", "A32XCE2E", "draft", "someone@azion.com", "2026-11-23T15:00:39Z"},
		},
		{
			name: "no items",
			mock: func() *httpmock.Registry {
				mock := httpmock.Registry{}
				mock.Register(
					httpmock.REST("GET", "workspace/applications"),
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
			err: errors.New("Failed to list your Applications: the page must not be negative. Check your settings and try again. If the error persists, contact Azion support."),
		},
		{
			name: "json invalid",
			mock: func() *httpmock.Registry {
				mock := httpmock.Registry{}
				mock.Register(
					httpmock.REST("GET", "workspace/applications"),
					httpmock.JSONFromString("{'name': 'some name',}"),
				)
				return &mock
			},
			err: errors.New("Failed to list your Applications: invalid character '\\'' looking for beginning of object key string. Check your settings and try again. If the error persists, contact Azion support."),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, out, _ := testutils.NewFactory(tt.mock())

			cmd := NewCmd(f)
			cmd.SetArgs(tt.args)
			_, err := cmd.ExecuteC()

			if tt.err != nil {
				if err == nil {
					t.Errorf("Expected error but got none")
				} else if err.Error() != tt.err.Error() {
					t.Errorf("Executec() err = %v, \nexpected %v", err, tt.err)
				}
			} else if err != nil {
				t.Errorf("Unexpected error: %v", err)
			}

			for _, want := range tt.contains {
				assert.Contains(t, out.String(), want)
			}
		})
	}
}

func TestNameIsTruncatedOnlyInTheTable(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	const name = "an-application-name-longer-than-thirty-bytes"

	tests := []struct {
		name   string
		format string
		args   []string
		want   string
		absent string
	}{
		{name: "table", want: "an-application-name-longer-tha...", absent: name},
		{name: "table with details", args: []string{"--details"}, want: "an-application-name-longer-tha...", absent: name},
		{name: "json", format: "json", want: name, absent: "..."},
		{name: "json with details", format: "json", args: []string{"--details"}, want: name, absent: "..."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			mock.Register(
				httpmock.REST("GET", "workspace/applications"),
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
