# lightning main-module benchmarks

- generated 2027-01-01T13:41:53Z
- go version go1.26.12 linux/amd64
- cpu: AMD EPYC 7763 64-Core Processor (4 cores)

The Benchmark* functions in the lightning module itself (`pkg/json`, `pkg/unstable`, …), as opposed to the competitor-comparison suite in `bench/` (see `results_<arch>.md`). One table per benchmark; lower ns/op is better; throughput (MB/s) and allocations are reported by `-benchmem`.

## ArrayEachIndex

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 197.5 | — | 0 | 0 |

## EscapeString

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| short_clean | 32.2 | 496.12 MB/s | 16 | 1 |
| sentence_clean | 43.8 | 1004.25 MB/s | 48 | 1 |
| url_clean | 41.3 | 1259.04 MB/s | 64 | 1 |
| log_line_clean | 91.5 | 3671.34 MB/s | 352 | 1 |
| path_with_backslash | 113.4 | 326.16 MB/s | 48 | 1 |
| json_in_json | 157.9 | 266.01 MB/s | 64 | 1 |
| prose_with_quotes | 85.0 | 446.95 MB/s | 48 | 1 |
| control_bytes | 111.9 | 214.44 MB/s | 48 | 1 |
| mostly_clean_one_quote | 102.9 | 2963.52 MB/s | 320 | 1 |
| unicode_clean | 287.0 | 822.40 MB/s | 240 | 1 |
| unicode_with_quotes | 150.5 | 418.69 MB/s | 80 | 1 |
| invalid_utf8_one_byte | 123.9 | 2462.61 MB/s | 320 | 1 |
| invalid_utf8_dense | 650.7 | 184.43 MB/s | 448 | 2 |

## EscapeStringInto

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| short_clean | 11.2 | 1425.41 MB/s | 0 | 0 |
| sentence_clean | 20.9 | 2103.35 MB/s | 0 | 0 |
| url_clean | 20.2 | 2568.40 MB/s | 0 | 0 |
| log_line_clean | 28.5 | 11795.67 MB/s | 0 | 0 |
| path_with_backslash | 70.3 | 525.96 MB/s | 0 | 0 |
| json_in_json | 112.6 | 373.15 MB/s | 0 | 0 |
| prose_with_quotes | 44.9 | 845.56 MB/s | 0 | 0 |
| control_bytes | 67.8 | 354.15 MB/s | 0 | 0 |
| mostly_clean_one_quote | 33.7 | 9045.66 MB/s | 0 | 0 |
| unicode_clean | 233.3 | 1011.62 MB/s | 0 | 0 |
| unicode_with_quotes | 100.0 | 629.95 MB/s | 0 | 0 |
| invalid_utf8_one_byte | 52.9 | 5768.29 MB/s | 0 | 0 |
| invalid_utf8_dense | 530.3 | 226.31 MB/s | 0 | 0 |

## ValidEscapedStrings

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| clean/value | 42.8 | 21002.62 MB/s | 0 | 0 |
| clean/key | 47.8 | 18935.79 MB/s | 0 | 0 |
| single/value | 432.7 | 1187.78 MB/s | 0 | 0 |
| single/key | 437.9 | 1189.72 MB/s | 0 | 0 |
| unicode/value | 396.8 | 1940.71 MB/s | 0 | 0 |
| unicode/key | 402.4 | 1930.92 MB/s | 0 | 0 |
| surrogates/value | 396.7 | 1941.26 MB/s | 0 | 0 |
| surrogates/key | 401.0 | 1937.58 MB/s | 0 | 0 |
| mixed/value | 490.9 | 1503.44 MB/s | 0 | 0 |
| mixed/key | 488.2 | 1526.08 MB/s | 0 | 0 |
| sparse/value | 50.9 | 17734.63 MB/s | 0 | 0 |
| sparse/key | 57.0 | 15961.86 MB/s | 0 | 0 |

## DecodeAnyEscapedStrings

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| clean | 212.9 | 4218.30 MB/s | 912 | 2 |
| single | 914.0 | 562.37 MB/s | 357 | 1 |
| unicode | 1051.0 | 732.41 MB/s | 1040 | 2 |
| surrogates | 962.0 | 800.44 MB/s | 528 | 1 |
| mixed | 1076.0 | 686.09 MB/s | 1040 | 2 |
| sparse | 285.4 | 3164.32 MB/s | 1040 | 2 |

## GetManyPretty

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 1970.0 | 5095.87 MB/s | 0 | 0 |

## GetPretty

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 1991.0 | 5043.39 MB/s | 0 | 0 |

## ObjectEachPretty

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 1927.0 | 5210.28 MB/s | 0 | 0 |

## StripDefaultsPretty

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 11952.0 | 840.12 MB/s | 0 | 0 |

## GetManyWithSkip

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 654.3 | 2767.78 MB/s | 0 | 0 |

## GetPathsWithSkip

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 1285.0 | 1409.42 MB/s | 0 | 0 |

## UnescapeString

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| short_clean | 3.7 | 4269.45 MB/s | 0 | 0 |
| sentence_clean | 5.6 | 7794.29 MB/s | 0 | 0 |
| url_clean | 5.6 | 9230.34 MB/s | 0 | 0 |
| log_line_clean | 9.2 | 36680.80 MB/s | 0 | 0 |
| path_escaped | 79.0 | 544.46 MB/s | 48 | 1 |
| json_in_json | 114.6 | 471.14 MB/s | 64 | 1 |
| prose_with_quotes | 61.8 | 663.11 MB/s | 48 | 1 |
| unicode_heavy | 4.4 | 6868.22 MB/s | 0 | 0 |
| unicode_escaped_dense | 339.7 | 565.15 MB/s | 192 | 1 |
| mostly_clean_one_escape | 86.0 | 3556.04 MB/s | 320 | 1 |

## UnescapeStringInto

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| short_clean | 4.1 | 3932.61 MB/s | 0 | 0 |
| sentence_clean | 6.2 | 7041.29 MB/s | 0 | 0 |
| url_clean | 6.3 | 8311.57 MB/s | 0 | 0 |
| log_line_clean | 9.4 | 35854.69 MB/s | 0 | 0 |
| path_escaped | 55.8 | 770.50 MB/s | 0 | 0 |
| json_in_json | 83.5 | 646.62 MB/s | 0 | 0 |
| prose_with_quotes | 40.6 | 1010.47 MB/s | 0 | 0 |
| unicode_heavy | 4.7 | 6409.77 MB/s | 0 | 0 |
| unicode_escaped_dense | 296.4 | 647.77 MB/s | 0 | 0 |
| mostly_clean_one_escape | 24.4 | 12552.16 MB/s | 0 | 0 |

## ParseIntShapes

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| 1digit | 4.4 | — | 0 | 0 |
| 3digit | 5.0 | — | 0 | 0 |
| 5digit | 5.0 | — | 0 | 0 |
| 10digit | 6.7 | — | 0 | 0 |
| 13digit | 6.7 | — | 0 | 0 |
| 16digit | 6.7 | — | 0 | 0 |
| 19digit | 8.3 | — | 0 | 0 |
| neg10digit | 6.6 | — | 0 | 0 |
| 20digit_overflow | 8.1 | — | 0 | 0 |
| notanint | 4.4 | — | 0 | 0 |

## ParseUintShapes

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| 3digit | 4.7 | — | 0 | 0 |
| 10digit | 5.9 | — | 0 | 0 |
| 13digit | 5.9 | — | 0 | 0 |
| 20digit | 7.8 | — | 0 | 0 |

## StringShapes

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| empty | 2.8 | — | 0 | 0 |
| short | 4.1 | — | 0 | 0 |
| medium | 5.0 | — | 0 | 0 |
| long | 8.1 | — | 0 | 0 |
| escaped | 36.5 | — | 8 | 1 |
| notastring | 2.5 | — | 0 | 0 |

## BoolShapes

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| true | 0.8 | — | 0 | 0 |
| false | 1.1 | — | 0 | 0 |
| null | 1.2 | — | 0 | 0 |

## KindOfShapes

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| string | 2.8 | — | 0 | 0 |
| number | 2.8 | — | 0 | 0 |
| object | 2.8 | — | 0 | 0 |
| array | 2.8 | — | 0 | 0 |
| null | 3.1 | — | 0 | 0 |
| true | 3.7 | — | 0 | 0 |
| invalid | 2.8 | — | 0 | 0 |
| ws_number | 3.8 | — | 0 | 0 |

## UnescapeCopyShapes

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| short | 17.1 | — | 8 | 1 |
| medium | 26.2 | — | 32 | 1 |
| long | 39.3 | — | 128 | 1 |
| escaped | 36.1 | — | 8 | 1 |
| long_late_escape | 55.7 | — | 144 | 1 |

## ArrayEachIndexVsEach

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| each | 1701.0 | 1293.67 MB/s | 0 | 0 |
| index | 1697.0 | 1297.03 MB/s | 0 | 0 |

## ArrayEachIndexShapes

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| scalars | 1702.0 | 1292.88 MB/s | 0 | 0 |
| strings | 922.5 | 2494.35 MB/s | 0 | 0 |
| records | 659.0 | 4201.56 MB/s | 0 | 0 |

## ErrStop

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 17.8 | — | 0 | 0 |

## ParseInt

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 8.4 | — | 0 | 0 |

## DecodeAnyArrays

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| numbers/0 | 8.1 | 246.58 MB/s | 0 | 0 |
| numbers/1 | 112.6 | 79.90 MB/s | 48 | 2 |
| numbers/4 | 199.7 | 165.29 MB/s | 120 | 2 |
| numbers/16 | 360.9 | 357.47 MB/s | 408 | 2 |
| numbers/17 | 385.6 | 355.31 MB/s | 482 | 2 |
| numbers/256 | 3235.0 | 633.31 MB/s | 6937 | 6 |
| numbers/4096 | 51574.0 | 635.37 MB/s | 98347 | 66 |
| strings/0 | 8.1 | 245.63 MB/s | 0 | 0 |
| strings/1 | 111.4 | 161.53 MB/s | 70 | 2 |
| strings/4 | 189.0 | 364.99 MB/s | 208 | 2 |
| strings/16 | 507.8 | 537.62 MB/s | 760 | 2 |
| strings/17 | 549.5 | 527.76 MB/s | 822 | 2 |
| strings/256 | 6534.0 | 666.18 MB/s | 12577 | 11 |
| strings/4096 | 110261.0 | 631.53 MB/s | 188689 | 158 |
| records/0 | 8.1 | 246.55 MB/s | 0 | 0 |
| records/1 | 432.8 | 99.35 MB/s | 482 | 5 |
| records/4 | 1399.0 | 120.81 MB/s | 1856 | 14 |
| records/16 | 5172.0 | 130.12 MB/s | 7353 | 51 |
| records/17 | 5508.0 | 129.82 MB/s | 7827 | 54 |
| records/256 | 80801.0 | 133.08 MB/s | 118060 | 790 |
| records/4096 | 1807407.0 | 95.18 MB/s | 1876610 | 12615 |

## ValidShapes

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| scalar | 32.6 | 214.82 MB/s | 0 | 0 |
| empty_object | 24.9 | 80.17 MB/s | 0 | 0 |
| record | 769.9 | 2352.24 MB/s | 0 | 0 |
| pretty_record | 857.7 | 2399.44 MB/s | 0 | 0 |
| records | 2063.0 | 1342.24 MB/s | 0 | 0 |
| strings | 721.1 | 3191.03 MB/s | 0 | 0 |
| numbers | 658.7 | 3341.64 MB/s | 0 | 0 |
| escapes | 2279.0 | 1492.39 MB/s | 0 | 0 |
| deep | 924.6 | 277.94 MB/s | 0 | 0 |

## String

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 4.8 | — | 0 | 0 |

## Set

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| append | 76.3 | — | 0 | 0 |
| append_empty | 21.8 | — | 0 | 0 |
| replace | 50.7 | — | 0 | 0 |
| create_nested | 50.7 | — | 0 | 0 |
| overwrite_nonobject | 56.0 | — | 0 | 0 |

## SetMany

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 136.9 | — | 0 | 0 |

## SetPaths

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 309.5 | — | 0 | 0 |

## SetManyEarlyExit

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 102.4 | — | 0 | 0 |

## SetPathsEarlyExit

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 137.5 | — | 0 | 0 |

## StreamMatrix

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| readall+walk | 369672.0 | 2992.55 MB/s | 2293536 | 25 |
| stream | 134364.0 | 8233.31 MB/s | 67136 | 5 |
| stream_reused | 123770.0 | 8938.01 MB/s | 34 | 1 |
| stream_points | 1136863.0 | 973.08 MB/s | 67136 | 5 |

## StreamShapes

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| scalars/inmemory | 16232.0 | 1355.42 MB/s | 0 | 0 |
| scalars/stream | 28130.0 | 782.11 MB/s | 67120 | 4 |
| scalars/stream_reused | 18569.0 | 1184.83 MB/s | 32 | 1 |
| strings/inmemory | 8795.0 | 2615.18 MB/s | 0 | 0 |
| strings/stream | 18113.0 | 1269.86 MB/s | 67120 | 4 |
| strings/stream_reused | 9601.0 | 2395.64 MB/s | 32 | 1 |
| records/inmemory | 6711.0 | 4201.95 MB/s | 0 | 0 |
| records/stream | 18777.0 | 1501.74 MB/s | 67120 | 4 |
| records/stream_reused | 7661.0 | 3680.63 MB/s | 32 | 1 |

## StreamSkipToKey

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 95663.0 | 9187.76 MB/s | 67136 | 5 |

## StreamObjectEach

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| stream | 797.5 | 1637.65 MB/s | 32 | 1 |
| inmemory | 663.5 | 1968.44 MB/s | 0 | 0 |

## StreamDescent

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| get | 1433.0 | 2517.41 MB/s | 32 | 1 |
| arrayeach | 1448.0 | 2490.55 MB/s | 32 | 1 |
| inmemory | 1325.0 | 2721.58 MB/s | 0 | 0 |

## StreamLargeElements

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 195570.0 | 6091.25 MB/s | 56 | 1 |

## StripDefaults

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 2232.0 | 1239.31 MB/s | 0 | 0 |

## StripDefaultsCompact

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 2151.0 | 1285.84 MB/s | 0 | 0 |

## UnescapeStringCopy

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 24.5 | — | 32 | 1 |

## Valid

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 171.1 | 1087.10 MB/s | 0 | 0 |

## ArrayEachStrings

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 926.7 | 2483.11 MB/s | 0 | 0 |

## ObjectEachRecord

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 706.9 | 2562.00 MB/s | 0 | 0 |

## ObjectEachRecordCompact

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 684.1 | 2647.09 MB/s | 0 | 0 |

## ObjectEachNested

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 686.3 | 2638.80 MB/s | 0 | 0 |

## ArrayEachRecords

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 655.1 | 4226.94 MB/s | 0 | 0 |

## ArrayEachScalars

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 1701.0 | 1294.21 MB/s | 0 | 0 |

## ArrayEachSeries

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 2926.0 | 452.86 MB/s | 0 | 0 |

## DecodeSmallSlices

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| plain | 106.6 | — | 24 | 1 |
| arena | 104.8 | — | 24 | 0 |

## ReadIntShapes

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| d01 | 1078.0 | — | 0 | 0 |
| d03 | 1321.0 | — | 0 | 0 |
| d06 | 1698.0 | — | 0 | 0 |
| d09 | 1383.0 | — | 0 | 0 |
| d10 | 1515.0 | — | 0 | 0 |
| d13 | 1773.0 | — | 0 | 0 |
| d18 | 2400.0 | — | 0 | 0 |

## EscapeScratch

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| carve | 25.3 | — | 64 | 0 |
| make | 25.8 | — | 64 | 1 |

## FloatRunShapes

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| short | 23890.0 | 2682.96 MB/s | 0 | 0 |
| short_space | 26042.0 | 2768.40 MB/s | 0 | 0 |
| digits6 | 21237.0 | 1699.73 MB/s | 0 | 0 |
| long17 | 45850.0 | 1746.94 MB/s | 0 | 0 |
| long16 | 32772.0 | 2199.96 MB/s | 0 | 0 |

## DecodeFloat64Array

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| short3/scalar | 57.0 | — | 0 | 0 |
| short3/kernel | 26.3 | — | 0 | 0 |
| coord2/scalar | 53.1 | — | 0 | 0 |
| coord2/kernel | 29.4 | — | 0 | 0 |
| pretty3/scalar | 68.0 | — | 0 | 0 |
| pretty3/kernel | 26.9 | — | 0 | 0 |

## DecodeIntSliceRun

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| scalar/sep"," | 38646.0 | 508.00 MB/s | 0 | 0 |
| kernel/sep"," | 9631.0 | 2038.33 MB/s | 0 | 0 |
| scalar/sep",_" | 38544.0 | 613.09 MB/s | 0 | 0 |
| kernel/sep",_" | 9967.0 | 2371.04 MB/s | 0 | 0 |
| kernel-only | 9583.0 | 2048.63 MB/s | 0 | 0 |

## ParseIntRunShapes

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| "1," | 8049.0 | 1003.87 MB/s | 0 | 0 |
| "12," | 8321.0 | 1451.79 MB/s | 0 | 0 |
| "123," | 8658.0 | 1857.29 MB/s | 0 | 0 |
| "1234," | 9015.0 | 2227.44 MB/s | 0 | 0 |
| "123456," | 9629.0 | 2916.06 MB/s | 0 | 0 |
| "1234567," | 10556.0 | 3039.09 MB/s | 0 | 0 |
| "1234,_" | 9352.0 | 2574.87 MB/s | 0 | 0 |

## DecodeIntSliceShort

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| 2/scalar | 47.0 | — | 16 | 1 |
| 2/kernel | 42.2 | — | 16 | 1 |
| 3/scalar | 57.2 | — | 24 | 1 |
| 3/kernel | 46.5 | — | 24 | 1 |
| 4/scalar | 67.1 | — | 32 | 1 |
| 4/kernel | 49.4 | — | 32 | 1 |
| 6/scalar | 85.8 | — | 48 | 1 |
| 6/kernel | 55.7 | — | 48 | 1 |
| 8/scalar | 104.2 | — | 64 | 1 |
| 8/kernel | 61.3 | — | 64 | 1 |
| 12/scalar | 141.7 | — | 96 | 1 |
| 12/kernel | 73.9 | — | 96 | 1 |

## ParseIntUnstable

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| d01 | 4.7 | — | 0 | 0 |
| d03 | 5.9 | — | 0 | 0 |
| d05 | 4.7 | — | 0 | 0 |
| d08 | 4.7 | — | 0 | 0 |
| d10 | 6.5 | — | 0 | 0 |
| d13 | 6.4 | — | 0 | 0 |
| d16 | 6.5 | — | 0 | 0 |
| d19 | 8.5 | — | 0 | 0 |
| d20 | 8.4 | — | 0 | 0 |

## Float64Points

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| canada/ring6 | 166.6 | — | — | — |
| canada/ring1000 | 25941.0 | — | — | — |
| geometry/ring6 | 147.0 | — | — | — |
| geometry/ring1000 | 21139.0 | — | — | — |
| citylots/ring6 | 178.1 | — | — | — |
| citylots/ring1000 | 30985.0 | — | — | — |

## ValueScanner

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| records/whole | 11750.0 | 783.77 MB/s | 0 | 0 |
| records/4k | 11737.0 | 784.59 MB/s | 0 | 0 |
| strings/whole | 4876.0 | 2298.07 MB/s | 0 | 0 |
| strings/4k | 4962.0 | 2257.99 MB/s | 0 | 0 |
| numbers/whole | 166.8 | 50392.19 MB/s | 0 | 0 |
| numbers/4k | 185.4 | 45323.00 MB/s | 0 | 0 |

## ScanFloatShapes

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| slow | 542.7 | — | 0 | 0 |
| canada | 424.8 | — | 0 | 0 |
| mesh | 374.9 | — | 0 | 0 |
| array | 293.3 | — | 0 | 0 |

## ScanFloatSlowShapes

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| slow | 433.9 | — | 0 | 0 |
| canada | 491.8 | — | 0 | 0 |
| mesh | 328.7 | — | 0 | 0 |
| array | 298.1 | — | 0 | 0 |

## SkipBlocksVariant

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| stringObj/goloop | 3666.0 | 6546.27 MB/s | 0 | 0 |
| numberObj/goloop | 1296.0 | 7866.02 MB/s | 0 | 0 |
| nestedMixed/goloop | 2122.0 | 5091.15 MB/s | 0 | 0 |
| stringObj/avx2 | 1940.0 | 12371.28 MB/s | 0 | 0 |
| numberObj/avx2 | 715.2 | 14258.31 MB/s | 0 | 0 |
| nestedMixed/avx2 | 1231.0 | 8774.94 MB/s | 0 | 0 |

## SkipContainer

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| stringObj/current | 10032.0 | 2392.20 MB/s | 0 | 0 |
| stringObj/dispatch | 1910.0 | 12566.75 MB/s | 0 | 0 |
| numberObj/current | 3850.0 | 2648.58 MB/s | 0 | 0 |
| numberObj/dispatch | 716.4 | 14235.02 MB/s | 0 | 0 |
| numberArr/current | 124.8 | 52908.05 MB/s | 0 | 0 |
| numberArr/dispatch | 134.0 | 49270.24 MB/s | 0 | 0 |
| nestedMixed/current | 15873.0 | 680.48 MB/s | 0 | 0 |
| nestedMixed/dispatch | 1234.0 | 8749.52 MB/s | 0 | 0 |

## SkipSmall

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| pair | 16.3 | 1103.84 MB/s | 0 | 0 |
| record | 10.1 | 5330.95 MB/s | 0 | 0 |
| tiny | 10.2 | 687.91 MB/s | 0 | 0 |
| twoBlock | 13.7 | 6415.40 MB/s | 0 | 0 |

## SkipSmallAtEnd

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| pair | 16.9 | 1064.12 MB/s | 0 | 0 |
| record | 11.0 | 4902.26 MB/s | 0 | 0 |
| tiny | 11.1 | 629.88 MB/s | 0 | 0 |
| twoBlock | 15.3 | 5740.51 MB/s | 0 | 0 |

## SkipSmallScalar

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| pair | 18.8 | 959.91 MB/s | 0 | 0 |
| record | 44.4 | 1215.63 MB/s | 0 | 0 |
| tiny | 16.6 | 421.16 MB/s | 0 | 0 |
| twoBlock | 25.8 | 3417.41 MB/s | 0 | 0 |

## IndexStructural

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| 8 | 8.4 | 947.80 MB/s | 0 | 0 |
| 24 | 15.0 | 1601.93 MB/s | 0 | 0 |
| 40 | 8.4 | 4738.27 MB/s | 0 | 0 |
| 72 | 9.1 | 7950.11 MB/s | 0 | 0 |
| 136 | 9.7 | 14018.20 MB/s | 0 | 0 |
| 520 | 15.6 | 33252.56 MB/s | 0 | 0 |
| 4104 | 82.5 | 49744.33 MB/s | 0 | 0 |
| 20000 | 352.1 | 56796.76 MB/s | 0 | 0 |

## ValidNumbers

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| flat | 15538.0 | 4118.87 MB/s | 0 | 0 |
| canada | 12649.0 | 3249.31 MB/s | 0 | 0 |
| geometry | 12626.0 | 3099.59 MB/s | 0 | 0 |
| objects | 28094.0 | 729.41 MB/s | 0 | 0 |
