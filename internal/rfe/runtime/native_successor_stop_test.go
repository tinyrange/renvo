//go:build !renvo

package runtime

import (
	"sync/atomic"
	"testing"
	"time"
)

// Each body exits after one instruction. After the two successors have
// trained, only the dispatcher can observe cancellation of the cycle.
func TestNativeTrainedSuccessorsObserveStop(t *testing.T) {
	if !NativeSessionsAvailable() {
		t.Skip("foreign boundary unavailable")
	}
	n, err := NewNative(1 << 20)
	if err != nil {
		t.Fatal(err)
	}
	defer n.Close()
	if err = n.PrepareLinks(2, 1); err != nil {
		t.Fatal(err)
	}
	m := new(MemoryContext)
	m.ClaimLinks(n)
	for pc := 0; pc < 2; pc++ {
		var b Builder
		b.Store(0, b.Binary(Add, b.Load(0), b.Constant(1)))
		b.Store(1, b.Constant(uint64(pc^1)))
		b.Checkpoint(2, 1)
		b.LoopContinue(b.Constant(0))
		entry, err := n.CompileLoop(b.FinishMemory(2), 2, 1)
		if err != nil {
			t.Fatal(err)
		}
		if err = n.PrepareTargetLink(uint64(pc), entry, 2, 1); err != nil {
			t.Fatal(err)
		}
		m.PublishLink(uint64(pc), entry, 1, [17]uint8{})
	}
	var stop uint32
	m.Stop = &stop
	state := []uint64{0, 0}
	const budget = 64 << 20
	signal := time.AfterFunc(10*time.Millisecond, func() { atomic.StoreUint32(&stop, 1) })
	defer signal.Stop()
	if err = n.RunLinkedSession(state, m, budget); err != nil {
		t.Fatal(err)
	}
	if atomic.LoadUint32(&stop) == 0 || m.Total >= budget || state[0] != m.Total || state[1] != m.Total%2 || m.Remaining != budget-m.Total {
		t.Fatalf("incorrect stop at cached successor: progress %d registers %v remaining %d", m.Total, state, m.Remaining)
	}
}
