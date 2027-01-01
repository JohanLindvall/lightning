# lightning main-module benchmarks

- generated 2027-01-01T13:41:56Z
- go version go1.26.12 linux/arm64
- cpu: unknown (4 cores)

The Benchmark* functions in the lightning module itself (`pkg/json`, `pkg/unstable`, …), as opposed to the competitor-comparison suite in `bench/` (see `results_<arch>.md`). One table per benchmark; lower ns/op is better; throughput (MB/s) and allocations are reported by `-benchmem`.

## ArrayEachIndex

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 129.2 | — | 0 | 0 |

## EscapeString

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| short_clean | 23.8 | 673.49 MB/s | 16 | 1 |
| sentence_clean | 34.5 | 1275.20 MB/s | 48 | 1 |
| url_clean | 37.9 | 1372.54 MB/s | 64 | 1 |
| log_line_clean | 93.0 | 3611.67 MB/s | 352 | 1 |
| path_with_backslash | 83.4 | 443.81 MB/s | 48 | 1 |
| json_in_json | 118.8 | 353.60 MB/s | 64 | 1 |
| prose_with_quotes | 61.9 | 613.62 MB/s | 48 | 1 |
| control_bytes | 77.4 | 310.07 MB/s | 48 | 1 |
| mostly_clean_one_quote | 98.4 | 3099.52 MB/s | 320 | 1 |
| unicode_clean | 200.9 | 1174.87 MB/s | 240 | 1 |
| unicode_with_quotes | 107.9 | 583.73 MB/s | 80 | 1 |
| invalid_utf8_one_byte | 103.5 | 2947.11 MB/s | 320 | 1 |
| invalid_utf8_dense | 444.8 | 269.76 MB/s | 448 | 2 |

## EscapeStringInto

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| short_clean | 5.6 | 2875.49 MB/s | 0 | 0 |
| sentence_clean | 10.9 | 4048.69 MB/s | 0 | 0 |
| url_clean | 7.6 | 6802.51 MB/s | 0 | 0 |
| log_line_clean | 29.5 | 11399.98 MB/s | 0 | 0 |
| path_with_backslash | 48.8 | 758.44 MB/s | 0 | 0 |
| json_in_json | 80.3 | 522.83 MB/s | 0 | 0 |
| prose_with_quotes | 27.8 | 1366.97 MB/s | 0 | 0 |
| control_bytes | 41.7 | 576.07 MB/s | 0 | 0 |
| mostly_clean_one_quote | 30.9 | 9858.25 MB/s | 0 | 0 |
| unicode_clean | 165.6 | 1425.04 MB/s | 0 | 0 |
| unicode_with_quotes | 71.1 | 885.57 MB/s | 0 | 0 |
| invalid_utf8_one_byte | 41.8 | 7291.74 MB/s | 0 | 0 |
| invalid_utf8_dense | 359.5 | 333.82 MB/s | 0 | 0 |

## ValidEscapedStrings

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| clean/value | 41.1 | 21833.77 MB/s | 0 | 0 |
| clean/key | 46.9 | 19306.28 MB/s | 0 | 0 |
| single/value | 317.4 | 1619.26 MB/s | 0 | 0 |
| single/key | 326.8 | 1594.46 MB/s | 0 | 0 |
| unicode/value | 269.5 | 2856.74 MB/s | 0 | 0 |
| unicode/key | 272.0 | 2856.59 MB/s | 0 | 0 |
| surrogates/value | 269.0 | 2862.38 MB/s | 0 | 0 |
| surrogates/key | 273.0 | 2846.44 MB/s | 0 | 0 |
| mixed/value | 578.7 | 1275.27 MB/s | 0 | 0 |
| mixed/key | 582.3 | 1279.32 MB/s | 0 | 0 |
| sparse/value | 48.1 | 18780.21 MB/s | 0 | 0 |
| sparse/key | 51.9 | 17524.30 MB/s | 0 | 0 |

## DecodeAnyEscapedStrings

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| clean | 235.5 | 3812.86 MB/s | 912 | 2 |
| single | 757.7 | 678.37 MB/s | 357 | 1 |
| unicode | 739.2 | 1041.68 MB/s | 1040 | 2 |
| surrogates | 656.8 | 1172.40 MB/s | 528 | 1 |
| mixed | 1053.0 | 701.18 MB/s | 1040 | 2 |
| sparse | 321.3 | 2810.10 MB/s | 1040 | 2 |

## GetManyPretty

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 2879.0 | 3487.50 MB/s | 0 | 0 |

## GetPretty

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 2874.0 | 3493.72 MB/s | 0 | 0 |

## ObjectEachPretty

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 2847.0 | 3526.38 MB/s | 0 | 0 |

## StripDefaultsPretty

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 8692.0 | 1155.17 MB/s | 0 | 0 |

## GetManyWithSkip

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 705.1 | 2568.44 MB/s | 0 | 0 |

## GetPathsWithSkip

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 887.3 | 2040.98 MB/s | 0 | 0 |

## UnescapeString

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| short_clean | 2.2 | 7280.17 MB/s | 0 | 0 |
| sentence_clean | 3.5 | 12748.00 MB/s | 0 | 0 |
| url_clean | 3.5 | 15062.83 MB/s | 0 | 0 |
| log_line_clean | 9.4 | 35589.23 MB/s | 0 | 0 |
| path_escaped | 67.5 | 637.28 MB/s | 48 | 1 |
| json_in_json | 99.0 | 545.26 MB/s | 64 | 1 |
| prose_with_quotes | 54.9 | 747.21 MB/s | 48 | 1 |
| unicode_heavy | 2.8 | 10630.28 MB/s | 0 | 0 |
| unicode_escaped_dense | 226.5 | 847.73 MB/s | 192 | 1 |
| mostly_clean_one_escape | 96.6 | 3167.44 MB/s | 320 | 1 |

## UnescapeStringInto

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| short_clean | 2.5 | 6383.23 MB/s | 0 | 0 |
| sentence_clean | 3.8 | 11709.75 MB/s | 0 | 0 |
| url_clean | 3.8 | 13809.07 MB/s | 0 | 0 |
| log_line_clean | 9.5 | 35426.66 MB/s | 0 | 0 |
| path_escaped | 39.7 | 1083.79 MB/s | 0 | 0 |
| json_in_json | 65.0 | 830.26 MB/s | 0 | 0 |
| prose_with_quotes | 28.4 | 1443.68 MB/s | 0 | 0 |
| unicode_heavy | 3.1 | 9567.43 MB/s | 0 | 0 |
| unicode_escaped_dense | 167.0 | 1149.71 MB/s | 0 | 0 |
| mostly_clean_one_escape | 17.9 | 17068.58 MB/s | 0 | 0 |

## ParseIntShapes

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| 1digit | 2.5 | — | 0 | 0 |
| 3digit | 3.4 | — | 0 | 0 |
| 5digit | 3.1 | — | 0 | 0 |
| 10digit | 3.5 | — | 0 | 0 |
| 13digit | 3.5 | — | 0 | 0 |
| 16digit | 3.5 | — | 0 | 0 |
| 19digit | 4.7 | — | 0 | 0 |
| neg10digit | 3.4 | — | 0 | 0 |
| 20digit_overflow | 5.0 | — | 0 | 0 |
| notanint | 2.5 | — | 0 | 0 |

## ParseUintShapes

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| 3digit | 2.8 | — | 0 | 0 |
| 10digit | 3.1 | — | 0 | 0 |
| 13digit | 3.1 | — | 0 | 0 |
| 20digit | 4.6 | — | 0 | 0 |

## StringShapes

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| empty | 1.9 | — | 0 | 0 |
| short | 2.5 | — | 0 | 0 |
| medium | 3.1 | — | 0 | 0 |
| long | 6.2 | — | 0 | 0 |
| escaped | 25.8 | — | 8 | 1 |
| notastring | 1.9 | — | 0 | 0 |

## BoolShapes

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| true | 0.6 | — | 0 | 0 |
| false | 0.8 | — | 0 | 0 |
| null | 0.8 | — | 0 | 0 |

## KindOfShapes

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| string | 1.9 | — | 0 | 0 |
| number | 1.9 | — | 0 | 0 |
| object | 1.9 | — | 0 | 0 |
| array | 1.9 | — | 0 | 0 |
| null | 2.5 | — | 0 | 0 |
| true | 2.5 | — | 0 | 0 |
| invalid | 1.9 | — | 0 | 0 |
| ws_number | 2.8 | — | 0 | 0 |

## UnescapeCopyShapes

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| short | 14.2 | — | 8 | 1 |
| medium | 24.8 | — | 32 | 1 |
| long | 43.9 | — | 128 | 1 |
| escaped | 25.5 | — | 8 | 1 |
| long_late_escape | 69.1 | — | 144 | 1 |

## ArrayEachIndexVsEach

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| each | 1327.0 | 1658.13 MB/s | 0 | 0 |
| index | 1452.0 | 1515.48 MB/s | 0 | 0 |

## ArrayEachIndexShapes

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| scalars | 1452.0 | 1515.46 MB/s | 0 | 0 |
| strings | 1063.0 | 2164.43 MB/s | 0 | 0 |
| records | 1034.0 | 2678.98 MB/s | 0 | 0 |

## ErrStop

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 11.6 | — | 0 | 0 |

## ParseInt

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 3.8 | — | 0 | 0 |

## DecodeAnyArrays

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| numbers/0 | 6.5 | 309.34 MB/s | 0 | 0 |
| numbers/1 | 82.4 | 109.28 MB/s | 48 | 2 |
| numbers/4 | 156.2 | 211.30 MB/s | 120 | 2 |
| numbers/16 | 292.1 | 441.63 MB/s | 408 | 2 |
| numbers/17 | 336.5 | 407.16 MB/s | 482 | 2 |
| numbers/256 | 2150.0 | 952.84 MB/s | 6937 | 6 |
| numbers/4096 | 30750.0 | 1065.65 MB/s | 98344 | 66 |
| strings/0 | 6.5 | 307.80 MB/s | 0 | 0 |
| strings/1 | 89.4 | 201.43 MB/s | 70 | 2 |
| strings/4 | 172.2 | 400.80 MB/s | 208 | 2 |
| strings/16 | 429.2 | 636.13 MB/s | 760 | 2 |
| strings/17 | 473.2 | 612.79 MB/s | 822 | 2 |
| strings/256 | 5139.0 | 847.03 MB/s | 12577 | 11 |
| strings/4096 | 82747.0 | 841.52 MB/s | 188610 | 158 |
| records/0 | 6.5 | 307.18 MB/s | 0 | 0 |
| records/1 | 390.3 | 110.18 MB/s | 482 | 5 |
| records/4 | 1317.0 | 128.31 MB/s | 1856 | 14 |
| records/16 | 5013.0 | 134.26 MB/s | 7353 | 51 |
| records/17 | 5280.0 | 135.41 MB/s | 7827 | 54 |
| records/256 | 78474.0 | 137.03 MB/s | 118060 | 790 |
| records/4096 | 1613673.0 | 106.61 MB/s | 1876606 | 12615 |

## ValidShapes

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| scalar | 31.2 | 223.98 MB/s | 0 | 0 |
| empty_object | 23.6 | 84.80 MB/s | 0 | 0 |
| record | 902.2 | 2007.26 MB/s | 0 | 0 |
| pretty_record | 985.5 | 2088.27 MB/s | 0 | 0 |
| records | 2079.0 | 1332.03 MB/s | 0 | 0 |
| strings | 916.5 | 2510.67 MB/s | 0 | 0 |
| numbers | 442.1 | 4978.27 MB/s | 0 | 0 |
| escapes | 2300.0 | 1478.89 MB/s | 0 | 0 |
| deep | 517.9 | 496.24 MB/s | 0 | 0 |

## String

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 3.1 | — | 0 | 0 |

## Set

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| append | 57.8 | — | 0 | 0 |
| append_empty | 15.4 | — | 0 | 0 |
| replace | 42.1 | — | 0 | 0 |
| create_nested | 39.0 | — | 0 | 0 |
| overwrite_nonobject | 44.6 | — | 0 | 0 |

## SetMany

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 95.6 | — | 0 | 0 |

## SetPaths

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 234.2 | — | 0 | 0 |

## SetManyEarlyExit

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 79.4 | — | 0 | 0 |

## SetPathsEarlyExit

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 98.6 | — | 0 | 0 |

## StreamMatrix

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| readall+walk | 370999.0 | 2981.85 MB/s | 2293537 | 25 |
| stream | 184635.0 | 5991.63 MB/s | 67136 | 5 |
| stream_reused | 177871.0 | 6219.48 MB/s | 35 | 1 |
| stream_points | 1233115.0 | 897.13 MB/s | 67136 | 5 |

## StreamShapes

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| scalars/inmemory | 13417.0 | 1639.78 MB/s | 0 | 0 |
| scalars/stream | 20533.0 | 1071.51 MB/s | 67120 | 4 |
| scalars/stream_reused | 14990.0 | 1467.72 MB/s | 32 | 1 |
| strings/inmemory | 10653.0 | 2159.14 MB/s | 0 | 0 |
| strings/stream | 17414.0 | 1320.81 MB/s | 67120 | 4 |
| strings/stream_reused | 12185.0 | 1887.68 MB/s | 32 | 1 |
| records/inmemory | 10396.0 | 2712.49 MB/s | 0 | 0 |
| records/stream | 16519.0 | 1706.95 MB/s | 67120 | 4 |
| records/stream_reused | 11342.0 | 2486.10 MB/s | 32 | 1 |

## StreamSkipToKey

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 127861.0 | 6874.04 MB/s | 67136 | 5 |

## StreamObjectEach

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| stream | 1054.0 | 1238.86 MB/s | 32 | 1 |
| inmemory | 861.8 | 1515.39 MB/s | 0 | 0 |

## StreamDescent

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| get | 2236.0 | 1612.88 MB/s | 32 | 1 |
| arrayeach | 2244.0 | 1607.38 MB/s | 32 | 1 |
| inmemory | 1701.0 | 2120.33 MB/s | 0 | 0 |

## StreamLargeElements

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 235672.0 | 5054.76 MB/s | 62 | 1 |

## StripDefaults

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 1631.0 | 1696.36 MB/s | 0 | 0 |

## StripDefaultsCompact

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 1603.0 | 1725.61 MB/s | 0 | 0 |

## UnescapeStringCopy

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 24.0 | — | 32 | 1 |

## Valid

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 190.2 | 978.04 MB/s | 0 | 0 |

## ArrayEachStrings

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 1062.0 | 2166.45 MB/s | 0 | 0 |

## ObjectEachRecord

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 838.8 | 2158.99 MB/s | 0 | 0 |

## ObjectEachRecordCompact

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 820.6 | 2206.91 MB/s | 0 | 0 |

## ObjectEachNested

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 823.6 | 2198.89 MB/s | 0 | 0 |

## ArrayEachRecords

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 1033.0 | 2681.81 MB/s | 0 | 0 |

## ArrayEachScalars

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 1329.0 | 1656.53 MB/s | 0 | 0 |

## ArrayEachSeries

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 2070.0 | 640.21 MB/s | 0 | 0 |

## DecodeSmallSlices

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| plain | 75.4 | — | 24 | 1 |
| arena | 65.8 | — | 24 | 0 |

## ReadIntShapes

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| d01 | 1570.0 | — | 0 | 0 |
| d03 | 1577.0 | — | 0 | 0 |
| d06 | 1579.0 | — | 0 | 0 |
| d09 | 1706.0 | — | 0 | 0 |
| d10 | 1718.0 | — | 0 | 0 |
| d13 | 1714.0 | — | 0 | 0 |
| d18 | 1896.0 | — | 0 | 0 |

## EscapeScratch

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| carve | 18.7 | — | 64 | 0 |
| make | 39.0 | — | 64 | 1 |

## FloatRunShapes

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| short | 14912.0 | 4298.34 MB/s | 0 | 0 |
| short_space | 24767.0 | 2910.98 MB/s | 0 | 0 |
| digits6 | 12422.0 | 2905.82 MB/s | 0 | 0 |
| long17 | 27653.0 | 2896.52 MB/s | 0 | 0 |
| long16 | 19217.0 | 3751.67 MB/s | 0 | 0 |

## DecodeFloat64Array

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| short3/scalar | 38.1 | — | 0 | 0 |
| short3/kernel | 22.6 | — | 0 | 0 |
| coord2/scalar | 35.5 | — | 0 | 0 |
| coord2/kernel | 22.0 | — | 0 | 0 |
| pretty3/scalar | 44.0 | — | 0 | 0 |
| pretty3/kernel | 26.4 | — | 0 | 0 |

## DecodeIntSliceRun

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| scalar/sep"," | 23003.0 | 853.45 MB/s | 0 | 0 |
| kernel/sep"," | 6932.0 | 2832.22 MB/s | 0 | 0 |
| scalar/sep",_" | 22114.0 | 1068.58 MB/s | 0 | 0 |
| kernel/sep",_" | 10267.0 | 2301.62 MB/s | 0 | 0 |
| kernel-only | 6930.0 | 2832.71 MB/s | 0 | 0 |

## ParseIntRunShapes

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| "1," | 5684.0 | 1421.49 MB/s | 0 | 0 |
| "12," | 6095.0 | 1981.93 MB/s | 0 | 0 |
| "123," | 6530.0 | 2462.61 MB/s | 0 | 0 |
| "1234," | 6990.0 | 2872.66 MB/s | 0 | 0 |
| "123456," | 7867.0 | 3569.51 MB/s | 0 | 0 |
| "1234567," | 8322.0 | 3855.06 MB/s | 0 | 0 |
| "1234,_" | 10201.0 | 2360.46 MB/s | 0 | 0 |

## DecodeIntSliceShort

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| 2/scalar | 45.9 | — | 16 | 1 |
| 2/kernel | 46.4 | — | 16 | 1 |
| 3/scalar | 57.4 | — | 24 | 1 |
| 3/kernel | 57.8 | — | 24 | 1 |
| 4/scalar | 66.4 | — | 32 | 1 |
| 4/kernel | 58.5 | — | 32 | 1 |
| 6/scalar | 83.3 | — | 48 | 1 |
| 6/kernel | 65.5 | — | 48 | 1 |
| 8/scalar | 101.2 | — | 64 | 1 |
| 8/kernel | 71.9 | — | 64 | 1 |
| 12/scalar | 128.2 | — | 96 | 1 |
| 12/kernel | 82.6 | — | 96 | 1 |

## ParseIntUnstable

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| d01 | 2.4 | — | 0 | 0 |
| d03 | 3.1 | — | 0 | 0 |
| d05 | 2.9 | — | 0 | 0 |
| d08 | 2.9 | — | 0 | 0 |
| d10 | 3.6 | — | 0 | 0 |
| d13 | 3.5 | — | 0 | 0 |
| d16 | 3.5 | — | 0 | 0 |
| d19 | 4.8 | — | 0 | 0 |
| d20 | 5.0 | — | 0 | 0 |

## Float64Points

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| canada/ring6 | 103.4 | — | — | — |
| canada/ring1000 | 15554.0 | — | — | — |
| geometry/ring6 | 95.5 | — | — | — |
| geometry/ring1000 | 14348.0 | — | — | — |
| citylots/ring6 | 159.8 | — | — | — |
| citylots/ring1000 | 24516.0 | — | — | — |

## ValueScanner

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| records/whole | 12863.0 | 715.94 MB/s | 0 | 0 |
| records/4k | 12898.0 | 714.01 MB/s | 0 | 0 |
| strings/whole | 5519.0 | 2030.26 MB/s | 0 | 0 |
| strings/4k | 5544.0 | 2021.05 MB/s | 0 | 0 |
| numbers/whole | 187.2 | 44884.99 MB/s | 0 | 0 |
| numbers/4k | 197.2 | 42601.08 MB/s | 0 | 0 |

## ScanFloatShapes

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| slow | 371.9 | — | 0 | 0 |
| canada | 278.4 | — | 0 | 0 |
| mesh | 215.9 | — | 0 | 0 |
| array | 179.7 | — | 0 | 0 |

## ScanFloatSlowShapes

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| slow | 254.9 | — | 0 | 0 |
| canada | 303.0 | — | 0 | 0 |
| mesh | 228.8 | — | 0 | 0 |
| array | 237.8 | — | 0 | 0 |

## SkipBlocksVariant

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| stringObj/goloop | 3518.0 | 6821.75 MB/s | 0 | 0 |
| numberObj/goloop | 1546.0 | 6597.57 MB/s | 0 | 0 |
| nestedMixed/goloop | 1679.0 | 6431.92 MB/s | 0 | 0 |
| stringObj/neon | 2938.0 | 8168.20 MB/s | 0 | 0 |
| numberObj/neon | 1254.0 | 8130.32 MB/s | 0 | 0 |
| nestedMixed/neon | 1472.0 | 7337.12 MB/s | 0 | 0 |

## SkipContainer

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| stringObj/current | 12653.0 | 1896.57 MB/s | 0 | 0 |
| stringObj/dispatch | 2938.0 | 8168.76 MB/s | 0 | 0 |
| numberObj/current | 4348.0 | 2345.45 MB/s | 0 | 0 |
| numberObj/dispatch | 1254.0 | 8130.18 MB/s | 0 | 0 |
| numberArr/current | 146.2 | 45142.60 MB/s | 0 | 0 |
| numberArr/dispatch | 149.1 | 44264.73 MB/s | 0 | 0 |
| nestedMixed/current | 17029.0 | 634.28 MB/s | 0 | 0 |
| nestedMixed/dispatch | 1474.0 | 7325.66 MB/s | 0 | 0 |

## SkipSmall

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| pair | 12.7 | 1422.57 MB/s | 0 | 0 |
| record | 9.2 | 5839.25 MB/s | 0 | 0 |
| tiny | 9.2 | 756.81 MB/s | 0 | 0 |
| twoBlock | 17.2 | 5106.63 MB/s | 0 | 0 |

## SkipSmallAtEnd

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| pair | 13.3 | 1351.86 MB/s | 0 | 0 |
| record | 9.3 | 5817.86 MB/s | 0 | 0 |
| tiny | 9.3 | 754.12 MB/s | 0 | 0 |
| twoBlock | 17.2 | 5107.42 MB/s | 0 | 0 |

## SkipSmallScalar

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| pair | 12.8 | 1407.20 MB/s | 0 | 0 |
| record | 39.3 | 1373.88 MB/s | 0 | 0 |
| tiny | 10.2 | 684.92 MB/s | 0 | 0 |
| twoBlock | 21.1 | 4178.61 MB/s | 0 | 0 |

## IndexStructural

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| 8 | 3.5 | 2283.69 MB/s | 0 | 0 |
| 24 | 4.3 | 5577.42 MB/s | 0 | 0 |
| 40 | 4.5 | 8916.62 MB/s | 0 | 0 |
| 72 | 5.2 | 13781.54 MB/s | 0 | 0 |
| 136 | 6.5 | 20818.44 MB/s | 0 | 0 |
| 520 | 12.9 | 40181.84 MB/s | 0 | 0 |
| 4104 | 89.8 | 45705.07 MB/s | 0 | 0 |
| 20000 | 433.4 | 46143.80 MB/s | 0 | 0 |

## ValidNumbers

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| flat | 7841.0 | 8161.97 MB/s | 0 | 0 |
| canada | 12535.0 | 3278.80 MB/s | 0 | 0 |
| geometry | 12535.0 | 3122.09 MB/s | 0 | 0 |
| objects | 30363.0 | 674.91 MB/s | 0 | 0 |
