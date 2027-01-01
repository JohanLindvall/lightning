# JSON Deserialization Benchmarks

- generated 2027-01-01T16:07:59Z
- go version go1.26.12 linux/arm64
- cpu: unknown (4 cores)

Lower ns/op is better; throughput (MB/s) and allocations are reported by `-benchmem`. **Speedup** is relative to the `encoding/json` (Stdlib) baseline.

## bench/apache_builds — 127275 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 81665 | 1558.51 MB/s | 49823 | 2 | 13.6× |
| LightningArena | 81792 | 1556.08 MB/s | 49822 | 2 | 13.5× |
| LightningDestructive | 82470 | 1543.29 MB/s | 49280 | 2 | 13.4× |
| Sonic | 183865 | 692.22 MB/s | 188485 | 10 | 6.0× |
| SonicFastest | 184001 | 691.71 MB/s | 188220 | 10 | 6.0× |
| Goccy | 213636 | 595.76 MB/s | 226025 | 884 | 5.2× |
| Easyjson | 214490 | 593.38 MB/s | 122864 | 14 | 5.2× |
| LightningDecodeAny | 323947 | 292.19 MB/s | 422067 | 1891 | 3.4× |
| JSONV2 | 433507 | 293.59 MB/s | 195120 | 1805 | 2.6× |
| Stdlib | 1107866 | 114.88 MB/s | 199696 | 2661 | 1.0× |

## bench/canada — 2251051 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 1613239 | 1395.36 MB/s | 2532848 | 1143 | 16.2× |
| Lightning | 1657817 | 1357.84 MB/s | 2532851 | 1143 | 15.8× |
| LightningArena | 2272852 | 990.41 MB/s | 2532849 | 1143 | 11.5× |
| SonicFastest | 4765886 | 472.33 MB/s | 15238869 | 970 | 5.5× |
| Sonic | 4822609 | 466.77 MB/s | 15233808 | 970 | 5.4× |
| LightningDecodeAny | 5680149 | 396.30 MB/s | 5646356 | 58759 | 4.6× |
| Goccy | 10597203 | 212.42 MB/s | 4134600 | 56533 | 2.5× |
| Easyjson | 11275749 | 199.64 MB/s | 3099809 | 2120 | 2.3× |
| JSONV2 | 16113273 | 139.70 MB/s | 3123215 | 3083 | 1.6× |
| Stdlib | 26160535 | 86.05 MB/s | 3123398 | 3095 | 1.0× |

## bench/canada_geometry — 270403 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 268837 | 1005.82 MB/s | 397297 | 567 | 12.5× |
| LightningDestructive | 270419 | 999.94 MB/s | 397296 | 567 | 12.5× |
| LightningArena | 348956 | 774.89 MB/s | 397297 | 567 | 9.7× |
| Sonic | 655017 | 412.82 MB/s | 478983 | 968 | 5.1× |
| SonicFastest | 657214 | 411.44 MB/s | 485021 | 968 | 5.1× |
| LightningDecodeAny | 919752 | 294.00 MB/s | 747094 | 8123 | 3.7× |
| Easyjson | 1418706 | 190.60 MB/s | 330272 | 749 | 2.4× |
| Goccy | 1423312 | 189.98 MB/s | 542314 | 8122 | 2.4× |
| JSONV2 | 2094792 | 129.08 MB/s | 348155 | 1628 | 1.6× |
| Stdlib | 3368811 | 80.27 MB/s | 348544 | 1641 | 1.0× |

## bench/citm_catalog — 1727204 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 959090 | 1800.88 MB/s | 765560 | 2798 | 14.0× |
| Lightning | 975561 | 1770.47 MB/s | 768034 | 2798 | 13.8× |
| LightningArena | 986691 | 1750.50 MB/s | 775432 | 2444 | 13.6× |
| Sonic | 2140628 | 806.87 MB/s | 2682714 | 4020 | 6.3× |
| SonicFastest | 2142273 | 806.25 MB/s | 2691468 | 4020 | 6.3× |
| Goccy | 2457790 | 702.75 MB/s | 2583299 | 14605 | 5.5× |
| LightningDecodeAny | 3631940 | 137.75 MB/s | 4166359 | 26053 | 3.7× |
| Easyjson | 4262515 | 405.21 MB/s | 972032 | 5389 | 3.2× |
| JSONV2 | 4276175 | 403.91 MB/s | 1011634 | 7594 | 3.1× |
| Stdlib | 13438158 | 128.53 MB/s | 1234448 | 17027 | 1.0× |

## bench/cloudflare-compact — 1812 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 831 | 2180.99 MB/s | 0 | 0 | 16.9× |
| Lightning | 834 | 2173.94 MB/s | 0 | 0 | 16.8× |
| LightningDestructive | 847 | 2138.54 MB/s | 0 | 0 | 16.6× |
| Easyjson | 2541 | 713.13 MB/s | 24 | 1 | 5.5× |
| Goccy | 2937 | 617.04 MB/s | 2608 | 4 | 4.8× |
| LightningDecodeAny | 4151 | 436.25 MB/s | 4496 | 19 | 3.4× |
| Sonic | 6081 | 297.96 MB/s | 3853 | 40 | 2.3× |
| SonicFastest | 6132 | 295.48 MB/s | 3936 | 40 | 2.3× |
| JSONV2 | 7857 | 230.61 MB/s | 640 | 6 | 1.8× |
| Stdlib | 14023 | 129.22 MB/s | 928 | 16 | 1.0× |

## bench/cloudflare-nocopy — 1812 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 843 | 2149.37 MB/s | 0 | 0 | 16.6× |
| LightningArena | 849 | 2133.55 MB/s | 0 | 0 | 16.5× |
| LightningDestructive | 867 | 2090.56 MB/s | 0 | 0 | 16.2× |
| Easyjson | 2552 | 709.94 MB/s | 24 | 1 | 5.5× |
| Goccy | 2941 | 616.13 MB/s | 2608 | 4 | 4.8× |
| LightningDecodeAny | 4226 | 428.56 MB/s | 4496 | 19 | 3.3× |
| SonicFastest | 6097 | 297.20 MB/s | 3939 | 40 | 2.3× |
| Sonic | 6109 | 296.59 MB/s | 3898 | 40 | 2.3× |
| JSONV2 | 7864 | 230.43 MB/s | 640 | 6 | 1.8× |
| Stdlib | 14018 | 129.26 MB/s | 928 | 16 | 1.0× |

## bench/cloudflare — 1812 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 1031 | 1757.92 MB/s | 144 | 10 | 13.6× |
| Lightning | 1034 | 1752.75 MB/s | 144 | 10 | 13.5× |
| LightningDestructive | 1086 | 1668.78 MB/s | 144 | 10 | 12.9× |
| Easyjson | 2779 | 652.09 MB/s | 144 | 10 | 5.0× |
| Goccy | 2998 | 604.37 MB/s | 2600 | 5 | 4.7× |
| LightningDecodeAny | 4050 | 447.13 MB/s | 4496 | 19 | 3.5× |
| Sonic | 6226 | 291.03 MB/s | 3780 | 42 | 2.3× |
| SonicFastest | 6282 | 288.44 MB/s | 3860 | 42 | 2.2× |
| JSONV2 | 8142 | 222.55 MB/s | 632 | 7 | 1.7× |
| Stdlib | 14009 | 129.35 MB/s | 920 | 17 | 1.0× |

## bench/float-array-slow — 494 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 619 | 798.58 MB/s | 160 | 1 | 8.9× |
| Lightning | 623 | 792.91 MB/s | 160 | 1 | 8.9× |
| LightningDecodeAny | 1091 | 452.04 MB/s | 850 | 4 | 5.1× |
| Sonic | 1285 | 384.54 MB/s | 1031 | 6 | 4.3× |
| SonicFastest | 1287 | 383.71 MB/s | 1047 | 6 | 4.3× |
| LightningArena | 1480 | 333.70 MB/s | 4120 | 2 | 3.7× |
| Easyjson | 2207 | 223.80 MB/s | 448 | 3 | 2.5× |
| Goccy | 2486 | 198.67 MB/s | 856 | 23 | 2.2× |
| JSONV2 | 3286 | 150.32 MB/s | 528 | 7 | 1.7× |
| Stdlib | 5528 | 89.37 MB/s | 760 | 12 | 1.0× |

## bench/float-array — 230 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 310 | 742.27 MB/s | 160 | 1 | 13.4× |
| LightningDestructive | 311 | 738.80 MB/s | 160 | 1 | 13.4× |
| LightningDecodeAny | 686 | 333.72 MB/s | 850 | 4 | 6.1× |
| Sonic | 906 | 253.94 MB/s | 659 | 6 | 4.6× |
| SonicFastest | 908 | 253.30 MB/s | 661 | 6 | 4.6× |
| LightningArena | 1119 | 205.47 MB/s | 4120 | 2 | 3.7× |
| Easyjson | 1403 | 163.90 MB/s | 448 | 3 | 3.0× |
| Goccy | 1602 | 143.59 MB/s | 584 | 23 | 2.6× |
| JSONV2 | 2501 | 91.97 MB/s | 528 | 7 | 1.7× |
| Stdlib | 4158 | 55.32 MB/s | 760 | 12 | 1.0× |

## bench/github_events — 65132 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 51885 | 1255.32 MB/s | 96513 | 54 | 10.7× |
| Lightning | 52322 | 1244.83 MB/s | 102881 | 55 | 10.6× |
| LightningArena | 52674 | 1236.51 MB/s | 102930 | 55 | 10.6× |
| SonicFastest | 102546 | 635.15 MB/s | 158987 | 75 | 5.4× |
| Sonic | 104179 | 625.20 MB/s | 159187 | 75 | 5.3× |
| LightningDecodeAny | 118362 | 450.56 MB/s | 140055 | 660 | 4.7× |
| Goccy | 151415 | 430.16 MB/s | 229573 | 134 | 3.7× |
| JSONV2 | 231524 | 281.32 MB/s | 206655 | 607 | 2.4× |
| Stdlib | 556831 | 116.97 MB/s | 214616 | 842 | 1.0× |

## bench/golang_source — 1940472 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 2139577 | 906.94 MB/s | 2185296 | 1350 | 11.0× |
| Lightning | 2228583 | 870.72 MB/s | 2185299 | 1350 | 10.5× |
| LightningArena | 2229002 | 870.56 MB/s | 2185297 | 1350 | 10.5× |
| SonicFastest | 4862905 | 399.04 MB/s | 14606972 | 1407 | 4.8× |
| Sonic | 4876778 | 397.90 MB/s | 14608703 | 1407 | 4.8× |
| Goccy | 4892186 | 396.65 MB/s | 4066596 | 13510 | 4.8× |
| LightningDecodeAny | 6956490 | 278.94 MB/s | 5603237 | 28383 | 3.4× |
| Easyjson | 7618418 | 254.71 MB/s | 3871264 | 15043 | 3.1× |
| JSONV2 | 11434114 | 169.71 MB/s | 3237223 | 13947 | 2.1× |
| Stdlib | 23476084 | 82.66 MB/s | 3551324 | 27166 | 1.0× |

## bench/gsoc_2018 — 3327831 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 895098 | 3717.84 MB/s | 351704 | 1286 | 23.5× |
| Lightning | 1348371 | 2468.04 MB/s | 2434351 | 1413 | 15.6× |
| LightningArena | 1348407 | 2467.97 MB/s | 2434366 | 1413 | 15.6× |
| LightningDecodeAny | 2703282 | 1137.05 MB/s | 4562821 | 15483 | 7.8× |
| Sonic | 2767578 | 1202.43 MB/s | 6449923 | 4248 | 7.6× |
| SonicFastest | 2787888 | 1193.67 MB/s | 6426655 | 4248 | 7.5× |
| Goccy | 4706248 | 707.11 MB/s | 3948909 | 3816 | 4.5× |
| JSONV2 | 7545657 | 441.03 MB/s | 5364516 | 13243 | 2.8× |
| Stdlib | 20999471 | 158.47 MB/s | 5565607 | 20690 | 1.0× |

## bench/instruments — 220346 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 171737 | 1283.04 MB/s | 111222 | 207 | 11.8× |
| Lightning | 172821 | 1275.00 MB/s | 111237 | 207 | 11.8× |
| LightningArena | 173782 | 1267.95 MB/s | 111270 | 207 | 11.7× |
| SonicFastest | 387776 | 568.23 MB/s | 310604 | 398 | 5.2× |
| Sonic | 388502 | 567.17 MB/s | 311870 | 398 | 5.2× |
| Goccy | 445368 | 494.75 MB/s | 364978 | 1067 | 4.6× |
| Easyjson | 553432 | 398.14 MB/s | 130512 | 245 | 3.7× |
| LightningDecodeAny | 578569 | 187.21 MB/s | 607029 | 2991 | 3.5× |
| JSONV2 | 743084 | 296.53 MB/s | 129740 | 470 | 2.7× |
| Stdlib | 2034268 | 108.32 MB/s | 131240 | 619 | 1.0× |

## bench/large-json — 8100039 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 8660492 | 935.29 MB/s | 8109648 | 20809 | 10.3× |
| Lightning | 8795906 | 920.89 MB/s | 8109653 | 20809 | 10.1× |
| LightningArena | 10003939 | 809.68 MB/s | 8109648 | 20809 | 8.9× |
| Sonic | 17334866 | 467.27 MB/s | 70873027 | 40014 | 5.1× |
| SonicFastest | 17543403 | 461.71 MB/s | 70887917 | 40014 | 5.1× |
| LightningDecodeAny | 22407321 | 232.20 MB/s | 24905639 | 194759 | 4.0× |
| Goccy | 23494949 | 344.76 MB/s | 17212127 | 107149 | 3.8× |
| Easyjson | 31094804 | 260.49 MB/s | 15059621 | 41643 | 2.9× |
| JSONV2 | 44068672 | 183.80 MB/s | 15233730 | 78972 | 2.0× |
| Stdlib | 89226765 | 90.78 MB/s | 15665068 | 150647 | 1.0× |

## bench/marine_ik — 2983466 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 3332188 | 895.35 MB/s | 3780458 | 1514 | 14.1× |
| LightningDestructive | 3616451 | 824.97 MB/s | 3758857 | 29356 | 13.0× |
| Lightning | 3768162 | 791.76 MB/s | 3758857 | 29356 | 12.4× |
| SonicFastest | 8833532 | 337.74 MB/s | 26633205 | 56760 | 5.3× |
| Sonic | 8894099 | 335.44 MB/s | 26615732 | 56760 | 5.3× |
| LightningDecodeAny | 10596537 | 173.09 MB/s | 15778525 | 61764 | 4.4× |
| Goccy | 16940941 | 176.11 MB/s | 10715487 | 273652 | 2.8× |
| Easyjson | 17075631 | 174.72 MB/s | 9479440 | 30115 | 2.7× |
| JSONV2 | 25279640 | 118.02 MB/s | 9257162 | 86278 | 1.9× |
| Stdlib | 46904203 | 63.61 MB/s | 9258093 | 86317 | 1.0× |

## bench/mesh — 723597 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 666130 | 1086.27 MB/s | 721953 | 29 | 17.3× |
| LightningDestructive | 666894 | 1085.03 MB/s | 713297 | 3610 | 17.2× |
| Lightning | 708695 | 1021.03 MB/s | 713292 | 3610 | 16.2× |
| LightningDecodeAny | 1456518 | 446.66 MB/s | 1987472 | 4796 | 7.9× |
| Sonic | 1822981 | 396.93 MB/s | 3173714 | 7226 | 6.3× |
| SonicFastest | 1830164 | 395.37 MB/s | 3173750 | 7226 | 6.3× |
| Easyjson | 4251891 | 170.18 MB/s | 2847908 | 3698 | 2.7× |
| Goccy | 4932570 | 146.70 MB/s | 2915763 | 80279 | 2.3× |
| JSONV2 | 5967032 | 121.27 MB/s | 2704624 | 7318 | 1.9× |
| Stdlib | 11496648 | 62.94 MB/s | 2704552 | 7324 | 1.0× |

## bench/mesh_pretty — 1577353 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 1039309 | 1517.69 MB/s | 721955 | 29 | 15.1× |
| LightningDestructive | 1054702 | 1495.54 MB/s | 713296 | 3610 | 14.9× |
| Lightning | 1075619 | 1466.46 MB/s | 713290 | 3610 | 14.6× |
| LightningDecodeAny | 1429034 | 527.21 MB/s | 1994239 | 4807 | 11.0× |
| SonicFastest | 2303354 | 684.81 MB/s | 5791871 | 7226 | 6.8× |
| Sonic | 2312430 | 682.12 MB/s | 5795494 | 7226 | 6.8× |
| Easyjson | 5663137 | 278.53 MB/s | 2847907 | 3698 | 2.8× |
| Goccy | 5710363 | 276.23 MB/s | 3621094 | 80269 | 2.8× |
| JSONV2 | 6532843 | 241.45 MB/s | 2704593 | 7318 | 2.4× |
| Stdlib | 15712638 | 100.39 MB/s | 2704550 | 7324 | 1.0× |

## bench/numbers — 150124 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 72285 | 2076.84 MB/s | 81920 | 1 | 25.6× |
| Lightning | 73277 | 2048.72 MB/s | 81920 | 1 | 25.2× |
| LightningArena | 74182 | 2023.72 MB/s | 81920 | 1 | 24.9× |
| LightningDecodeAny | 144476 | 1039.07 MB/s | 244015 | 158 | 12.8× |
| SonicFastest | 275154 | 545.60 MB/s | 251904 | 6 | 6.7× |
| Sonic | 275214 | 545.48 MB/s | 251876 | 6 | 6.7× |
| Goccy | 879593 | 170.67 MB/s | 329263 | 10005 | 2.1× |
| JSONV2 | 1112378 | 134.96 MB/s | 357715 | 20 | 1.7× |
| Stdlib | 1847603 | 81.25 MB/s | 357800 | 22 | 1.0× |

## bench/payload_large — 28117 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 27633 | 1017.50 MB/s | 29088 | 101 | 11.0× |
| Lightning | 27701 | 1015.01 MB/s | 29238 | 101 | 11.0× |
| LightningArena | 27756 | 1013.01 MB/s | 29237 | 101 | 11.0× |
| Sonic | 64279 | 437.42 MB/s | 47234 | 103 | 4.7× |
| SonicFastest | 64321 | 437.13 MB/s | 47543 | 103 | 4.7× |
| Easyjson | 69442 | 404.90 MB/s | 32304 | 138 | 4.4× |
| Goccy | 72619 | 387.19 MB/s | 59187 | 188 | 4.2× |
| LightningDecodeAny | 88744 | 316.83 MB/s | 93008 | 438 | 3.4× |
| JSONV2 | 135914 | 206.87 MB/s | 36895 | 242 | 2.2× |
| Stdlib | 304390 | 92.37 MB/s | 43968 | 513 | 1.0× |

## bench/payload_medium — 2328 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 1498 | 1554.39 MB/s | 32 | 1 | 15.1× |
| Lightning | 1516 | 1535.96 MB/s | 32 | 1 | 14.9× |
| LightningDestructive | 1598 | 1456.62 MB/s | 32 | 1 | 14.1× |
| Easyjson | 4216 | 552.21 MB/s | 192 | 2 | 5.4× |
| Goccy | 4310 | 540.12 MB/s | 3649 | 4 | 5.2× |
| Sonic | 5210 | 446.85 MB/s | 4311 | 6 | 4.3× |
| SonicFastest | 5325 | 437.16 MB/s | 4327 | 6 | 4.2× |
| LightningDecodeAny | 7035 | 239.52 MB/s | 8133 | 45 | 3.2× |
| JSONV2 | 8583 | 271.24 MB/s | 1000 | 6 | 2.6× |
| Stdlib | 22592 | 103.04 MB/s | 2288 | 46 | 1.0× |

## bench/payload_small — 189 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 179 | 1057.68 MB/s | 0 | 0 | 13.5× |
| LightningArena | 179 | 1055.66 MB/s | 0 | 0 | 13.5× |
| LightningDestructive | 180 | 1048.53 MB/s | 0 | 0 | 13.4× |
| Goccy | 396 | 477.77 MB/s | 304 | 2 | 6.1× |
| Easyjson | 485 | 390.03 MB/s | 0 | 0 | 5.0× |
| LightningDecodeAny | 752 | 178.19 MB/s | 830 | 4 | 3.2× |
| Sonic | 820 | 230.48 MB/s | 504 | 4 | 2.9× |
| SonicFastest | 822 | 229.91 MB/s | 501 | 4 | 2.9× |
| JSONV2 | 1033 | 182.99 MB/s | 112 | 1 | 2.3× |
| Stdlib | 2415 | 78.25 MB/s | 416 | 9 | 1.0× |

## bench/pretty — 2191 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 1086 | 2017.46 MB/s | 0 | 0 | 14.7× |
| Lightning | 1089 | 2012.51 MB/s | 0 | 0 | 14.6× |
| LightningDestructive | 1118 | 1960.40 MB/s | 0 | 0 | 14.2× |
| Easyjson | 3194 | 686.05 MB/s | 24 | 1 | 5.0× |
| Goccy | 3203 | 684.10 MB/s | 2864 | 4 | 5.0× |
| LightningDecodeAny | 4062 | 445.83 MB/s | 4496 | 19 | 3.9× |
| Sonic | 6417 | 341.45 MB/s | 3972 | 40 | 2.5× |
| SonicFastest | 6418 | 341.38 MB/s | 3984 | 40 | 2.5× |
| JSONV2 | 8067 | 271.59 MB/s | 640 | 6 | 2.0× |
| Stdlib | 15918 | 137.64 MB/s | 928 | 16 | 1.0× |

## bench/random — 510476 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 549249 | 929.41 MB/s | 318401 | 1005 | 11.1× |
| LightningArena | 552791 | 923.45 MB/s | 318401 | 1005 | 11.0× |
| LightningDestructive | 553925 | 921.56 MB/s | 318400 | 1005 | 11.0× |
| SonicFastest | 1194889 | 427.22 MB/s | 900004 | 2006 | 5.1× |
| Sonic | 1196162 | 426.76 MB/s | 902784 | 2006 | 5.1× |
| Goccy | 1206337 | 423.16 MB/s | 1143652 | 5007 | 5.1× |
| Easyjson | 1577932 | 323.51 MB/s | 863778 | 3012 | 3.9× |
| LightningDecodeAny | 2193413 | 210.39 MB/s | 2261562 | 11609 | 2.8× |
| JSONV2 | 3279461 | 155.66 MB/s | 1076020 | 12646 | 1.9× |
| Stdlib | 6108280 | 83.57 MB/s | 1162119 | 16023 | 1.0× |

## bench/skip-heavy — 19789 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 462 | 42879.13 MB/s | 0 | 0 | 241.8× |
| LightningArena | 462 | 42865.02 MB/s | 0 | 0 | 241.7× |
| LightningDestructive | 479 | 41337.05 MB/s | 0 | 0 | 233.2× |
| Goccy | 20598 | 960.72 MB/s | 20491 | 2 | 5.4× |
| LightningDecodeAny | 22622 | 874.72 MB/s | 49180 | 35 | 4.9× |
| SonicFastest | 27551 | 718.26 MB/s | 22550 | 4 | 4.1× |
| Sonic | 27665 | 715.31 MB/s | 22679 | 4 | 4.0× |
| JSONV2 | 29808 | 663.89 MB/s | 8 | 1 | 3.7× |
| Easyjson | 86075 | 229.90 MB/s | 0 | 0 | 1.3× |
| Stdlib | 111611 | 177.30 MB/s | 240 | 6 | 1.0× |

## bench/string_unicode — 18124 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 1754 | 10335.82 MB/s | 0 | 0 | 59.2× |
| LightningArena | 1828 | 9916.41 MB/s | 405 | 0 | 56.8× |
| Lightning | 1829 | 9909.68 MB/s | 405 | 0 | 56.7× |
| Easyjson | 4020 | 4508.61 MB/s | 432 | 2 | 25.8× |
| SonicFastest | 10289 | 1761.43 MB/s | 22908 | 6 | 10.1× |
| Sonic | 10292 | 1761.05 MB/s | 23047 | 6 | 10.1× |
| LightningDecodeAny | 12209 | 1464.64 MB/s | 23912 | 135 | 8.5× |
| Goccy | 16508 | 1097.88 MB/s | 19459 | 2 | 6.3× |
| JSONV2 | 46394 | 390.65 MB/s | 16500 | 50 | 2.2× |
| Stdlib | 103751 | 174.69 MB/s | 19320 | 67 | 1.0× |

## bench/synthea_fhir — 2008494 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 2093638 | 959.33 MB/s | 3089565 | 6821 | 9.0× |
| LightningArena | 2176279 | 922.90 MB/s | 3100707 | 6700 | 8.6× |
| Lightning | 2200077 | 912.92 MB/s | 3097334 | 6823 | 8.5× |
| Goccy | 4275537 | 469.76 MB/s | 5410634 | 15831 | 4.4× |
| Sonic | 4539250 | 442.47 MB/s | 10958505 | 13683 | 4.1× |
| SonicFastest | 4588478 | 437.73 MB/s | 10969712 | 13683 | 4.1× |
| Easyjson | 5014853 | 400.51 MB/s | 2981489 | 7439 | 3.7× |
| LightningDecodeAny | 5911186 | 193.24 MB/s | 6682992 | 45053 | 3.2× |
| JSONV2 | 6977699 | 287.84 MB/s | 3173679 | 14563 | 2.7× |
| Stdlib | 18767106 | 107.02 MB/s | 3589318 | 29340 | 1.0× |

## bench/time-array — 549 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 828 | 662.61 MB/s | 480 | 1 | 6.8× |
| Lightning | 832 | 659.95 MB/s | 480 | 1 | 6.8× |
| LightningDestructive | 841 | 653.03 MB/s | 480 | 1 | 6.7× |
| LightningDecodeAny | 952 | 575.32 MB/s | 1482 | 4 | 5.9× |
| Easyjson | 2177 | 252.15 MB/s | 1616 | 5 | 2.6× |
| Sonic | 2721 | 201.78 MB/s | 1959 | 26 | 2.1× |
| SonicFastest | 2752 | 199.51 MB/s | 1963 | 26 | 2.0× |
| Goccy | 3008 | 182.54 MB/s | 2128 | 43 | 1.9× |
| JSONV2 | 3331 | 164.84 MB/s | 1664 | 7 | 1.7× |
| Stdlib | 5628 | 97.55 MB/s | 1896 | 12 | 1.0× |

## bench/twitter_status — 631514 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 421650 | 1497.72 MB/s | 400053 | 478 | 12.8× |
| Lightning | 458501 | 1377.35 MB/s | 447437 | 482 | 11.8× |
| LightningArena | 466100 | 1354.89 MB/s | 451776 | 338 | 11.6× |
| SonicFastest | 1024626 | 616.34 MB/s | 991006 | 1102 | 5.3× |
| Sonic | 1038806 | 607.92 MB/s | 1010731 | 1102 | 5.2× |
| Easyjson | 1155264 | 546.64 MB/s | 422505 | 936 | 4.7× |
| Goccy | 1182036 | 534.26 MB/s | 986689 | 1201 | 4.6× |
| LightningDecodeAny | 1417868 | 329.30 MB/s | 1307682 | 7412 | 3.8× |
| JSONV2 | 2165273 | 291.66 MB/s | 571618 | 3144 | 2.5× |
| Stdlib | 5409187 | 116.75 MB/s | 654667 | 6472 | 1.0× |

## bench/twitterescaped — 562408 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 574352 | 979.20 MB/s | 390818 | 329 | 9.2× |
| Lightning | 649551 | 865.84 MB/s | 507111 | 337 | 8.2× |
| LightningArena | 652897 | 861.40 MB/s | 510789 | 192 | 8.1× |
| Sonic | 1056016 | 532.58 MB/s | 965672 | 1476 | 5.0× |
| SonicFastest | 1059092 | 531.03 MB/s | 970079 | 1476 | 5.0× |
| Goccy | 1336413 | 420.83 MB/s | 1032093 | 1028 | 4.0× |
| LightningDecodeAny | 1573314 | 357.47 MB/s | 1308369 | 7559 | 3.4× |
| Easyjson | 1767643 | 318.17 MB/s | 775155 | 1254 | 3.0× |
| JSONV2 | 2779547 | 202.34 MB/s | 927447 | 3482 | 1.9× |
| Stdlib | 5305073 | 106.01 MB/s | 1011673 | 6763 | 1.0× |

## bench/update_center — 533178 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 566088 | 941.86 MB/s | 333416 | 2084 | 9.7× |
| Lightning | 574219 | 928.53 MB/s | 367567 | 2086 | 9.6× |
| LightningArena | 579261 | 920.45 MB/s | 367633 | 2086 | 9.5× |
| Easyjson | 1142409 | 466.71 MB/s | 428362 | 3273 | 4.8× |
| Sonic | 1173531 | 454.34 MB/s | 1038030 | 4351 | 4.7× |
| SonicFastest | 1175426 | 453.60 MB/s | 1031945 | 4351 | 4.7× |
| Goccy | 1339142 | 398.15 MB/s | 1167235 | 5409 | 4.1× |
| LightningDecodeAny | 1850493 | 288.13 MB/s | 1896504 | 10201 | 3.0× |
| JSONV2 | 2603697 | 204.78 MB/s | 745449 | 13288 | 2.1× |
| Stdlib | 5509999 | 96.77 MB/s | 798692 | 17133 | 1.0× |
