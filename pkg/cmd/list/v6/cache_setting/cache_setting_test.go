package cachesetting

import (
	"fmt"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/cache_setting"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

const listPath = "workspace/applications/42/cache_settings"

func TestNewCmd(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	tests := []struct {
		name     string
		args     []string
		response httpmock.Responder
		contains []string
		absent   []string
		err      string
	}{
		{
			name:     "listing with success",
			args:     []string{"--application-id", "42"},
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			contains: []string{"ID", "NAME", "BROWSER CACHE", "107313", "phototypesetting", "override", "107314", "no-cache"},
			absent:   []string{"CACHE MAX AGE", "TIERED CACHE", "3600"},
		},
		{
			name:     "listing with details",
			args:     []string{"--application-id", "42", "--details"},
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			contains: []string{"BROWSER MAX AGE", "CACHE MAX AGE", "TIERED CACHE"},
		},
		{
			name:     "no items",
			args:     []string{"--application-id", "42"},
			response: httpmock.JSONFromFile("./fixtures/no_items.json"),
			contains: []string{"ID", "NAME"},
		},
		{
			name: "negative page is refused before calling the API",
			args: []string{"--application-id", "42", "--page", "-1"},
			err:  fmt.Sprintf(msg.ErrorListCacheSettings.Error(), "the page must not be negative"),
		},
		{
			name: "non-positive Application ID is refused before calling the API",
			args: []string{"--application-id", "-42"},
			err:  msg.ErrorInvalidApplicationID.Error(),
		},
		{
			name:     "json invalid",
			args:     []string{"--application-id", "42"},
			response: httpmock.JSONFromString("{'name': 'some name',}"),
			err:      fmt.Sprintf(msg.ErrorListCacheSettings.Error(), "invalid character '\\'' looking for beginning of object key string"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			if tt.response != nil {
				mock.Register(httpmock.REST("GET", listPath), tt.response)
			}
			f, out, _ := testutils.NewFactory(mock)

			cmd := NewCmd(f)
			cmd.SetArgs(tt.args)
			err := cmd.Execute()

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
			mock.Verify(t)
		})
	}
}

// The details row carries each setting in its column; a null tiered cache
// reads as disabled.
func TestDetailsRows(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	mock := &httpmock.Registry{}
	mock.Register(httpmock.REST("GET", listPath), httpmock.JSONFromFile("./fixtures/response.json"))
	f, out, _ := testutils.NewFactory(mock)
	cmd := NewCmd(f)
	cmd.SetArgs([]string{"--application-id", "42", "--details"})

	require.NoError(t, cmd.Execute())
	assert.Regexp(t, `107313\s+phototypesetting\s+override\s+3600\s+honor\s+60\s+true`, out.String())
	assert.Regexp(t, `107314\s+\S+\s+no-cache\s+0\s+override\s+120\s+false`, out.String())
}

func TestApplicationIDIsAskedFor(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	tests := []struct {
		name   string
		answer string
		err    error
	}{
		{name: "valid id", answer: "42"},
		{name: "invalid id", answer: "abc", err: msg.ErrorInvalidApplicationID},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			if tt.err == nil {
				mock.Register(httpmock.REST("GET", listPath), httpmock.JSONFromFile("./fixtures/response.json"))
			}
			f, _, _ := testutils.NewFactory(mock)

			listCmd := NewListCmd(f)
			listCmd.AskInput = func(prompt string) (string, error) {
				assert.Equal(t, msg.ListAskInputApplicationID, prompt)
				return tt.answer, nil
			}
			cmd := NewCobraCmd(listCmd, f)
			cmd.SetArgs([]string{})

			err := cmd.Execute()
			if tt.err != nil {
				require.ErrorIs(t, err, tt.err)
			} else {
				require.NoError(t, err)
			}
			mock.Verify(t)
		})
	}
}

func TestNameIsTruncatedOnlyInTheTable(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	const name = "a-cache-setting-name-longer-than-thirty-bytes"

	tests := []struct {
		name   string
		format string
		want   string
		absent string
	}{
		{name: "table", want: "a-cache-setting-name-longer-th...", absent: name},
		{name: "json", format: "json", want: name, absent: "..."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			mock.Register(httpmock.REST("GET", listPath), httpmock.JSONFromFile("./fixtures/response.json"))

			f, out, _ := testutils.NewFactory(mock)
			f.Flags.Format = tt.format

			cmd := NewCmd(f)
			cmd.SetArgs([]string{"--application-id", "42"})

			assert.NoError(t, cmd.Execute())
			assert.Contains(t, out.String(), tt.want)
			assert.NotContains(t, out.String(), tt.absent)
		})
	}
}
