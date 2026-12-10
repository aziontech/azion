package login

import (
	"testing"

	"github.com/AlecAivazis/survey/v2"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/aziontech/azion-cli/pkg/token"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

func Test_login_terminalLogin(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	type fields struct {
		askOne      func(p survey.Prompt, response interface{}, opts ...survey.AskOpt) error
		run         func(input string) error
		server      Server
		token       token.TokenInterface
		marshalToml func(v interface{}) ([]byte, error)
		askInput    func(msg string) (string, error)
		askPassword func(msg string) (string, error)
	}

	type register struct {
		matcher  httpmock.Matcher
		reponder httpmock.Responder
	}

	tests := []struct {
		name     string
		fields   fields
		flags    []string
		register register
		wantErr  bool
	}{
		{
			name: "success flow",
			fields: fields{
				run: func(input string) error {
					return nil
				},
				askOne: func(
					p survey.Prompt,
					response interface{},
					opts ...survey.AskOpt,
				) error {
					// Usamos type assertion para garantir que 'response' seja um ponteiro para string
					if respPtr, ok := response.(*string); ok {
						*respPtr = "terminal"
					}
					return nil
				},
				token: &token.TokenMock{},
				marshalToml: func(v interface{}) ([]byte, error) {
					return []byte(""), nil
				},
			},
			flags: []string{"--username", "max", "--password", "1235"},
			register: register{
				httpmock.REST("POST", "iam/personal_tokens"),
				httpmock.JSONFromFile("./.fixtures/response.json"),
			},
			wantErr: false,
		},
		{
			name: "success flow, no informed flags",
			fields: fields{
				run: func(input string) error {
					return nil
				},
				askOne: func(
					p survey.Prompt,
					response interface{},
					opts ...survey.AskOpt,
				) error {
					// Usamos type assertion para garantir que 'response' seja um ponteiro para string
					if respPtr, ok := response.(*string); ok {
						*respPtr = "terminal"
					}
					return nil
				},
				askInput: func(msg string) (string, error) {
					return "admin", nil
				},
				askPassword: func(msg string) (string, error) {
					return "admin", nil
				},
				token: &token.TokenMock{},
				marshalToml: func(v interface{}) ([]byte, error) {
					return []byte(""), nil
				},
			},
			flags: []string{},
			register: register{
				httpmock.REST("POST", "iam/personal_tokens"),
				httpmock.JSONFromFile("./.fixtures/response.json"),
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Mock confirmFn to return false (don't create new profile)
			originalConfirmFn := confirmFn
			confirmFn = func(globalFlagAll bool, msg string, defaultYes bool) bool {
				return false
			}
			defer func() {
				confirmFn = originalConfirmFn
			}()

			mock := &httpmock.Registry{}
			mock.Register(tt.register.matcher, tt.register.reponder)
			f, _, _ := testutils.NewFactory(mock)
			l := &login{
				factory:     f,
				askOne:      tt.fields.askOne,
				run:         tt.fields.run,
				server:      tt.fields.server,
				token:       tt.fields.token,
				marshalToml: tt.fields.marshalToml,
				askInput:    tt.fields.askInput,
				askPassword: tt.fields.askPassword,
			}
			cmd := cmd(l)
			cmd.SetArgs(tt.flags)
			if err := cmd.Execute(); (err != nil) != tt.wantErr {
				t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// tempToken issues a fixed temporary credential for the username and password.
type tempToken struct{ token.TokenMock }

func (*tempToken) Create(string) (*token.Response, error) {
	return &token.Response{Token: "temp-token"}, nil
}

// The personal token is issued with the credential of the username and
// password, never with the configured token, which can be another account's.
func TestTerminalLoginIssuesWithTheTemporaryCredential(t *testing.T) {
	logger.New(zapcore.DebugLevel)
	originalConfirmFn := confirmFn
	confirmFn = func(bool, string, bool) bool { return false }
	defer func() { confirmFn = originalConfirmFn }()

	mock := &httpmock.Registry{}
	mock.Register(httpmock.REST("POST", "iam/personal_tokens"), httpmock.JSONFromFile("./.fixtures/response.json"))
	f, _, _ := testutils.NewFactory(mock)
	f.Config.(*viper.Viper).Set("token", "other-account-token")
	l := &login{
		factory:     f,
		run:         func(string) error { return nil },
		token:       &tempToken{},
		marshalToml: func(any) ([]byte, error) { return nil, nil },
		askOne: func(_ survey.Prompt, response any, _ ...survey.AskOpt) error {
			if p, ok := response.(*string); ok {
				*p = "terminal"
			}
			return nil
		},
	}
	c := cmd(l)
	c.SetArgs([]string{"--username", "max", "--password", "1235"})

	require.NoError(t, c.Execute())
	require.Len(t, mock.Requests, 1)
	auth := mock.Requests[0].Header.Get("Authorization")
	assert.Contains(t, auth, "temp-token")
	assert.NotContains(t, auth, "other-account-token")
}

// With --username or --password the login method is not asked; the profile
// question still is.
func TestLoginWithCredentialFlagsSkipsLoginMethod(t *testing.T) {
	logger.New(zapcore.DebugLevel)
	originalConfirmFn := confirmFn
	profileAsked := false
	confirmFn = func(bool, string, bool) bool {
		profileAsked = true
		return false
	}
	defer func() { confirmFn = originalConfirmFn }()

	mock := &httpmock.Registry{}
	mock.Register(httpmock.REST("POST", "iam/personal_tokens"), httpmock.JSONFromFile("./.fixtures/response.json"))
	f, _, _ := testutils.NewFactory(mock)
	l := &login{
		factory:     f,
		run:         func(string) error { return nil },
		token:       &tempToken{},
		marshalToml: func(any) ([]byte, error) { return nil, nil },
		askOne: func(p survey.Prompt, _ any, _ ...survey.AskOpt) error {
			t.Fatalf("unexpected prompt: %v", p)
			return nil
		},
		askInput: func(msg string) (string, error) {
			t.Fatalf("unexpected prompt: %s", msg)
			return "", nil
		},
		askPassword: func(msg string) (string, error) {
			t.Fatalf("unexpected prompt: %s", msg)
			return "", nil
		},
	}
	c := cmd(l)
	c.SetArgs([]string{"--username", "max", "--password", "1235"})

	require.NoError(t, c.Execute())
	assert.True(t, profileAsked)
	require.Len(t, mock.Requests, 1)
}
