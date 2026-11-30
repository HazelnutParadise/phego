package runtime

import (
	"math/bits"
	"sync/atomic"
	"testing"
)

// BenchmarkVMWorkloadFloor measures two bounds for the W-17 stage 9B target
// (REQ-001, REQ-025, REQ-026: every workload at most 0.2 times php -n), on
// the machine that times BenchmarkVMWorkloads and PHP:
//
//   - native/<workload>: the workload written directly in Go, compiled by
//     the Go compiler, keeping the checks PHP's semantics need (integer
//     overflow, a cancellation flag read on every loop back-edge and call).
//     No interpreter written in Go can be faster than this.
//   - interp/<workload>: the workload hand-compiled for an interpreter that
//     has everything stage 9B could give it: unboxed int64 and float64
//     registers, operand kinds proved ahead of time, constants folded into
//     the instruction, compare fused with the branch, and one dispatch per
//     instruction with nothing else in the loop. It counts no steps and
//     reads the cancellation flag on back-edges and calls only. This is
//     what dispatch alone costs.
//
// Neither is Phego's interpreter; they exist so the distance to the target
// can be read next to it. ns/elem divides by the same element counts as
// testdata/vmbench/workloads.json.
func BenchmarkVMWorkloadFloor(b *testing.B) {
	var cancelled atomic.Bool
	run := func(name string, elems int, want int64, f func() int64) {
		b.Run(name, func(b *testing.B) {
			if got := f(); got != want {
				b.Fatalf("returned %d, want %d", got, want)
			}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				floorSink = f()
			}
			b.StopTimer()
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(elems), "ns/elem")
		})
	}
	run("native/arith", 2000, 996986, func() int64 { return floorArith(&cancelled) })
	run("native/float", 2000, 499500, func() int64 { return floorFloat(&cancelled) })
	run("native/call", 2000, 1999000, func() int64 { return floorCall(&cancelled) })
	run("native/recursion", 5167, 1597, func() int64 { return floorFib(17, &cancelled) })
	arith, float, fib := floorArithCode(), floorFloatCode(), floorFibCode()
	regs := make([]floorReg, 1<<12)
	run("interp/arith", 2000, 996986, func() int64 { return floorInterp(arith, regs, &cancelled) })
	run("interp/float", 2000, 499500, func() int64 { return floorInterp(float, regs, &cancelled) })
	run("interp/recursion", 5167, 1597, func() int64 { return floorInterp(fib, regs, &cancelled) })
}

var floorSink int64

func floorArith(cancelled *atomic.Bool) int64 {
	var s int64
	for i := int64(0); i < 2000; i++ {
		m, ok := mul64(i, 3)
		if !ok {
			panic("overflow")
		}
		t := s + m
		if (t > s) != (m > 0) && m != 0 {
			panic("overflow")
		}
		s = t % 1000003
		if i%3 == 0 {
			s += 2
		} else {
			s--
		}
		if cancelled.Load() {
			return -1
		}
	}
	return s
}

func mul64(a, b int64) (int64, bool) {
	hi, lo := bits.Mul64(uint64(a), uint64(b))
	// Signed overflow check for the operand ranges the workloads use
	// (both non-negative): the high word must be zero and the sign clear.
	if a < 0 || b < 0 || hi != 0 || int64(lo) < 0 {
		return 0, false
	}
	return int64(lo), true
}

func floorFloat(cancelled *atomic.Bool) int64 {
	s := 0.5
	for i := int64(0); i < 2000; i++ {
		x := float64(i) * 0.25
		s += x
		if x < s {
			s -= 0.125
		}
		if cancelled.Load() {
			return -1
		}
	}
	return int64(s)
}

//go:noinline
func floorAdd(a, b int64, cancelled *atomic.Bool) int64 {
	if cancelled.Load() {
		return -1
	}
	r := a + b
	if (r > a) != (b > 0) && b != 0 {
		panic("overflow")
	}
	return r
}

func floorCall(cancelled *atomic.Bool) int64 {
	var s int64
	for i := int64(0); i < 2000; i++ {
		s = floorAdd(s, i, cancelled)
		if cancelled.Load() {
			return -1
		}
	}
	return s
}

func floorFib(n int64, cancelled *atomic.Bool) int64 {
	if cancelled.Load() {
		return -1
	}
	if n < 2 {
		return n
	}
	a, b := floorFib(n-1, cancelled), floorFib(n-2, cancelled)
	r := a + b
	if r < a {
		panic("overflow")
	}
	return r
}

// floorReg is an unboxed register: the compiler knows which field is live.
type floorReg struct {
	i int64
	f float64
}

type floorOp uint8

const (
	flMulK           floorOp = iota // a = b * k
	flAdd                           // a = b + c
	flAddK                          // a = b + k
	flModK                          // a = b % k
	flJmpNeK                        // if b != k goto a
	flJmp                           // goto a
	flIncLtK                        // b++; if b < k goto a (a back-edge: polls)
	flRet                           // return b (or pop a frame)
	flIntToFloatMulK                // a.f = float(b.i) * fk
	flFAdd                          // a.f = b.f + c.f
	flFSubKIfLt                     // if b.f < a.f { a.f -= fk }
	flRetFloat                      // return int(b.f)
	flJmpGeK                        // if b >= k goto a
	flCallSubK                      // push a frame: new r0 = b - k, return into register c
	flAddRet                        // return b + c from a frame
)

type floorInstr struct {
	op      floorOp
	a, b, c int32
	k       int64
	fk      float64
}

func floorArithCode() []floorInstr {
	// r0 = s, r1 = i, r2 = t
	return []floorInstr{
		{op: flMulK, a: 2, b: 1, k: 3},
		{op: flAdd, a: 2, b: 0, c: 2},
		{op: flModK, a: 0, b: 2, k: 1000003},
		{op: flModK, a: 2, b: 1, k: 3},
		{op: flJmpNeK, a: 7, b: 2, k: 0},
		{op: flAddK, a: 0, b: 0, k: 2},
		{op: flJmp, a: 8},
		{op: flAddK, a: 0, b: 0, k: -1},
		{op: flIncLtK, a: 0, b: 1, k: 2000},
		{op: flRet, b: 0},
	}
}

func floorFloatCode() []floorInstr {
	// r0.f = s, r1.i = i, r2.f = x
	return []floorInstr{
		{op: flIntToFloatMulK, a: 2, b: 1, fk: 0.25},
		{op: flFAdd, a: 0, b: 0, c: 2},
		{op: flFSubKIfLt, a: 0, b: 2, fk: 0.125},
		{op: flIncLtK, a: 0, b: 1, k: 2000},
		{op: flRetFloat, b: 0},
	}
}

func floorFibCode() []floorInstr {
	// A frame is four registers: r0 = n, r1 and r2 the two results.
	return []floorInstr{
		{op: flJmpGeK, a: 2, b: 0, k: 2},
		{op: flRet, b: 0},
		{op: flCallSubK, b: 0, c: 1, k: 1},
		{op: flCallSubK, b: 0, c: 2, k: 2},
		{op: flAddRet, b: 1, c: 2},
	}
}

type floorFrame struct {
	pc, base, dst int32
}

func floorInterp(code []floorInstr, regs []floorReg, cancelled *atomic.Bool) int64 {
	for i := range regs[:8] {
		regs[i] = floorReg{}
	}
	if code[0].op == flJmpGeK {
		regs[0].i = 17
	}
	if code[0].op == flIntToFloatMulK {
		regs[0].f = 0.5
	}
	var stack [64]floorFrame
	sp := 0
	base := int32(0)
	r := regs[base : base+4 : base+4]
	pc := 0
	for {
		in := &code[pc]
		pc++
		switch in.op {
		case flMulK:
			v, ok := mul64(r[in.b].i, in.k)
			if !ok {
				panic("overflow")
			}
			r[in.a].i = v
		case flAdd:
			x, y := r[in.b].i, r[in.c].i
			v := x + y
			if (v > x) != (y > 0) && y != 0 {
				panic("overflow")
			}
			r[in.a].i = v
		case flAddK:
			x := r[in.b].i
			v := x + in.k
			if (v > x) != (in.k > 0) {
				panic("overflow")
			}
			r[in.a].i = v
		case flModK:
			r[in.a].i = r[in.b].i % in.k
		case flJmpNeK:
			if r[in.b].i != in.k {
				pc = int(in.a)
			}
		case flJmpGeK:
			if r[in.b].i >= in.k {
				pc = int(in.a)
			}
		case flJmp:
			pc = int(in.a)
		case flIncLtK:
			r[in.b].i++
			if r[in.b].i < in.k {
				if cancelled.Load() {
					return -1
				}
				pc = int(in.a)
			}
		case flIntToFloatMulK:
			r[in.a].f = float64(r[in.b].i) * in.fk
		case flFAdd:
			r[in.a].f = r[in.b].f + r[in.c].f
		case flFSubKIfLt:
			if r[in.b].f < r[in.a].f {
				r[in.a].f -= in.fk
			}
		case flRetFloat:
			return int64(r[in.b].f)
		case flCallSubK:
			if cancelled.Load() {
				return -1
			}
			stack[sp] = floorFrame{pc: int32(pc), base: base, dst: in.c}
			sp++
			n := r[in.b].i - in.k
			base += 4
			r = regs[base : base+4 : base+4]
			r[0].i = n
			pc = 0
		case flRet, flAddRet:
			v := r[in.b].i
			if in.op == flAddRet {
				v += r[in.c].i
			}
			if sp == 0 {
				return v
			}
			sp--
			fr := stack[sp]
			base, pc = fr.base, int(fr.pc)
			r = regs[base : base+4 : base+4]
			r[fr.dst].i = v
		}
	}
}
