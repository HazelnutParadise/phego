package runtime

import (
	"math"
	"math/bits"

	"github.com/HazelnutParadise/phego/internal/bytecode"
)

// The fast chain (W-17 stage 9B; REQ-001, REQ-025, REQ-026).
//
// A quickened sequence (vm_quick.go) still pays the instruction loop's
// per-dispatch work, a call, and the decoding of its operand modes on every
// run. quicken therefore also decodes the quickened sequences of a function,
// with its Jumps and Checkpoints, into fastOps that name their operands as
// slots of the frame's window and their successors as other fastOps. The
// loop enters the chain at any of them (opFast) and runFast runs fastOp
// after fastOp without going back to the loop.
//
// Every fastOp is one quickened sequence, a Jump or a Checkpoint, and keeps
// that instruction's contract: it first checks that the sequence takes its
// plain path (numeric operands, no overflow, a destination holding nothing
// to release, no step check inside it) and otherwise leaves the chain
// having changed nothing, at its own pc, where the loop runs the format's
// instructions one by one. Steps are charged per sequence as before, and
// cancellation is polled at the same instructions with the same pc and step
// count: every Checkpoint and every backward Jump or Branch.
//
// What a quickened sequence checked on each run and the chain checks once
// on entry:
//   - the location registers the sequences read name the locals the
//     function's Local instructions give them (fastLocs). No fastOp writes
//     a location register.
//   - none of the Value registers the chain's sequences write or leave
//     unwritten (fastRegs: their temporaries, register destinations and
//     IncDec results) holds an array, object or reference. A sequence
//     skips the writes of its temporaries, which is only right when those
//     registers hold nothing to release; fastOps write scalars only, so
//     what holds on entry holds throughout. Other registers, such as the
//     one a foreach keeps its array in, are not touched by the chain.
const opFast bytecode.Opcode = 0xff03

// fastOp codes.
const (
	fAdd uint8 = iota + 1
	fSub
	fMul
	fMod
	fAnd
	fOr
	fXor
	fLtBr
	fLeBr
	fEqBr
	fNeBr
	fIdBr
	fNiBr
	fCmp // a comparison stored as a bool
	fInc
	fDec
	fJump
	fPoll
	fExit // leave the chain for the loop at npc
	// fJumpPoll is a backward Jump to a Checkpoint: both instructions,
	// each with its own step and poll. alt is what follows the Checkpoint.
	fJumpPoll
	// With an integer constant as the right operand, in k.
	fAddI
	fSubI
	fMulI
	fModI
	fLtBrI
	fLeBrI
	fEqBrI
	fNeBrI
)

type fastOp struct {
	// code is what runFast dispatches on; gen is the operation without
	// the specialization for a constant operand, which the general path
	// dispatches on when the specialized check fails.
	code, gen uint8
	n         uint8 // instructions of the sequence, a folded Jump included
	bop       uint8 // the bytecode.BinaryOp, for fCmp and the float path
	// xc and yc say the operand is a constant of the program, not a slot;
	// dl that the destination is a local, which may hold anything.
	xc, yc, dl bool
	x, y, dst  int32
	pc         int32 // the first instruction of the sequence
	at         int32 // the Branch or Jump that may poll
	next, alt  int32 // the fastOps that follow (alt: the Branch not taken)
	npc, apc   int32 // and their pcs
	k          int64 // the integer constant of a specialized operation
}

type fastLoc struct {
	reg  uint32
	want int32
}

// runFast outcomes.
const (
	fastNone  = iota // nothing ran: run the quickened instruction at pc
	fastGo           // go on at the returned pc, whose step is not charged
	fastStop         // the run ended
	fastPlain        // nothing ran and an operand check failed: run the plain instruction at pc
	fastGuard        // as fastGo, and the operation at that pc failed an operand check
)

// buildFast decodes f.quick into f.fast and marks the entries. It runs
// after quicken has formed the sequences and reads nothing else.
func (f *vmFunction) buildFast(consts []value) {
	if len(f.quick) == 0 || &f.quick[0] == &f.code[0] {
		return // nothing was quickened
	}
	if f.nvals+f.locals > math.MaxInt32/2 || len(f.code) > math.MaxInt32/2 {
		return
	}
	// The local each location register names, when every Local instruction
	// that writes it agrees.
	locOf := make(map[uint32]int32)
	for pc := range f.code {
		if in := &f.code[pc]; in.op == bytecode.OpLocal {
			want := int32(in.b) + 1
			if old, ok := locOf[in.a]; ok && old != want {
				want = -1
			}
			locOf[in.a] = want
		}
	}
	// usedLocs and usedRegs are what the accepted operations rely on:
	// the location registers they read through, and the Value registers
	// they write or leave unwritten (a sequence's temporaries and register
	// destination, an IncDec's result). opLocs and opRegs collect them for
	// the operation being decoded.
	usedLocs, usedRegs := make(map[uint32]bool), make(map[uint32]bool)
	var opLocs, opRegs []uint32
	local := func(reg uint32) (int32, bool) {
		want, ok := locOf[reg]
		if !ok || want <= 0 || int(want) > f.locals || int(reg) >= f.nlocs {
			return 0, false
		}
		opLocs = append(opLocs, reg)
		return int32(f.nvals) + want - 1, true
	}
	temp := func(reg uint32) bool {
		opRegs = append(opRegs, reg)
		return int(reg) < f.nvals
	}
	operand := func(mode uint16, field uint32) (slot int32, isConst, ok bool) {
		switch mode {
		case quickReg:
			return int32(field), false, int(field) < f.nvals
		case quickLocal:
			slot, ok = local(field & 0xffff)
			return slot, false, ok && temp(field>>16)
		}
		return int32(field & 0xffff), true, temp(field >> 16)
	}
	var ops []fastOp
	at := make([]int32, len(f.code))
	for pc := range f.code {
		q := &f.quick[pc]
		op := fastOp{pc: int32(pc), n: 1, next: -1, alt: -1}
		opLocs, opRegs = opLocs[:0], opRegs[:0]
		switch q.op {
		case opQuickBinary:
			modes := q.nkill
			op.n = uint8(modes >> 8)
			op.bop = uint8(q.aux)
			var ok bool
			if op.x, op.xc, ok = operand(modes&3, q.b); !ok {
				continue
			}
			if op.y, op.yc, ok = operand(modes>>2&3, q.c); !ok {
				continue
			}
			compare := quickCompareOp(bytecode.BinaryOp(q.aux))
			switch modes >> 4 & 3 {
			case quickReg:
				if !temp(q.a) {
					continue
				}
				op.dst = int32(q.a)
			case quickLocal:
				if op.dst, ok = local(q.a & 0xffff); !ok || !temp(q.a>>16) {
					continue
				}
				op.dl = true
			default:
				if !temp(q.a >> 16) {
					continue
				}
				op.at = int32(pc) + int32(op.n) - 1
				op.npc, op.apc = int32(q.kill), int32(q.cache)
			}
			branch := modes>>4&3 == quickBranch
			switch bytecode.BinaryOp(q.aux) {
			case bytecode.Add:
				op.code = fAdd
			case bytecode.Subtract:
				op.code = fSub
			case bytecode.Multiply:
				op.code = fMul
			case bytecode.Modulo:
				op.code = fMod
			case bytecode.BitAnd:
				op.code = fAnd
			case bytecode.BitOr:
				op.code = fOr
			case bytecode.BitXor:
				op.code = fXor
			case bytecode.Less:
				op.code = fLtBr
			case bytecode.LessOrEqual:
				op.code = fLeBr
			case bytecode.Equal:
				op.code = fEqBr
			case bytecode.NotEqual:
				op.code = fNeBr
			case bytecode.Identical:
				op.code = fIdBr
			case bytecode.NotIdentical:
				op.code = fNiBr
			default:
				continue
			}
			if compare != branch {
				if !compare {
					continue // quicken forms no arithmetic Branch
				}
				op.code = fCmp
			}
			if !branch {
				op.npc = int32(pc) + int32(op.n)
			}
		case opQuickIncDec:
			slot, ok := local(q.b)
			if !ok || !temp(q.a) {
				continue
			}
			op.x, op.dst, op.dl = slot, slot, true
			op.code = fDec
			if aux := bytecode.IncDecOp(q.aux); aux == bytecode.PreInc || aux == bytecode.PostInc {
				op.code = fInc
			}
			op.npc = int32(pc) + 1
		case bytecode.OpJump:
			if q.nkill != 0 {
				continue
			}
			op.code, op.at, op.npc = fJump, int32(pc), int32(q.a)
		case bytecode.OpCheckpoint:
			if q.nkill != 0 {
				continue
			}
			op.code, op.at, op.npc = fPoll, int32(pc), int32(pc)+1
		default:
			continue
		}
		ops = append(ops, op)
		at[pc] = int32(len(ops))
		for _, r := range opLocs {
			usedLocs[r] = true
		}
		for _, r := range opRegs {
			usedRegs[r] = true
		}
	}
	inCode := func(pc int32) bool { return pc >= 0 && int(pc) < len(f.code) }
	for i := range ops {
		op := &ops[i]
		// A forward Jump right after a sequence that stores runs with it;
		// a backward Jump polls and stays an operation of its own.
		if op.code < fLtBr || op.code == fCmp || op.code == fInc || op.code == fDec {
			if j := op.npc; inCode(j) && at[j] != 0 && ops[at[j]-1].code == fJump && ops[at[j]-1].npc > j && op.n < math.MaxUint8 {
				op.n++
				op.npc = ops[at[j]-1].npc
			}
		}
	}
	for i := range ops {
		op := &ops[i]
		if inCode(op.npc) && at[op.npc] != 0 {
			op.next = at[op.npc] - 1
		}
		if op.code >= fLtBr && op.code <= fNiBr && inCode(op.apc) && at[op.apc] != 0 {
			op.alt = at[op.apc] - 1
		}
		specializeFast(op, consts)
	}
	quick := append([]vmInstr(nil), f.quick...)
	// The loop enters the chain where a sequence is followed by another
	// fastOp. A Jump or Checkpoint is reached from the chain only, and a
	// sequence with no fastOp after it stays the quickened instruction it
	// was: entering the chain for one operation costs more than it saves.
	// Only where the chain can go round a loop without leaving: at an
	// operation that lies on a cycle of the chain. Entering costs a few
	// checks. Straight-line code runs each sequence once per call (the
	// recursion workload lost 4% to 14%), and a loop that leaves the
	// chain on every round, for a Yield or a Call, pays the entry every
	// round (the generator workload lost 4% on one amd64 CPU).
	onCycle := fastCycles(ops)
	entries := 0
	for i := range ops {
		op := &ops[i]
		if op.gen == fJump || op.gen == fPoll || op.next < 0 && op.alt < 0 || !onCycle[i] {
			continue
		}
		quick[op.pc] = vmInstr{op: opFast}
		entries++
	}
	if entries == 0 {
		return
	}
	for i := range ops {
		op := &ops[i]
		if op.gen == fJump && op.npc <= op.at && op.next >= 0 && ops[op.next].gen == fPoll {
			op.code, op.alt, op.apc = fJumpPoll, ops[op.next].next, ops[op.next].npc
		}
	}
	// Every successor outside the chain becomes an fExit, so that an
	// operation always has a next one.
	exit := func(pc int32) int32 {
		ops = append(ops, fastOp{code: fExit, gen: fExit, pc: pc, npc: pc})
		return int32(len(ops) - 1)
	}
	for i, n := 0, len(ops); i < n; i++ {
		if ops[i].next < 0 {
			ops[i].next = exit(ops[i].npc)
		}
		if g := ops[i].gen; (g >= fLtBr && g <= fNiBr || ops[i].code == fJumpPoll) && ops[i].alt < 0 {
			ops[i].alt = exit(ops[i].apc)
		}
	}
	f.quickBase = f.quick
	f.quick, f.fast, f.fastAt = quick, ops, at
	for reg := range usedLocs {
		f.fastLocs = append(f.fastLocs, fastLoc{reg: reg, want: locOf[reg]})
	}
	for reg := range usedRegs {
		f.fastRegs = append(f.fastRegs, reg)
	}
}

// specializeFast sets op.gen and gives a sequence whose right operand is an
// integer constant its specialized code.
func specializeFast(op *fastOp, consts []value) {
	op.gen = op.code
	if !op.xc && op.yc && int(op.y) < len(consts) && consts[op.y].kind == valueInt {
		k := consts[op.y].integer
		c := uint8(0)
		switch op.code {
		case fAdd:
			c = fAddI
		case fSub:
			c = fSubI
		case fMul:
			c = fMulI
		case fMod:
			if k != 0 && k != -1 {
				c = fModI
			}
		case fLtBr:
			c = fLtBrI
		case fLeBr:
			c = fLeBrI
		case fEqBr, fIdBr:
			c = fEqBrI
		case fNeBr, fNiBr:
			c = fNeBrI
		}
		if c != 0 {
			op.code, op.k = c, k
		}
	}
}

// fastCycles reports, for each operation, whether it lies on a cycle of the
// chain: whether following next and alt from it can come back to it. It is
// Tarjan's strongly connected components without recursion; successors of
// -1 lead out of the chain.
var layoutSink int

// layoutPad only shifts the functions after it (a layout experiment).
//
//go:noinline
func layoutPad(x int) int {
	x = x*3 ^ 1
	x = x*5 ^ 7920
	x = x*7 ^ 15839
	x = x*9 ^ 23758
	x = x*11 ^ 31677
	x = x*13 ^ 39596
	x = x*15 ^ 47515
	x = x*17 ^ 55434
	x = x*19 ^ 63353
	x = x*21 ^ 71272
	x = x*23 ^ 79191
	x = x*25 ^ 87110
	x = x*27 ^ 95029
	x = x*29 ^ 102948
	x = x*31 ^ 110867
	x = x*33 ^ 118786
	x = x*35 ^ 126705
	x = x*37 ^ 134624
	x = x*39 ^ 142543
	x = x*41 ^ 150462
	x = x*43 ^ 158381
	x = x*45 ^ 166300
	x = x*47 ^ 174219
	x = x*49 ^ 182138
	x = x*51 ^ 190057
	x = x*53 ^ 197976
	x = x*55 ^ 205895
	x = x*57 ^ 213814
	x = x*59 ^ 221733
	x = x*61 ^ 229652
	x = x*63 ^ 237571
	x = x*65 ^ 245490
	x = x*67 ^ 253409
	x = x*69 ^ 261328
	x = x*71 ^ 269247
	x = x*73 ^ 277166
	x = x*75 ^ 285085
	x = x*77 ^ 293004
	x = x*79 ^ 300923
	x = x*81 ^ 308842
	x = x*83 ^ 316761
	x = x*85 ^ 324680
	x = x*87 ^ 332599
	x = x*89 ^ 340518
	x = x*91 ^ 348437
	x = x*93 ^ 356356
	x = x*95 ^ 364275
	x = x*97 ^ 372194
	x = x*99 ^ 380113
	x = x*101 ^ 388032
	x = x*103 ^ 395951
	x = x*105 ^ 403870
	x = x*107 ^ 411789
	x = x*109 ^ 419708
	x = x*111 ^ 427627
	x = x*113 ^ 435546
	x = x*115 ^ 443465
	x = x*117 ^ 451384
	x = x*119 ^ 459303
	x = x*121 ^ 467222
	x = x*123 ^ 475141
	x = x*125 ^ 483060
	x = x*127 ^ 490979
	x = x*129 ^ 498898
	x = x*131 ^ 506817
	x = x*133 ^ 514736
	x = x*135 ^ 522655
	x = x*137 ^ 530574
	x = x*139 ^ 538493
	x = x*141 ^ 546412
	x = x*143 ^ 554331
	x = x*145 ^ 562250
	x = x*147 ^ 570169
	x = x*149 ^ 578088
	x = x*151 ^ 586007
	x = x*153 ^ 593926
	x = x*155 ^ 601845
	x = x*157 ^ 609764
	x = x*159 ^ 617683
	x = x*161 ^ 625602
	x = x*163 ^ 633521
	x = x*165 ^ 641440
	x = x*167 ^ 649359
	x = x*169 ^ 657278
	x = x*171 ^ 665197
	x = x*173 ^ 673116
	x = x*175 ^ 681035
	x = x*177 ^ 688954
	x = x*179 ^ 696873
	x = x*181 ^ 704792
	x = x*183 ^ 712711
	x = x*185 ^ 720630
	x = x*187 ^ 728549
	x = x*189 ^ 736468
	x = x*191 ^ 744387
	x = x*193 ^ 752306
	x = x*195 ^ 760225
	x = x*197 ^ 768144
	x = x*199 ^ 776063
	x = x*201 ^ 783982
	x = x*203 ^ 791901
	x = x*205 ^ 799820
	x = x*207 ^ 807739
	x = x*209 ^ 815658
	x = x*211 ^ 823577
	x = x*213 ^ 831496
	x = x*215 ^ 839415
	x = x*217 ^ 847334
	x = x*219 ^ 855253
	x = x*221 ^ 863172
	x = x*223 ^ 871091
	x = x*225 ^ 879010
	x = x*227 ^ 886929
	x = x*229 ^ 894848
	x = x*231 ^ 902767
	x = x*233 ^ 910686
	x = x*235 ^ 918605
	x = x*237 ^ 926524
	x = x*239 ^ 934443
	x = x*241 ^ 942362
	x = x*243 ^ 950281
	x = x*245 ^ 958200
	x = x*247 ^ 966119
	x = x*249 ^ 974038
	x = x*251 ^ 981957
	x = x*253 ^ 989876
	x = x*255 ^ 997795
	x = x*257 ^ 1005714
	x = x*259 ^ 1013633
	x = x*261 ^ 1021552
	x = x*263 ^ 1029471
	x = x*265 ^ 1037390
	x = x*267 ^ 1045309
	x = x*269 ^ 1053228
	x = x*271 ^ 1061147
	x = x*273 ^ 1069066
	x = x*275 ^ 1076985
	x = x*277 ^ 1084904
	x = x*279 ^ 1092823
	x = x*281 ^ 1100742
	x = x*283 ^ 1108661
	x = x*285 ^ 1116580
	x = x*287 ^ 1124499
	x = x*289 ^ 1132418
	x = x*291 ^ 1140337
	x = x*293 ^ 1148256
	x = x*295 ^ 1156175
	x = x*297 ^ 1164094
	x = x*299 ^ 1172013
	x = x*301 ^ 1179932
	x = x*303 ^ 1187851
	x = x*305 ^ 1195770
	x = x*307 ^ 1203689
	x = x*309 ^ 1211608
	x = x*311 ^ 1219527
	x = x*313 ^ 1227446
	x = x*315 ^ 1235365
	x = x*317 ^ 1243284
	x = x*319 ^ 1251203
	x = x*321 ^ 1259122
	x = x*323 ^ 1267041
	x = x*325 ^ 1274960
	x = x*327 ^ 1282879
	x = x*329 ^ 1290798
	x = x*331 ^ 1298717
	x = x*333 ^ 1306636
	x = x*335 ^ 1314555
	x = x*337 ^ 1322474
	x = x*339 ^ 1330393
	x = x*341 ^ 1338312
	x = x*343 ^ 1346231
	x = x*345 ^ 1354150
	x = x*347 ^ 1362069
	x = x*349 ^ 1369988
	x = x*351 ^ 1377907
	x = x*353 ^ 1385826
	x = x*355 ^ 1393745
	x = x*357 ^ 1401664
	x = x*359 ^ 1409583
	x = x*361 ^ 1417502
	x = x*363 ^ 1425421
	x = x*365 ^ 1433340
	x = x*367 ^ 1441259
	x = x*369 ^ 1449178
	x = x*371 ^ 1457097
	x = x*373 ^ 1465016
	x = x*375 ^ 1472935
	x = x*377 ^ 1480854
	x = x*379 ^ 1488773
	x = x*381 ^ 1496692
	x = x*383 ^ 1504611
	x = x*385 ^ 1512530
	x = x*387 ^ 1520449
	x = x*389 ^ 1528368
	x = x*391 ^ 1536287
	x = x*393 ^ 1544206
	x = x*395 ^ 1552125
	x = x*397 ^ 1560044
	x = x*399 ^ 1567963
	x = x*401 ^ 1575882
	x = x*403 ^ 1583801
	x = x*405 ^ 1591720
	x = x*407 ^ 1599639
	x = x*409 ^ 1607558
	x = x*411 ^ 1615477
	x = x*413 ^ 1623396
	x = x*415 ^ 1631315
	x = x*417 ^ 1639234
	x = x*419 ^ 1647153
	x = x*421 ^ 1655072
	x = x*423 ^ 1662991
	x = x*425 ^ 1670910
	x = x*427 ^ 1678829
	x = x*429 ^ 1686748
	x = x*431 ^ 1694667
	x = x*433 ^ 1702586
	x = x*435 ^ 1710505
	x = x*437 ^ 1718424
	x = x*439 ^ 1726343
	x = x*441 ^ 1734262
	x = x*443 ^ 1742181
	x = x*445 ^ 1750100
	x = x*447 ^ 1758019
	x = x*449 ^ 1765938
	x = x*451 ^ 1773857
	x = x*453 ^ 1781776
	x = x*455 ^ 1789695
	x = x*457 ^ 1797614
	x = x*459 ^ 1805533
	x = x*461 ^ 1813452
	x = x*463 ^ 1821371
	x = x*465 ^ 1829290
	x = x*467 ^ 1837209
	x = x*469 ^ 1845128
	x = x*471 ^ 1853047
	x = x*473 ^ 1860966
	x = x*475 ^ 1868885
	x = x*477 ^ 1876804
	x = x*479 ^ 1884723
	x = x*481 ^ 1892642
	x = x*483 ^ 1900561
	x = x*485 ^ 1908480
	x = x*487 ^ 1916399
	x = x*489 ^ 1924318
	x = x*491 ^ 1932237
	x = x*493 ^ 1940156
	x = x*495 ^ 1948075
	x = x*497 ^ 1955994
	x = x*499 ^ 1963913
	x = x*501 ^ 1971832
	x = x*503 ^ 1979751
	x = x*505 ^ 1987670
	x = x*507 ^ 1995589
	x = x*509 ^ 2003508
	x = x*511 ^ 2011427
	x = x*513 ^ 2019346
	x = x*515 ^ 2027265
	x = x*517 ^ 2035184
	x = x*519 ^ 2043103
	x = x*521 ^ 2051022
	x = x*523 ^ 2058941
	x = x*525 ^ 2066860
	x = x*527 ^ 2074779
	x = x*529 ^ 2082698
	x = x*531 ^ 2090617
	x = x*533 ^ 2098536
	x = x*535 ^ 2106455
	x = x*537 ^ 2114374
	x = x*539 ^ 2122293
	x = x*541 ^ 2130212
	x = x*543 ^ 2138131
	x = x*545 ^ 2146050
	x = x*547 ^ 2153969
	x = x*549 ^ 2161888
	x = x*551 ^ 2169807
	x = x*553 ^ 2177726
	x = x*555 ^ 2185645
	x = x*557 ^ 2193564
	x = x*559 ^ 2201483
	x = x*561 ^ 2209402
	x = x*563 ^ 2217321
	x = x*565 ^ 2225240
	x = x*567 ^ 2233159
	x = x*569 ^ 2241078
	x = x*571 ^ 2248997
	x = x*573 ^ 2256916
	x = x*575 ^ 2264835
	x = x*577 ^ 2272754
	x = x*579 ^ 2280673
	x = x*581 ^ 2288592
	x = x*583 ^ 2296511
	x = x*585 ^ 2304430
	x = x*587 ^ 2312349
	x = x*589 ^ 2320268
	x = x*591 ^ 2328187
	x = x*593 ^ 2336106
	x = x*595 ^ 2344025
	x = x*597 ^ 2351944
	x = x*599 ^ 2359863
	x = x*601 ^ 2367782
	x = x*603 ^ 2375701
	x = x*605 ^ 2383620
	x = x*607 ^ 2391539
	x = x*609 ^ 2399458
	x = x*611 ^ 2407377
	x = x*613 ^ 2415296
	x = x*615 ^ 2423215
	x = x*617 ^ 2431134
	x = x*619 ^ 2439053
	x = x*621 ^ 2446972
	x = x*623 ^ 2454891
	x = x*625 ^ 2462810
	x = x*627 ^ 2470729
	x = x*629 ^ 2478648
	x = x*631 ^ 2486567
	x = x*633 ^ 2494486
	x = x*635 ^ 2502405
	x = x*637 ^ 2510324
	x = x*639 ^ 2518243
	x = x*641 ^ 2526162
	x = x*643 ^ 2534081
	x = x*645 ^ 2542000
	x = x*647 ^ 2549919
	x = x*649 ^ 2557838
	x = x*651 ^ 2565757
	x = x*653 ^ 2573676
	x = x*655 ^ 2581595
	x = x*657 ^ 2589514
	x = x*659 ^ 2597433
	x = x*661 ^ 2605352
	x = x*663 ^ 2613271
	x = x*665 ^ 2621190
	x = x*667 ^ 2629109
	x = x*669 ^ 2637028
	x = x*671 ^ 2644947
	x = x*673 ^ 2652866
	x = x*675 ^ 2660785
	x = x*677 ^ 2668704
	x = x*679 ^ 2676623
	x = x*681 ^ 2684542
	x = x*683 ^ 2692461
	x = x*685 ^ 2700380
	x = x*687 ^ 2708299
	x = x*689 ^ 2716218
	x = x*691 ^ 2724137
	x = x*693 ^ 2732056
	x = x*695 ^ 2739975
	x = x*697 ^ 2747894
	x = x*699 ^ 2755813
	x = x*701 ^ 2763732
	x = x*703 ^ 2771651
	x = x*705 ^ 2779570
	x = x*707 ^ 2787489
	x = x*709 ^ 2795408
	x = x*711 ^ 2803327
	x = x*713 ^ 2811246
	x = x*715 ^ 2819165
	x = x*717 ^ 2827084
	x = x*719 ^ 2835003
	x = x*721 ^ 2842922
	x = x*723 ^ 2850841
	x = x*725 ^ 2858760
	x = x*727 ^ 2866679
	x = x*729 ^ 2874598
	x = x*731 ^ 2882517
	x = x*733 ^ 2890436
	x = x*735 ^ 2898355
	x = x*737 ^ 2906274
	x = x*739 ^ 2914193
	x = x*741 ^ 2922112
	x = x*743 ^ 2930031
	x = x*745 ^ 2937950
	x = x*747 ^ 2945869
	x = x*749 ^ 2953788
	x = x*751 ^ 2961707
	x = x*753 ^ 2969626
	x = x*755 ^ 2977545
	x = x*757 ^ 2985464
	x = x*759 ^ 2993383
	x = x*761 ^ 3001302
	x = x*763 ^ 3009221
	x = x*765 ^ 3017140
	x = x*767 ^ 3025059
	x = x*769 ^ 3032978
	x = x*771 ^ 3040897
	x = x*773 ^ 3048816
	x = x*775 ^ 3056735
	x = x*777 ^ 3064654
	x = x*779 ^ 3072573
	x = x*781 ^ 3080492
	x = x*783 ^ 3088411
	x = x*785 ^ 3096330
	x = x*787 ^ 3104249
	x = x*789 ^ 3112168
	x = x*791 ^ 3120087
	x = x*793 ^ 3128006
	x = x*795 ^ 3135925
	x = x*797 ^ 3143844
	x = x*799 ^ 3151763
	x = x*801 ^ 3159682
	x = x*803 ^ 3167601
	x = x*805 ^ 3175520
	x = x*807 ^ 3183439
	x = x*809 ^ 3191358
	x = x*811 ^ 3199277
	x = x*813 ^ 3207196
	x = x*815 ^ 3215115
	x = x*817 ^ 3223034
	x = x*819 ^ 3230953
	x = x*821 ^ 3238872
	x = x*823 ^ 3246791
	x = x*825 ^ 3254710
	x = x*827 ^ 3262629
	x = x*829 ^ 3270548
	x = x*831 ^ 3278467
	x = x*833 ^ 3286386
	x = x*835 ^ 3294305
	x = x*837 ^ 3302224
	x = x*839 ^ 3310143
	x = x*841 ^ 3318062
	x = x*843 ^ 3325981
	x = x*845 ^ 3333900
	x = x*847 ^ 3341819
	x = x*849 ^ 3349738
	x = x*851 ^ 3357657
	x = x*853 ^ 3365576
	x = x*855 ^ 3373495
	x = x*857 ^ 3381414
	x = x*859 ^ 3389333
	x = x*861 ^ 3397252
	x = x*863 ^ 3405171
	x = x*865 ^ 3413090
	x = x*867 ^ 3421009
	x = x*869 ^ 3428928
	x = x*871 ^ 3436847
	x = x*873 ^ 3444766
	x = x*875 ^ 3452685
	x = x*877 ^ 3460604
	x = x*879 ^ 3468523
	x = x*881 ^ 3476442
	x = x*883 ^ 3484361
	x = x*885 ^ 3492280
	x = x*887 ^ 3500199
	x = x*889 ^ 3508118
	x = x*891 ^ 3516037
	x = x*893 ^ 3523956
	x = x*895 ^ 3531875
	x = x*897 ^ 3539794
	x = x*899 ^ 3547713
	x = x*901 ^ 3555632
	x = x*903 ^ 3563551
	x = x*905 ^ 3571470
	x = x*907 ^ 3579389
	x = x*909 ^ 3587308
	x = x*911 ^ 3595227
	x = x*913 ^ 3603146
	x = x*915 ^ 3611065
	x = x*917 ^ 3618984
	x = x*919 ^ 3626903
	x = x*921 ^ 3634822
	x = x*923 ^ 3642741
	x = x*925 ^ 3650660
	x = x*927 ^ 3658579
	x = x*929 ^ 3666498
	x = x*931 ^ 3674417
	x = x*933 ^ 3682336
	x = x*935 ^ 3690255
	x = x*937 ^ 3698174
	x = x*939 ^ 3706093
	x = x*941 ^ 3714012
	x = x*943 ^ 3721931
	x = x*945 ^ 3729850
	x = x*947 ^ 3737769
	x = x*949 ^ 3745688
	x = x*951 ^ 3753607
	x = x*953 ^ 3761526
	x = x*955 ^ 3769445
	x = x*957 ^ 3777364
	x = x*959 ^ 3785283
	x = x*961 ^ 3793202
	x = x*963 ^ 3801121
	x = x*965 ^ 3809040
	x = x*967 ^ 3816959
	x = x*969 ^ 3824878
	x = x*971 ^ 3832797
	x = x*973 ^ 3840716
	x = x*975 ^ 3848635
	x = x*977 ^ 3856554
	x = x*979 ^ 3864473
	x = x*981 ^ 3872392
	x = x*983 ^ 3880311
	x = x*985 ^ 3888230
	x = x*987 ^ 3896149
	x = x*989 ^ 3904068
	x = x*991 ^ 3911987
	x = x*993 ^ 3919906
	x = x*995 ^ 3927825
	x = x*997 ^ 3935744
	x = x*999 ^ 3943663
	x = x*1001 ^ 3951582
	x = x*1003 ^ 3959501
	x = x*1005 ^ 3967420
	x = x*1007 ^ 3975339
	x = x*1009 ^ 3983258
	x = x*1011 ^ 3991177
	x = x*1013 ^ 3999096
	x = x*1015 ^ 4007015
	x = x*1017 ^ 4014934
	x = x*1019 ^ 4022853
	x = x*1021 ^ 4030772
	x = x*1023 ^ 4038691
	x = x*1025 ^ 4046610
	x = x*1027 ^ 4054529
	x = x*1029 ^ 4062448
	x = x*1031 ^ 4070367
	x = x*1033 ^ 4078286
	x = x*1035 ^ 4086205
	x = x*1037 ^ 4094124
	x = x*1039 ^ 4102043
	x = x*1041 ^ 4109962
	x = x*1043 ^ 4117881
	x = x*1045 ^ 4125800
	x = x*1047 ^ 4133719
	x = x*1049 ^ 4141638
	x = x*1051 ^ 4149557
	x = x*1053 ^ 4157476
	x = x*1055 ^ 4165395
	x = x*1057 ^ 4173314
	x = x*1059 ^ 4181233
	x = x*1061 ^ 4189152
	x = x*1063 ^ 4197071
	x = x*1065 ^ 4204990
	x = x*1067 ^ 4212909
	x = x*1069 ^ 4220828
	x = x*1071 ^ 4228747
	x = x*1073 ^ 4236666
	x = x*1075 ^ 4244585
	x = x*1077 ^ 4252504
	x = x*1079 ^ 4260423
	x = x*1081 ^ 4268342
	x = x*1083 ^ 4276261
	x = x*1085 ^ 4284180
	x = x*1087 ^ 4292099
	x = x*1089 ^ 4300018
	x = x*1091 ^ 4307937
	x = x*1093 ^ 4315856
	x = x*1095 ^ 4323775
	x = x*1097 ^ 4331694
	x = x*1099 ^ 4339613
	x = x*1101 ^ 4347532
	x = x*1103 ^ 4355451
	x = x*1105 ^ 4363370
	x = x*1107 ^ 4371289
	x = x*1109 ^ 4379208
	x = x*1111 ^ 4387127
	x = x*1113 ^ 4395046
	x = x*1115 ^ 4402965
	x = x*1117 ^ 4410884
	x = x*1119 ^ 4418803
	x = x*1121 ^ 4426722
	x = x*1123 ^ 4434641
	x = x*1125 ^ 4442560
	x = x*1127 ^ 4450479
	x = x*1129 ^ 4458398
	x = x*1131 ^ 4466317
	x = x*1133 ^ 4474236
	x = x*1135 ^ 4482155
	x = x*1137 ^ 4490074
	x = x*1139 ^ 4497993
	x = x*1141 ^ 4505912
	x = x*1143 ^ 4513831
	x = x*1145 ^ 4521750
	x = x*1147 ^ 4529669
	x = x*1149 ^ 4537588
	x = x*1151 ^ 4545507
	x = x*1153 ^ 4553426
	x = x*1155 ^ 4561345
	x = x*1157 ^ 4569264
	x = x*1159 ^ 4577183
	x = x*1161 ^ 4585102
	x = x*1163 ^ 4593021
	x = x*1165 ^ 4600940
	x = x*1167 ^ 4608859
	x = x*1169 ^ 4616778
	x = x*1171 ^ 4624697
	x = x*1173 ^ 4632616
	x = x*1175 ^ 4640535
	x = x*1177 ^ 4648454
	x = x*1179 ^ 4656373
	x = x*1181 ^ 4664292
	x = x*1183 ^ 4672211
	x = x*1185 ^ 4680130
	x = x*1187 ^ 4688049
	x = x*1189 ^ 4695968
	x = x*1191 ^ 4703887
	x = x*1193 ^ 4711806
	x = x*1195 ^ 4719725
	x = x*1197 ^ 4727644
	x = x*1199 ^ 4735563
	x = x*1201 ^ 4743482
	x = x*1203 ^ 4751401
	x = x*1205 ^ 4759320
	x = x*1207 ^ 4767239
	x = x*1209 ^ 4775158
	x = x*1211 ^ 4783077
	x = x*1213 ^ 4790996
	x = x*1215 ^ 4798915
	x = x*1217 ^ 4806834
	x = x*1219 ^ 4814753
	x = x*1221 ^ 4822672
	x = x*1223 ^ 4830591
	x = x*1225 ^ 4838510
	x = x*1227 ^ 4846429
	x = x*1229 ^ 4854348
	x = x*1231 ^ 4862267
	x = x*1233 ^ 4870186
	x = x*1235 ^ 4878105
	x = x*1237 ^ 4886024
	x = x*1239 ^ 4893943
	x = x*1241 ^ 4901862
	x = x*1243 ^ 4909781
	x = x*1245 ^ 4917700
	x = x*1247 ^ 4925619
	x = x*1249 ^ 4933538
	x = x*1251 ^ 4941457
	x = x*1253 ^ 4949376
	x = x*1255 ^ 4957295
	x = x*1257 ^ 4965214
	x = x*1259 ^ 4973133
	x = x*1261 ^ 4981052
	x = x*1263 ^ 4988971
	x = x*1265 ^ 4996890
	x = x*1267 ^ 5004809
	x = x*1269 ^ 5012728
	x = x*1271 ^ 5020647
	x = x*1273 ^ 5028566
	x = x*1275 ^ 5036485
	x = x*1277 ^ 5044404
	x = x*1279 ^ 5052323
	x = x*1281 ^ 5060242
	x = x*1283 ^ 5068161
	x = x*1285 ^ 5076080
	x = x*1287 ^ 5083999
	x = x*1289 ^ 5091918
	x = x*1291 ^ 5099837
	x = x*1293 ^ 5107756
	x = x*1295 ^ 5115675
	x = x*1297 ^ 5123594
	x = x*1299 ^ 5131513
	x = x*1301 ^ 5139432
	x = x*1303 ^ 5147351
	x = x*1305 ^ 5155270
	x = x*1307 ^ 5163189
	x = x*1309 ^ 5171108
	x = x*1311 ^ 5179027
	x = x*1313 ^ 5186946
	x = x*1315 ^ 5194865
	x = x*1317 ^ 5202784
	x = x*1319 ^ 5210703
	x = x*1321 ^ 5218622
	x = x*1323 ^ 5226541
	x = x*1325 ^ 5234460
	x = x*1327 ^ 5242379
	x = x*1329 ^ 5250298
	x = x*1331 ^ 5258217
	x = x*1333 ^ 5266136
	x = x*1335 ^ 5274055
	x = x*1337 ^ 5281974
	x = x*1339 ^ 5289893
	x = x*1341 ^ 5297812
	x = x*1343 ^ 5305731
	x = x*1345 ^ 5313650
	x = x*1347 ^ 5321569
	x = x*1349 ^ 5329488
	x = x*1351 ^ 5337407
	x = x*1353 ^ 5345326
	x = x*1355 ^ 5353245
	x = x*1357 ^ 5361164
	x = x*1359 ^ 5369083
	x = x*1361 ^ 5377002
	x = x*1363 ^ 5384921
	x = x*1365 ^ 5392840
	x = x*1367 ^ 5400759
	x = x*1369 ^ 5408678
	x = x*1371 ^ 5416597
	x = x*1373 ^ 5424516
	x = x*1375 ^ 5432435
	x = x*1377 ^ 5440354
	x = x*1379 ^ 5448273
	x = x*1381 ^ 5456192
	x = x*1383 ^ 5464111
	x = x*1385 ^ 5472030
	x = x*1387 ^ 5479949
	x = x*1389 ^ 5487868
	x = x*1391 ^ 5495787
	x = x*1393 ^ 5503706
	x = x*1395 ^ 5511625
	x = x*1397 ^ 5519544
	x = x*1399 ^ 5527463
	x = x*1401 ^ 5535382
	x = x*1403 ^ 5543301
	x = x*1405 ^ 5551220
	x = x*1407 ^ 5559139
	x = x*1409 ^ 5567058
	x = x*1411 ^ 5574977
	x = x*1413 ^ 5582896
	x = x*1415 ^ 5590815
	x = x*1417 ^ 5598734
	x = x*1419 ^ 5606653
	x = x*1421 ^ 5614572
	x = x*1423 ^ 5622491
	x = x*1425 ^ 5630410
	x = x*1427 ^ 5638329
	x = x*1429 ^ 5646248
	x = x*1431 ^ 5654167
	x = x*1433 ^ 5662086
	x = x*1435 ^ 5670005
	x = x*1437 ^ 5677924
	x = x*1439 ^ 5685843
	x = x*1441 ^ 5693762
	x = x*1443 ^ 5701681
	x = x*1445 ^ 5709600
	x = x*1447 ^ 5717519
	x = x*1449 ^ 5725438
	x = x*1451 ^ 5733357
	x = x*1453 ^ 5741276
	x = x*1455 ^ 5749195
	x = x*1457 ^ 5757114
	x = x*1459 ^ 5765033
	x = x*1461 ^ 5772952
	x = x*1463 ^ 5780871
	x = x*1465 ^ 5788790
	x = x*1467 ^ 5796709
	x = x*1469 ^ 5804628
	x = x*1471 ^ 5812547
	x = x*1473 ^ 5820466
	x = x*1475 ^ 5828385
	x = x*1477 ^ 5836304
	x = x*1479 ^ 5844223
	x = x*1481 ^ 5852142
	x = x*1483 ^ 5860061
	x = x*1485 ^ 5867980
	x = x*1487 ^ 5875899
	x = x*1489 ^ 5883818
	x = x*1491 ^ 5891737
	x = x*1493 ^ 5899656
	x = x*1495 ^ 5907575
	x = x*1497 ^ 5915494
	x = x*1499 ^ 5923413
	x = x*1501 ^ 5931332
	x = x*1503 ^ 5939251
	x = x*1505 ^ 5947170
	x = x*1507 ^ 5955089
	x = x*1509 ^ 5963008
	x = x*1511 ^ 5970927
	x = x*1513 ^ 5978846
	x = x*1515 ^ 5986765
	x = x*1517 ^ 5994684
	x = x*1519 ^ 6002603
	x = x*1521 ^ 6010522
	x = x*1523 ^ 6018441
	x = x*1525 ^ 6026360
	x = x*1527 ^ 6034279
	x = x*1529 ^ 6042198
	x = x*1531 ^ 6050117
	x = x*1533 ^ 6058036
	x = x*1535 ^ 6065955
	x = x*1537 ^ 6073874
	x = x*1539 ^ 6081793
	x = x*1541 ^ 6089712
	x = x*1543 ^ 6097631
	x = x*1545 ^ 6105550
	x = x*1547 ^ 6113469
	x = x*1549 ^ 6121388
	x = x*1551 ^ 6129307
	x = x*1553 ^ 6137226
	x = x*1555 ^ 6145145
	x = x*1557 ^ 6153064
	x = x*1559 ^ 6160983
	x = x*1561 ^ 6168902
	x = x*1563 ^ 6176821
	x = x*1565 ^ 6184740
	x = x*1567 ^ 6192659
	return x
}

func fastCycles(ops []fastOp) []bool {
	// alt is -1 for everything but a Branch, whatever its specialized code.
	succ := func(i int32) [2]int32 { return [2]int32{ops[i].next, ops[i].alt} }
	n := len(ops)
	index := make([]int32, n) // visit order plus one; 0 is unvisited
	low := make([]int32, n)
	onStack := make([]bool, n)
	cyclic := make([]bool, n)
	type frame struct {
		node int32
		edge int8
	}
	var stack []int32
	var work []frame
	next := int32(0)
	for root := range ops {
		if index[root] != 0 {
			continue
		}
		work = append(work, frame{node: int32(root)})
		for len(work) > 0 {
			fr := &work[len(work)-1]
			v := fr.node
			if fr.edge == 0 && index[v] == 0 {
				next++
				index[v], low[v] = next, next
				stack = append(stack, v)
				onStack[v] = true
			}
			if fr.edge < 2 {
				w := succ(v)[fr.edge]
				fr.edge++
				switch {
				case w < 0:
				case w == v:
					cyclic[v] = true
				case index[w] == 0:
					work = append(work, frame{node: w})
				case onStack[w]:
					low[v] = min(low[v], index[w])
				}
				continue
			}
			work = work[:len(work)-1]
			if len(work) > 0 {
				parent := work[len(work)-1].node
				low[parent] = min(low[parent], low[v])
			}
			if low[v] != index[v] {
				continue
			}
			// v is the root of a component: more than one member is a cycle.
			top := len(stack) - 1
			many := stack[top] != v
			for {
				w := stack[top]
				stack = stack[:top]
				onStack[w] = false
				if many {
					cyclic[w] = true
				}
				if w == v {
					break
				}
				top--
			}
		}
	}
	return cyclic
}

// mulExact64 is the product of two 64-bit integers and whether it is exact.
func mulExact64(a, b int64) (int64, bool) {
	hi, lo := bits.Mul64(uint64(a), uint64(b))
	// The signed high word of the 128-bit product.
	h := int64(hi) - (a >> 63 & b) - (b >> 63 & a)
	return int64(lo), h == int64(lo)>>63
}

// numericBinary is op on a float and a float or integer, the operations
// whose result stays in doubles: PHP converts the integer operand to a
// double. It reports false for any other operands or operation.
func numericBinary(op bytecode.BinaryOp, x, y *value) (fr float64, cond bool, kind valueKind, ok bool) {
	var g, k float64
	switch {
	case x.kind == valueFloat:
		g = x.floating
	case x.kind == valueInt:
		g = float64(x.integer)
	default:
		return 0, false, 0, false
	}
	switch {
	case y.kind == valueFloat:
		k = y.floating
	case y.kind == valueInt:
		k = float64(y.integer)
	default:
		return 0, false, 0, false
	}
	if x.kind == valueInt && y.kind == valueInt {
		return 0, false, 0, false
	}
	switch op {
	case bytecode.Add:
		return g + k, false, valueFloat, true
	case bytecode.Subtract:
		return g - k, false, valueFloat, true
	case bytecode.Multiply:
		return g * k, false, valueFloat, true
	case bytecode.Less:
		return 0, g < k, valueBool, true
	case bytecode.LessOrEqual:
		return 0, g <= k, valueBool, true
	case bytecode.Equal:
		return 0, g == k, valueBool, true
	case bytecode.NotEqual:
		return 0, g != k, valueBool, true
	case bytecode.Identical:
		return 0, x.kind == y.kind && g == k, valueBool, true
	case bytecode.NotIdentical:
		return 0, x.kind != y.kind || g != k, valueBool, true
	}
	return 0, false, 0, false
}

// runFast runs the chain from the fastOp at pc, whose step the loop has
// charged. See the outcomes above.
func (s *vmState) runFast(f *vmFrame, pc int) (int, int) {
	fn := f.fn
	nv := fn.nvals
	// The window: regs with locals right behind them in the same block.
	if len(f.regs) != nv || len(f.locals) != fn.locals || cap(f.regs) < nv+fn.locals {
		return pc, fastNone
	}
	win := f.regs[:nv+fn.locals]
	if fn.locals > 0 && &win[nv] != &f.locals[0] {
		return pc, fastNone
	}
	for _, m := range fn.fastLocs {
		if f.locs[m.reg] != m.want {
			return pc, fastNone
		}
	}
	for _, r := range fn.fastRegs {
		if win[r].kind >= valueArray {
			return pc, fastNone
		}
	}
	ops := fn.fast
	consts := s.prog.consts
	wide := s.h.width == 64
	next := s.next
	start := s.steps - 1
	steps := start
	op := &ops[fn.fastAt[pc]-1]
chain:
	for {
		if steps+int64(op.n) >= next {
			break
		}
		var r int64
		var d *value
		switch op.code {
		case fExit:
			s.steps = steps
			return int(op.npc), fastGo
		case fJump:
			steps++
			if op.npc <= op.at {
				f.pc, s.steps = int(op.at), steps
				if s.poll() {
					return 0, fastStop
				}
			}
			op = &ops[op.next]
			continue
		case fJumpPoll:
			steps++
			f.pc, s.steps = int(op.at), steps
			if s.poll() {
				return 0, fastStop
			}
			if steps+1 >= next {
				// The Checkpoint's step check: the loop makes it.
				return int(op.npc), fastGo
			}
			steps++
			f.pc, s.steps = int(op.npc), steps
			if s.poll() {
				return 0, fastStop
			}
			op = &ops[op.alt]
			continue
		case fPoll:
			steps++
			f.pc, s.steps = int(op.at), steps
			if s.poll() {
				return 0, fastStop
			}
			op = &ops[op.next]
			continue
		case fInc:
			d = &win[op.dst]
			r = d.integer + 1
			if d.kind != valueInt || r < d.integer || !wide && r > math.MaxInt32 {
				break chain
			}
			d.integer = r
			steps += int64(op.n)
			op = &ops[op.next]
			continue
		case fDec:
			d = &win[op.dst]
			r = d.integer - 1
			if d.kind != valueInt || r > d.integer || !wide && r < math.MinInt32 {
				break chain
			}
			d.integer = r
			steps += int64(op.n)
			op = &ops[op.next]
			continue
		// The sequences whose right operand is an integer constant: its
		// kind and value are known, so only the left operand is checked.
		case fAddI:
			x := &win[op.x]
			if x.kind != valueInt {
				goto general
			}
			r = x.integer + op.k
			if (r > x.integer) != (op.k > 0) {
				break chain
			}
			goto storeInt
		case fSubI:
			x := &win[op.x]
			if x.kind != valueInt {
				goto general
			}
			r = x.integer - op.k
			if (r < x.integer) != (op.k > 0) {
				break chain
			}
			goto storeInt
		case fMulI:
			x := &win[op.x]
			if x.kind != valueInt {
				goto general
			}
			var exact bool
			if r, exact = mulExact64(x.integer, op.k); !exact {
				break chain
			}
			goto storeInt
		case fModI:
			// buildFast leaves a divisor of 0 or -1 to the general path.
			x := &win[op.x]
			if x.kind != valueInt {
				goto general
			}
			r = x.integer % op.k
			goto storeInt
		case fLtBrI:
			x := &win[op.x]
			if x.kind != valueInt {
				goto general
			}
			if x.integer < op.k {
				goto taken
			}
			goto untaken
		case fLeBrI:
			x := &win[op.x]
			if x.kind != valueInt {
				goto general
			}
			if x.integer <= op.k {
				goto taken
			}
			goto untaken
		case fEqBrI:
			x := &win[op.x]
			if x.kind != valueInt {
				goto general
			}
			if x.integer == op.k {
				goto taken
			}
			goto untaken
		case fNeBrI:
			x := &win[op.x]
			if x.kind != valueInt {
				goto general
			}
			if x.integer != op.k {
				goto taken
			}
			goto untaken
		}
	general:
		{
			var x, y *value
			if op.xc {
				x = &consts[op.x]
			} else {
				x = &win[op.x]
			}
			if op.yc {
				y = &consts[op.y]
			} else {
				y = &win[op.y]
			}
			if x.kind != valueInt || y.kind != valueInt {
				fr, cond, kind, ok := numericBinary(bytecode.BinaryOp(op.bop), x, y)
				if !ok {
					break chain
				}
				if kind == valueBool {
					if op.gen == fCmp {
						d = &win[op.dst]
						if op.dl && d.kind >= valueArray {
							break chain
						}
						*d = value{kind: valueBool, boolean: cond}
						goto stored
					}
					if cond {
						goto taken
					}
					goto untaken
				}
				d = &win[op.dst]
				if d.kind == valueFloat {
					d.floating = fr
				} else {
					if op.dl && d.kind >= valueArray {
						break chain
					}
					*d = value{kind: valueFloat, floating: fr}
				}
				goto stored
			}
			i, j := x.integer, y.integer
			switch op.gen {
			case fAdd:
				r = i + j
				if (r > i) != (j > 0) {
					break chain
				}
			case fSub:
				r = i - j
				if (r < i) != (j > 0) {
					break chain
				}
			case fMul:
				var exact bool
				if r, exact = mulExact64(i, j); !exact {
					break chain
				}
			case fMod:
				if j == 0 || j == -1 {
					break chain
				}
				r = i % j
			case fAnd:
				r = i & j
			case fOr:
				r = i | j
			case fXor:
				r = i ^ j
			case fLtBr:
				if i < j {
					goto taken
				}
				goto untaken
			case fLeBr:
				if i <= j {
					goto taken
				}
				goto untaken
			case fEqBr, fIdBr:
				if i == j {
					goto taken
				}
				goto untaken
			case fNeBr, fNiBr:
				if i != j {
					goto taken
				}
				goto untaken
			case fCmp:
				var cond bool
				switch bytecode.BinaryOp(op.bop) {
				case bytecode.Less:
					cond = i < j
				case bytecode.LessOrEqual:
					cond = i <= j
				case bytecode.Equal, bytecode.Identical:
					cond = i == j
				default:
					cond = i != j
				}
				d = &win[op.dst]
				if op.dl && d.kind >= valueArray {
					break chain
				}
				*d = value{kind: valueBool, boolean: cond}
				goto stored
			default:
				break chain
			}
		}
	storeInt:
		if !wide && (r < math.MinInt32 || r > math.MaxInt32) {
			break chain
		}
		d = &win[op.dst]
		if d.kind == valueInt {
			d.integer = r
		} else {
			if op.dl && d.kind >= valueArray {
				break chain
			}
			*d = value{kind: valueInt, integer: r}
		}
	stored:
		steps += int64(op.n)
		op = &ops[op.next]
		continue
	taken:
		steps += int64(op.n)
		if op.npc <= op.at {
			f.pc, s.steps = int(op.at), steps
			if s.poll() {
				return 0, fastStop
			}
		}
		op = &ops[op.next]
		continue
	untaken:
		steps += int64(op.n)
		if op.apc <= op.at {
			f.pc, s.steps = int(op.at), steps
			if s.poll() {
				return 0, fastStop
			}
		}
		op = &ops[op.alt]
	}
	// The loop ended on a step check (the loop makes it) or on an
	// operation's own check, which the same operation would fail again.
	guard := steps+int64(op.n) < next
	if steps == start {
		if guard {
			return pc, fastPlain
		}
		return pc, fastNone
	}
	s.steps = steps
	if guard && fn.quick[op.pc].op == opFast {
		return int(op.pc), fastGuard
	}
	return int(op.pc), fastGo
}
