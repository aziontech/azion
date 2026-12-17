package functioninstance

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/update/function_instance"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/aziontech/azion-cli/utils"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

const instancePath = "workspace/applications/42/functions/42069"

func TestUpdate(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	response, err := os.ReadFile("./fixtures/response.json")
	require.NoError(t, err)

	ids := []string{"--application-id", "42", "--instance-id", "42069"}
	success := fmt.Sprintf(msg.OutputSuccess, 42069)

	tests := []struct {
		name    string
		args    []string
		answers map[string]string
		// payload is the PATCH body the API must receive; nil means no PATCH.
		payload     map[string]interface{}
		output      string
		err         error
		errContains string
	}{
		{
			name:    "only the name, and nothing else is sent",
			args:    append([]string{"--name", "renamed"}, ids...),
			payload: map[string]interface{}{"name": "renamed"},
			output:  success,
		},
		{
			name:    "only the function",
			args:    append([]string{"--function-id", "4313"}, ids...),
			payload: map[string]interface{}{"function": float64(4313)},
			output:  success,
		},
		{
			name: "every setting",
			args: append([]string{"--name", "renamed", "--function-id", "4313", "--args", "./fixtures/args.json"}, ids...),
			payload: map[string]interface{}{
				"name": "renamed", "function": float64(4313),
				"args": map[string]interface{}{"realm": "admin", "ttl": float64(60)},
			},
			output: success,
		},
		{
			name:    "update with file",
			args:    append([]string{"--file", "./fixtures/update.json"}, ids...),
			payload: map[string]interface{}{"args": map[string]interface{}{"realm": "guest"}},
			output:  success,
		},
		{
			name:    "missing IDs are asked for",
			args:    []string{"--name", "renamed"},
			answers: map[string]string{msg.AskInputApplicationID: "42", msg.AskInputInstanceID: "42069"},
			payload: map[string]interface{}{"name": "renamed"},
			output:  success,
		},
		{
			name:    "missing IDs are asked for with a file too",
			args:    []string{"--file", "./fixtures/update.json"},
			answers: map[string]string{msg.AskInputApplicationID: "42", msg.AskInputInstanceID: "42069"},
			payload: map[string]interface{}{"args": map[string]interface{}{"realm": "guest"}},
			output:  success,
		},
		{
			name: "error no setting given",
			args: ids,
			err:  msg.ErrorNoFieldInformed,
		},
		{
			name: "error file with no setting",
			args: append([]string{"--file", "./fixtures/empty.json"}, ids...),
			err:  msg.ErrorNoFieldInformed,
		},
		{
			name: "error --file with a setting flag is refused, not silently preferred",
			args: append([]string{"--file", "./fixtures/update.json", "--name", "other"}, ids...),
			err:  fmt.Errorf(msg.ErrorFileWithSettingFlag.Error(), "name"),
		},
		{
			name: "error file with the v4 active field, which v6 cannot send",
			args: append([]string{"--file", "./fixtures/active.json"}, ids...),
			err:  fmt.Errorf(msg.ErrorFileDroppedField.Error(), "active"),
		},
		{
			name: "error file with null args",
			args: append([]string{"--file", "./fixtures/null_args.json"}, ids...),
			err:  fmt.Errorf(msg.ErrorFileDroppedField.Error(), "args"),
		},
		{
			name:        "error file with a second JSON value is refused whole",
			args:        append([]string{"--file", "./fixtures/two_objects.json"}, ids...),
			errContains: "Failed to read the Function Instance from the file",
		},
		{
			name:        "error file that is not JSON",
			args:        append([]string{"--file", "./fixtures/not_json.txt"}, ids...),
			errContains: "Failed to read the Function Instance from the file",
		},
		{
			name: "error file does not exist",
			args: append([]string{"--file", "./fixtures/no_exist.json"}, ids...),
			err:  fmt.Errorf("%w: %s", utils.ErrorOpeningFile, "./fixtures/no_exist.json"),
		},
		{
			name: "error non-positive Function ID",
			args: append([]string{"--function-id", "0"}, ids...),
			err:  msg.ErrorInvalidFunctionID,
		},
		{
			name:        "error args that are a list",
			args:        append([]string{"--args", "./fixtures/args_list.json"}, ids...),
			errContains: msg.ErrorParseArgs.Error(),
		},
		{
			name:        "error null args are refused, not left out",
			args:        append([]string{"--args", "./fixtures/args_null.json"}, ids...),
			errContains: msg.ErrorParseArgs.Error(),
		},
		{
			name:        "error args file does not exist",
			args:        append([]string{"--args", "./fixtures/no_exist.json"}, ids...),
			errContains: msg.ErrorArgsFlag.Error(),
		},
		{
			name: "error non-positive Function Instance ID",
			args: []string{"--application-id", "42", "--instance-id", "0", "--name", "renamed"},
			err:  msg.ErrorInvalidInstanceID,
		},
		{
			name:    "error invalid Application ID typed",
			args:    []string{"--instance-id", "42069", "--name", "renamed"},
			answers: map[string]string{msg.AskInputApplicationID: "abc"},
			err:     msg.ErrorInvalidApplicationID,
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
					httpmock.REST("PATCH", instancePath),
					httpmock.WithHeader(httpmock.RESTPayload(http.StatusOK, string(response), func(payload map[string]interface{}) {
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
	mock.Register(httpmock.REST("PATCH", instancePath), httpmock.StatusStringResponse(http.StatusNotFound, `{"errors":[{"detail":"Not found."}]}`))
	f, out, _ := testutils.NewFactory(mock)

	cmd := NewCmd(f)
	cmd.SetArgs([]string{"--application-id", "42", "--instance-id", "42069", "--name", "renamed"})

	require.EqualError(t, cmd.Execute(), fmt.Sprintf(msg.ErrorUpdate.Error(), utils.ErrorNotFound404))
	assert.Empty(t, out.String())
}

func TestGlobalFlagsAreNotAFieldToUpdate(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	f, _, _ := testutils.NewFactory(&httpmock.Registry{})

	// The root command's --format is inherited into the command's flags.
	root := &cobra.Command{Use: "azion"}
	root.PersistentFlags().String("format", "", "")
	root.AddCommand(NewCmd(f))
	root.SetArgs([]string{"function-instance", "--application-id", "42", "--instance-id", "42069", "--format", "json"})

	require.ErrorIs(t, root.Execute(), msg.ErrorNoFieldInformed)
}

// An integer a float64 cannot hold, nested in the arguments, reaches the API
// with the digits the user wrote.
func TestArgsNumbersAreSentExact(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	response, err := os.ReadFile("./fixtures/response.json")
	require.NoError(t, err)

	for name, args := range map[string][]string{
		"--args": {"--application-id", "42", "--instance-id", "42069", "--args", "./fixtures/args_big_id.json"},
		"--file": {"--application-id", "42", "--instance-id", "42069", "--file", "./fixtures/file_big_id.json"},
	} {
		t.Run(name, func(t *testing.T) {
			var sent string
			mock := &httpmock.Registry{}
			mock.Register(httpmock.REST("PATCH", instancePath), func(req *http.Request) (*http.Response, error) {
				body, err := io.ReadAll(req.Body)
				sent = string(body)
				if err != nil {
					return nil, err
				}
				return httpmock.WithHeader(httpmock.StatusStringResponse(http.StatusOK, string(response)), "Content-Type", "application/json")(req)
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
	cmd.SetArgs([]string{"--application-id", "42", "--instance-id", "42069", "--file", "./fixtures/control_char_field.json"})

	err := cmd.Execute()

	require.Error(t, err)
	assert.NotContains(t, err.Error(), "\x1b")
	assert.Contains(t, err.Error(), `"\x1b[2J"`)
}
