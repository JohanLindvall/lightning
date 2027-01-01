// Command cpuname prints the detected CPU brand string (e.g. "Apple M2"), or an empty
// line if there is none. The bench scripts use it because Go's benchmark `cpu:` header is
// only "unknown" on arm64.
package main

import (
	"fmt"

	"github.com/klauspost/cpuid/v2"
)

func main() {
	fmt.Println(cpuid.CPU.BrandName)
}
