package fetch

import (
	"bytes"
	"context"
	"os/exec"
	"time"
)

func ExecRun(ctx context.Context, name string, args ...string) (stdout, stderr []byte, err error) { //nolint:nonamedreturns // the results are documented by name
	var out, errb bytes.Buffer

	cmd := exec.CommandContext(ctx, name, args...) //nolint:gosec // the caller chooses the tool; Config.Tools holds fixed paths
	cmd.Stdout = &out
	cmd.Stderr = &errb
	cmd.WaitDelay = time.Second

	err = cmd.Run()
	if ctx.Err() != nil {
		err = ctx.Err()
	}

	return out.Bytes(), errb.Bytes(), err
}
