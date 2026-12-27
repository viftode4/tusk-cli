package runner

import (
	"testing"

	"github.com/Use-Tusk/tusk-cli/internal/config"
	"github.com/stretchr/testify/require"
)

// StartService starts a monitor goroutine that calls cmd.Wait() on the service
// process. StopService then calls killProcessGroup, which calls cmd.Wait() again
// from another goroutine while the monitor is still waiting. Run with -race.
func TestH3StartStopConcurrentWait(t *testing.T) {
	for i := 0; i < 5; i++ {
		config.Invalidate()
		configPath := createTestConfig(t, 13040+i, "sleep 30", "")
		require.NoError(t, config.Load(configPath))
		e := newExecutorForServiceLifecycleTests()
		require.NoError(t, e.StartService())
		_ = e.StopService()
	}
}
