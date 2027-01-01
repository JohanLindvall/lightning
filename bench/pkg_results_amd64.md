# lightning main-module benchmarks

- generated 2027-01-01T15:45:43Z
- go version go1.26.12 linux/amd64
- cpu: Intel(R) Xeon(R) 6975P-C (4 cores)

The Benchmark* functions in the lightning module itself (`pkg/json`, `pkg/unstable`, …), as opposed to the competitor-comparison suite in `bench/` (see `results_<arch>.md`). One table per benchmark; lower ns/op is better; throughput (MB/s) and allocations are reported by `-benchmem`.

## ArrayEachIndex

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 117.0 | — | 0 | 0 |

## EscapeString

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| short_clean | 19.6 | 815.82 MB/s | 16 | 1 |
| sentence_clean | 24.7 | 1780.54 MB/s | 48 | 1 |
| url_clean | 27.1 | 1922.64 MB/s | 64 | 1 |
| log_line_clean | 83.6 | 4020.53 MB/s | 352 | 1 |
| path_with_backslash | 72.9 | 507.49 MB/s | 48 | 1 |
| json_in_json | 103.5 | 405.75 MB/s | 64 | 1 |
| prose_with_quotes | 56.0 | 677.99 MB/s | 48 | 1 |
| control_bytes | 71.2 | 337.00 MB/s | 48 | 1 |
| mostly_clean_one_quote | 84.1 | 3624.96 MB/s | 320 | 1 |
| unicode_clean | 221.5 | 1065.67 MB/s | 240 | 1 |
| unicode_with_quotes | 104.8 | 601.23 MB/s | 80 | 1 |
| invalid_utf8_one_byte | 90.8 | 3358.37 MB/s | 320 | 1 |
| invalid_utf8_dense | 511.3 | 234.71 MB/s | 448 | 2 |

## EscapeStringInto

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| short_clean | 7.5 | 2137.86 MB/s | 0 | 0 |
| sentence_clean | 8.4 | 5234.33 MB/s | 0 | 0 |
| url_clean | 8.4 | 6176.62 MB/s | 0 | 0 |
| log_line_clean | 15.5 | 21682.72 MB/s | 0 | 0 |
| path_with_backslash | 45.9 | 805.51 MB/s | 0 | 0 |
| json_in_json | 72.2 | 581.82 MB/s | 0 | 0 |
| prose_with_quotes | 29.9 | 1270.88 MB/s | 0 | 0 |
| control_bytes | 43.9 | 547.02 MB/s | 0 | 0 |
| mostly_clean_one_quote | 18.9 | 16165.90 MB/s | 0 | 0 |
| unicode_clean | 183.3 | 1287.84 MB/s | 0 | 0 |
| unicode_with_quotes | 69.8 | 902.29 MB/s | 0 | 0 |
| invalid_utf8_one_byte | 30.4 | 10023.89 MB/s | 0 | 0 |
| invalid_utf8_dense | 408.3 | 293.92 MB/s | 0 | 0 |

## ValidEscapedStrings

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| clean/value | 24.0 | 37415.77 MB/s | 0 | 0 |
| clean/key | 28.9 | 31314.40 MB/s | 0 | 0 |
| single/value | 272.1 | 1889.11 MB/s | 0 | 0 |
| single/key | 276.2 | 1886.04 MB/s | 0 | 0 |
| unicode/value | 278.7 | 2762.62 MB/s | 0 | 0 |
| unicode/key | 282.2 | 2752.88 MB/s | 0 | 0 |
| surrogates/value | 279.2 | 2758.12 MB/s | 0 | 0 |
| surrogates/key | 281.4 | 2761.34 MB/s | 0 | 0 |
| mixed/value | 345.0 | 2139.38 MB/s | 0 | 0 |
| mixed/key | 351.9 | 2116.83 MB/s | 0 | 0 |
| sparse/value | 28.1 | 32116.23 MB/s | 0 | 0 |
| sparse/key | 33.0 | 27536.62 MB/s | 0 | 0 |

## DecodeAnyEscapedStrings

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| clean | 197.1 | 4556.52 MB/s | 912 | 2 |
| single | 601.4 | 854.70 MB/s | 357 | 1 |
| unicode | 780.8 | 986.21 MB/s | 1040 | 2 |
| surrogates | 644.1 | 1195.56 MB/s | 528 | 1 |
| mixed | 737.5 | 1000.69 MB/s | 1040 | 2 |
| sparse | 248.9 | 3627.40 MB/s | 1040 | 2 |

## GetManyPretty

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 1276.0 | 7871.02 MB/s | 0 | 0 |

## GetPretty

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 1227.0 | 8181.86 MB/s | 0 | 0 |

## ObjectEachPretty

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 1181.0 | 8505.62 MB/s | 0 | 0 |

## StripDefaultsPretty

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 8037.0 | 1249.40 MB/s | 0 | 0 |

## GetManyWithSkip

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 508.3 | 3563.18 MB/s | 0 | 0 |

## GetPathsWithSkip

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 849.7 | 2131.38 MB/s | 0 | 0 |

## UnescapeString

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| short_clean | 2.0 | 8196.19 MB/s | 0 | 0 |
| sentence_clean | 3.6 | 12089.30 MB/s | 0 | 0 |
| url_clean | 3.6 | 14283.75 MB/s | 0 | 0 |
| log_line_clean | 6.5 | 52055.28 MB/s | 0 | 0 |
| path_escaped | 58.8 | 731.40 MB/s | 48 | 1 |
| json_in_json | 88.8 | 608.17 MB/s | 64 | 1 |
| prose_with_quotes | 49.0 | 836.26 MB/s | 48 | 1 |
| unicode_heavy | 2.5 | 12136.68 MB/s | 0 | 0 |
| unicode_escaped_dense | 221.5 | 866.77 MB/s | 192 | 1 |
| mostly_clean_one_escape | 77.0 | 3975.73 MB/s | 320 | 1 |

## UnescapeStringInto

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| short_clean | 2.5 | 6497.36 MB/s | 0 | 0 |
| sentence_clean | 4.1 | 10617.39 MB/s | 0 | 0 |
| url_clean | 4.0 | 12877.01 MB/s | 0 | 0 |
| log_line_clean | 6.7 | 49931.25 MB/s | 0 | 0 |
| path_escaped | 42.9 | 1001.82 MB/s | 0 | 0 |
| json_in_json | 64.0 | 844.11 MB/s | 0 | 0 |
| prose_with_quotes | 30.9 | 1326.90 MB/s | 0 | 0 |
| unicode_heavy | 2.7 | 10939.03 MB/s | 0 | 0 |
| unicode_escaped_dense | 187.0 | 1026.64 MB/s | 0 | 0 |
| mostly_clean_one_escape | 16.0 | 19139.39 MB/s | 0 | 0 |

## ParseIntShapes

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| 1digit | 2.2 | — | 0 | 0 |
| 3digit | 2.9 | — | 0 | 0 |
| 5digit | 3.4 | — | 0 | 0 |
| 10digit | 4.4 | — | 0 | 0 |
| 13digit | 4.4 | — | 0 | 0 |
| 16digit | 4.4 | — | 0 | 0 |
| 19digit | 5.8 | — | 0 | 0 |
| neg10digit | 4.4 | — | 0 | 0 |
| 20digit_overflow | 5.6 | — | 0 | 0 |
| notanint | 2.2 | — | 0 | 0 |

## ParseUintShapes

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| 3digit | 2.6 | — | 0 | 0 |
| 10digit | 4.2 | — | 0 | 0 |
| 13digit | 4.2 | — | 0 | 0 |
| 20digit | 5.2 | — | 0 | 0 |

## StringShapes

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| empty | 1.7 | — | 0 | 0 |
| short | 2.3 | — | 0 | 0 |
| medium | 2.9 | — | 0 | 0 |
| long | 5.4 | — | 0 | 0 |
| escaped | 23.4 | — | 8 | 1 |
| notastring | 1.3 | — | 0 | 0 |

## BoolShapes

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| true | 0.6 | — | 0 | 0 |
| false | 0.7 | — | 0 | 0 |
| null | 0.6 | — | 0 | 0 |

## KindOfShapes

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| string | 1.0 | — | 0 | 0 |
| number | 1.0 | — | 0 | 0 |
| object | 1.0 | — | 0 | 0 |
| array | 1.0 | — | 0 | 0 |
| null | 1.6 | — | 0 | 0 |
| true | 1.7 | — | 0 | 0 |
| invalid | 1.3 | — | 0 | 0 |
| ws_number | 1.6 | — | 0 | 0 |

## UnescapeCopyShapes

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| short | 10.6 | — | 8 | 1 |
| medium | 16.3 | — | 32 | 1 |
| long | 32.7 | — | 128 | 1 |
| escaped | 23.3 | — | 8 | 1 |
| long_late_escape | 42.9 | — | 144 | 1 |

## ArrayEachIndexVsEach

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| each | 1835.0 | 1199.54 MB/s | 0 | 0 |
| index | 1427.0 | 1542.31 MB/s | 0 | 0 |

## ArrayEachIndexShapes

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| scalars | 1432.0 | 1537.20 MB/s | 0 | 0 |
| strings | 591.9 | 3887.46 MB/s | 0 | 0 |
| records | 473.1 | 5852.73 MB/s | 0 | 0 |

## ErrStop

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 14.8 | — | 0 | 0 |

## ParseInt

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 7.6 | — | 0 | 0 |

## DecodeAnyArrays

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| numbers/0 | 5.0 | 399.74 MB/s | 0 | 0 |
| numbers/1 | 76.9 | 117.09 MB/s | 48 | 2 |
| numbers/4 | 146.7 | 224.96 MB/s | 120 | 2 |
| numbers/16 | 320.3 | 402.78 MB/s | 408 | 2 |
| numbers/17 | 356.5 | 384.33 MB/s | 482 | 2 |
| numbers/256 | 2727.0 | 751.32 MB/s | 6937 | 6 |
| numbers/4096 | 42281.0 | 775.02 MB/s | 98348 | 66 |
| strings/0 | 5.0 | 399.84 MB/s | 0 | 0 |
| strings/1 | 74.3 | 242.25 MB/s | 70 | 2 |
| strings/4 | 133.5 | 516.75 MB/s | 208 | 2 |
| strings/16 | 378.2 | 721.89 MB/s | 760 | 2 |
| strings/17 | 406.4 | 713.65 MB/s | 822 | 2 |
| strings/256 | 4934.0 | 882.19 MB/s | 12577 | 11 |
| strings/4096 | 80275.0 | 867.44 MB/s | 188642 | 158 |
| records/0 | 5.0 | 400.41 MB/s | 0 | 0 |
| records/1 | 315.7 | 136.19 MB/s | 482 | 5 |
| records/4 | 1035.0 | 163.22 MB/s | 1856 | 14 |
| records/16 | 3830.0 | 175.74 MB/s | 7353 | 51 |
| records/17 | 4043.0 | 176.86 MB/s | 7827 | 54 |
| records/256 | 59588.0 | 180.46 MB/s | 118061 | 790 |
| records/4096 | 1182222.0 | 145.52 MB/s | 1876594 | 12616 |

## ValidShapes

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| scalar | 24.6 | 284.20 MB/s | 0 | 0 |
| empty_object | 14.9 | 133.95 MB/s | 0 | 0 |
| record | 733.9 | 2467.68 MB/s | 0 | 0 |
| pretty_record | 734.2 | 2803.24 MB/s | 0 | 0 |
| records | 1673.0 | 1655.16 MB/s | 0 | 0 |
| strings | 539.8 | 4262.96 MB/s | 0 | 0 |
| numbers | 254.2 | 8659.52 MB/s | 0 | 0 |
| escapes | 1531.0 | 2220.71 MB/s | 0 | 0 |
| deep | 798.2 | 321.97 MB/s | 0 | 0 |

## String

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 2.9 | — | 0 | 0 |

## Set

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| append | 43.9 | — | 0 | 0 |
| append_empty | 14.2 | — | 0 | 0 |
| replace | 32.1 | — | 0 | 0 |
| create_nested | 29.0 | — | 0 | 0 |
| overwrite_nonobject | 34.0 | — | 0 | 0 |

## SetMany

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 85.6 | — | 0 | 0 |

## SetPaths

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 211.1 | — | 0 | 0 |

## SetManyEarlyExit

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 66.0 | — | 0 | 0 |

## SetPathsEarlyExit

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 86.2 | — | 0 | 0 |

## StreamMatrix

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| readall+walk | 406329.0 | 2722.58 MB/s | 2293536 | 25 |
| stream | 76495.0 | 14461.94 MB/s | 67136 | 5 |
| stream_reused | 65969.0 | 16769.35 MB/s | 33 | 1 |
| stream_points | 673998.0 | 1641.34 MB/s | 67136 | 5 |

## StreamShapes

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| scalars/inmemory | 17329.0 | 1269.60 MB/s | 0 | 0 |
| scalars/stream | 24223.0 | 908.28 MB/s | 67120 | 4 |
| scalars/stream_reused | 14815.0 | 1485.01 MB/s | 32 | 1 |
| strings/inmemory | 5876.0 | 3914.08 MB/s | 0 | 0 |
| strings/stream | 15030.0 | 1530.35 MB/s | 67120 | 4 |
| strings/stream_reused | 5760.0 | 3993.08 MB/s | 32 | 1 |
| records/inmemory | 4822.0 | 5847.75 MB/s | 0 | 0 |
| records/stream | 14654.0 | 1924.28 MB/s | 67120 | 4 |
| records/stream_reused | 5303.0 | 5317.83 MB/s | 32 | 1 |

## StreamSkipToKey

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 51692.0 | 17003.03 MB/s | 67136 | 5 |

## StreamObjectEach

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| stream | 647.0 | 2018.41 MB/s | 32 | 1 |
| inmemory | 623.5 | 2094.73 MB/s | 0 | 0 |

## StreamDescent

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| get | 998.4 | 3612.88 MB/s | 32 | 1 |
| arrayeach | 1010.0 | 3569.88 MB/s | 32 | 1 |
| inmemory | 932.7 | 3867.18 MB/s | 0 | 0 |

## StreamLargeElements

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 104137.0 | 11439.35 MB/s | 45 | 1 |

## StripDefaults

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 1639.0 | 1687.27 MB/s | 0 | 0 |

## StripDefaultsCompact

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 1565.0 | 1766.87 MB/s | 0 | 0 |

## UnescapeStringCopy

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 16.4 | — | 32 | 1 |

## Valid

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 130.3 | 1427.09 MB/s | 0 | 0 |

## ArrayEachStrings

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 564.8 | 4074.16 MB/s | 0 | 0 |

## ObjectEachRecord

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 637.0 | 2843.03 MB/s | 0 | 0 |

## ObjectEachRecordCompact

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 630.4 | 2872.85 MB/s | 0 | 0 |

## ObjectEachNested

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 652.7 | 2774.63 MB/s | 0 | 0 |

## ArrayEachRecords

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 491.5 | 5633.85 MB/s | 0 | 0 |

## ArrayEachScalars

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 1855.0 | 1186.76 MB/s | 0 | 0 |

## ArrayEachSeries

`github.com/JohanLindvall/lightning/pkg/json`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| — | 1911.0 | 693.19 MB/s | 0 | 0 |

## DecodeSmallSlices

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| plain | 64.8 | — | 24 | 1 |
| arena | 64.1 | — | 24 | 0 |

## ReadIntShapes

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| d01 | 699.9 | — | 0 | 0 |
| d03 | 884.4 | — | 0 | 0 |
| d06 | 1045.0 | — | 0 | 0 |
| d09 | 907.6 | — | 0 | 0 |
| d10 | 959.8 | — | 0 | 0 |
| d13 | 1178.0 | — | 0 | 0 |
| d18 | 1589.0 | — | 0 | 0 |

## EscapeScratch

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| carve | 19.6 | — | 64 | 0 |
| make | 19.2 | — | 64 | 1 |

## FloatRunShapes

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| short | 26058.0 | 2459.77 MB/s | 0 | 0 |
| short_space | 25300.0 | 2849.65 MB/s | 0 | 0 |
| digits6 | 18603.0 | 1940.34 MB/s | 0 | 0 |
| long17 | 37577.0 | 2131.54 MB/s | 0 | 0 |
| long16 | 33116.0 | 2177.11 MB/s | 0 | 0 |

## DecodeFloat64Array

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| short3/scalar | 36.1 | — | 0 | 0 |
| short3/kernel | 17.2 | — | 0 | 0 |
| coord2/scalar | 32.4 | — | 0 | 0 |
| coord2/kernel | 20.6 | — | 0 | 0 |
| pretty3/scalar | 44.1 | — | 0 | 0 |
| pretty3/kernel | 21.7 | — | 0 | 0 |

## DecodeIntSliceRun

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| scalar/sep"," | 26533.0 | 739.91 MB/s | 0 | 0 |
| kernel/sep"," | 6906.0 | 2842.64 MB/s | 0 | 0 |
| scalar/sep",_" | 26796.0 | 881.88 MB/s | 0 | 0 |
| kernel/sep",_" | 7195.0 | 3284.32 MB/s | 0 | 0 |
| kernel-only | 6922.0 | 2836.10 MB/s | 0 | 0 |

## ParseIntRunShapes

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| "1," | 6074.0 | 1330.29 MB/s | 0 | 0 |
| "12," | 6324.0 | 1910.05 MB/s | 0 | 0 |
| "123," | 6499.0 | 2474.21 MB/s | 0 | 0 |
| "1234," | 6835.0 | 2937.66 MB/s | 0 | 0 |
| "123456," | 7356.0 | 3817.10 MB/s | 0 | 0 |
| "1234567," | 7588.0 | 4227.51 MB/s | 0 | 0 |
| "1234,_" | 7110.0 | 3386.62 MB/s | 0 | 0 |

## DecodeIntSliceShort

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| 2/scalar | 31.4 | — | 16 | 1 |
| 2/kernel | 26.5 | — | 16 | 1 |
| 3/scalar | 38.3 | — | 24 | 1 |
| 3/kernel | 29.0 | — | 24 | 1 |
| 4/scalar | 45.0 | — | 32 | 1 |
| 4/kernel | 31.8 | — | 32 | 1 |
| 6/scalar | 58.6 | — | 48 | 1 |
| 6/kernel | 37.6 | — | 48 | 1 |
| 8/scalar | 71.7 | — | 64 | 1 |
| 8/kernel | 42.8 | — | 64 | 1 |
| 12/scalar | 98.7 | — | 96 | 1 |
| 12/kernel | 53.7 | — | 96 | 1 |

## ParseIntUnstable

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| d01 | 2.2 | — | 0 | 0 |
| d03 | 2.8 | — | 0 | 0 |
| d05 | 3.2 | — | 0 | 0 |
| d08 | 3.2 | — | 0 | 0 |
| d10 | 4.6 | — | 0 | 0 |
| d13 | 4.5 | — | 0 | 0 |
| d16 | 4.6 | — | 0 | 0 |
| d19 | 5.8 | — | 0 | 0 |
| d20 | 5.8 | — | 0 | 0 |

## Float64Points

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| canada/ring6 | 147.9 | — | — | — |
| canada/ring1000 | 24475.0 | — | — | — |
| geometry/ring6 | 126.2 | — | — | — |
| geometry/ring1000 | 19528.0 | — | — | — |
| citylots/ring6 | 161.4 | — | — | — |
| citylots/ring1000 | 26611.0 | — | — | — |

## ValueScanner

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| records/whole | 10192.0 | 903.52 MB/s | 0 | 0 |
| records/4k | 10263.0 | 897.32 MB/s | 0 | 0 |
| strings/whole | 4120.0 | 2719.95 MB/s | 0 | 0 |
| strings/4k | 4146.0 | 2702.38 MB/s | 0 | 0 |
| numbers/whole | 73.4 | 114540.83 MB/s | 0 | 0 |
| numbers/4k | 76.7 | 109605.78 MB/s | 0 | 0 |

## ScanFloatShapes

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| slow | 338.6 | — | 0 | 0 |
| canada | 260.7 | — | 0 | 0 |
| mesh | 201.4 | — | 0 | 0 |
| array | 164.8 | — | 0 | 0 |

## ScanFloatSlowShapes

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| slow | 312.1 | — | 0 | 0 |
| canada | 330.1 | — | 0 | 0 |
| mesh | 248.1 | — | 0 | 0 |
| array | 247.5 | — | 0 | 0 |

## Scanners

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| quote/end/3 | 2.6 | — | 0 | 0 |
| quote/match/3 | 2.9 | — | 0 | 0 |
| quote/end/15 | 2.6 | — | 0 | 0 |
| quote/match/15 | 2.9 | — | 0 | 0 |
| quote/end/24 | 3.6 | — | 0 | 0 |
| quote/match/24 | 3.6 | — | 0 | 0 |
| quote/end/40 | 3.7 | — | 0 | 0 |
| quote/match/40 | 3.8 | — | 0 | 0 |
| quote/end/100 | 4.4 | — | 0 | 0 |
| quote/match/100 | 4.7 | — | 0 | 0 |
| quote/end/300 | 6.5 | — | 0 | 0 |
| quote/match/300 | 7.1 | — | 0 | 0 |
| quote/end/2000 | 45.0 | — | 0 | 0 |
| quote/match/2000 | 39.6 | — | 0 | 0 |
| quote/end/mixed | 5.5 | — | 0 | 0 |
| escape/end/3 | 3.5 | — | 0 | 0 |
| escape/match/3 | 3.2 | — | 0 | 0 |
| escape/end/15 | 3.5 | — | 0 | 0 |
| escape/match/15 | 3.1 | — | 0 | 0 |
| escape/end/24 | 3.2 | — | 0 | 0 |
| escape/match/24 | 3.2 | — | 0 | 0 |
| escape/end/40 | 3.8 | — | 0 | 0 |
| escape/match/40 | 3.8 | — | 0 | 0 |
| escape/end/100 | 5.0 | — | 0 | 0 |
| escape/match/100 | 4.8 | — | 0 | 0 |
| escape/end/300 | 8.4 | — | 0 | 0 |
| escape/match/300 | 8.3 | — | 0 | 0 |
| escape/end/2000 | 41.3 | — | 0 | 0 |
| escape/match/2000 | 47.0 | — | 0 | 0 |
| escape/end/mixed | 4.9 | — | 0 | 0 |
| nonascii/end/3 | 3.1 | — | 0 | 0 |
| nonascii/match/3 | 2.7 | — | 0 | 0 |
| nonascii/end/15 | 3.1 | — | 0 | 0 |
| nonascii/match/15 | 2.6 | — | 0 | 0 |
| nonascii/end/24 | 3.2 | — | 0 | 0 |
| nonascii/match/24 | 3.5 | — | 0 | 0 |
| nonascii/end/40 | 3.8 | — | 0 | 0 |
| nonascii/match/40 | 3.8 | — | 0 | 0 |
| nonascii/end/100 | 4.9 | — | 0 | 0 |
| nonascii/match/100 | 4.7 | — | 0 | 0 |
| nonascii/end/300 | 7.9 | — | 0 | 0 |
| nonascii/match/300 | 7.8 | — | 0 | 0 |
| nonascii/end/2000 | 40.3 | — | 0 | 0 |
| nonascii/match/2000 | 43.8 | — | 0 | 0 |
| nonascii/end/mixed | 4.8 | — | 0 | 0 |

## SkipBlocksVariant

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| stringObj/goloop | 3684.0 | 6513.98 MB/s | 0 | 0 |
| numberObj/goloop | 1323.0 | 7710.91 MB/s | 0 | 0 |
| nestedMixed/goloop | 1764.0 | 6123.49 MB/s | 0 | 0 |
| stringObj/avx2 | 1700.0 | 14116.42 MB/s | 0 | 0 |
| numberObj/avx2 | 507.3 | 20103.59 MB/s | 0 | 0 |
| nestedMixed/avx2 | 690.9 | 15634.36 MB/s | 0 | 0 |
| stringObj/avx512 | 1110.0 | 21625.46 MB/s | 0 | 0 |
| numberObj/avx512 | 265.6 | 38394.05 MB/s | 0 | 0 |
| nestedMixed/avx512 | 420.3 | 25699.80 MB/s | 0 | 0 |

## SkipContainer

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| stringObj/current | 10071.0 | 2382.99 MB/s | 0 | 0 |
| stringObj/dispatch | 1112.0 | 21576.41 MB/s | 0 | 0 |
| numberObj/current | 3437.0 | 2967.34 MB/s | 0 | 0 |
| numberObj/dispatch | 264.8 | 38506.68 MB/s | 0 | 0 |
| numberArr/current | 58.6 | 112660.54 MB/s | 0 | 0 |
| numberArr/dispatch | 61.8 | 106888.52 MB/s | 0 | 0 |
| nestedMixed/current | 16474.0 | 655.66 MB/s | 0 | 0 |
| nestedMixed/dispatch | 420.8 | 25669.37 MB/s | 0 | 0 |

## SkipSmall

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| pair | 8.8 | 2042.11 MB/s | 0 | 0 |
| record | 5.8 | 9325.55 MB/s | 0 | 0 |
| tiny | 5.8 | 1213.98 MB/s | 0 | 0 |
| twoBlock | 7.6 | 11595.00 MB/s | 0 | 0 |

## SkipSmallAtEnd

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| pair | 9.0 | 1999.99 MB/s | 0 | 0 |
| record | 6.1 | 8910.30 MB/s | 0 | 0 |
| tiny | 6.1 | 1155.14 MB/s | 0 | 0 |
| twoBlock | 7.6 | 11557.09 MB/s | 0 | 0 |

## SkipSmallScalar

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| pair | 10.4 | 1731.76 MB/s | 0 | 0 |
| record | 28.0 | 1927.92 MB/s | 0 | 0 |
| tiny | 8.2 | 854.60 MB/s | 0 | 0 |
| twoBlock | 15.9 | 5545.79 MB/s | 0 | 0 |

## IndexStructural

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| 8 | 3.1 | 2620.02 MB/s | 0 | 0 |
| 24 | 5.0 | 4779.53 MB/s | 0 | 0 |
| 40 | 5.0 | 7923.32 MB/s | 0 | 0 |
| 72 | 5.0 | 14305.35 MB/s | 0 | 0 |
| 136 | 5.6 | 24466.91 MB/s | 0 | 0 |
| 520 | 7.7 | 67289.07 MB/s | 0 | 0 |
| 4104 | 34.5 | 118809.90 MB/s | 0 | 0 |
| 20000 | 165.8 | 120591.91 MB/s | 0 | 0 |

## ValidNumbers

`github.com/JohanLindvall/lightning/pkg/unstable`

| Case | ns/op | Throughput | B/op | allocs/op |
|---|--:|--:|--:|--:|
| flat | 5593.0 | 11442.53 MB/s | 0 | 0 |
| canada | 3560.0 | 11546.10 MB/s | 0 | 0 |
| geometry | 3385.0 | 11561.97 MB/s | 0 | 0 |
| objects | 16176.0 | 1266.80 MB/s | 0 | 0 |
