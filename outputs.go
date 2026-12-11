package main

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/circleci-functions/toolkit/functionyaml"
	"github.com/circleci-functions/toolkit/sdk"
)

// outputs are the values the install command hands to later steps in the job,
// read with ${{ steps.<id>.outputs.<name> }}. install-packages sets none.
var outputs = []functionyaml.Output{
	{Name: "version", Type: "string", Description: "The exact Bun version that was installed or found on PATH, such as 1.4.2, not the version spec that was asked for."},
	{Name: "path", Type: "string", Description: "The root directory of the Bun install, which holds bin/ with bun and bunx. For a Bun already on PATH, the directory above the bin/ holding it, after following any symlink."},
}

// setOutputs sets the outputs of an install of version at root. A run outside
// a job is not an error.
func setOutputs(ctx context.Context, client *sdk.Client, version, root string) error {
	if err := setOutput(ctx, client, "version", version); err != nil {
		return err
	}
	return setOutput(ctx, client, "path", root)
}

func setOutput(ctx context.Context, client *sdk.Client, name string, value any) error {
	err := client.SetOutput(ctx, name, value)
	if err != nil && !errors.Is(err, sdk.ErrNoServer) && !errors.Is(err, sdk.ErrOutputsUnavailable) {
		return fmt.Errorf("set output %s: %w", name, err)
	}
	return nil
}

// installRoot returns the root of the install that holds the bun binary bin:
// the directory above its bin/, or the directory itself when it is not in one.
// A symlinked bin is followed first, so a link such as Homebrew's resolves to
// the real install; a link that cannot be resolved is used as it is.
func installRoot(bin string) string {
	if resolved, err := filepath.EvalSymlinks(bin); err == nil {
		bin = resolved
	}
	dir := filepath.Dir(bin)
	if filepath.Base(dir) == "bin" {
		return filepath.Dir(dir)
	}
	return dir
}
