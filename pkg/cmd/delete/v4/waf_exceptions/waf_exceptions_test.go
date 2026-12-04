package wafexceptions

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"

	msg "github.com/aziontech/azion-cli/messages/delete/waf_exceptions"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
)

// The WAF ID must come before the exception ID in the path. The two used to be
// swapped, which sent the request to a path that does not exist.
const deletePath = "workspace/wafs/50965/exceptions/327496"

func TestDelete(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	t.Run("deletes the exception under its WAF", func(t *testing.T) {
		mock := &httpmock.Registry{}
		mock.Register(
			httpmock.REST(http.MethodDelete, deletePath),
			// The API answers with JSON; without the header the SDK cannot decode it.
			httpmock.WithHeader(
				httpmock.StatusStringResponse(http.StatusAccepted, `{"state":"executed"}`),
				"Content-Type", "application/json",
			),
		)

		f, stdout, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--waf-id", "50965", "--exception-id", "327496"})

		require.NoError(t, cmd.Execute())
		require.Equal(t, fmt.Sprintf(msg.OutputSuccess, int64(327496)), stdout.String())
		mock.Verify(t)
	})

	t.Run("reports a not found exception", func(t *testing.T) {
		mock := &httpmock.Registry{}
		mock.Register(
			httpmock.REST(http.MethodDelete, deletePath),
			httpmock.StatusStringResponse(http.StatusNotFound, `{"errors":[{"status":"404","detail":"Not found."}]}`),
		)

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--waf-id", "50965", "--exception-id", "327496"})

		require.Error(t, cmd.Execute())
	})
}
