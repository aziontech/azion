package purge

import (
	"context"
	"errors"
	"net/http"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/purge"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

func TestPurge(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	tests := []struct {
		name         string
		request      httpmock.Matcher
		response     httpmock.Responder
		args         []string
		mockInput    func() ([]string, error)
		mockGetPurge func() (string, error)
		err          error
		expectErr    bool
	}{
		{
			name:     "purge urls",
			request:  httpmock.REST("POST", "workspace/purge/url"),
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			args:     []string{"--urls", "http://www.example.com/,http://www.pudim.com/"},
		},
		{
			name:     "purge wildcard",
			request:  httpmock.REST("POST", "workspace/purge/wildcard"),
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			args:     []string{"--wildcard", "www.example.com/*"},
		},
		{
			name:     "purge cache keys",
			request:  httpmock.REST("POST", "workspace/purge/cachekey"),
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			args:     []string{"--cachekey", "www.domain.com/@@cookie_name=cookie_value,www.domain.com/test.js"},
		},
		{
			name:     "purge urls - explicit layer",
			request:  httpmock.REST("POST", "workspace/purge/url"),
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			args:     []string{"--urls", "www.example.com", "--layer", "cache"},
		},
		{
			name:         "purge urls - ask input",
			request:      httpmock.REST("POST", "workspace/purge/url"),
			response:     httpmock.JSONFromFile("./fixtures/response.json"),
			mockInput:    func() ([]string, error) { return []string{"www.example.com/", "www.pudim.com/"}, nil },
			mockGetPurge: func() (string, error) { return "url", nil },
		},
		{
			name:         "purge wildcard - ask input",
			request:      httpmock.REST("POST", "workspace/purge/wildcard"),
			response:     httpmock.JSONFromFile("./fixtures/response.json"),
			mockInput:    func() ([]string, error) { return []string{"www.example.com/*"}, nil },
			mockGetPurge: func() (string, error) { return "wildcard", nil },
		},
		{
			name:         "purge cachekey - ask input",
			request:      httpmock.REST("POST", "workspace/purge/cachekey"),
			response:     httpmock.JSONFromFile("./fixtures/response.json"),
			mockInput:    func() ([]string, error) { return []string{"www.domain.com/@@cookie_name=cookie_value"}, nil },
			mockGetPurge: func() (string, error) { return "cachekey", nil },
		},
		{
			name:      "wildcard - more than one item",
			request:   httpmock.REST("POST", "workspace/purge/wildcard"),
			response:  httpmock.JSONFromFile("./fixtures/response.json"),
			args:      []string{"--wildcard", "www.example.com/*,www.pudim.com/*"},
			err:       msg.ErrorTooManyUrls,
			expectErr: true,
		},
		{
			name:         "wildcard - more than one item typed",
			request:      httpmock.REST("POST", "workspace/purge/wildcard"),
			response:     httpmock.JSONFromFile("./fixtures/response.json"),
			mockInput:    func() ([]string, error) { return []string{"www.example.com/*", "www.pudim.com/*"}, nil },
			mockGetPurge: func() (string, error) { return "wildcard", nil },
			err:          msg.ErrorTooManyUrls,
			expectErr:    true,
		},
		{
			name:      "no items",
			request:   httpmock.REST("POST", "workspace/purge/url"),
			response:  httpmock.JSONFromFile("./fixtures/response.json"),
			args:      []string{"--urls", "  "},
			err:       msg.ErrorNoItems,
			expectErr: true,
		},
		{
			name:      "empty item in the list",
			request:   httpmock.REST("POST", "workspace/purge/url"),
			response:  httpmock.JSONFromFile("./fixtures/response.json"),
			args:      []string{"--urls", "www.example.com/a,,www.example.com/b"},
			err:       msg.ErrorEmptyItem,
			expectErr: true,
		},
		{
			name:         "empty item typed",
			request:      httpmock.REST("POST", "workspace/purge/cachekey"),
			response:     httpmock.JSONFromFile("./fixtures/response.json"),
			mockInput:    func() ([]string, error) { return splitItems("www.example.com/a, "), nil },
			mockGetPurge: func() (string, error) { return "cachekey", nil },
			err:          msg.ErrorEmptyItem,
			expectErr:    true,
		},
		{
			name:      "item outside the flags",
			request:   httpmock.REST("POST", "workspace/purge/url"),
			response:  httpmock.JSONFromFile("./fixtures/response.json"),
			args:      []string{"--urls", "www.example.com/a", "www.example.com/b"},
			err:       msg.ErrorUnexpectedArguments,
			expectErr: true,
		},
		{
			name:      "empty layer",
			request:   httpmock.REST("POST", "workspace/purge/url"),
			response:  httpmock.JSONFromFile("./fixtures/response.json"),
			args:      []string{"--urls", "www.example.com", "--layer", ""},
			err:       msg.ErrorEmptyLayer,
			expectErr: true,
		},
		{
			name:      "invalid urls",
			request:   httpmock.REST("POST", "workspace/purge/url"),
			response:  httpmock.StatusStringResponse(http.StatusBadRequest, `{"errors":[{"detail":"Invalid URL"}]}`),
			args:      []string{"--urls", "invalid-url"},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			mock.Register(tt.request, tt.response)

			f, stdout, _ := testutils.NewFactory(mock)
			purgeCmd := NewPurgeCmd(f)
			purgeCmd.AskForInput = tt.mockInput
			purgeCmd.GetPurgeType = tt.mockGetPurge
			cmd := NewCobraCmd(purgeCmd, f)
			cmd.SetArgs(tt.args)

			err := cmd.Execute()

			if tt.expectErr {
				require.Error(t, err)
				if tt.err != nil {
					require.ErrorIs(t, err, tt.err)
				}
				assert.NotContains(t, stdout.String(), msg.PurgeSuccessful)
				return
			}
			require.NoError(t, err)
			assert.Contains(t, stdout.String(), msg.PurgeSuccessful)
		})
	}
}

// Every purge type asked for gets its own request, with the items split and
// the layer passed on.
func TestPurgeSendsOneRequestPerType(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	type call struct {
		purgeType string
		items     []string
		layer     string
	}
	var calls []call

	f, _, _ := testutils.NewFactory(&httpmock.Registry{})
	purgeCmd := NewPurgeCmd(f)
	purgeCmd.PurgeCache = func(_ context.Context, items []string, purgeType, layer string) error {
		calls = append(calls, call{purgeType, items, layer})
		return nil
	}
	cmd := NewCobraCmd(purgeCmd, f)
	cmd.SetArgs([]string{
		"--cachekey", "www.domain.com/test.js",
		"--urls", "www.example.com, www.pudim.com",
		"--wildcard", "www.example.com/*",
	})

	require.NoError(t, cmd.Execute())
	assert.Equal(t, []call{
		{"url", []string{"www.example.com", "www.pudim.com"}, "cache"},
		{"wildcard", []string{"www.example.com/*"}, "cache"},
		{"cachekey", []string{"www.domain.com/test.js"}, "cache"},
	}, calls)
}

// A bad flag stops the command before anything is purged.
func TestPurgeChecksEveryFlagBeforeTheFirstRequest(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	called := false
	f, _, _ := testutils.NewFactory(&httpmock.Registry{})
	purgeCmd := NewPurgeCmd(f)
	purgeCmd.PurgeCache = func(context.Context, []string, string, string) error {
		called = true
		return nil
	}
	cmd := NewCobraCmd(purgeCmd, f)
	cmd.SetArgs([]string{"--urls", "www.example.com", "--wildcard", "a/*,b/*"})

	require.ErrorIs(t, cmd.Execute(), msg.ErrorTooManyUrls)
	assert.False(t, called)
}

func TestPurgePromptErrors(t *testing.T) {
	logger.New(zapcore.DebugLevel)
	errPrompt := errors.New("interrupt")

	tests := []struct {
		name         string
		mockGetPurge func() (string, error)
		mockInput    func() ([]string, error)
	}{
		{
			name:         "purge type",
			mockGetPurge: func() (string, error) { return "", errPrompt },
		},
		{
			name:         "items",
			mockGetPurge: func() (string, error) { return "url", nil },
			mockInput:    func() ([]string, error) { return nil, errPrompt },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, _, _ := testutils.NewFactory(&httpmock.Registry{})
			purgeCmd := NewPurgeCmd(f)
			purgeCmd.GetPurgeType = tt.mockGetPurge
			purgeCmd.AskForInput = tt.mockInput
			cmd := NewCobraCmd(purgeCmd, f)
			cmd.SetArgs([]string{})

			require.ErrorIs(t, cmd.Execute(), errPrompt)
		})
	}
}

func TestSplitItems(t *testing.T) {
	assert.Equal(t, []string{"a", "b"}, splitItems(" a ,b "))
	assert.Equal(t, []string{"a", "", "b", ""}, splitItems("a,,b,"))
	assert.Empty(t, splitItems(""))
	assert.Empty(t, splitItems("  "))
}

// Every choice the prompt offers maps to the purge type the API expects: the
// command tests mock the prompt, so nothing else would catch a wrong mapping.
func TestPurgeTypeOptionsMapToTheAPITypes(t *testing.T) {
	want := map[string]string{
		"URL":       "url",
		"Wildcard":  "wildcard",
		"Cache Key": "cachekey",
	}

	assert.Equal(t, want, purgeTypes)
	assert.Len(t, purgeTypeOptions, len(want))
	for _, option := range purgeTypeOptions {
		assert.Contains(t, want, option, "the prompt offers %q, which maps to no purge type", option)
	}
}

// Neither an item outside the flags nor an empty layer reaches the API, and
// the prompts are not opened for them.
func TestPurgeRefusesBadInputBeforeAnyRequest(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	for name, tt := range map[string]struct {
		args []string
		err  error
	}{
		"item outside the flags":        {[]string{"--urls", "a", "b"}, msg.ErrorUnexpectedArguments},
		"only items outside the flags":  {[]string{"a"}, msg.ErrorUnexpectedArguments},
		"empty layer":                   {[]string{"--urls", "a", "--layer", ""}, msg.ErrorEmptyLayer},
		"empty item after a good flag":  {[]string{"--urls", "a", "--cachekey", "b,"}, msg.ErrorEmptyItem},
		"blank layer, nothing to purge": {[]string{"--layer", " "}, msg.ErrorEmptyLayer},
	} {
		t.Run(name, func(t *testing.T) {
			f, _, _ := testutils.NewFactory(&httpmock.Registry{})
			purgeCmd := NewPurgeCmd(f)
			purgeCmd.PurgeCache = func(context.Context, []string, string, string) error {
				t.Error("the API was called")
				return nil
			}
			purgeCmd.GetPurgeType = func() (string, error) {
				t.Error("the prompt was opened")
				return "", nil
			}
			cmd := NewCobraCmd(purgeCmd, f)
			cmd.SetArgs(tt.args)

			require.ErrorIs(t, cmd.Execute(), tt.err)
		})
	}
}
