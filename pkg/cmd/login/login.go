package login

import (
	"fmt"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/login"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/token"
	"github.com/aziontech/azion-cli/utils"
	"github.com/pelletier/go-toml/v2"
	"github.com/spf13/cobra"
	"go.uber.org/zap"

	"github.com/skratchdot/open-golang/open"
)

var confirmFn = utils.Confirm

type login struct {
	factory          *cmdutil.Factory
	askOne           func(p survey.Prompt, response interface{}, opts ...survey.AskOpt) error
	run              func(input string) error
	server           Server
	token            token.TokenInterface
	marshalToml      func(v interface{}) ([]byte, error)
	askInput         func(msg string) (string, error)
	askPassword      func(msg string) (string, error)
	Username         string
	Password         string
	TokenValue       string
	Uuid             string
	UserInfo         token.UserInfo
	CreateNewProfile bool
	NewProfileName   string
}

func New(f *cmdutil.Factory) *cobra.Command {
	return cmd(factory(f))
}

func factory(f *cmdutil.Factory) *login {
	tk := token.New(&token.Config{Client: f.HttpClient})
	return &login{
		factory:     f,
		askOne:      survey.AskOne,
		run:         open.Run,
		server:      nil, // Will be initialized dynamically in browserLogin
		token:       tk,
		marshalToml: toml.Marshal,
		askInput:    utils.AskInput,
		askPassword: utils.AskPassword,
	}
}

func cmd(l *login) *cobra.Command {
	cmd := &cobra.Command{
		Use:   msg.Usage,
		Short: msg.ShortDescription,
		Long:  msg.LongDescription,
		Example: heredoc.Doc(`
		$ azion login --help
		$ azion login --username fulanodasilva@gmail.com --password "senhasecreta"
        `),
		RunE: func(cmd *cobra.Command, args []string) error {
			l.CreateNewProfile = confirmFn(l.factory.GlobalFlagAll, msg.QuestionCreateProfile, true)
			if l.CreateNewProfile {
				profileNameInput, err := utils.AskInput(msg.AskProfileName)
				if err != nil {
					return fmt.Errorf(msg.ErrorGetProfileName.Error(), err)
				}
				l.NewProfileName = profileNameInput
			}

			// Credentials passed as flags already choose the terminal login.
			answer := "terminal"
			if !cmd.Flags().Changed("username") && !cmd.Flags().Changed("password") {
				var err error
				answer, err = l.selectLoginMode()
				if err != nil {
					return err
				}
			}

			switch {
			case strings.Contains(answer, "browser"):
				err := l.browserLogin() // Server will be initialized in browserLogin
				if err != nil {
					return err
				}
			case strings.Contains(answer, "terminal"):
				err := l.terminalLogin(cmd)
				if err != nil {
					return err
				}
			default:
				return msg.ErrorInvalidLogin
			}

			if err := l.validateToken(l.TokenValue); err != nil {
				return err
			}

			if err := l.saveSettings(); err != nil {
				return err
			}

			loginOut := output.GeneralOutput{
				Msg:   fmt.Sprintf(msg.Success),
				Out:   l.factory.IOStreams.Out,
				Flags: l.factory.Flags,
			}
			return output.Print(&loginOut)
		},
	}

	flags := cmd.Flags()
	flags.StringVar(&l.Username, "username", "", msg.FlagUsername)
	flags.StringVar(&l.Password, "password", "", msg.FlagPassword)
	flags.BoolP("help", "h", false, msg.FlagHelp)

	return cmd
}

func (l *login) selectLoginMode() (answer string, err error) {
	prompt := &survey.Select{
		Message: "Choose a login method:",
		Options: []string{"Log in via browser", "Log in via terminal"},
	}
	err = l.askOne(prompt, &answer)
	if err != nil {
		return "", err
	}
	return answer, nil
}

func (l *login) saveSettings() error {
	settings := token.Settings{
		UUID:        l.Uuid,
		Token:       l.TokenValue,
		ClientId:    l.UserInfo.Results.ClientID,
		Email:       l.UserInfo.Results.Email,
		S3AccessKey: "",
		S3SecretKey: "",
		S3Bucket:    "",
	}

	var profileName string
	if l.CreateNewProfile {
		profileName = l.NewProfileName

		err := token.WriteSettings(settings, profileName)
		if err != nil {
			return err
		}

		profile := token.Profile{Name: profileName}
		err = token.WriteProfiles(profile)
		if err != nil {
			return fmt.Errorf(msg.ErrorSetActiveProfile.Error(), err)
		}

		fmt.Fprintf(l.factory.IOStreams.Out, msg.ProfileCreated+"\n", profileName)
	} else {
		profileName = l.factory.GetActiveProfile()
		err := token.WriteSettings(settings, profileName)
		if err != nil {
			return err
		}
	}

	fmt.Fprintf(l.factory.IOStreams.Out, msg.TokenSavedToProfile+"\n", profileName)
	return nil
}

func (l *login) validateToken(token string) error {
	tokenValid, user, err := l.token.Validate(&token)
	l.UserInfo = user
	if err != nil {
		logger.Debug("Error while validating the token", zap.Error(err))
		return err
	}

	if !tokenValid {
		return msg.ErrorTokenCreateInvalid
	}

	return nil
}
