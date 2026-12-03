package storage

import (
	"bytes"
	"testing"

	"github.com/aziontech/azion-cli/pkg/api/v6/v6test"
	"github.com/aziontech/azion-cli/pkg/apiversion"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/iostreams"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/spf13/viper"
	"go.uber.org/zap/zapcore"
)

const buckets = "/workspace/storage/buckets"

func factory(t *testing.T, api *v6test.API) (*cmdutil.Factory, *bytes.Buffer) {
	t.Helper()
	logger.New(zapcore.DebugLevel)
	out := &bytes.Buffer{}
	cfg := viper.New()
	cfg.Set("storage_v6_url", v6test.URL)
	cfg.Set("token", "token")
	return &cmdutil.Factory{
		HttpClient: api.Client(),
		IOStreams:  &iostreams.IOStreams{Out: out, Err: &bytes.Buffer{}},
		Config:     cfg,
		APIVersion: apiversion.V6,
	}, out
}

func bucket(name string) map[string]any {
	return map[string]any{
		"name": name, "workloads_access": "read_only", "state": "executed",
		"product_version": "1.0", "last_editor": "someone", "last_modified": "2026-11-23T15:00:39Z",
	}
}
