package utils

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

func TestAzionJsonV6RoundTrip(t *testing.T) {
	logger.New(zapcore.DebugLevel)
	t.Chdir(t.TempDir())

	empty, err := GetAzionJsonContentV6("azion")
	require.NoError(t, err, "a first v6 deploy starts without azion.json")
	assert.Equal(t, &contracts.AzionApplicationOptionsV6{}, empty)

	conf := &contracts.AzionApplicationOptionsV6{
		Name:         "site",
		Applications: []contracts.AzionJsonV6Resource{{ID: 1, Name: "site", VersionID: "A1", VersionState: "ready"}},
		Deployments:  []contracts.AzionJsonV6Deployment{{Name: "site-deploy", ID: 201, Release: contracts.AzionJsonV6Release{ID: "R", Activated: true}}},
	}
	require.NoError(t, WriteAzionJsonContentV6(conf, "azion"))

	got, err := GetAzionJsonContentV6("azion")
	require.NoError(t, err)
	assert.Equal(t, conf.Applications, got.Applications)
	assert.Equal(t, conf.Deployments, got.Deployments)

	require.NoError(t, os.WriteFile(filepath.Join("azion", "azion.json"), []byte("{"), 0644))
	_, err = GetAzionJsonContentV6("azion")
	assert.ErrorIs(t, err, ErrorUnmarshalAzionJsonFile)
}

// A project made by the v4 "azion init" (every account got one before init
// learned about v6) is read as a fresh v6 project with the same name, preset,
// bucket and prefix.
func TestAzionJsonV6ReadsAV4Project(t *testing.T) {
	logger.New(zapcore.DebugLevel)
	t.Chdir(t.TempDir())
	require.NoError(t, os.MkdirAll("azion", 0755))
	v4 := `{"name":"genuinely-chevalgrand","bucket":"b1","preset":"eleventy","env":"production","prefix":"p1",
	"rotate-prefix":true,"not-first-run":true,"function":[],"application":{"id":7,"name":"__DEFAULT__"},
	"domain":{"id":0,"name":"__DEFAULT__"},"rules-engine":{"created":false,"rules":null},
	"workloads":{"id":0,"name":"","domains":null,"url":"","deployment_id":null},"connectors":null}`
	require.NoError(t, os.WriteFile(filepath.Join("azion", "azion.json"), []byte(v4), 0644))

	got, err := GetAzionJsonContentV6("azion")
	require.NoError(t, err)
	rotate := true
	assert.Equal(t, &contracts.AzionApplicationOptionsV6{
		Name: "genuinely-chevalgrand", Bucket: "b1", Preset: "eleventy", Env: "production", Prefix: "p1",
		RotatePrefix: &rotate,
	}, got, "v4 ids are dropped and not-first-run is reset so the v6 placeholders get replaced")
}

// Environments and Deployments used to have short_ids. Those resources were
// deleted when the API moved them to numeric ids, so a short_id in azion.json
// is dropped, along with the release of that Deployment, and the deploy finds
// or creates them by name. Numeric ids, and the release ids, which are still
// short_ids, are kept.
func TestAzionJsonV6DropsShortIDs(t *testing.T) {
	logger.New(zapcore.DebugLevel)
	t.Chdir(t.TempDir())
	require.NoError(t, os.MkdirAll("azion", 0755))
	old := `{"name":"site","not-first-run":true,
	"environments":[{"id":"AXK29QMP","name":"Production","policy":"single_version"},{"id":102,"name":"Staging"}],
	"deployments":[{"id":"BQZ71KDM","name":"site-deploy","release":{"id":"REL00001","state":"ready","activated":true}},
		{"id":202,"name":"staging-deploy","release":{"id":"REL00002","state":"ready"}}],
	"applications":[{"id":1,"name":"site","version-id":"A1"}]}`
	require.NoError(t, os.WriteFile(filepath.Join("azion", "azion.json"), []byte(old), 0644))

	got, err := GetAzionJsonContentV6("azion")
	require.NoError(t, err)
	assert.Equal(t, "site", got.Name)
	assert.True(t, got.NotFirstRun)
	assert.Equal(t, []contracts.AzionJsonV6Environment{
		{Name: "Production", Policy: "single_version"},
		{ID: 102, Name: "Staging"},
	}, got.Environments)
	assert.Equal(t, []contracts.AzionJsonV6Deployment{
		{Name: "site-deploy"},
		{ID: 202, Name: "staging-deploy", Release: contracts.AzionJsonV6Release{ID: "REL00002", State: "ready"}},
	}, got.Deployments)
	assert.Equal(t, []contracts.AzionJsonV6Resource{{ID: 1, Name: "site", VersionID: "A1"}}, got.Applications)
}
