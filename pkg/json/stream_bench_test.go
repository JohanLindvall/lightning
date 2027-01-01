package json

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"
)

// matrixDoc is a Prometheus-style matrix: series of labels and [timestamp, value] pairs.
func matrixDoc(series, points int) []byte {
	var b bytes.Buffer
	b.WriteString(`{"status":"success","data":{"resultType":"matrix","result":[`)
	for s := 0; s < series; s++ {
		if s > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"metric":{"__name__":"http_requests_total","instance":"host-%04d:9100","job":"node","path":"/api/v1/query"},"values":[`, s)
		for p := 0; p < points; p++ {
			if p > 0 {
				b.WriteByte(',')
			}
			fmt.Fprintf(&b, `[%d,"%d.%03d"]`, 1788087600+p*15, p, s)
		}
		b.WriteString(`]}`)
	}
	b.WriteString(`]}}`)
	return b.Bytes()
}

// BenchmarkStreamMatrix compares io.ReadAll and an in-memory walk with streaming. Its B/op
// is the document for the former and the buffer for the latter.
func BenchmarkStreamMatrix(b *testing.B) {
	doc := matrixDoc(200, 240)
	b.Logf("document: %.1f MB", float64(len(doc))/(1<<20))
	b.ResetTimer()
	count := func(v []byte) error { streamSink += len(v); return nil }

	b.Run("readall+walk", func(b *testing.B) {
		b.SetBytes(int64(len(doc)))
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			data, err := io.ReadAll(&chunkReader{data: doc, n: 32 << 10})
			if err != nil {
				b.Fatal(err)
			}
			if err := ArrayEach(data, count, "data", "result"); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("stream", func(b *testing.B) {
		b.SetBytes(int64(len(doc)))
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			r := NewReader(&chunkReader{data: doc, n: 32 << 10})
			if err := r.ArrayEach(count, "data", "result"); err != nil {
				b.Fatal(err)
			}
		}
	})
	// One reader across documents pays for the buffer once.
	b.Run("stream_reused", func(b *testing.B) {
		b.SetBytes(int64(len(doc)))
		b.ReportAllocs()
		r := NewReader(&chunkReader{})
		for i := 0; i < b.N; i++ {
			r.Reset(&chunkReader{data: doc, n: 32 << 10})
			if err := r.ArrayEach(count, "data", "result"); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("stream_points", func(b *testing.B) {
		b.SetBytes(int64(len(doc)))
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			r := NewReader(&chunkReader{data: doc, n: 32 << 10})
			if err := r.ArrayEach(func(series []byte) error {
				return ArrayEach(series, count, "values")
			}, "data", "result"); err != nil {
				b.Fatal(err)
			}
		}
	})
}

var streamSink int

// BenchmarkStreamShapes compares the streaming and in-memory walks over the element kinds
// whose skips differ.
func BenchmarkStreamShapes(b *testing.B) {
	docs := map[string][]byte{
		"scalars": walkScalarArray(2000),
		"strings": walkStringArray(1000),
		"records": walkRecordArray(500),
	}
	count := func(v []byte) error { streamSink += len(v); return nil }
	for name, doc := range docs {
		b.Run(name+"/inmemory", func(b *testing.B) {
			b.SetBytes(int64(len(doc)))
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if err := ArrayEach(doc, count); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(name+"/stream", func(b *testing.B) {
			b.SetBytes(int64(len(doc)))
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				r := NewReader(&chunkReader{data: doc, n: 32 << 10})
				if err := r.ArrayEach(count); err != nil {
					b.Fatal(err)
				}
			}
		})
		// Reusing the Reader isolates the walk: on a small document, allocating the
		// buffer dominates the row above.
		b.Run(name+"/stream_reused", func(b *testing.B) {
			b.SetBytes(int64(len(doc)))
			b.ReportAllocs()
			r := NewReader(&chunkReader{})
			for i := 0; i < b.N; i++ {
				r.Reset(&chunkReader{data: doc, n: 32 << 10})
				if err := r.ArrayEach(count); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// BenchmarkStreamSkipToKey measures the descent past a megabyte of unwanted members.
func BenchmarkStreamSkipToKey(b *testing.B) {
	var sb strings.Builder
	sb.WriteString(`{"skip":[`)
	for i := 0; i < 4000; i++ {
		if i > 0 {
			sb.WriteByte(',')
		}
		fmt.Fprintf(&sb, `{"pad":"%s","n":%d}`, strings.Repeat("p", 200), i)
	}
	sb.WriteString(`],"want":{"deep":[1,2,3]}}`)
	doc := []byte(sb.String())
	b.SetBytes(int64(len(doc)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r := NewReader(&chunkReader{data: doc, n: 32 << 10})
		if err := r.ArrayEach(func(v []byte) error { streamSink += len(v); return nil }, "want", "deep"); err != nil {
			b.Fatal(err)
		}
	}
}

// recordDoc is a flat record, as an API response has.
func recordDoc(members int) []byte {
	var b bytes.Buffer
	b.WriteByte('{')
	for i := 0; i < members; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `"field_number_%02d":"value-%02d"`, i, i)
	}
	b.WriteByte('}')
	return b.Bytes()
}

// descentDoc's wanted key is last, after members that each fit the buffer, unlike
// [BenchmarkStreamSkipToKey]'s.
func descentDoc(members int) []byte {
	var b bytes.Buffer
	b.WriteByte('{')
	for i := 0; i < members; i++ {
		fmt.Fprintf(&b, `"field_%02d":{"id":%d,"name":"value-%02d","tags":["a","b"]},`, i, i*7919, i)
	}
	b.WriteString(`"want":{"deep":[1,2,3]}}`)
	return b.Bytes()
}

// largeElementDoc holds elements several times the buffer, each assembled over many refills.
func largeElementDoc(elems, rows int) []byte {
	var b bytes.Buffer
	b.WriteByte('[')
	for i := 0; i < elems; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"id":%d,"rows":[`, i)
		for j := 0; j < rows; j++ {
			if j > 0 {
				b.WriteByte(',')
			}
			fmt.Fprintf(&b, `{"t":%d,"v":"%d.%03d","tag":"host-%04d"}`, 1788087600+j, j, i, j)
		}
		b.WriteString(`]}`)
	}
	b.WriteByte(']')
	return b.Bytes()
}

// BenchmarkStreamObjectEach compares the member walks over one record, with a reused reader.
func BenchmarkStreamObjectEach(b *testing.B) {
	doc := recordDoc(45)
	fn := func(k string, v []byte) error { streamSink += len(k) + len(v); return nil }
	b.Run("stream", func(b *testing.B) {
		b.SetBytes(int64(len(doc)))
		b.ReportAllocs()
		r := NewReader(&chunkReader{})
		for i := 0; i < b.N; i++ {
			r.Reset(&chunkReader{data: doc, n: 32 << 10})
			if err := r.ObjectEach(fn); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("inmemory", func(b *testing.B) {
		b.SetBytes(int64(len(doc)))
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if err := ObjectEach(doc, fn); err != nil {
				b.Fatal(err)
			}
		}
	})
}

// BenchmarkStreamDescent measures stepping over the members before the wanted key.
func BenchmarkStreamDescent(b *testing.B) {
	doc := descentDoc(60)
	count := func(v []byte) error { streamSink += len(v); return nil }
	b.Run("get", func(b *testing.B) {
		b.SetBytes(int64(len(doc)))
		b.ReportAllocs()
		r := NewReader(&chunkReader{})
		for i := 0; i < b.N; i++ {
			r.Reset(&chunkReader{data: doc, n: 32 << 10})
			v, err := r.Get("want", "deep")
			if err != nil {
				b.Fatal(err)
			}
			streamSink += len(v)
		}
	})
	b.Run("arrayeach", func(b *testing.B) {
		b.SetBytes(int64(len(doc)))
		b.ReportAllocs()
		r := NewReader(&chunkReader{})
		for i := 0; i < b.N; i++ {
			r.Reset(&chunkReader{data: doc, n: 32 << 10})
			if err := r.ArrayEach(count, "want", "deep"); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("inmemory", func(b *testing.B) {
		b.SetBytes(int64(len(doc)))
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if err := ArrayEach(doc, count, "want", "deep"); err != nil {
				b.Fatal(err)
			}
		}
	})
}

// BenchmarkStreamLargeElements walks elements far larger than the buffer, which must be
// scanned once however many refills they take.
func BenchmarkStreamLargeElements(b *testing.B) {
	doc := largeElementDoc(8, 3000)
	b.Logf("element: %.0f KB, buffer: 64 KB", float64(len(doc))/8/1024)
	b.SetBytes(int64(len(doc)))
	b.ReportAllocs()
	b.ResetTimer()
	r := NewReader(&chunkReader{})
	for i := 0; i < b.N; i++ {
		r.Reset(&chunkReader{data: doc, n: 32 << 10})
		if err := r.ArrayEach(func(v []byte) error { streamSink += len(v); return nil }); err != nil {
			b.Fatal(err)
		}
	}
}
