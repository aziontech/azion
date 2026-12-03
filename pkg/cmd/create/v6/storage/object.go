package storage

import (
	"context"
	"fmt"
	"os"

	"github.com/MakeNowJust/heredoc"
	"github.com/spf13/cobra"
	"go.uber.org/zap"

	msg "github.com/aziontech/azion-cli/messages/storage"
	"github.com/aziontech/azion-cli/pkg/cmd/storagev6"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/aziontech/azion-cli/utils"
)

// Object is `azion create storage object`.
type Object struct {
	BucketName string `json:"bucket-name"`
	ObjectKey  string `json:"object-key"`
	Source     string `json:"source"`
	fileJSON   string

	factory *cmdutil.Factory
	prompts storagev6.Prompts
	// Create is the API call, swapped out in tests.
	Create func(ctx context.Context, bucket, key, contentType string, body *os.File) error
}

func NewObject(f *cmdutil.Factory) *Object {
	return &Object{
		factory: f,
		prompts: storagev6.DefaultPrompts(),
		Create: func(ctx context.Context, bucket, key, contentType string, body *os.File) error {
			return registry.StorageV6(f).CreateObject(ctx, bucket, key, contentType, body)
		},
	}
}

func NewObjectCmd(o *Object) *cobra.Command {
	cmd := &cobra.Command{
		Use:           msg.USAGE_OBJECTS,
		Short:         msg.SHORT_DESCRIPTION_CREATE_OBJECTS,
		Long:          msg.LONG_DESCRIPTION_CREATE_OBJECTS,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example:       heredoc.Doc(msg.EXAMPLE_CREATE_OBJECTS),
		RunE:          o.RunE,
	}

	flags := cmd.Flags()
	flags.StringVar(&o.BucketName, "bucket-name", "", msg.FLAG_NAME_BUCKET)
	flags.StringVar(&o.ObjectKey, "object-key", "", msg.FLAG_NAME_CREATE_OBJECT)
	flags.StringVar(&o.Source, "source", "", msg.FLAG_NAME_CREATE_SOURCE)
	flags.StringVar(&o.fileJSON, "file", "", msg.FLAG_FILE_JSON_CREATE_OBJECTS)
	flags.BoolP("help", "h", false, msg.FLAG_HELP_CREATE_OBJECTS)
	return cmd
}

func (o *Object) RunE(cmd *cobra.Command, args []string) error {
	if cmd.Flags().Changed("file") {
		if err := utils.FlagFileUnmarshalJSON(o.fileJSON, o); err != nil {
			return utils.ErrorUnmarshalReader
		}
	} else if err := o.askMissing(cmd); err != nil {
		return err
	}

	file, contentType, err := storagev6.OpenSource(o.Source)
	if err != nil {
		logger.Debug("Error while reading the file to upload", zap.String("source", o.Source), zap.Error(err))
		return fmt.Errorf(msg.ERROR_CREATE_OBJECT, err)
	}
	defer file.Close()

	if err := o.Create(context.Background(), o.BucketName, o.ObjectKey, contentType, file); err != nil {
		return fmt.Errorf(msg.ERROR_CREATE_OBJECT, err)
	}

	return output.Print(&output.GeneralOutput{
		Msg:   msg.OUTPUT_CREATE_OBJECT,
		Out:   o.factory.IOStreams.Out,
		Flags: o.factory.Flags,
	})
}

func (o *Object) askMissing(cmd *cobra.Command) error {
	asks := []struct {
		flag   string
		prompt string
		dst    *string
	}{
		{"bucket-name", msg.ASK_NAME_CREATE_BUCKET, &o.BucketName},
		{"object-key", msg.ASK_OBJECT_KEY_CREATE_OBJECT, &o.ObjectKey},
		{"source", msg.ASK_SOURCE_CREATE_OBJECT, &o.Source},
	}
	for _, a := range asks {
		if cmd.Flags().Changed(a.flag) {
			continue
		}
		answer, err := o.prompts.AskInput(a.prompt)
		if err != nil {
			logger.Debug("Error while parsing answer", zap.Error(err))
			return utils.ErrorParseResponse
		}
		*a.dst = answer
	}
	return nil
}
