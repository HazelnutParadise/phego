package runtime

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// vmWorkload is one entry of testdata/vmbench/workloads.json: a PHP program
// that defines run() and ends with "return run();", the number of elements
// (rounds, calls) it works through and the value PHP 8.5.12 returns for it.
type vmWorkload struct {
	Name  string `json:"name"`
	File  string `json:"file"`
	Elems int    `json:"elems"`
	Want  int64  `json:"want"`
}

func loadVMWorkloads(t testing.TB) []vmWorkload {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "vmbench", "workloads.json"))
	if err != nil {
		t.Fatal(err)
	}
	var ws []vmWorkload
	if err := json.Unmarshal(raw, &ws); err != nil {
		t.Fatal(err)
	}
	return ws
}

// BenchmarkVMWorkloads times the fixed workload set of W-17 stage 9
// (REQ-001, REQ-025, REQ-026): arithmetic, string concatenation, array
// reads and writes, foreach, calls, recursion, methods and properties,
// closures and a generator. tools/vmbench-vs-php.sh times the same files
// with PHP on the same machine. Every op is one complete Run; the empty
// workload is what Run costs by itself, and ns/elem is ns/op divided by the
// workload's element count.
func BenchmarkVMWorkloads(b *testing.B) {
	for _, w := range loadVMWorkloads(b) {
		src, err := os.ReadFile(filepath.Join("testdata", "vmbench", w.File))
		if err != nil {
			b.Fatal(err)
		}
		p := phpProgram(b, string(src))
		b.Run(w.Name, func(b *testing.B) {
			cfg := vmConfig(b, 64)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			cfg.Context = ctx
			res := p.Run(cfg)
			if res.End != Completed || res.Return != any(w.Want) {
				b.Fatalf("%v %v: returned %v, want %v", res.End, res.Err, res.Return, w.Want)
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
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(w.Elems), "ns/elem")
			b.ReportMetric(float64(res.Steps), "steps/op")
		})
	}
}
