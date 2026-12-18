package runtime

import "sync"

// Per-run scratch memory (W-17 stage 9B; REQ-001, REQ-025, REQ-026).
//
// Every run needs frame objects and the first chunk of the value, location
// and element stacks before its first instruction. Allocating them fresh
// was most of what an empty program cost. A run now takes one vmScratch
// from a pool and gives it back when it has ended.
//
// The memory carries nothing from one run to the next: recycle zeroes all
// of it before the pool sees it, and a run that did not end with its
// request closed, or that still has a nested loop on the Go stack, keeps
// its scratch out of the pool, so the garbage collector frees it as
// before. Nothing outside the vmState refers into it once Run returns: the
// result holds exported snapshots and strings, a generator's frame has its
// own storage, and the run's heap is shut down. The scratch has no
// identity that a check could mistake for another run's, unlike the heap,
// whose address is every value's owner; the heap, the execution and the
// vmState stay freshly allocated.
const (
	vmScratchFrames = 16
	vmScratchVals   = 48
	vmScratchLocs   = 32
	vmScratchElems  = 16
	// The slots of runInt's first calls (vm_intfn.go): a call tree that
	// needs more moves to memory the run allocates.
	vmScratchInts = 64
)

type vmScratch struct {
	block [vmScratchFrames]vmFrame
	objs  [vmScratchFrames]*vmFrame
	live  [vmScratchFrames]*vmFrame
	vals  [vmScratchVals]value
	locs  [vmScratchLocs]int32
	elems [vmScratchElems]*value
	ints  [vmScratchInts]int64
}

var vmScratchPool = sync.Pool{New: func() any { return new(vmScratch) }}

// adopt gives a new vmState its scratch. The slices are capped at the
// arrays, so growing past them moves to memory the run allocates.
func (s *vmState) adopt() {
	sc := vmScratchPool.Get().(*vmScratch)
	for i := range sc.block {
		sc.objs[i] = &sc.block[i]
	}
	s.mem = sc
	s.frameObjs = sc.objs[:len(sc.objs):len(sc.objs)]
	s.frames = sc.live[:0:len(sc.live)]
	s.vals.cur = sc.vals[:]
	s.locs.cur = sc.locs[:]
	s.elems.cur = sc.elems[:]
}

// recycle ends the vmState's use of its scratch. clean says the run ended
// with its request closed. The state must not run again afterwards.
func (s *vmState) recycle(clean bool) {
	sc := s.mem
	if sc == nil {
		return
	}
	s.mem = nil
	s.frameObjs, s.frames = nil, nil
	s.vals, s.locs, s.elems = vmStack[value]{}, vmStack[int32]{}, vmStack[*value]{}
	s.intStack = nil
	if !clean || s.nesting != 0 {
		return
	}
	s.h.recycleBuckets()
	*sc = vmScratch{}
	vmScratchPool.Put(sc)
}
