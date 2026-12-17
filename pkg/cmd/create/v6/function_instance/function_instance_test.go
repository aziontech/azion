package functioninstance

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/create/function_instance"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/aziontech/azion-cli/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

const createPath = "workspace/applications/42/functions"

func TestCreate(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	response, err := os.ReadFile("./fixtures/response.json")
	require.NoError(t, err)

	success := fmt.Sprintf(msg.OutputSuccess, 42069)

	tests := []struct {
		name    string
		args    []string
		answers map[string]string
		// payload is the POST body the API must receive; nil means no POST.
		payload map[string]interface{}
		output  string
		// err is the whole error; errContains is used where the error ends
		// with one the standard library words.
		err         error
		errContains string
	}{
		{
			name:    "name and function",
			args:    []string{"--application-id", "42", "--function-id", "4312", "--name", "auth"},
			payload: map[string]interface{}{"name": "auth", "function": float64(4312)},
			output:  success,
		},
		{
			name: "with args",
			args: []string{"--application-id", "42", "--function-id", "4312", "--name", "auth", "--args", "./fixtures/args.json"},
			payload: map[string]interface{}{
				"name": "auth", "function": float64(4312),
				"args": map[string]interface{}{"realm": "admin", "ttl": float64(60)},
			},
			output: success,
		},
		{
			name: "everything missing is asked for",
			answers: map[string]string{
				msg.AskInputApplicationID: "42",
				msg.AskInputFunctionID:    " 4312 ",
				msg.AskInputName:          "auth",
			},
			payload: map[string]interface{}{"name": "auth", "function": float64(4312)},
			output:  success,
		},
		{
			name: "from a file, with the settings only a file sets",
			args: []string{"--application-id", "42", "--file", "./fixtures/create.json"},
			payload: map[string]interface{}{
				"name": "auth", "function": float64(4312),
				"args":       map[string]interface{}{"realm": "admin"},
				"azion_form": map[string]interface{}{"arg": map[string]interface{}{"type": "object"}},
			},
			output: success,
		},
		{
			name:    "error empty name typed",
			args:    []string{"--application-id", "42", "--function-id", "4312"},
			answers: map[string]string{msg.AskInputName: ""},
			err:     msg.ErrorMandatoryName,
		},
		{
			name: "error empty --name",
			args: []string{"--application-id", "42", "--function-id", "4312", "--name", ""},
			err:  msg.ErrorMandatoryName,
		},
		{
			name: "error non-positive Application ID",
			args: []string{"--application-id", "0", "--function-id", "4312", "--name", "auth"},
			err:  msg.ErrorInvalidApplicationID,
		},
		{
			name: "error non-positive Function ID",
			args: []string{"--application-id", "42", "--function-id", "-1", "--name", "auth"},
			err:  msg.ErrorInvalidFunctionID,
		},
		{
			name:    "error invalid Function ID typed",
			args:    []string{"--application-id", "42", "--name", "auth"},
			answers: map[string]string{msg.AskInputFunctionID: "abc"},
			err:     msg.ErrorInvalidFunctionID,
		},
		{
			name:        "error args file does not exist",
			args:        []string{"--application-id", "42", "--function-id", "4312", "--name", "auth", "--args", "./fixtures/no_exist.json"},
			errContains: msg.ErrorArgsFlag.Error(),
		},
		{
			name:        "error args that are not JSON",
			args:        []string{"--application-id", "42", "--function-id", "4312", "--name", "auth", "--args", "./fixtures/not_json.txt"},
			errContains: msg.ErrorParseArgs.Error(),
		},
		{
			name:        "error args that are a list",
			args:        []string{"--application-id", "42", "--function-id", "4312", "--name", "auth", "--args", "./fixtures/args_list.json"},
			errContains: msg.ErrorParseArgs.Error(),
		},
		{
			name:        "error null args are refused, not left out",
			args:        []string{"--application-id", "42", "--function-id", "4312", "--name", "auth", "--args", "./fixtures/args_null.json"},
			errContains: msg.ErrorParseArgs.Error(),
		},
		{
			name: "error --file with a setting flag is refused, not silently preferred",
			args: []string{"--application-id", "42", "--file", "./fixtures/create.json", "--name", "other"},
			err:  fmt.Errorf(msg.ErrorFileWithSettingFlag.Error(), "name"),
		},
		{
			name: "error --file with --function-id",
			args: []string{"--application-id", "42", "--file", "./fixtures/create.json", "--function-id", "1"},
			err:  fmt.Errorf(msg.ErrorFileWithSettingFlag.Error(), "function-id"),
		},
		{
			name: "error file with the v4 active field, which v6 cannot send",
			args: []string{"--application-id", "42", "--file", "./fixtures/active.json"},
			err:  fmt.Errorf(msg.ErrorFileDroppedField.Error(), "active"),
		},
		{
			name: "error file with null args",
			args: []string{"--application-id", "42", "--file", "./fixtures/null_args.json"},
			err:  fmt.Errorf(msg.ErrorFileDroppedField.Error(), "args"),
		},
		{
			name:        "error file without the required name",
			args:        []string{"--application-id", "42", "--file", "./fixtures/no_name.json"},
			errContains: "no value given for required property name",
		},
		{
			name:        "error file with a second JSON value is refused whole",
			args:        []string{"--application-id", "42", "--file", "./fixtures/two_objects.json"},
			errContains: "Failed to read the Function Instance from the file",
		},
		{
			name:        "error file that is not JSON",
			args:        []string{"--application-id", "42", "--file", "./fixtures/not_json.txt"},
			errContains: "Failed to read the Function Instance from the file",
		},
		{
			name: "error file does not exist",
			args: []string{"--application-id", "42", "--file", "./fixtures/no_exist.json"},
			err:  fmt.Errorf("%w: %s", utils.ErrorOpeningFile, "./fixtures/no_exist.json"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Every prompt must have an answer: an unexpected one fails.
			askInput = func(prompt string) (string, error) {
				answer, ok := tt.answers[prompt]
				if !ok {
					t.Errorf("unexpected prompt %q", prompt)
				}
				return answer, nil
			}
			t.Cleanup(func() { askInput = utils.AskInput })

			mock := &httpmock.Registry{}
			if tt.payload != nil {
				mock.Register(
					httpmock.REST("POST", createPath),
					httpmock.WithHeader(httpmock.RESTPayload(http.StatusCreated, string(response), func(payload map[string]interface{}) {
						assert.Equal(t, tt.payload, payload)
					}), "Content-Type", "application/json"),
				)
			}
			f, out, _ := testutils.NewFactory(mock)

			cmd := NewCmd(f)
			cmd.SetArgs(tt.args)
			err := cmd.Execute()

			switch {
			case tt.err != nil:
				require.EqualError(t, err, tt.err.Error())
			case tt.errContains != "":
				require.ErrorContains(t, err, tt.errContains)
			default:
				require.NoError(t, err)
			}
			assert.Equal(t, tt.output, out.String())
			mock.Verify(t)
		})
	}
}

func TestAPIErrorIsReported(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	mock := &httpmock.Registry{}
	mock.Register(
		httpmock.REST("POST", createPath),
		httpmock.StatusStringResponse(http.StatusNotFound, `{"errors":[{"detail":"Not found."}]}`),
	)
	f, out, _ := testutils.NewFactory(mock)

	cmd := NewCmd(f)
	cmd.SetArgs([]string{"--application-id", "42", "--function-id", "4312", "--name", "auth"})

	require.EqualError(t, cmd.Execute(), fmt.Sprintf(msg.ErrorCreate.Error(), utils.ErrorNotFound404))
	assert.Empty(t, out.String())
}

// An integer a float64 cannot hold, nested in the arguments, reaches the API
// with the digits the user wrote.
func TestArgsNumbersAreSentExact(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	response, err := os.ReadFile("./fixtures/response.json")
	require.NoError(t, err)

	for name, args := range map[string][]string{
		"--args": {"--application-id", "42", "--function-id", "4312", "--name", "auth", "--args", "./fixtures/args_big_id.json"},
		"--file": {"--application-id", "42", "--file", "./fixtures/file_big_id.json"},
	} {
		t.Run(name, func(t *testing.T) {
			var sent string
			mock := &httpmock.Registry{}
			mock.Register(httpmock.REST("POST", createPath), func(req *http.Request) (*http.Response, error) {
				body, err := io.ReadAll(req.Body)
				sent = string(body)
				if err != nil {
					return nil, err
				}
				return httpmock.WithHeader(httpmock.StatusStringResponse(http.StatusCreated, string(response)), "Content-Type", "application/json")(req)
			})
			f, _, _ := testutils.NewFactory(mock)

			cmd := NewCmd(f)
			cmd.SetArgs(args)

			require.NoError(t, cmd.Execute())
			assert.Contains(t, sent, `"id":9007199254740993`)
		})
	}
}

// A field name from the file is printed escaped: a control character in it
// must not reach the terminal.
func TestDroppedFieldIsPrintedEscaped(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	f, _, _ := testutils.NewFactory(&httpmock.Registry{})
	cmd := NewCmd(f)
	cmd.SetArgs([]string{"--application-id", "42", "--file", "./fixtures/control_char_field.json"})

	err := cmd.Execute()

	require.Error(t, err)
	assert.NotContains(t, err.Error(), "\x1b")
	assert.Contains(t, err.Error(), `"\x1b[2J"`)
}
