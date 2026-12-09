package wafexceptions

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"

	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
)

const listPath = "workspace/wafs/50965/exceptions"

// One exception targets rule 1010; the other has no rule_id (it applies to
// every rule) and no path.
const listResponse = `{
  "count": 2,
  "results": [
    {"id": 327496, "rule_id": 1010, "name": "E1", "path": "/api", "operator": "contains",
     "conditions": [{"match": "any_url"}], "active": true,
     "last_editor": "someone@example.com", "last_modified": "2026-12-04T16:02:19Z"},
    {"id": 327497, "name": "E2", "path": null, "operator": "regex",
     "conditions": [{"match": "any_url"}], "active": false,
     "last_editor": "someone@example.com", "last_modified": "2026-12-04T16:02:19Z"}
  ]
}`

// ruleIDs runs the list command and returns the RULE ID column by exception ID.
func ruleIDs(t *testing.T, args ...string) map[string]string {
	t.Helper()
	logger.New(zapcore.DebugLevel)

	mock := &httpmock.Registry{}
	mock.Register(
		httpmock.REST(http.MethodGet, listPath),
		httpmock.WithHeader(
			httpmock.StatusStringResponse(http.StatusOK, listResponse),
			"Content-Type", "application/json",
		),
	)

	f, stdout, _ := testutils.NewFactory(mock)
	cmd := NewCobraCmd(NewListCmd(f), f)
	cmd.SetArgs(append([]string{"--waf-id", "50965"}, args...))
	require.NoError(t, cmd.Execute())
	mock.Verify(t)

	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	require.Len(t, lines, 3, "header and two rows:\n%s", stdout.String())
	require.Equal(t, []string{"ID", "NAME", "RULE", "ID"}, strings.Fields(lines[0])[:4])

	got := map[string]string{}
	for _, line := range lines[1:] {
		cols := strings.Fields(line) // ID, NAME, RULE ID, ... (names have no spaces here)
		got[cols[0]] = cols[2]
	}
	return got
}

// RuleId is a *int64 in the SDK; formatting it with %d printed the pointer's
// address (e.g. 54496026692248) instead of the rule ID.
func TestListShowsTheRuleID(t *testing.T) {
	want := map[string]string{"327496": "1010", "327497": "0"}

	t.Run("table", func(t *testing.T) {
		require.Equal(t, want, ruleIDs(t))
	})

	t.Run("table with details", func(t *testing.T) {
		require.Equal(t, want, ruleIDs(t, "--details"))
	})
}
