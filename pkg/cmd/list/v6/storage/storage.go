// Package storage is `azion list storage` for v6 accounts. It keeps the v4
// command's shape and flags and calls the v6 storage API.
package storage

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/MakeNowJust/heredoc"
	"github.com/spf13/cobra"

	"github.com/aziontech/azion-cli/messages/general"
	msg "github.com/aziontech/azion-cli/messages/storage"
	api "github.com/aziontech/azion-cli/pkg/api/v6/storage"
	"github.com/aziontech/azion-cli/pkg/cmd/storagev6"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/registry"
	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"
)

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:           msg.USAGE,
		Short:         msg.SHORT_DESCRIPTION_LIST,
		Long:          msg.LONG_DESCRIPTION_LIST,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example:       msg.EXAMPLE_LIST,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.AddCommand(NewBucketCmd(NewBucket(f)))
	cmd.AddCommand(NewObjectCmd(NewObject(f)))
	cmd.Flags().BoolP("help", "h", false, msg.FLAG_HELP)
	return cmd
}

// Bucket is `azion list storage bucket`.
type Bucket struct {
	Options contracts.ListOptions

	factory *cmdutil.Factory
	// List is the API call, swapped out in tests.
	List func(ctx context.Context, opts *contracts.ListOptions) (*sdk.PaginatedBucketList, error)
}

func NewBucket(f *cmdutil.Factory) *Bucket {
	return &Bucket{
		factory: f,
		List: func(ctx context.Context, opts *contracts.ListOptions) (*sdk.PaginatedBucketList, error) {
			return registry.StorageV6(f).ListBuckets(ctx, opts)
		},
	}
}

func NewBucketCmd(b *Bucket) *cobra.Command {
	cmd := &cobra.Command{
		Use:           msg.USAGE_BUCKET,
		Short:         msg.SHORT_DESCRIPTION_LIST_BUCKET,
		Long:          msg.LONG_DESCRIPTION_LIST_BUCKET,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example:       heredoc.Doc(msg.EXAMPLE_LIST_BUCKET),
		RunE:          b.RunE,
	}

	flags := cmd.Flags()
	flags.Int64Var(&b.Options.Page, "page", 1, general.ApiListFlagPage)
	flags.Int64Var(&b.Options.PageSize, "page-size", 50, general.ApiListFlagPageSize)
	flags.BoolVar(&b.Options.Details, "details", false, general.ApiListFlagDetails)
	flags.BoolP("help", "h", false, msg.FLAG_HELP_LIST_BUCKET)
	return cmd
}

func (b *Bucket) RunE(cmd *cobra.Command, args []string) error {
	resp, err := b.List(context.Background(), &b.Options)
	if err != nil {
		return fmt.Errorf(msg.ERROR_LIST_BUCKET, err)
	}

	listOut := output.ListOutput{
		Columns: []string{"NAME", "WORKLOADS ACCESS"},
		GeneralOutput: output.GeneralOutput{
			Out:   b.factory.IOStreams.Out,
			Flags: b.factory.Flags,
		},
	}
	if b.Options.Details {
		listOut.Columns = append(listOut.Columns, "STATE", "LAST EDITOR", "LAST MODIFIED")
	}

	for _, v := range resp.GetResults() {
		ln := []string{v.GetName(), v.GetWorkloadsAccess()}
		if b.Options.Details {
			ln = append(ln, v.GetState(), v.GetLastEditor(), formatTime(v.GetLastModified()))
		}
		listOut.Lines = append(listOut.Lines, ln)
	}
	return output.Print(&listOut)
}

// Object is `azion list storage object`.
type Object struct {
	BucketName string
	Options    contracts.ListOptions
	Prefix     string
	FirstLevel bool

	factory *cmdutil.Factory
	prompts storagev6.Prompts
	// List is the API call, swapped out in tests.
	List func(ctx context.Context, bucket string, opts api.ObjectListOptions) (*sdk.ResponseBucketObject, error)
	// Cursors keeps the continuation token of each listing for --next-page,
	// swapped out in tests.
	Cursors CursorStore
}

func NewObject(f *cmdutil.Factory) *Object {
	return &Object{
		factory: f,
		prompts: storagev6.DefaultPrompts(),
		List: func(ctx context.Context, bucket string, opts api.ObjectListOptions) (*sdk.ResponseBucketObject, error) {
			return registry.StorageV6(f).ListObjects(ctx, bucket, opts)
		},
		Cursors: newFileCursors(),
	}
}

func NewObjectCmd(o *Object) *cobra.Command {
	cmd := &cobra.Command{
		Use:           msg.USAGE_OBJECTS,
		Short:         msg.SHORT_DESCRIPTION_LIST_OBJECT,
		Long:          msg.LONG_DESCRIPTION_LIST_OBJECT,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example:       heredoc.Doc(msg.EXAMPLE_LIST_OBJECT_V6),
		RunE:          o.RunE,
	}

	flags := cmd.Flags()
	flags.StringVar(&o.BucketName, "bucket-name", "", msg.FLAG_NAME_BUCKET)
	flags.StringVar(&o.Prefix, "prefix", "", msg.FLAG_PREFIX_LIST_OBJECT)
	flags.BoolVar(&o.FirstLevel, "first-level", false, msg.FLAG_FIRST_LEVEL_LIST_OBJECT)
	flags.BoolVar(&o.Options.Details, "details", false, msg.FLAG_HELP_DETAILS_OBJECTS)
	flags.Int64Var(&o.Options.PageSize, "page-size", 50, general.ApiListFlagPageSize)
	flags.BoolVar(&o.Options.NextPage, "next-page", false, general.ApiListFlagNextPage)
	flags.BoolP("help", "h", false, msg.FLAG_HELP_LIST_OBJECT)
	return cmd
}

func (o *Object) RunE(cmd *cobra.Command, args []string) error {
	if !cmd.Flags().Changed("bucket-name") {
		answer, err := o.prompts.AskInput(msg.ASK_NAME_CREATE_BUCKET)
		if err != nil {
			return err
		}
		o.BucketName = answer
	}

	// Checked before the cursor lookup, so --next-page reports the size and
	// not a missing listing.
	if o.Options.PageSize < 0 {
		return fmt.Errorf(msg.ERROR_LIST_OBJECT, api.ErrInvalidObjectPageSize)
	}

	profile := o.factory.GetActiveProfile()
	query := cursorQuery{
		Target: registry.StorageV6Target(o.factory),
		Bucket: o.BucketName, Prefix: o.Prefix, FirstLevel: o.FirstLevel, PageSize: o.Options.PageSize,
	}

	opts := api.ObjectListOptions{PageSize: o.Options.PageSize, Prefix: o.Prefix}
	if o.Options.NextPage {
		// The token must come from this very listing, and there must be a
		// page left: without one, the API would start over at page one.
		next, found, err := o.Cursors.Load(profile, query)
		if err != nil {
			return err
		}
		if !found {
			return ErrNoListing
		}
		if next == "" {
			return ErrLastPage
		}
		opts.ContinuationToken = next
	}
	if o.FirstLevel {
		firstLevel := false
		opts.AllLevels = &firstLevel
	}

	resp, err := o.List(context.Background(), o.BucketName, opts)
	if err != nil {
		return fmt.Errorf(msg.ERROR_LIST_OBJECT, err)
	}

	// The output helpers drop write errors on stdout, so the writer records
	// them: a page that did not reach stdout must not move the cursor.
	stdout := &pageWriter{Writer: o.factory.IOStreams.Out}
	listOut := output.ListOutput{
		Columns: []string{"KEY", "LAST MODIFIED"},
		GeneralOutput: output.GeneralOutput{
			Out:   stdout,
			Flags: o.factory.Flags,
		},
	}
	if o.Options.Details {
		listOut.Columns = append(listOut.Columns, "SIZE", "FOLDER")
	}

	for _, res := range resp.GetResults() {
		ln := []string{res.GetKey(), formatTime(res.GetLastModified())}
		if o.Options.Details {
			ln = append(ln, fmt.Sprintf("%d", res.GetSize()), fmt.Sprintf("%t", res.GetIsFolder()))
		}
		listOut.Lines = append(listOut.Lines, ln)
	}
	// The cursor moves only once the page is delivered: saved before, a page
	// that failed to print or to be written with --out would be skipped by
	// the next --next-page.
	if o.factory.Out != "" {
		// The file is the delivery. Its notice goes to stdout only after
		// the cursor is saved: a write to a closed stdout pipe can end the
		// process (SIGPIPE) between the file and the cursor.
		listOut.Out = io.Discard
		if err := output.Print(&listOut); err != nil {
			return err
		}
		if err := o.Cursors.Save(profile, query, resp.GetContinuationToken()); err != nil {
			return err
		}
		logger.FInfo(o.factory.IOStreams.Out, fmt.Sprintf(output.WRITE_SUCCESS, o.factory.Out))
		return nil
	}

	if err := output.Print(&listOut); err != nil {
		return err
	}
	if stdout.err != nil {
		return stdout.err
	}
	if !logger.ShouldPrint() {
		// --silent printed nothing: the page was not delivered.
		return nil
	}
	return o.Cursors.Save(profile, query, resp.GetContinuationToken())
}

// pageWriter passes writes through and keeps the first error, a short write
// included.
type pageWriter struct {
	io.Writer
	err error
}

func (w *pageWriter) Write(p []byte) (int, error) {
	n, err := w.Writer.Write(p)
	if err == nil && n != len(p) {
		err = io.ErrShortWrite
	}
	if w.err == nil {
		w.err = err
	}
	return n, err
}

// formatTime prints t in RFC 3339, and nothing for the zero time the API
// leaves on folder entries.
func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.RFC3339)
}
