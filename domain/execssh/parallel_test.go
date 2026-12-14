package execssh

import (
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sudhanshuraheja/golem/pkg/utils"
)

func TestRunParallel(t *testing.T) {
	var done, running, peak atomic.Int32
	runParallel([]int{1, 2, 3, 4, 5, 6}, 2, func(int) {
		now := running.Add(1)
		for old := peak.Load(); now > old && !peak.CompareAndSwap(old, now); old = peak.Load() {
		}
		time.Sleep(10 * time.Millisecond)
		running.Add(-1)
		done.Add(1)
	}, nil)
	utils.Test().Equals(t, int32(6), done.Load())
	utils.Test().Equals(t, int32(2), peak.Load())
}

func TestRunParallelEmptyAndInterrupted(t *testing.T) {
	runParallel([]int{}, 0, func(int) {}, nil)

	quit := make(chan os.Signal, 1)
	quit <- os.Interrupt
	release := make(chan struct{})
	defer close(release)
	runParallel([]int{1}, 1, func(int) { <-release }, quit)
}
