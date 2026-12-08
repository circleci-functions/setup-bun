package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"gotest.tools/v3/assert"
	"gotest.tools/v3/assert/cmp"

	"github.com/circleci-functions/toolkit/functionyaml"
	"github.com/circleci-functions/toolkit/sdk"
	"github.com/circleci-functions/toolkit/sdk/sdktest"
)

func TestSetOutputs(t *testing.T) {
	srv := sdktest.NewServer(t)
	assert.NilError(t, setOutputs(context.Background(), srv.Client(), "1.4.2", "/home/circleci/.cache/setup-bun/1.4.2-linux-x64"))
	assert.Check(t, cmp.DeepEqual(srv.Outputs(), map[string]any{
		"version": "1.4.2",
		"path":    "/home/circleci/.cache/setup-bun/1.4.2-linux-x64",
	}))
}

func TestSetOutputsAreDeclared(t *testing.T) {
	srv := sdktest.NewServer(t)
	assert.NilError(t, setOutputs(context.Background(), srv.Client(), "1.4.2", "/opt/bun"))
	declared := map[string]string{}
	for _, o := range outputs {
		declared[o.Name] = o.Type
	}
	for name := range srv.Outputs() {
		assert.Check(t, cmp.Equal(declared[name], "string"), "output %q", name)
	}
}

func TestInstallRoot(t *testing.T) {
	cases := map[string]string{
		filepath.Join("/home", "me", ".bun", "bin", "bun"): filepath.Join("/home", "me", ".bun"),
		filepath.Join("/opt", "tools", "bun"):              filepath.Join("/opt", "tools"),
	}
	for bin, want := range cases {
		assert.Check(t, cmp.Equal(installRoot(bin), want), "bin %s", bin)
	}
}

func TestOutputsAreValid(t *testing.T) {
	err := functionyaml.Validate(functionyaml.Descriptor{Name: "setup-bun", Outputs: outputs})
	assert.NilError(t, err)
}

func TestSetOutputsToleratesAStepThatCannotSetOutputs(t *testing.T) {
	refuse := func(msg string) *sdk.Client {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error": "` + msg + `"}`))
		}))
		t.Cleanup(srv.Close)
		return sdk.NewWithBaseURL(srv.URL)
	}

	assert.NilError(t, setOutputs(context.Background(), refuse("this step cannot set outputs"), "1.4.2", "/opt/bun"))

	err := setOutputs(context.Background(), refuse(`output "path" is not declared`), "1.4.2", "/opt/bun")
	assert.ErrorContains(t, err, "set output version")
}

func TestSetOutput_OutputsUnavailable(t *testing.T) {
	srv := sdktest.NewServer(t)
	srv.RefuseOutputs()

	err := setOutput(context.Background(), srv.Client(), outputs[0].Name, "value")
	assert.NilError(t, err)
	assert.Check(t, cmp.Len(srv.Outputs(), 0))
}
