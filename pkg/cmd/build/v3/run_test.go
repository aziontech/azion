package build

import (
	"errors"
	"io"
	"io/fs"
	"strings"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/build"
	msgVulcan "github.com/aziontech/azion-cli/messages/vulcan"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/pkg/iostreams"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/spf13/viper"
	"go.uber.org/zap/zapcore"
)

func TestBuildCmd_run(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	type fields struct {
		Io                    *iostreams.IOStreams
		WriteFile             func(filename string, data []byte, perm fs.FileMode) error
		CommandRunnerStream   func(out io.Writer, cmd string, envvars []string) error
		CommandRunInteractive func(f *cmdutil.Factory, comm string) error
		CommandRunner         func(f *cmdutil.Factory, comm string, envVars []string) (string, error)
		FileReader            func(path string) ([]byte, error)
		GetAzionJsonContent   func(pathConf string) (*contracts.AzionApplicationOptionsV3, error)
		WriteAzionJsonContent func(conf *contracts.AzionApplicationOptionsV3, confPath string) error
		EnvLoader             func(path string) ([]string, error)
		Stat                  func(path string) (fs.FileInfo, error)
		GetWorkDir            func() (string, error)
		f                     *cmdutil.Factory
	}
	type args struct {
		fields *contracts.BuildInfoV3
		msgs   *[]string
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		{
			name: "flow completed with success",
			fields: fields{
				GetAzionJsonContent: func(pathConf string) (*contracts.AzionApplicationOptionsV3, error) {
					return &contracts.AzionApplicationOptionsV3{}, nil
				},
				Io: iostreams.System(),
				CommandRunner: func(
					f *cmdutil.Factory,
					comm string,
					envVars []string,
				) (string, error) {
					return "", nil
				},
				CommandRunInteractive: func(f *cmdutil.Factory, comm string) error {
					return nil
				},
				WriteAzionJsonContent: func(
					conf *contracts.AzionApplicationOptionsV3,
					confPath string,
				) error {
					return nil
				},
				f: &cmdutil.Factory{
					Flags: cmdutil.Flags{
						GlobalFlagAll: false,
						Format:        "",
						Out:           "",
						NoColor:       false,
					},
					IOStreams: iostreams.System(),
					Config:    viper.New(),
				},
			},
			args: args{
				fields: &contracts.BuildInfoV3{
					ProjectPath: "",
				},
				msgs: &[]string{},
			},
		},
		{
			name: "flow completed with success, fields full values",
			fields: fields{
				GetAzionJsonContent: func(pathConf string) (*contracts.AzionApplicationOptionsV3, error) {
					return &contracts.AzionApplicationOptionsV3{}, nil
				},
				Io: iostreams.System(),
				CommandRunner: func(
					f *cmdutil.Factory,
					comm string,
					envVars []string,
				) (string, error) {
					return "", nil
				},
				CommandRunInteractive: func(f *cmdutil.Factory, comm string) error {
					return nil
				},
				WriteAzionJsonContent: func(
					conf *contracts.AzionApplicationOptionsV3,
					confPath string,
				) error {
					return nil
				},
				f: &cmdutil.Factory{
					Flags: cmdutil.Flags{
						GlobalFlagAll: false,
						Format:        "",
						Out:           "",
						NoColor:       false,
					},
					IOStreams: iostreams.System(),
					Config:    viper.New(),
				},
			},
			args: args{
				fields: &contracts.BuildInfoV3{
					ProjectPath:   "",
					Preset:        "vanilla",
					Entry:         "no",
					NodePolyfills: "true",
					OwnWorker:     "true",
					IsFirewall:    true,
				},
				msgs: &[]string{},
			},
		},
		{
			name: "Error Get Azion json",
			fields: fields{
				GetAzionJsonContent: func(pathConf string) (*contracts.AzionApplicationOptionsV3, error) {
					return &contracts.AzionApplicationOptionsV3{}, msg.ErrorBuilding
				},
				Io: iostreams.System(),
				CommandRunner: func(
					f *cmdutil.Factory,
					comm string,
					envVars []string,
				) (string, error) {
					return "", nil
				},
				CommandRunInteractive: func(f *cmdutil.Factory, comm string) error {
					return nil
				},
				WriteAzionJsonContent: func(
					conf *contracts.AzionApplicationOptionsV3,
					confPath string,
				) error {
					return nil
				},
				f: &cmdutil.Factory{
					Flags: cmdutil.Flags{
						GlobalFlagAll: false,
						Format:        "",
						Out:           "",
						NoColor:       false,
					},
					IOStreams: iostreams.System(),
					Config:    viper.New(),
				},
			},
			args: args{
				fields: &contracts.BuildInfoV3{
					ProjectPath:   "",
					Preset:        "vanilla",
					Entry:         "no",
					NodePolyfills: "true",
					OwnWorker:     "true",
					IsFirewall:    true,
				},
				msgs: &[]string{},
			},
			wantErr: true,
		},
		{
			name: "Error parse NodePolyfills",
			fields: fields{
				GetAzionJsonContent: func(pathConf string) (*contracts.AzionApplicationOptionsV3, error) {
					return &contracts.AzionApplicationOptionsV3{}, nil
				},
				Io: iostreams.System(),
				CommandRunner: func(
					f *cmdutil.Factory,
					comm string,
					envVars []string,
				) (string, error) {
					return "", nil
				},
				CommandRunInteractive: func(f *cmdutil.Factory, comm string) error {
					return nil
				},
				WriteAzionJsonContent: func(
					conf *contracts.AzionApplicationOptionsV3,
					confPath string,
				) error {
					return nil
				},
				f: &cmdutil.Factory{
					Flags: cmdutil.Flags{
						GlobalFlagAll: false,
						Format:        "",
						Out:           "",
						NoColor:       false,
					},
					IOStreams: iostreams.System(),
					Config:    viper.New(),
				},
			},
			args: args{
				fields: &contracts.BuildInfoV3{
					ProjectPath:   "",
					Preset:        "vanilla",
					Entry:         "no",
					NodePolyfills: "adf",
					OwnWorker:     "true",
					IsFirewall:    true,
				},
				msgs: &[]string{},
			},
			wantErr: true,
		},
		{
			name: "Error parse OwnWorker",
			fields: fields{
				GetAzionJsonContent: func(pathConf string) (*contracts.AzionApplicationOptionsV3, error) {
					return &contracts.AzionApplicationOptionsV3{}, nil
				},
				Io: iostreams.System(),
				CommandRunner: func(
					f *cmdutil.Factory,
					comm string,
					envVars []string,
				) (string, error) {
					return "", nil
				},
				CommandRunInteractive: func(f *cmdutil.Factory, comm string) error {
					return nil
				},
				WriteAzionJsonContent: func(
					conf *contracts.AzionApplicationOptionsV3,
					confPath string,
				) error {
					return nil
				},
				f: &cmdutil.Factory{
					Flags: cmdutil.Flags{
						GlobalFlagAll: false,
						Format:        "",
						Out:           "",
						NoColor:       false,
					},
					IOStreams: iostreams.System(),
					Config:    viper.New(),
				},
			},
			args: args{
				fields: &contracts.BuildInfoV3{
					ProjectPath:   "",
					Preset:        "vanilla",
					Entry:         "no",
					NodePolyfills: "true",
					OwnWorker:     "adf",
					IsFirewall:    true,
				},
				msgs: &[]string{},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := &BuildCmd{
				Io:                    tt.fields.Io,
				WriteFile:             tt.fields.WriteFile,
				CommandRunnerStream:   tt.fields.CommandRunnerStream,
				CommandRunInteractive: tt.fields.CommandRunInteractive,
				CommandRunner:         tt.fields.CommandRunner,
				FileReader:            tt.fields.FileReader,
				GetAzionJsonContent:   tt.fields.GetAzionJsonContent,
				WriteAzionJsonContent: tt.fields.WriteAzionJsonContent,
				EnvLoader:             tt.fields.EnvLoader,
				Stat:                  tt.fields.Stat,
				GetWorkDir:            tt.fields.GetWorkDir,
				f:                     tt.fields.f,
			}
			if err := b.run(tt.args.fields, tt.args.msgs); (err != nil) != tt.wantErr {
				t.Errorf("BuildCmd.run() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestBuildCmd_run_aliasEnv(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	tests := []struct {
		name     string
		aliasEnv bool
		wantHas  bool
	}{
		{
			name:     "alias env sent to bundler",
			aliasEnv: true,
			wantHas:  true,
		},
		{
			name:     "alias env not informed",
			aliasEnv: false,
			wantHas:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var commandRun string
			b := &BuildCmd{
				Io: iostreams.System(),
				GetAzionJsonContent: func(pathConf string) (*contracts.AzionApplicationOptionsV3, error) {
					return &contracts.AzionApplicationOptionsV3{}, nil
				},
				WriteAzionJsonContent: func(conf *contracts.AzionApplicationOptionsV3, confPath string) error {
					return nil
				},
				CommandRunner: func(f *cmdutil.Factory, comm string, envVars []string) (string, error) {
					return "", nil
				},
				CommandRunInteractive: func(f *cmdutil.Factory, comm string) error {
					commandRun = comm
					return nil
				},
				f: &cmdutil.Factory{
					IOStreams: iostreams.System(),
					Config:    viper.New(),
				},
			}

			msgs := []string{}
			if err := b.run(&contracts.BuildInfoV3{AliasEnv: tt.aliasEnv}, &msgs); err != nil {
				t.Fatalf("BuildCmd.run() error = %v", err)
			}

			if strings.Contains(commandRun, "--alias-env") != tt.wantHas {
				t.Errorf("BuildCmd.run() command = %q, want contains --alias-env = %v", commandRun, tt.wantHas)
			}
		})
	}
}

func TestBuildCmd_run_refusesAnInvalidPreset(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	newBuild := func(captured *string) *BuildCmd {
		return &BuildCmd{
			Io: iostreams.System(),
			GetAzionJsonContent: func(string) (*contracts.AzionApplicationOptionsV3, error) {
				return &contracts.AzionApplicationOptionsV3{}, nil
			},
			WriteAzionJsonContent: func(*contracts.AzionApplicationOptionsV3, string) error { return nil },
			CommandRunner: func(*cmdutil.Factory, string, []string) (string, error) {
				return "", nil
			},
			CommandRunInteractive: func(_ *cmdutil.Factory, comm string) error {
				*captured = comm
				return nil
			},
			f: &cmdutil.Factory{IOStreams: iostreams.System(), Config: viper.New()},
		}
	}

	t.Run("a preset name is sent as it always was", func(t *testing.T) {
		var captured string
		if err := newBuild(&captured).run(&contracts.BuildInfoV3{Preset: "vanilla"}, &[]string{}); err != nil {
			t.Fatalf("run() error = %v", err)
		}
		if want := "build --preset vanilla"; !strings.HasSuffix(captured, want) {
			t.Errorf("command = %s, want it to end in %s", captured, want)
		}
	})

	t.Run("anything else is refused before a command runs", func(t *testing.T) {
		captured := "none"
		err := newBuild(&captured).run(&contracts.BuildInfoV3{Preset: "x'$(id)'x; id #"}, &[]string{})
		if !errors.Is(err, msgVulcan.ErrInvalidPreset) {
			t.Fatalf("run() error = %v, want ErrInvalidPreset", err)
		}
		if captured != "none" {
			t.Errorf("a command was run with the invalid preset: %q", captured)
		}
	})
}
