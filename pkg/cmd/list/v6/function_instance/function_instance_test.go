package functioninstance

import (
	"fmt"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/list/function_instance"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

const (
	listPath = "workspace/applications/42/functions"
	longName = "a function instance whose name is much longer than the table column shows"
)

func TestList(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	tests := []struct {
		name     string
		args     []string
		answers  map[string]string
		format   string
		response httpmock.Responder
		contains []string
		absent   []string
		err      string
	}{
		{
			name:     "listing with success",
			args:     []string{"--application-id", "42"},
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			contains: []string{"ID", "NAME", "FUNCTION", "42069", "auth", "4312", "42070", "4313"},
			absent:   []string{"LAST EDITOR", "dev@example.com", longName},
		},
		{
			name:     "listing with details leaves a missing date empty",
			args:     []string{"--application-id", "42", "--details"},
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			contains: []string{"LAST EDITOR", "LAST MODIFIED", "dev@example.com", "2026-12-01T10:00:00Z"},
			absent:   []string{"0001-01-01"},
		},
		{
			name:     "json export carries the whole name",
			args:     []string{"--application-id", "42"},
			format:   "json",
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			contains: []string{longName},
		},
		{
			name:     "the Application ID is asked for",
			answers:  map[string]string{msg.AskInputApplicationId: "42"},
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			contains: []string{"42069"},
		},
		{
			name:     "no items",
			args:     []string{"--application-id", "42"},
			response: httpmock.JSONFromFile("./fixtures/no_items.json"),
			contains: []string{"ID", "NAME", "FUNCTION"},
		},
		{
			name: "negative page is refused before calling the API",
			args: []string{"--application-id", "42", "--page", "-1"},
			err:  fmt.Sprintf(msg.ErrorGetAll, "the page must not be negative"),
		},
		{
			name: "non-positive Application ID is refused before calling the API",
			args: []string{"--application-id", "-42"},
			err:  msg.ErrorInvalidApplicationID.Error(),
		},
		{
			name:    "invalid Application ID typed",
			answers: map[string]string{msg.AskInputApplicationId: "abc"},
			err:     msg.ErrorInvalidApplicationID.Error(),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			if tt.response != nil {
				mock.Register(httpmock.REST("GET", listPath), tt.response)
			}
			f, out, _ := testutils.NewFactory(mock)
			f.Flags.Format = tt.format

			listCmd := NewListCmd(f)
			listCmd.AskInput = func(prompt string) (string, error) {
				answer, ok := tt.answers[prompt]
				if !ok {
					t.Errorf("unexpected prompt %q", prompt)
				}
				return answer, nil
			}
			cmd := NewCobraCmd(listCmd, f)
			cmd.SetArgs(tt.args)
			err := cmd.Execute()

			if tt.err != "" {
				require.EqualError(t, err, tt.err)
			} else {
				require.NoError(t, err)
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

// The filter, ordering and pagination flags reach the API as query parameters.
func TestListSendsTheQuery(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	mock := &httpmock.Registry{}
	mock.Register(httpmock.REST("GET", listPath), httpmock.JSONFromFile("./fixtures/no_items.json"))
	f, _, _ := testutils.NewFactory(mock)

	cmd := NewCmd(f)
	cmd.SetArgs([]string{"--application-id", "42", "--filter", "auth", "--order-by", "-name", "--page", "2", "--page-size", "5"})
	require.NoError(t, cmd.Execute())

	require.Len(t, mock.Requests, 1)
	query := mock.Requests[0].URL.Query()
	assert.Equal(t, "auth", query.Get("name"))
	assert.Equal(t, "-name", query.Get("ordering"))
	assert.Equal(t, "2", query.Get("page"))
	assert.Equal(t, "5", query.Get("page_size"))
}
