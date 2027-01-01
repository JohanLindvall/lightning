package unstable

import (
	"errors"
	"strings"
	"testing"
)

// Bounds on hostile input: the scalar skip's recursion depth (a stack overflow cannot be
// recovered) and the presize counters, whose result becomes a make() capacity.

// nestedObjectDoc returns a well-formed document nesting exactly depth objects.
func nestedObjectDoc(depth int) []byte {
	var b strings.Builder
	b.Grow(depth*6 + 8)
	for i := 1; i < depth; i++ {
		b.WriteString(`{"a":`)
	}
	b.WriteString(`{"b":1}`)
	b.WriteString(strings.Repeat("}", depth-1))
	return []byte(b.String())
}

// nestedScalarFirstArrayDoc returns [0,[[[…]]]] nested exactly depth levels. The leading
// scalar is essential: SkipValue then uses the recursive skipContainer on every machine.
func nestedScalarFirstArrayDoc(depth int) []byte {
	n := depth - 1
	return []byte("[0," + strings.Repeat("[", n) + "1" + strings.Repeat("]", n) + "]")
}

// TestSkipDepthBound checks that the scalar container skip refuses to descend past MaxDepth.
func TestSkipDepthBound(t *testing.T) {
	// The array shape reaches the recursive path through SkipValue on every machine.
	t.Run("array/SkipValue", func(t *testing.T) {
		doc := nestedScalarFirstArrayDoc(MaxDepth)
		end, err := SkipValue(doc, 0)
		if err != nil || end != len(doc) {
			t.Fatalf("at MaxDepth: SkipValue = (%d, %v), want (%d, nil)", end, err, len(doc))
		}
		doc = nestedScalarFirstArrayDoc(MaxDepth + 1)
		if _, err := SkipValue(doc, 0); !errors.Is(err, ErrMaxDepth) {
			t.Fatalf("at MaxDepth+1: SkipValue err = %v, want ErrMaxDepth", err)
		}
	})

	// Objects go to the SIMD skip where it exists, so call the recursive path directly.
	// Without it SkipValue lands here too, which the second half asserts.
	t.Run("object/scalarPath", func(t *testing.T) {
		doc := nestedObjectDoc(MaxDepth)
		end, err := skipContainer(doc, 0)
		if err != nil || end != len(doc) {
			t.Fatalf("at MaxDepth: skipContainer = (%d, %v), want (%d, nil)", end, err, len(doc))
		}
		doc = nestedObjectDoc(MaxDepth + 1)
		if _, err := skipContainer(doc, 0); !errors.Is(err, ErrMaxDepth) {
			t.Fatalf("at MaxDepth+1: skipContainer err = %v, want ErrMaxDepth", err)
		}
		if !fastSkipAvail {
			if _, err := SkipValue(doc, 0); !errors.Is(err, ErrMaxDepth) {
				t.Fatalf("at MaxDepth+1: SkipValue err = %v, want ErrMaxDepth", err)
			}
		}
	})

	// The other half of the mutual recursion.
	t.Run("array/scalarPath", func(t *testing.T) {
		ok := []byte(strings.Repeat("[", MaxDepth) + "1" + strings.Repeat("]", MaxDepth))
		if end, err := skipContainer(ok, 0); err != nil || end != len(ok) {
			t.Fatalf("at MaxDepth: skipContainer = (%d, %v), want (%d, nil)", end, err, len(ok))
		}
		deep := []byte(strings.Repeat("[", MaxDepth+1) + "1" + strings.Repeat("]", MaxDepth+1))
		if _, err := skipContainer(deep, 0); !errors.Is(err, ErrMaxDepth) {
			t.Fatalf("at MaxDepth+1: skipContainer err = %v, want ErrMaxDepth", err)
		}
	})

	// A deep array as a member value, as Get and unknown-field skipping reach it.
	t.Run("repro/embedded", func(t *testing.T) {
		inner := nestedScalarFirstArrayDoc(MaxDepth + 1)
		doc := append([]byte(`{"k":1,"a":`), inner...)
		doc = append(doc, `,"zz":7}`...)
		if _, err := SkipValue(doc, len(`{"k":1,"a":`)); !errors.Is(err, ErrMaxDepth) {
			t.Fatalf("embedded: SkipValue err = %v, want ErrMaxDepth", err)
		}
	})
}

// TestSkipDepthBoundKeepsShallowDocs checks that the bound leaves ordinary documents alone.
func TestSkipDepthBoundKeepsShallowDocs(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{`{"a":{"b":{"c":[1,[2,[3]]]}}}`, 29},
		{`[[1],[2,[3]]]`, 13},
		{`{"a":"}]{["}`, 12},
	}
	for _, c := range cases {
		end, err := SkipValue([]byte(c.in), 0)
		if err != nil || end != c.want {
			t.Errorf("SkipValue(%q) = (%d, %v), want (%d, nil)", c.in, end, err, c.want)
		}
	}
}

// TestCountHintsClampedToSpan pins the clamp on the presize counters. They do not parse
// strings, so a string's contents can inflate the count, which becomes a make() capacity. The
// clamp is the byte span: n elements need n-1 commas plus at least one byte each, two for an
// object.
func TestCountHintsClampedToSpan(t *testing.T) {
	const n = 4096

	t.Run("objects", func(t *testing.T) {
		doc := []byte(`[{"s":"` + strings.Repeat("{", n) + `","t":"x"}]`)
		span := len(doc) - 2 // content between '[' and the closing ']'
		lim := (span + 1) / 3
		got := CountArrayObjects(doc, 0)
		if got > lim {
			t.Fatalf("CountArrayObjects = %d, want <= %d (span %d)", got, lim, span)
		}
		if got >= n {
			t.Fatalf("CountArrayObjects = %d: clamp did not fire (unclamped would be %d)", got, n+1)
		}
		if got < 1 {
			t.Fatalf("CountArrayObjects = %d, want a usable hint >= 1", got)
		}
	})

	t.Run("scalars", func(t *testing.T) {
		// Reachable because []time.Time counts as a scalar element.
		doc := []byte(`["a` + strings.Repeat(",", n) + `"]`)
		span := len(doc) - 2
		lim := (span + 1) / 2
		got := CountArrayScalars(doc, 0)
		if got > lim {
			t.Fatalf("CountArrayScalars = %d, want <= %d (span %d)", got, lim, span)
		}
		if got >= n {
			t.Fatalf("CountArrayScalars = %d: clamp did not fire (unclamped would be %d)", got, n+1)
		}
	})

	t.Run("elements", func(t *testing.T) {
		// One-byte elements set the sampled density, then a huge element stretches the span it is
		// applied to.
		doc := []byte("[" + strings.Repeat("1,", countSampleCap) + `"` + strings.Repeat("x", 100000) + `"]`)
		span := len(doc) - 1 // '[' .. ']'
		lim := span / 2
		got := CountArrayElements(doc, 0)
		if got > lim {
			t.Fatalf("CountArrayElements = %d, want <= %d (span %d)", got, lim, span)
		}
	})
}

// TestCountHintsHonestCountsUnchanged checks that the clamps never cut a real count, even at
// the densest legal packing.
func TestCountHintsHonestCountsUnchanged(t *testing.T) {
	for n := 1; n <= 64; n++ {
		objs := "[" + strings.TrimSuffix(strings.Repeat("{},", n), ",") + "]"
		if got := CountArrayObjects([]byte(objs), 0); got != n {
			t.Fatalf("CountArrayObjects(%d elems) = %d, want %d", n, got, n)
		}
		scal := "[" + strings.TrimSuffix(strings.Repeat("1,", n), ",") + "]"
		if got := CountArrayScalars([]byte(scal), 0); got != n {
			t.Fatalf("CountArrayScalars(%d elems) = %d, want %d", n, got, n)
		}
		if got := CountArrayElements([]byte(scal), 0); got != n {
			t.Fatalf("CountArrayElements(%d elems) = %d, want %d", n, got, n)
		}
	}
	// Past the sample cap the count is extrapolated; for the densest array the clamp is
	// exactly the true count.
	const big = 1000
	dense := "[" + strings.TrimSuffix(strings.Repeat("1,", big), ",") + "]"
	if got := CountArrayElements([]byte(dense), 0); got < big {
		t.Fatalf("CountArrayElements(%d dense elems) = %d, want >= %d", big, got, big)
	}
}
