package init

import (
	"encoding/json"
	"errors"
	"os"
	"testing"

	"github.com/AlecAivazis/survey/v2"
	msg "github.com/aziontech/azion-cli/messages/init"
	msgVulcan "github.com/aziontech/azion-cli/messages/vulcan"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/logger"
	vulcanPkg "github.com/aziontech/azion-cli/pkg/vulcan"
	"go.uber.org/zap/zapcore"
)

func Test_initCmd_askForInput(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	type fields struct {
		askOne func(p survey.Prompt, response interface{}, opts ...survey.AskOpt) error
	}
	type args struct {
		msg       string
		defaultIn string
	}
	tests := []struct {
		name     string
		fields   fields
		args     args
		want     string
		wantErr  bool
		readFile func(filename string) ([]byte, error)
	}{
		{
			name: "success flow",
			readFile: func(filename string) ([]byte, error) {
				return nil, nil
			},
			fields: fields{
				askOne: func(
					p survey.Prompt,
					response interface{},
					opts ...survey.AskOpt,
				) error {
					return nil
				},
			},
			args: args{
				msg:       "",
				defaultIn: "",
			},
			want:    "",
			wantErr: false,
		},
		{
			name: "error askOne",
			fields: fields{
				askOne: func(
					p survey.Prompt,
					response interface{},
					opts ...survey.AskOpt,
				) error {
					return errors.New("error askOne")
				},
			},
			args: args{
				msg:       "",
				defaultIn: "",
			},
			want:    "",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := &initCmd{
				askOne:     tt.fields.askOne,
				fileReader: tt.readFile,
			}
			got, err := cmd.askForInput(tt.args.msg, tt.args.defaultIn)
			if (err != nil) != tt.wantErr {
				t.Errorf("initCmd.askForInput() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("initCmd.askForInput() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_initCmd_selectVulcanTemplates(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	type fields struct {
		preset                string
		auto                  bool
		packageManager        string
		pathWorkingDir        string
		commandRunner         func(envVars []string, comm string) (string, int, error)
		commandRunnerOutput   func(f *cmdutil.Factory, comm string, envVars []string) (string, error)
		commandRunInteractive func(f *cmdutil.Factory, comm string) error
		load                  func(filenames ...string) (err error)
		fileReader            func(path string) ([]byte, error)
		unmarshal             func(data []byte, v any) error
	}
	type args struct {
		vul *vulcanPkg.VulcanPkg
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		{
			name: "success flow",
			fields: fields{
				unmarshal: json.Unmarshal,
				fileReader: func(filename string) ([]byte, error) {
					return []byte(infoJsonData), nil
				},
				commandRunnerOutput: func(
					f *cmdutil.Factory,
					comm string,
					envVars []string,
				) (string, error) {
					return "3.2.1", nil
				},
				commandRunInteractive: func(f *cmdutil.Factory, comm string) error {
					return nil
				},
				load: func(filenames ...string) (err error) {
					os.Setenv("preset", "vanilla")
					return nil
				},
			},
			args: args{
				vul: &vulcanPkg.VulcanPkg{
					CheckVulcanMajor: func(
						currentVersion string,
						f *cmdutil.Factory,
						vulcan *vulcanPkg.VulcanPkg,
					) error {
						return nil
					},
					Command: func(flags, params string, f *cmdutil.Factory) string {
						return "init"
					},
				},
			},
			wantErr: false,
		},
		{
			name: "success flow with the flags",
			fields: fields{
				unmarshal: json.Unmarshal,
				fileReader: func(filename string) ([]byte, error) {
					return []byte(infoJsonData), nil
				},
				preset:         "vanilla",
				pathWorkingDir: "./azion/pathmock",
				commandRunnerOutput: func(
					f *cmdutil.Factory,
					comm string,
					envVars []string,
				) (string, error) {
					return "3.2.1", nil
				},
				commandRunInteractive: func(f *cmdutil.Factory, comm string) error {
					return nil
				},
				load: func(filenames ...string) (err error) {
					os.Setenv("preset", "vite")
					return nil
				},
			},
			args: args{
				vul: &vulcanPkg.VulcanPkg{
					CheckVulcanMajor: func(
						currentVersion string,
						f *cmdutil.Factory,
						vulcan *vulcanPkg.VulcanPkg,
					) error {
						return nil
					},
					Command: func(flags, params string, f *cmdutil.Factory) string {
						return "init"
					},
				},
			},
			wantErr: false,
		},
		{
			name: "error command runner output",
			fields: fields{
				preset:         "vanilla",
				pathWorkingDir: "./azion/pathmock",
				commandRunnerOutput: func(
					f *cmdutil.Factory,
					comm string,
					envVars []string,
				) (string, error) {
					return "3.2.1", errors.New("error commandRunnerOutput")
				},
				commandRunInteractive: func(f *cmdutil.Factory, comm string) error {
					return nil
				},
				load: func(filenames ...string) (err error) {
					os.Setenv("preset", "vanilla")
					return nil
				},
			},
			args: args{
				vul: &vulcanPkg.VulcanPkg{
					CheckVulcanMajor: func(
						currentVersion string,
						f *cmdutil.Factory,
						vulcan *vulcanPkg.VulcanPkg,
					) error {
						return nil
					},
					Command: func(flags, params string, f *cmdutil.Factory) string {
						return "init"
					},
				},
			},
			wantErr: true,
		},
		{
			name: "error CheckVulcanMajor",
			fields: fields{
				preset:         "vanilla",
				pathWorkingDir: "./azion/pathmock",
				commandRunnerOutput: func(
					f *cmdutil.Factory,
					comm string,
					envVars []string,
				) (string, error) {
					return "3.2.1", nil
				},
				commandRunInteractive: func(f *cmdutil.Factory, comm string) error {
					return nil
				},
				load: func(filenames ...string) (err error) {
					os.Setenv("preset", "vanilla")
					return nil
				},
			},
			args: args{
				vul: &vulcanPkg.VulcanPkg{
					CheckVulcanMajor: func(
						currentVersion string,
						f *cmdutil.Factory,
						vulcan *vulcanPkg.VulcanPkg,
					) error {
						return errors.New("error CheckVulcanMajor")
					},
					Command: func(flags, params string, f *cmdutil.Factory) string {
						return "init"
					},
				},
			},
			wantErr: true,
		},
		{
			name: "error getVulcanEnvInfo",
			fields: fields{
				preset:         "vanilla",
				pathWorkingDir: "./azion/pathmock",
				commandRunnerOutput: func(
					f *cmdutil.Factory,
					comm string,
					envVars []string,
				) (string, error) {
					return "3.2.1", nil
				},
				commandRunInteractive: func(f *cmdutil.Factory, comm string) error {
					return nil
				},
				load: func(filenames ...string) (err error) {
					return errors.New("error load")
				},
				fileReader: func(path string) ([]byte, error) {
					return nil, errors.New("error reading info.json")
				},
			},
			args: args{
				vul: &vulcanPkg.VulcanPkg{
					CheckVulcanMajor: func(
						currentVersion string,
						f *cmdutil.Factory,
						vulcan *vulcanPkg.VulcanPkg,
					) error {
						return nil
					},
					Command: func(flags, params string, f *cmdutil.Factory) string {
						return "init"
					},
				},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := &initCmd{
				preset:                tt.fields.preset,
				auto:                  tt.fields.auto,
				packageManager:        tt.fields.packageManager,
				pathWorkingDir:        tt.fields.pathWorkingDir,
				commandRunner:         tt.fields.commandRunner,
				commandRunnerOutput:   tt.fields.commandRunnerOutput,
				commandRunInteractive: tt.fields.commandRunInteractive,
				load:                  tt.fields.load,
				fileReader:            tt.fields.fileReader,
				unmarshal:             tt.fields.unmarshal,
			}
			if err := cmd.selectVulcanTemplates(tt.args.vul); (err != nil) != tt.wantErr {
				t.Errorf("initCmd.selectVulcanTemplates() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_initCmd_depsInstall(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	type fields struct {
		packageManager        string
		commandRunInteractive func(f *cmdutil.Factory, comm string) error
	}
	tests := []struct {
		name    string
		fields  fields
		wantErr bool
	}{
		{
			name: "flow completed with success",
			fields: fields{
				packageManager: "npm",
				commandRunInteractive: func(f *cmdutil.Factory, comm string) error {
					return nil
				},
			},
			wantErr: false,
		},
		{
			name: "error run command interactive",
			fields: fields{
				packageManager: "npm",
				commandRunInteractive: func(f *cmdutil.Factory, comm string) error {
					return msg.ErrorDeps
				},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := &initCmd{
				packageManager:        tt.fields.packageManager,
				commandRunInteractive: tt.fields.commandRunInteractive,
			}
			if err := cmd.depsInstall(); (err != nil) != tt.wantErr {
				t.Errorf("initCmd.depsInstall() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_initCmd_getVulcanInfo(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	type fields struct {
		pathWorkingDir string
		unmarshal      func(data []byte, v interface{}) error
	}
	tests := []struct {
		name       string
		fields     fields
		mockFile   string
		wantPreset string
		wantErr    bool
		readFile   func(filename string) ([]byte, error)
	}{
		{
			name: "flow completed with success",
			fields: fields{
				pathWorkingDir: "/path/to/working/dir",
				unmarshal: func(data []byte, v interface{}) error {
					// Mocking unmarshalling process
					*(v.(*Item)) = Item{
						Preset: "astro",
					}
					return nil
				},
			},
			wantPreset: "astro",
			wantErr:    false,
			readFile: func(filename string) ([]byte, error) {
				return []byte(`{"name": "Test Template", "message": "A test template", "preset": "astro", "path": "/test"}`), nil
			},
		},
		{
			name: "flow completed with complex extras structure",
			fields: fields{
				pathWorkingDir: "/path/to/working/dir",
				unmarshal: func(data []byte, v interface{}) error {
					// Mocking unmarshalling process with complex structure
					*(v.(*Item)) = Item{
						Name:    "Cosmic - Simple Astro Blog",
						Message: "An Astro blog template powered by Cosmic",
						Preset:  "astro",
						Path:    "/cosmic-simple-astro-blog",
						Extras: &Extras{
							Type: "env",
							Inputs: []ExtraInput{
								{Key: "PUBLIC_COSMIC_BUCKET_SLUG", Text: "Type the Bucket Slug of your Cosmic project"},
								{Key: "PUBLIC_COSMIC_READ_KEY", Text: "Type the Read Key of your Cosmic project"},
							},
						},
					}
					return nil
				},
			},
			wantPreset: "astro",
			wantErr:    false,
			readFile: func(filename string) ([]byte, error) {
				return []byte(`{
					"name": "Cosmic - Simple Astro Blog",
					"message": "An Astro blog template powered by Cosmic",
					"preset": "astro",
					"path": "/cosmic-simple-astro-blog",
					"extras": {
						"type": "env",
						"inputs": [
							{"key": "PUBLIC_COSMIC_BUCKET_SLUG", "text": "Type the Bucket Slug of your Cosmic project"},
							{"key": "PUBLIC_COSMIC_READ_KEY", "text": "Type the Read Key of your Cosmic project"}
						]
					}
				}`), nil
			},
		},
		{
			name: "error reading the file",
			fields: fields{
				pathWorkingDir: "/path/to/working/dir",
				unmarshal: func(data []byte, v interface{}) error {
					return errors.New("error unmarshalling json")
				},
			},
			wantPreset: "",
			wantErr:    true,
			readFile: func(filename string) ([]byte, error) {
				return nil, errors.New("error reading json")
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := &initCmd{
				pathWorkingDir: tt.fields.pathWorkingDir,
				unmarshal:      tt.fields.unmarshal,
				fileReader:     tt.readFile,
			}

			gotPreset, err := cmd.getVulcanInfo()
			if (err != nil) != tt.wantErr {
				t.Errorf("initCmd.getVulcanInfo() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if gotPreset != tt.wantPreset {
				t.Errorf("initCmd.getVulcanInfo() gotPreset = %v, want %v", gotPreset, tt.wantPreset)
			}
		})
	}
}

func Test_initCmd_selectOption(t *testing.T) {
	options := []string{"Astro", "Next"}
	noPrompt := func(survey.Prompt, interface{}, ...survey.AskOpt) error {
		return errors.New("unexpected prompt")
	}

	tests := []struct {
		name    string
		auto    bool
		value   string
		options []string
		askOne  func(p survey.Prompt, response interface{}, opts ...survey.AskOpt) error
		want    string
		wantErr bool
	}{
		{name: "flag value, case insensitive", value: "next", options: options, askOne: noPrompt, want: "Next"},
		{name: "flag value not listed", value: "nope", options: options, askOne: noPrompt, wantErr: true},
		{name: "auto with a single option", auto: true, options: []string{"Astro"}, askOne: noPrompt, want: "Astro"},
		{name: "auto without the flag", auto: true, options: options, askOne: noPrompt, wantErr: true},
		{
			name:    "asks when not auto",
			options: options,
			askOne: func(_ survey.Prompt, response interface{}, _ ...survey.AskOpt) error {
				*response.(*string) = "Astro"
				return nil
			},
			want: "Astro",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := &initCmd{auto: tt.auto, askOne: tt.askOne}
			got, err := cmd.selectOption("preset", tt.value, "Choose a preset:", tt.options)
			if (err != nil) != tt.wantErr {
				t.Fatalf("selectOption() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("selectOption() = %q, want %q", got, tt.want)
			}
		})
	}
}

func Test_initCmd_selectVulcanTemplates_preset(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	run := func(preset string) (string, bool, error) {
		var params string
		var ran bool
		cmd := &initCmd{
			preset:    preset,
			unmarshal: json.Unmarshal,
			fileReader: func(string) ([]byte, error) {
				return []byte(infoJsonData), nil
			},
			commandRunnerOutput: func(*cmdutil.Factory, string, []string) (string, error) {
				return "3.2.1", nil
			},
			commandRunInteractive: func(*cmdutil.Factory, string) error {
				ran = true
				return nil
			},
		}
		vul := &vulcanPkg.VulcanPkg{
			CheckVulcanMajor: func(string, *cmdutil.Factory, *vulcanPkg.VulcanPkg) error { return nil },
			Command: func(_, p string, _ *cmdutil.Factory) string {
				params = p
				return p
			},
		}
		err := cmd.selectVulcanTemplates(vul)
		return params, ran, err
	}

	t.Run("a preset name is quoted and sent", func(t *testing.T) {
		params, ran, err := run("astro")
		if err != nil {
			t.Fatalf("selectVulcanTemplates() error = %v", err)
		}
		if want := `build --preset 'astro' --only-generate-config`; params != want || !ran {
			t.Errorf("bundler params = %s (ran: %v), want %s", params, ran, want)
		}
	})

	t.Run("anything else is refused before a command runs", func(t *testing.T) {
		for _, preset := range []string{"x'$(id)'x; id #", "astro; id", "$(id)", "a b"} {
			_, ran, err := run(preset)
			if !errors.Is(err, msgVulcan.ErrInvalidPreset) {
				t.Errorf("selectVulcanTemplates() with preset %q error = %v, want ErrInvalidPreset", preset, err)
			}
			if ran {
				t.Errorf("a command was run with the invalid preset %q", preset)
			}
		}
	})
}
