package runtime

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// W-17 stage 8B: REQ-001, REQ-016, REQ-025, REQ-026. The two layouts of a
// resumed generator's frame in one binary: the frame runs on the
// generator's own storage (production), or every resume copies its values
// into the value stack and back when it leaves (vmGenCopyFrames).

func BenchmarkVMGeneratorFrames(b *testing.B) {
	for _, w := range []struct{ name, file string }{
		{"foreach", "gen_foreach.php"}, {"yieldfrom", "gen_yield_from.php"}, {"send", "gen_send.php"},
	} {
		src, err := os.ReadFile(filepath.Join("testdata", "vmbench", w.file))
		if err != nil {
			b.Fatal(err)
		}
		p := phpProgram(b, string(src))
		for _, layout := range []struct {
			name string
			copy bool
		}{{"own", false}, {"copy", true}} {
			b.Run(w.name+"/frame="+layout.name, func(b *testing.B) {
				saved := vmGenCopyFrames
				vmGenCopyFrames = layout.copy
				defer func() { vmGenCopyFrames = saved }()
				cfg := vmConfig(b, 64)
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				cfg.Context = ctx
				if res := p.Run(cfg); res.End != Completed {
					b.Fatalf("%v %v", res.End, res.Err)
				}
				req := make([]*Request, b.N)
				for i := range req {
					req[i] = readyRequest(b)
				}
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					cfg.Request = req[i]
					p.Run(cfg)
				}
				b.StopTimer()
				b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/vmGenBenchElements, "ns/elem")
			})
		}
	}
}

// TestVMGeneratorFramesCopyCandidate checks that the measured candidate is
// correct: with every resume copying the frame, the resume programs end
// at every step budget and cancellation exactly as with the production
// layout.
func TestVMGeneratorFramesCopyCandidate(t *testing.T) {
	saved := vmGenCopyFrames
	defer func() { vmGenCopyFrames = saved }()
	for _, p := range vmResumePrograms {
		vmGenCopyFrames = false
		want := vmResumeRecord(t, p.name, p.src)
		vmGenCopyFrames = true
		got := vmResumeRecord(t, p.name, p.src)
		if got != want {
			g, w := strings.Split(got, "\n"), strings.Split(want, "\n")
			for i := range min(len(g), len(w)) {
				if g[i] != w[i] {
					t.Fatalf("%s: copying the frame changes line %d:\n got: %s\nwant: %s", p.name, i+1, g[i], w[i])
				}
			}
			t.Fatalf("%s: copying the frame changes the record's length", p.name)
		}
	}
}
