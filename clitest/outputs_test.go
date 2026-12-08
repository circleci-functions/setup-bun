package clitest_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gotest.tools/v3/assert"
)

func TestInstall_SetsTheResolvedVersionAndRootAsOutputs(t *testing.T) {
	skipOnWindows(t)
	srv := releases(t)
	s, run := sandbox(t)

	out, err := run(t, nil, installArgs(s, srv, "--bun-version", "^1.4")...)
	assert.NilError(t, err, "got: %s", out)
	outputs := s.Cache.Outputs()
	assert.Equal(t, len(outputs), 2, "got: %v", outputs)
	assert.Equal(t, outputs["version"], "1.4.5")
	root, ok := outputs["path"].(string)
	assert.Assert(t, ok, "got: %v", outputs)
	assert.Equal(t, filepath.Dir(root), s.InstallDir)
	assert.Assert(t, strings.HasPrefix(filepath.Base(root), "1.4.5-"), "got: %s", root)
	_, err = os.Stat(filepath.Join(root, "bin", "bun"))
	assert.NilError(t, err)
}

func TestInstall_SetsOutputsForTheBunOnPath(t *testing.T) {
	skipOnWindows(t)
	srv := releases(t)
	s, run := sandbox(t)
	path := stubPATH(t, map[string]string{"bun": "#!/bin/sh\necho 1.2.0\n"})
	stubDir, _, _ := strings.Cut(path, string(os.PathListSeparator))

	out, err := run(t, map[string]string{"PATH": path}, installArgs(s, srv)...)
	assert.NilError(t, err, "got: %s", out)
	outputs := s.Cache.Outputs()
	assert.Equal(t, outputs["version"], "1.2.0")
	assert.Equal(t, outputs["path"], stubDir)
}

func TestInstallPackages_SetsNoOutputs(t *testing.T) {
	skipOnWindows(t)
	s, run := sandbox(t)
	path := stubPATH(t, map[string]string{"bun": "#!/bin/sh\nexit 0\n"})

	out, err := run(t, map[string]string{"PATH": path}, "install-packages", "--override-command", "bun install", "--cache=false", "--app-dir", s.Home)
	assert.NilError(t, err, "got: %s", out)
	assert.Equal(t, len(s.Cache.Outputs()), 0)
}
