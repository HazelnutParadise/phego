package runtime

import (
	"math/bits"
	"sync"
)

// bucketPools keep the bucket chunks of runs that ended cleanly, one pool
// per chunk size (bucketChunk). A chunk goes back only when its request is
// Closed, so no PHP code can reach it any more, and it is cleared first:
// the next run gets zeroed buckets, as from make.
var bucketPools [3]sync.Pool

func bucketPoolIndex(n int) int {
	switch n {
	case 5:
		return 0
	case 13:
		return 1
	}
	return 2
}

// takeBucketChunk returns a zeroed chunk of n buckets.
func takeBucketChunk(n int) []bucket {
	if c, ok := bucketPools[bucketPoolIndex(n)].Get().(*[]bucket); ok && len(*c) == n {
		return *c
	}
	return make([]bucket, n)
}

// recycleBuckets clears the heap's bucket chunks and returns them to the
// pools. The caller has established that the run ended with its request
// Closed.
func (h *heap) recycleBuckets() {
	for _, c := range h.bucketBlocks {
		clear(c)
		bucketPools[bucketPoolIndex(len(c))].Put(&c)
	}
	h.bucketBlocks = nil
	h.bucketSpare = nil
	for _, l := range h.bucketLists {
		l = l[:cap(l)]
		clear(l)
		bucketListPools[bits.Len(uint(cap(l)))-1].Put(&l)
	}
	h.bucketLists = nil
}

// Bucket lists come in powers of two from minBucketList to maxBucketList
// elements; bucketListPools[i] holds lists of 1<<i.
const (
	minBucketList = 8
	maxBucketList = 1 << 20
)

var bucketListPools [21]sync.Pool

// growBuckets makes room for n entries in a's bucket list. An array of a
// heap takes a list of the next power of two from the pools and the heap
// records it, so it returns to the pools with the heap's chunks; the old
// list is left as it was. Other arrays, and lists past maxBucketList,
// grow as append would.
func (a *phpArray) growBuckets(n int) {
	if n <= cap(a.buckets) {
		return
	}
	h := a.owner
	c := 2 * cap(a.buckets)
	if c < n {
		c = n
	}
	if h == nil || c > maxBucketList {
		a.buckets = append(a.buckets[:cap(a.buckets)], make([]*bucket, c-cap(a.buckets))...)[:len(a.buckets)]
		return
	}
	if c < minBucketList {
		c = minBucketList
	}
	c = 1 << bits.Len(uint(c-1))
	var l []*bucket
	if p, ok := bucketListPools[bits.Len(uint(c))-1].Get().(*[]*bucket); ok && cap(*p) == c {
		l = (*p)[:len(a.buckets)]
	} else {
		l = make([]*bucket, len(a.buckets), c)
	}
	copy(l, a.buckets)
	a.buckets = l
	h.bucketLists = append(h.bucketLists, l[:0])
}
