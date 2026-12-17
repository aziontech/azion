package connector

import (
	"fmt"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/connector"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

const listPath = "workspace/connectors"

func TestList(t *testing.T) {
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
			name:     "every type is listed",
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			contains: []string{"ID", "NAME", "TYPE", "4312", "origin", "http", "4313", "storage", "4314", "live_ingest", "VERSION", "VERSION STATE", "C1", "draft"},
			absent:   []string{"LAST EDITOR", "LAST MODIFIED", "dev@example.com"},
		},
		{
			name:     "listing with details",
			args:     []string{"--details"},
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			contains: []string{"VERSION", "VERSION STATE", "LAST EDITOR", "LAST MODIFIED"},
		},
		{
			name:     "no items",
			response: httpmock.JSONFromFile("./fixtures/no_items.json"),
			contains: []string{"ID", "NAME", "TYPE"},
		},
		{
			name: "negative page is refused before calling the API",
			args: []string{"--page", "-1"},
			err:  fmt.Sprintf(msg.ErrorGetConnectors.Error(), "the page must not be negative"),
		},
		{
			name:     "json invalid",
			response: httpmock.JSONFromString("{'name': 'some name',}"),
			err:      fmt.Sprintf(msg.ErrorGetConnectors.Error(), "invalid character '\\'' looking for beginning of object key string"),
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

func TestDetailsRows(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	mock := &httpmock.Registry{}
	mock.Register(httpmock.REST("GET", listPath), httpmock.JSONFromFile("./fixtures/response.json"))
	f, out, _ := testutils.NewFactory(mock)
	cmd := NewCmd(f)
	cmd.SetArgs([]string{"--details"})

	require.NoError(t, cmd.Execute())
	assert.Regexp(t, `4312\s+origin\s+http\s+C1\s+draft\s+dev@example\.com\s+2026-12-01T10:00:00Z`, out.String())
	assert.Regexp(t, `4313\s+\S+\s+storage\s+C7\s+ready\s+ops@example\.com\s+2026-12-02T11:30:00Z`, out.String())
	// No version and no modification date: the columns are left empty, not
	// filled with a zero date.
	assert.Regexp(t, `4314\s+live\s+live_ingest\s+ops@example\.com\s*\n`, out.String())
	assert.NotContains(t, out.String(), "0001-01-01")
}

func TestNameIsTruncatedOnlyInTheTable(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	const name = "a-connector-name-longer-than-thirty-bytes"

	tests := []struct {
		name   string
		format string
		want   string
		absent string
	}{
		{name: "table", want: "a-connector-name-longer-than-t...", absent: name},
		{name: "json", format: "json", want: name, absent: "..."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			mock.Register(httpmock.REST("GET", listPath), httpmock.JSONFromFile("./fixtures/response.json"))

			f, out, _ := testutils.NewFactory(mock)
			f.Flags.Format = tt.format

			cmd := NewCmd(f)
			cmd.SetArgs([]string{})

			assert.NoError(t, cmd.Execute())
			assert.Contains(t, out.String(), tt.want)
			assert.NotContains(t, out.String(), tt.absent)
		})
	}
}
