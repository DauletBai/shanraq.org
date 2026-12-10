package main

import (
	"fmt"
	"math"
	"testing"
)

func TestCosineGeometry(t *testing.T) {
	for _, scale := range []float64{1, 10} {
		got, err := cosine([]float64{2 * scale, 0}, []float64{1, 1})
		if err != nil || math.Abs(got-1/math.Sqrt2) > 1e-12 {
			t.Fatalf("unexpected diagonal similarity: %v, %v", got, err)
		}
	}
	for _, v := range [][]float64{nil, {1}, {0, 0}} {
		if _, err := cosine(v, []float64{1, 0}); err == nil {
			t.Fatalf("accepted invalid vector %v", v)
		}
	}
}

func TestFusionDisagreement(t *testing.T) {
	exact := lexical("pool pool")
	if len(exact) != 1 || exact[0].score != 1 {
		t.Fatalf("unexpected lexical hits: %v", exact)
	}
	got := fuse(exact, []candidate{{"archive", 1}, {"seminar", 0.7071}, {"pool", 0}})
	if got[0].id != "pool" || math.Abs(got[0].score-(1.0/61+1.0/63)) > 1e-12 {
		t.Fatalf("wrong fused result: %v", got)
	}
}

func Example() {
	if err := run("records shut", ""); err != nil {
		fmt.Println(err)
	}
	// Output:
	// lexical:
	// vector: archive=1.0000 seminar=0.7071 pool=0.0000
	// fusion: archive=0.0164 seminar=0.0161 pool=0.0159
}
