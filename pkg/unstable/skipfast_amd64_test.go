//go:build amd64

package unstable

import "testing"

// TestSkipBlocksVariants tests every skip implementation the host has (AVX-512, AVX2 and the
// Go maskBlock loop) against the scalar oracle.
func TestSkipBlocksVariants(t *testing.T) {
	if !useSkipBlocks {
		t.Skip("no assembly skip loop on this machine")
	}
	sb, sb512 := useSkipBlocks, useSkipBlocks512
	defer func() { useSkipBlocks, useSkipBlocks512 = sb, sb512 }()

	variants := []struct {
		name         string
		blocks, b512 bool
	}{
		{"goloop", false, false},
		{"avx2", true, false},
	}
	if sb512 {
		variants = append(variants, struct {
			name         string
			blocks, b512 bool
		}{"avx512", true, true})
	}
	for _, va := range variants {
		useSkipBlocks, useSkipBlocks512 = va.blocks, va.b512
		testSkipVariantCorpus(t, va.name)
		testSkipTailSweep(t, va.name)
	}
}

// BenchmarkSkipBlocksVariant compares the AVX2, AVX-512 and Go maskBlock loops.
func BenchmarkSkipBlocksVariant(b *testing.B) {
	if !useSkipBlocks {
		b.Skip("no assembly skip loop")
	}
	sb, sb512 := useSkipBlocks, useSkipBlocks512
	defer func() { useSkipBlocks, useSkipBlocks512 = sb, sb512 }()
	variants := []struct {
		name         string
		blocks, b512 bool
	}{
		{"goloop", false, false},
		{"avx2", true, false},
	}
	if sb512 {
		variants = append(variants, struct {
			name         string
			blocks, b512 bool
		}{"avx512", true, true})
	}
	shapes := []struct {
		name string
		data []byte
	}{
		{"stringObj", bigStringObject(300)},
		{"numberObj", numberObject(300)},
		{"nestedMixed", nestedMixed(200)},
	}
	for _, va := range variants {
		for _, s := range shapes {
			b.Run(s.name+"/"+va.name, func(b *testing.B) {
				useSkipBlocks, useSkipBlocks512 = va.blocks, va.b512
				b.SetBytes(int64(len(s.data)))
				for i := 0; i < b.N; i++ {
					if _, err := skipContainerFast(s.data, 0, s.data[0]); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}

// TestArrayEndAtVariants covers the three arms of the growth estimate's container scan: the
// assembly loop, the Go block loop and the scalar element walk.
func TestArrayEndAtVariants(t *testing.T) {
	sb, fs := useSkipBlocks, fastSkipAvail
	defer func() { useSkipBlocks, fastSkipAvail = sb, fs }()
	for _, v := range []struct {
		name             string
		blocks, fastSkip bool
	}{
		{"asm", sb, fs},
		{"goloop", false, fs},
		{"scalar", false, false},
	} {
		if v.blocks && !sb {
			continue // no assembly on this host
		}
		t.Run(v.name, func(t *testing.T) {
			useSkipBlocks, fastSkipAvail = v.blocks, v.fastSkip
			checkArrayEndAt(t)
		})
	}
}
