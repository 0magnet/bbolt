package bbolt

import (
	"testing"
	"unsafe"
)

// TestTxStatsAligned guards the 64-bit atomic counters in Tx.stats. On a
// 32-bit platform they panic with "unaligned 64-bit atomic operation" unless
// stats starts on an 8-byte boundary, which only the first field of an
// allocated struct is guaranteed to.
func TestTxStatsAligned(t *testing.T) {
	var tx Tx
	if off := unsafe.Offsetof(tx.stats); off%8 != 0 {
		t.Fatalf("Tx.stats is at offset %d, not 64-bit aligned", off)
	}
}
