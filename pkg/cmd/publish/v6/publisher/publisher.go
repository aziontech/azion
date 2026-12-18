// Package publisher builds one version of a v6 resource and waits for the
// build to settle. It is what every `azion publish <resource>` subcommand runs:
// the subcommands only differ in which client they hand it and how they read
// the resource's current version.
//
// In API v6 a create or an update saves a Draft, and nothing uses it until a
// build takes it through queued and building to ready. The deploy does that
// for the resources it writes (pkg/cmd/deploy_remote/v6/build.go); publish
// does it for one resource the user names.
package publisher

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	msg "github.com/aziontech/azion-cli/messages/publish"
	"github.com/aziontech/azion-cli/pkg/api/v6/version"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/poll"
	"go.uber.org/zap"
)

// BuildComment is recorded on every build publish starts.
const BuildComment = "azion-cli publish"

// cleanupTimeout bounds the call that cancels an interrupted build.
const cleanupTimeout = 10 * time.Second

// Publisher builds versions of one kind of resource.
type Publisher struct {
	// Kind names the resource in messages: "Application", "Function"...
	Kind   string
	Client version.Versioned
	// CurrentVersion reads the version the resource points at now. It is
	// used when no version is named.
	CurrentVersion func(ctx context.Context, id int64) (string, error)
	// Poll tunes the wait; tests replace its clock.
	Poll poll.Options
	// Out receives the progress lines; nil writes nothing.
	Out io.Writer
	// Format and OutPath are the --format and --out flags: progress is not
	// written when the result is formatted.
	Format, OutPath string
}

// Result is how a publish ended.
type Result struct {
	VersionID string
	State     version.State
	// Built is false when the version was already ready and nothing was built.
	Built   bool
	Elapsed time.Duration
}

// Publish builds versionID of the resource id, or its current version when
// versionID is empty, and waits until the build settles.
//
//   - a Draft is built;
//   - a version already queued or building is only waited on;
//   - a ready version is left as it is;
//   - a version that failed, was canceled or archived cannot be built again.
//
// When ctx ends while the build it started is running, it asks the API to
// stop that build, so Ctrl-C does not leave work running nobody asked for.
func (p *Publisher) Publish(ctx context.Context, id int64, versionID string) (Result, error) {
	if versionID == "" {
		current, err := p.CurrentVersion(ctx, id)
		if err != nil {
			return Result{}, err
		}
		if current == "" {
			return Result{}, msg.ErrorNoVersion
		}
		versionID = current
	}
	res := Result{VersionID: versionID}

	state, err := p.Client.VersionState(ctx, id, versionID)
	if err != nil {
		return res, err
	}
	res.State = state

	started := false
	switch {
	case state == version.Ready:
		return res, nil
	case state.Failed():
		return res, p.buildError(id, versionID, state, msg.ErrorCannotPublish)
	case state == version.Draft:
		if err := p.Client.Build(ctx, id, versionID, BuildComment); err != nil {
			return res, p.buildError(id, versionID, "", err)
		}
		started = true
		p.say(fmt.Sprintf(msg.OutputBuildStarted, p.Kind, id, versionID))
	default:
		p.say(fmt.Sprintf(msg.OutputBuildRunning, p.Kind, id, versionID, state))
	}
	res.Built = true

	start := time.Now()
	last := state
	opts := p.Poll
	if opts.Retryable == nil {
		opts.Retryable = version.Retryable
	}
	state, err = poll.Until(ctx, opts,
		func(ctx context.Context) (version.State, error) {
			return p.Client.VersionState(ctx, id, versionID)
		},
		func(st version.State) (bool, error) {
			if st != last {
				p.say(fmt.Sprintf(msg.OutputBuildProgress, p.Kind, id, versionID, last, st, time.Since(start).Round(time.Second)))
				last = st
			}
			return version.BuildDone(st)
		})
	res.Elapsed = time.Since(start)
	if state != "" {
		res.State = state
	}

	if ctx.Err() != nil {
		if started {
			cctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
			defer cancel()
			if cerr := p.Client.CancelBuild(cctx, id, versionID); cerr != nil {
				logger.Debug("Could not cancel an interrupted build", zap.String("kind", p.Kind), zap.Int64("id", id), zap.Error(cerr))
			}
		}
		return res, ctx.Err()
	}
	switch {
	case err == nil:
		return res, nil
	case errors.Is(err, version.ErrBuildFailed):
		return res, p.buildError(id, versionID, res.State, fmt.Errorf("%w: %w", msg.ErrorBuildFailed, err))
	case errors.Is(err, poll.ErrTimeout):
		return res, p.buildError(id, versionID, res.State, fmt.Errorf("%w: %w", msg.ErrorBuildTimeout, err))
	default:
		return res, p.buildError(id, versionID, res.State, err)
	}
}

// buildError names the version that did not get built, and the state it was
// last seen in, in front of why.
func (p *Publisher) buildError(id int64, versionID string, state version.State, err error) error {
	if state != "" {
		return fmt.Errorf("%s %d version %s is %s: %w", p.Kind, id, versionID, state, err)
	}
	return fmt.Errorf("%s %d version %s: %w", p.Kind, id, versionID, err)
}

func (p *Publisher) say(line string) {
	if p.Out == nil {
		return
	}
	logger.FInfoFlags(p.Out, line, p.Format, p.OutPath)
}

// Message is the line a successful publish ends with.
func (r Result) Message(kind string, id int64) string {
	if !r.Built {
		return fmt.Sprintf(msg.OutputAlreadyPublished, kind, id, r.VersionID)
	}
	return fmt.Sprintf(msg.OutputPublished, kind, id, r.VersionID, r.Elapsed.Round(time.Second))
}
