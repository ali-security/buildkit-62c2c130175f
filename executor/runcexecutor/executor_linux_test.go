package runcexecutor

import (
	"context"
	"testing"

	"github.com/moby/buildkit/executor"
	"github.com/stretchr/testify/require"
)

func TestRunInvalidContainerID(t *testing.T) {
	t.Parallel()

	w := &runcExecutor{
		root:    t.TempDir(),
		running: make(map[string]chan error),
	}

	for _, id := range []string{"..", "../../escape", "a/b", "abc-123"} {
		_, err := w.Run(context.TODO(), id, executor.Mount{}, nil, executor.ProcessInfo{}, nil)
		require.ErrorContains(t, err, "invalid container id", "id %q", id)
	}
}
