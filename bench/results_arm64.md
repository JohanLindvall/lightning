# JSON Deserialization Benchmarks

- generated 2027-01-01T14:01:40Z
- go version go1.26.12 linux/arm64
- cpu: unknown (4 cores)

Lower ns/op is better; throughput (MB/s) and allocations are reported by `-benchmem`. **Speedup** is relative to the `encoding/json` (Stdlib) baseline.

## bench/apache_builds — 127275 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 80152 | 1587.92 MB/s | 49799 | 2 | 9.7× |
| LightningDestructive | 80501 | 1581.05 MB/s | 49280 | 2 | 9.7× |
| LightningArena | 80583 | 1579.42 MB/s | 49794 | 2 | 9.7× |
| Goccy | 140307 | 907.12 MB/s | 223947 | 883 | 5.6× |
| SonicFastest | 155526 | 818.35 MB/s | 187129 | 10 | 5.0× |
| Sonic | 156631 | 812.58 MB/s | 191624 | 10 | 5.0× |
| Easyjson | 175326 | 725.93 MB/s | 122864 | 14 | 4.4× |
| JSONV2 | 255031 | 499.06 MB/s | 195121 | 1805 | 3.1× |
| LightningDecodeAny | 258788 | 365.76 MB/s | 422379 | 1891 | 3.0× |
| Stdlib | 780183 | 163.13 MB/s | 199696 | 2661 | 1.0× |

## bench/canada — 2251051 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 1204186 | 1869.35 MB/s | 2532849 | 1143 | 14.4× |
| Lightning | 1236855 | 1819.98 MB/s | 2532852 | 1143 | 14.1× |
| LightningArena | 1765536 | 1275.00 MB/s | 2532850 | 1143 | 9.8× |
| Sonic | 3695887 | 609.07 MB/s | 15255061 | 970 | 4.7× |
| SonicFastest | 3730189 | 603.47 MB/s | 15244393 | 970 | 4.7× |
| LightningDecodeAny | 4564728 | 493.13 MB/s | 5646249 | 58759 | 3.8× |
| Goccy | 7589587 | 296.60 MB/s | 4113213 | 56532 | 2.3× |
| Easyjson | 8139582 | 276.56 MB/s | 3099808 | 2120 | 2.1× |
| JSONV2 | 10005678 | 224.98 MB/s | 3123205 | 3083 | 1.7× |
| Stdlib | 17382585 | 129.50 MB/s | 3123393 | 3095 | 1.0× |

## bench/canada_geometry — 270403 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 184834 | 1462.95 MB/s | 397297 | 567 | 12.2× |
| Lightning | 188434 | 1435.00 MB/s | 397298 | 567 | 12.0× |
| LightningArena | 262484 | 1030.17 MB/s | 397297 | 567 | 8.6× |
| SonicFastest | 480630 | 562.60 MB/s | 489722 | 968 | 4.7× |
| Sonic | 481185 | 561.95 MB/s | 488297 | 968 | 4.7× |
| LightningDecodeAny | 717592 | 376.82 MB/s | 747076 | 8123 | 3.2× |
| Goccy | 1039566 | 260.11 MB/s | 541725 | 8122 | 2.2× |
| Easyjson | 1056619 | 255.91 MB/s | 330272 | 749 | 2.1× |
| JSONV2 | 1316434 | 205.41 MB/s | 348150 | 1628 | 1.7× |
| Stdlib | 2264051 | 119.43 MB/s | 348544 | 1641 | 1.0× |

## bench/citm_catalog — 1727204 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 791830 | 2181.28 MB/s | 765560 | 2798 | 12.5× |
| Lightning | 813428 | 2123.36 MB/s | 768032 | 2798 | 12.1× |
| LightningArena | 818815 | 2109.39 MB/s | 775192 | 2444 | 12.0× |
| Sonic | 1619096 | 1066.77 MB/s | 2807169 | 4020 | 6.1× |
| SonicFastest | 1631105 | 1058.92 MB/s | 2720539 | 4020 | 6.0× |
| Goccy | 1740458 | 992.38 MB/s | 2581664 | 14604 | 5.7× |
| LightningDecodeAny | 2579031 | 193.99 MB/s | 4165991 | 26053 | 3.8× |
| JSONV2 | 2590237 | 666.81 MB/s | 1011628 | 7594 | 3.8× |
| Easyjson | 3721475 | 464.12 MB/s | 972032 | 5389 | 2.6× |
| Stdlib | 9859292 | 175.19 MB/s | 1234448 | 17027 | 1.0× |

## bench/cloudflare-compact — 1812 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 844 | 2147.41 MB/s | 0 | 0 | 11.6× |
| Lightning | 848 | 2137.70 MB/s | 0 | 0 | 11.5× |
| LightningDestructive | 860 | 2106.15 MB/s | 0 | 0 | 11.3× |
| Easyjson | 1824 | 993.24 MB/s | 24 | 1 | 5.4× |
| Goccy | 1991 | 909.95 MB/s | 2608 | 4 | 4.9× |
| LightningDecodeAny | 3038 | 596.14 MB/s | 4496 | 19 | 3.2× |
| Sonic | 4556 | 397.68 MB/s | 3888 | 40 | 2.1× |
| SonicFastest | 4597 | 394.13 MB/s | 3886 | 40 | 2.1× |
| JSONV2 | 4843 | 374.14 MB/s | 640 | 6 | 2.0× |
| Stdlib | 9759 | 185.67 MB/s | 928 | 16 | 1.0× |

## bench/cloudflare-nocopy — 1812 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 849 | 2134.71 MB/s | 0 | 0 | 11.5× |
| Lightning | 849 | 2133.97 MB/s | 0 | 0 | 11.5× |
| LightningDestructive | 871 | 2081.13 MB/s | 0 | 0 | 11.2× |
| Easyjson | 1823 | 993.94 MB/s | 24 | 1 | 5.4× |
| Goccy | 2002 | 904.94 MB/s | 2608 | 4 | 4.9× |
| LightningDecodeAny | 3036 | 596.42 MB/s | 4496 | 19 | 3.2× |
| SonicFastest | 4582 | 395.49 MB/s | 3860 | 40 | 2.1× |
| Sonic | 4599 | 393.98 MB/s | 3868 | 40 | 2.1× |
| JSONV2 | 4805 | 377.10 MB/s | 640 | 6 | 2.0× |
| Stdlib | 9765 | 185.56 MB/s | 928 | 16 | 1.0× |

## bench/cloudflare — 1812 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 964 | 1880.00 MB/s | 144 | 10 | 10.1× |
| LightningArena | 964 | 1879.90 MB/s | 144 | 10 | 10.1× |
| Lightning | 965 | 1878.40 MB/s | 144 | 10 | 10.1× |
| Easyjson | 2039 | 888.76 MB/s | 144 | 10 | 4.8× |
| Goccy | 2058 | 880.50 MB/s | 2600 | 5 | 4.7× |
| LightningDecodeAny | 3062 | 591.41 MB/s | 4496 | 19 | 3.2× |
| Sonic | 4654 | 389.36 MB/s | 3829 | 42 | 2.1× |
| SonicFastest | 4685 | 386.77 MB/s | 3817 | 42 | 2.1× |
| JSONV2 | 4978 | 364.00 MB/s | 632 | 7 | 2.0× |
| Stdlib | 9711 | 186.59 MB/s | 920 | 17 | 1.0× |

## bench/float-array-slow — 494 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 505 | 978.84 MB/s | 160 | 1 | 7.2× |
| LightningDestructive | 513 | 963.14 MB/s | 160 | 1 | 7.1× |
| LightningDecodeAny | 811 | 608.16 MB/s | 850 | 4 | 4.5× |
| SonicFastest | 942 | 524.13 MB/s | 1031 | 6 | 3.9× |
| Sonic | 946 | 522.22 MB/s | 1029 | 6 | 3.9× |
| LightningArena | 1142 | 432.39 MB/s | 4120 | 2 | 3.2× |
| Easyjson | 1385 | 356.74 MB/s | 448 | 3 | 2.6× |
| Goccy | 1523 | 324.32 MB/s | 856 | 23 | 2.4× |
| JSONV2 | 1831 | 269.75 MB/s | 528 | 7 | 2.0× |
| Stdlib | 3645 | 135.54 MB/s | 760 | 12 | 1.0× |

## bench/float-array — 230 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 240 | 960.20 MB/s | 160 | 1 | 10.8× |
| LightningDestructive | 243 | 946.41 MB/s | 160 | 1 | 10.6× |
| LightningDecodeAny | 532 | 430.75 MB/s | 850 | 4 | 4.9× |
| SonicFastest | 678 | 339.30 MB/s | 685 | 6 | 3.8× |
| Sonic | 683 | 336.64 MB/s | 684 | 6 | 3.8× |
| LightningArena | 916 | 251.11 MB/s | 4120 | 2 | 2.8× |
| Easyjson | 931 | 246.97 MB/s | 448 | 3 | 2.8× |
| Goccy | 1032 | 222.83 MB/s | 584 | 23 | 2.5× |
| JSONV2 | 1424 | 161.54 MB/s | 528 | 7 | 1.8× |
| Stdlib | 2582 | 89.07 MB/s | 760 | 12 | 1.0× |

## bench/github_events — 65132 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 40625 | 1603.26 MB/s | 96490 | 54 | 9.6× |
| LightningArena | 42186 | 1543.93 MB/s | 102950 | 55 | 9.3× |
| Lightning | 42313 | 1539.31 MB/s | 102941 | 55 | 9.2× |
| Sonic | 78046 | 834.53 MB/s | 160690 | 75 | 5.0× |
| SonicFastest | 78495 | 829.76 MB/s | 161479 | 75 | 5.0× |
| LightningDecodeAny | 89731 | 594.32 MB/s | 140095 | 660 | 4.4× |
| Goccy | 103555 | 628.96 MB/s | 227882 | 134 | 3.8× |
| JSONV2 | 144383 | 451.11 MB/s | 206658 | 607 | 2.7× |
| Stdlib | 390759 | 166.68 MB/s | 214617 | 842 | 1.0× |

## bench/golang_source — 1940472 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 1885405 | 1029.21 MB/s | 2185297 | 1350 | 8.3× |
| LightningArena | 1915319 | 1013.13 MB/s | 2185299 | 1350 | 8.2× |
| Lightning | 1956869 | 991.62 MB/s | 2185300 | 1350 | 8.0× |
| Goccy | 3230724 | 600.63 MB/s | 4063510 | 13509 | 4.9× |
| SonicFastest | 3693585 | 525.36 MB/s | 14610796 | 1407 | 4.3× |
| Sonic | 3710998 | 522.90 MB/s | 14608253 | 1407 | 4.2× |
| LightningDecodeAny | 5171908 | 375.19 MB/s | 5603223 | 28383 | 3.0× |
| Easyjson | 5393674 | 359.77 MB/s | 3871265 | 15043 | 2.9× |
| JSONV2 | 6748541 | 287.54 MB/s | 3237221 | 13947 | 2.3× |
| Stdlib | 15725538 | 123.40 MB/s | 3551319 | 27166 | 1.0× |

## bench/gsoc_2018 — 3327831 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 754440 | 4411.00 MB/s | 351704 | 1286 | 21.4× |
| LightningArena | 1002065 | 3320.97 MB/s | 2434378 | 1413 | 16.1× |
| Lightning | 1004323 | 3313.51 MB/s | 2434411 | 1413 | 16.1× |
| LightningDecodeAny | 1866357 | 1646.93 MB/s | 4562349 | 15483 | 8.6× |
| Sonic | 2116787 | 1572.11 MB/s | 6774764 | 4248 | 7.6× |
| SonicFastest | 2120793 | 1569.14 MB/s | 6809230 | 4248 | 7.6× |
| Goccy | 3428188 | 970.73 MB/s | 3948908 | 3816 | 4.7× |
| JSONV2 | 5339998 | 623.19 MB/s | 5364517 | 13243 | 3.0× |
| Stdlib | 16121935 | 206.42 MB/s | 5565607 | 20690 | 1.0× |

## bench/instruments — 220346 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 154883 | 1422.66 MB/s | 111002 | 207 | 9.0× |
| Lightning | 157341 | 1400.44 MB/s | 111223 | 207 | 8.8× |
| LightningArena | 157411 | 1399.82 MB/s | 111204 | 207 | 8.8× |
| SonicFastest | 302158 | 729.24 MB/s | 323845 | 398 | 4.6× |
| Sonic | 303340 | 726.40 MB/s | 331931 | 398 | 4.6× |
| Goccy | 310423 | 709.82 MB/s | 365988 | 1068 | 4.5× |
| JSONV2 | 431711 | 510.40 MB/s | 129742 | 470 | 3.2× |
| LightningDecodeAny | 439528 | 246.43 MB/s | 607030 | 2991 | 3.2× |
| Easyjson | 447590 | 492.29 MB/s | 130512 | 245 | 3.1× |
| Stdlib | 1390610 | 158.45 MB/s | 131240 | 619 | 1.0× |

## bench/large-json — 8100039 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 7921526 | 1022.54 MB/s | 8109652 | 20809 | 7.6× |
| LightningDestructive | 8185601 | 989.55 MB/s | 8109648 | 20809 | 7.4× |
| LightningArena | 8597438 | 942.15 MB/s | 8109648 | 20809 | 7.0× |
| SonicFastest | 13875179 | 583.78 MB/s | 70920413 | 40014 | 4.3× |
| Sonic | 14089405 | 574.90 MB/s | 70884857 | 40014 | 4.3× |
| LightningDecodeAny | 16417123 | 316.93 MB/s | 24906604 | 194759 | 3.7× |
| Goccy | 16422799 | 493.22 MB/s | 17007316 | 107147 | 3.7× |
| Easyjson | 23876349 | 339.25 MB/s | 15059618 | 41643 | 2.5× |
| JSONV2 | 27044275 | 299.51 MB/s | 15233715 | 78972 | 2.2× |
| Stdlib | 60226293 | 134.49 MB/s | 15665066 | 150647 | 1.0× |

## bench/marine_ik — 2983466 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 2352378 | 1268.28 MB/s | 3780459 | 1514 | 13.4× |
| LightningDestructive | 2593471 | 1150.38 MB/s | 3758857 | 29356 | 12.2× |
| Lightning | 2690633 | 1108.83 MB/s | 3758860 | 29356 | 11.7× |
| Sonic | 6436381 | 463.53 MB/s | 26704413 | 56760 | 4.9× |
| SonicFastest | 6500582 | 458.95 MB/s | 26684676 | 56760 | 4.9× |
| LightningDecodeAny | 7204955 | 254.57 MB/s | 15778515 | 61764 | 4.4× |
| Goccy | 11045336 | 270.11 MB/s | 10269087 | 273637 | 2.9× |
| Easyjson | 12347203 | 241.63 MB/s | 9479441 | 30115 | 2.6× |
| JSONV2 | 15549499 | 191.87 MB/s | 9257132 | 86278 | 2.0× |
| Stdlib | 31545176 | 94.58 MB/s | 9258090 | 86317 | 1.0× |

## bench/mesh — 723597 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 487062 | 1485.64 MB/s | 721952 | 29 | 15.8× |
| LightningDestructive | 511440 | 1414.82 MB/s | 713297 | 3610 | 15.0× |
| Lightning | 537390 | 1346.50 MB/s | 713293 | 3610 | 14.3× |
| LightningDecodeAny | 1011778 | 643.00 MB/s | 1987414 | 4796 | 7.6× |
| SonicFastest | 1297603 | 557.64 MB/s | 3184086 | 7226 | 5.9× |
| Sonic | 1297789 | 557.56 MB/s | 3158296 | 7226 | 5.9× |
| Easyjson | 3136123 | 230.73 MB/s | 2847909 | 3698 | 2.5× |
| Goccy | 3426523 | 211.18 MB/s | 2925380 | 80280 | 2.2× |
| JSONV2 | 3710674 | 195.00 MB/s | 2704639 | 7318 | 2.1× |
| Stdlib | 7687692 | 94.12 MB/s | 2704553 | 7324 | 1.0× |

## bench/mesh_pretty — 1577353 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 788133 | 2001.38 MB/s | 721956 | 29 | 13.7× |
| LightningDestructive | 829995 | 1900.44 MB/s | 713297 | 3610 | 13.0× |
| Lightning | 832300 | 1895.17 MB/s | 713292 | 3610 | 13.0× |
| LightningDecodeAny | 969135 | 777.39 MB/s | 1993380 | 4807 | 11.2× |
| Sonic | 1791237 | 880.59 MB/s | 5789444 | 7226 | 6.0× |
| SonicFastest | 1805268 | 873.75 MB/s | 5796906 | 7226 | 6.0× |
| Goccy | 4089524 | 385.71 MB/s | 3543384 | 80266 | 2.6× |
| JSONV2 | 4227113 | 373.15 MB/s | 2704592 | 7318 | 2.6× |
| Easyjson | 4558598 | 346.02 MB/s | 2847907 | 3698 | 2.4× |
| Stdlib | 10831183 | 145.63 MB/s | 2704547 | 7324 | 1.0× |

## bench/numbers — 150124 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 48328 | 3106.33 MB/s | 81920 | 1 | 26.2× |
| Lightning | 48506 | 3094.94 MB/s | 81920 | 1 | 26.1× |
| LightningArena | 48970 | 3065.66 MB/s | 81920 | 1 | 25.9× |
| LightningDecodeAny | 96058 | 1562.82 MB/s | 243956 | 158 | 13.2× |
| Sonic | 211014 | 711.44 MB/s | 260937 | 6 | 6.0× |
| SonicFastest | 211427 | 710.05 MB/s | 262262 | 6 | 6.0× |
| Goccy | 648369 | 231.54 MB/s | 322950 | 10004 | 2.0× |
| JSONV2 | 698863 | 214.81 MB/s | 357715 | 20 | 1.8× |
| Stdlib | 1267874 | 118.41 MB/s | 357800 | 22 | 1.0× |

## bench/payload_large — 28117 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 23628 | 1190.01 MB/s | 29088 | 101 | 8.8× |
| Lightning | 24175 | 1163.06 MB/s | 29242 | 101 | 8.6× |
| LightningArena | 24234 | 1160.23 MB/s | 29243 | 101 | 8.6× |
| Easyjson | 48305 | 582.07 MB/s | 32304 | 138 | 4.3× |
| Goccy | 50222 | 559.85 MB/s | 59194 | 188 | 4.1× |
| SonicFastest | 50802 | 553.47 MB/s | 46355 | 103 | 4.1× |
| Sonic | 51007 | 551.23 MB/s | 46851 | 103 | 4.1× |
| LightningDecodeAny | 69738 | 403.18 MB/s | 93050 | 438 | 3.0× |
| JSONV2 | 83285 | 337.60 MB/s | 36896 | 242 | 2.5× |
| Stdlib | 207931 | 135.22 MB/s | 43968 | 513 | 1.0× |

## bench/payload_medium — 2328 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 1516 | 1535.58 MB/s | 32 | 1 | 10.3× |
| Lightning | 1518 | 1533.65 MB/s | 32 | 1 | 10.3× |
| LightningDestructive | 1548 | 1504.22 MB/s | 32 | 1 | 10.1× |
| Goccy | 2872 | 810.65 MB/s | 3649 | 4 | 5.4× |
| Easyjson | 3501 | 664.96 MB/s | 192 | 2 | 4.5× |
| Sonic | 4356 | 534.41 MB/s | 4403 | 6 | 3.6× |
| SonicFastest | 4365 | 533.38 MB/s | 4414 | 6 | 3.6× |
| JSONV2 | 4976 | 467.87 MB/s | 1000 | 6 | 3.1× |
| LightningDecodeAny | 5399 | 312.09 MB/s | 8133 | 45 | 2.9× |
| Stdlib | 15596 | 149.27 MB/s | 2288 | 46 | 1.0× |

## bench/payload_small — 189 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 180 | 1052.80 MB/s | 0 | 0 | 9.6× |
| LightningArena | 180 | 1050.98 MB/s | 0 | 0 | 9.6× |
| LightningDestructive | 180 | 1046.97 MB/s | 0 | 0 | 9.6× |
| Goccy | 281 | 673.65 MB/s | 304 | 2 | 6.2× |
| Easyjson | 396 | 476.74 MB/s | 0 | 0 | 4.4× |
| LightningDecodeAny | 566 | 236.75 MB/s | 830 | 4 | 3.1× |
| JSONV2 | 629 | 300.50 MB/s | 112 | 1 | 2.7× |
| SonicFastest | 634 | 297.93 MB/s | 514 | 4 | 2.7× |
| Sonic | 635 | 297.53 MB/s | 516 | 4 | 2.7× |
| Stdlib | 1727 | 109.43 MB/s | 416 | 9 | 1.0× |

## bench/pretty — 2191 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 1111 | 1971.94 MB/s | 0 | 0 | 10.2× |
| Lightning | 1114 | 1967.04 MB/s | 0 | 0 | 10.2× |
| LightningDestructive | 1135 | 1930.80 MB/s | 0 | 0 | 10.0× |
| Goccy | 2178 | 1005.91 MB/s | 2864 | 4 | 5.2× |
| Easyjson | 2463 | 889.67 MB/s | 24 | 1 | 4.6× |
| LightningDecodeAny | 3053 | 593.28 MB/s | 4496 | 19 | 3.7× |
| JSONV2 | 4970 | 440.84 MB/s | 640 | 6 | 2.3× |
| SonicFastest | 5013 | 437.02 MB/s | 4048 | 40 | 2.3× |
| Sonic | 5023 | 436.23 MB/s | 4069 | 40 | 2.3× |
| Stdlib | 11314 | 193.66 MB/s | 928 | 16 | 1.0× |

## bench/random — 510476 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 496551 | 1028.04 MB/s | 318401 | 1005 | 8.5× |
| LightningArena | 496769 | 1027.59 MB/s | 318401 | 1005 | 8.5× |
| LightningDestructive | 498505 | 1024.01 MB/s | 318400 | 1005 | 8.5× |
| Goccy | 816119 | 625.49 MB/s | 1136794 | 5006 | 5.2× |
| SonicFastest | 948605 | 538.13 MB/s | 922251 | 2006 | 4.5× |
| Sonic | 950216 | 537.22 MB/s | 917722 | 2006 | 4.5× |
| Easyjson | 1156157 | 441.53 MB/s | 863779 | 3012 | 3.7× |
| LightningDecodeAny | 1623918 | 284.17 MB/s | 2261562 | 11609 | 2.6× |
| JSONV2 | 2086910 | 244.61 MB/s | 1076005 | 12646 | 2.0× |
| Stdlib | 4245373 | 120.24 MB/s | 1162118 | 16023 | 1.0× |

## bench/skip-heavy — 19789 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 461 | 42941.99 MB/s | 0 | 0 | 208.1× |
| LightningArena | 461 | 42911.04 MB/s | 0 | 0 | 207.9× |
| LightningDestructive | 472 | 41915.07 MB/s | 0 | 0 | 203.1× |
| Goccy | 14559 | 1359.26 MB/s | 20491 | 2 | 6.6× |
| LightningDecodeAny | 15344 | 1289.63 MB/s | 49181 | 35 | 6.2× |
| SonicFastest | 18673 | 1059.74 MB/s | 21879 | 4 | 5.1× |
| Sonic | 18705 | 1057.95 MB/s | 21954 | 4 | 5.1× |
| JSONV2 | 20444 | 967.96 MB/s | 8 | 1 | 4.7× |
| Easyjson | 73342 | 269.82 MB/s | 0 | 0 | 1.3× |
| Stdlib | 95882 | 206.39 MB/s | 240 | 6 | 1.0× |

## bench/string_unicode — 18124 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 1707 | 10615.30 MB/s | 0 | 0 | 47.2× |
| LightningArena | 1779 | 10187.58 MB/s | 405 | 0 | 45.3× |
| Lightning | 1780 | 10179.75 MB/s | 405 | 0 | 45.3× |
| Easyjson | 3225 | 5620.43 MB/s | 432 | 2 | 25.0× |
| Sonic | 8142 | 2226.10 MB/s | 22904 | 6 | 9.9× |
| SonicFastest | 8292 | 2185.83 MB/s | 23085 | 6 | 9.7× |
| LightningDecodeAny | 9536 | 1875.28 MB/s | 23924 | 135 | 8.5× |
| Goccy | 12924 | 1402.39 MB/s | 19459 | 2 | 6.2× |
| JSONV2 | 31689 | 571.94 MB/s | 16499 | 50 | 2.5× |
| Stdlib | 80633 | 224.77 MB/s | 19320 | 67 | 1.0× |

## bench/synthea_fhir — 2008494 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 1561820 | 1286.00 MB/s | 3089565 | 6821 | 8.3× |
| Lightning | 1664847 | 1206.41 MB/s | 3096411 | 6822 | 7.8× |
| LightningArena | 1669097 | 1203.34 MB/s | 3099846 | 6700 | 7.8× |
| Goccy | 2753209 | 729.51 MB/s | 5412439 | 15832 | 4.7× |
| SonicFastest | 3406841 | 589.55 MB/s | 10928011 | 13683 | 3.8× |
| Sonic | 3413208 | 588.45 MB/s | 10957868 | 13683 | 3.8× |
| Easyjson | 3945322 | 509.08 MB/s | 2981484 | 7439 | 3.3× |
| LightningDecodeAny | 4058143 | 281.48 MB/s | 6683254 | 45053 | 3.2× |
| JSONV2 | 4224495 | 475.44 MB/s | 3173683 | 14563 | 3.1× |
| Stdlib | 12973802 | 154.81 MB/s | 3589317 | 29340 | 1.0× |

## bench/time-array — 549 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 615 | 892.18 MB/s | 480 | 1 | 6.3× |
| LightningDestructive | 617 | 889.26 MB/s | 480 | 1 | 6.2× |
| Lightning | 620 | 885.27 MB/s | 480 | 1 | 6.2× |
| LightningDecodeAny | 757 | 723.54 MB/s | 1482 | 4 | 5.1× |
| Easyjson | 1490 | 368.55 MB/s | 1616 | 5 | 2.6× |
| Sonic | 2040 | 269.08 MB/s | 2006 | 26 | 1.9× |
| SonicFastest | 2047 | 268.20 MB/s | 2010 | 26 | 1.9× |
| JSONV2 | 2060 | 266.47 MB/s | 1664 | 7 | 1.9× |
| Goccy | 2107 | 260.61 MB/s | 2128 | 43 | 1.8× |
| Stdlib | 3851 | 142.55 MB/s | 1896 | 12 | 1.0× |

## bench/twitter_status — 631514 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 344067 | 1835.44 MB/s | 399945 | 478 | 11.1× |
| Lightning | 378844 | 1666.95 MB/s | 447593 | 482 | 10.1× |
| LightningArena | 382057 | 1652.93 MB/s | 451595 | 338 | 10.0× |
| Goccy | 742885 | 850.08 MB/s | 984401 | 1201 | 5.1× |
| Sonic | 765347 | 825.13 MB/s | 990982 | 1102 | 5.0× |
| SonicFastest | 767705 | 822.60 MB/s | 993606 | 1102 | 5.0× |
| Easyjson | 894872 | 705.70 MB/s | 422505 | 936 | 4.3× |
| LightningDecodeAny | 1038245 | 449.71 MB/s | 1307724 | 7412 | 3.7× |
| JSONV2 | 1308767 | 482.53 MB/s | 571622 | 3144 | 2.9× |
| Stdlib | 3816621 | 165.46 MB/s | 654666 | 6472 | 1.0× |

## bench/twitterescaped — 562408 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 439090 | 1280.85 MB/s | 390595 | 329 | 8.5× |
| Lightning | 491368 | 1144.58 MB/s | 506882 | 337 | 7.6× |
| LightningArena | 491783 | 1143.61 MB/s | 510162 | 191 | 7.6× |
| SonicFastest | 724581 | 776.18 MB/s | 929191 | 1476 | 5.1× |
| Sonic | 729830 | 770.60 MB/s | 943147 | 1476 | 5.1× |
| Goccy | 922967 | 609.35 MB/s | 1031197 | 1029 | 4.0× |
| LightningDecodeAny | 1171393 | 480.12 MB/s | 1308575 | 7559 | 3.2× |
| Easyjson | 1299857 | 432.67 MB/s | 775154 | 1254 | 2.9× |
| JSONV2 | 1778416 | 316.24 MB/s | 927459 | 3482 | 2.1× |
| Stdlib | 3721282 | 151.13 MB/s | 1011671 | 6763 | 1.0× |

## bench/update_center — 533178 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 459632 | 1160.01 MB/s | 333416 | 2084 | 8.5× |
| Lightning | 485355 | 1098.53 MB/s | 368073 | 2086 | 8.1× |
| LightningArena | 489476 | 1089.28 MB/s | 368042 | 2086 | 8.0× |
| Easyjson | 870092 | 612.78 MB/s | 428362 | 3273 | 4.5× |
| Sonic | 902117 | 591.03 MB/s | 1038956 | 4351 | 4.3× |
| SonicFastest | 902285 | 590.92 MB/s | 1029484 | 4351 | 4.3× |
| Goccy | 908973 | 586.57 MB/s | 1167252 | 5409 | 4.3× |
| LightningDecodeAny | 1444303 | 369.16 MB/s | 1897142 | 10201 | 2.7× |
| JSONV2 | 1717926 | 310.36 MB/s | 745463 | 13288 | 2.3× |
| Stdlib | 3912318 | 136.28 MB/s | 798693 | 17133 | 1.0× |
