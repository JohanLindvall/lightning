# JSON Deserialization Benchmarks

- generated 2027-01-01T14:02:22Z
- go version go1.26.12 linux/amd64
- cpu: AMD EPYC 7763 64-Core Processor (4 cores)

Lower ns/op is better; throughput (MB/s) and allocations are reported by `-benchmem`. **Speedup** is relative to the `encoding/json` (Stdlib) baseline.

## bench/apache_builds — 127275 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 81886 | 1554.29 MB/s | 49883 | 2 | 16.1× |
| LightningDestructive | 82934 | 1534.65 MB/s | 49280 | 2 | 15.9× |
| Lightning | 83568 | 1523.02 MB/s | 49897 | 2 | 15.8× |
| Sonic | 199550 | 637.81 MB/s | 214320 | 15 | 6.6× |
| SonicFastest | 201182 | 632.64 MB/s | 214600 | 15 | 6.6× |
| Easyjson | 241556 | 526.90 MB/s | 122864 | 14 | 5.5× |
| Goccy | 250975 | 507.12 MB/s | 225044 | 884 | 5.3× |
| LightningDecodeAny | 347195 | 272.62 MB/s | 423624 | 1892 | 3.8× |
| JSONV2 | 455938 | 279.15 MB/s | 195128 | 1805 | 2.9× |
| Stdlib | 1320665 | 96.37 MB/s | 199696 | 2661 | 1.0× |

## bench/canada — 2251051 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 1943554 | 1158.21 MB/s | 2532848 | 1143 | 16.2× |
| Lightning | 2018933 | 1114.97 MB/s | 2532850 | 1143 | 15.6× |
| LightningArena | 2332782 | 964.96 MB/s | 2532848 | 1143 | 13.5× |
| SonicFastest | 5204700 | 432.50 MB/s | 4871650 | 2584 | 6.0× |
| Sonic | 5264466 | 427.59 MB/s | 4869715 | 2584 | 6.0× |
| LightningDecodeAny | 6132614 | 367.06 MB/s | 5646418 | 58759 | 5.1× |
| Goccy | 12378329 | 181.85 MB/s | 4195159 | 56535 | 2.5× |
| Easyjson | 13424540 | 167.68 MB/s | 3099809 | 2120 | 2.3× |
| JSONV2 | 17164551 | 131.15 MB/s | 3123188 | 3083 | 1.8× |
| Stdlib | 31458375 | 71.56 MB/s | 3123392 | 3095 | 1.0× |

## bench/canada_geometry — 270403 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 324453 | 833.41 MB/s | 397296 | 567 | 12.6× |
| LightningDestructive | 338413 | 799.03 MB/s | 397296 | 567 | 12.0× |
| LightningArena | 370658 | 729.52 MB/s | 397296 | 567 | 11.0× |
| Sonic | 756575 | 357.40 MB/s | 642078 | 1147 | 5.4× |
| SonicFastest | 758760 | 356.37 MB/s | 642587 | 1147 | 5.4× |
| LightningDecodeAny | 925428 | 292.19 MB/s | 747152 | 8124 | 4.4× |
| Goccy | 1703073 | 158.77 MB/s | 542503 | 8122 | 2.4× |
| Easyjson | 1740919 | 155.32 MB/s | 330272 | 749 | 2.3× |
| JSONV2 | 2363897 | 114.39 MB/s | 348160 | 1628 | 1.7× |
| Stdlib | 4073724 | 66.38 MB/s | 348544 | 1641 | 1.0× |

## bench/citm_catalog — 1727204 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 919875 | 1877.65 MB/s | 765560 | 2798 | 18.9× |
| LightningArena | 944708 | 1828.29 MB/s | 775125 | 2444 | 18.4× |
| Lightning | 966993 | 1786.16 MB/s | 767952 | 2798 | 18.0× |
| SonicFastest | 2175596 | 793.90 MB/s | 2694628 | 5547 | 8.0× |
| Sonic | 2198577 | 785.60 MB/s | 2694699 | 5547 | 7.9× |
| Goccy | 2951763 | 585.14 MB/s | 2581539 | 14604 | 5.9× |
| LightningDecodeAny | 3350836 | 149.31 MB/s | 4165523 | 26053 | 5.2× |
| Easyjson | 4024690 | 429.15 MB/s | 972032 | 5389 | 4.3× |
| JSONV2 | 4571200 | 377.84 MB/s | 1011613 | 7594 | 3.8× |
| Stdlib | 17361429 | 99.49 MB/s | 1234448 | 17027 | 1.0× |

## bench/cloudflare-compact — 1812 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 697 | 2599.88 MB/s | 0 | 0 | 23.5× |
| Lightning | 700 | 2588.51 MB/s | 0 | 0 | 23.4× |
| LightningDestructive | 741 | 2445.28 MB/s | 0 | 0 | 22.1× |
| Easyjson | 2897 | 625.44 MB/s | 24 | 1 | 5.7× |
| Goccy | 3214 | 563.73 MB/s | 2608 | 4 | 5.1× |
| LightningDecodeAny | 4724 | 383.34 MB/s | 4497 | 19 | 3.5× |
| SonicFastest | 6207 | 291.93 MB/s | 3348 | 38 | 2.6× |
| Sonic | 6468 | 280.17 MB/s | 3345 | 38 | 2.5× |
| JSONV2 | 8173 | 221.70 MB/s | 640 | 6 | 2.0× |
| Stdlib | 16406 | 110.45 MB/s | 928 | 16 | 1.0× |

## bench/cloudflare-nocopy — 1812 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 710 | 2551.88 MB/s | 0 | 0 | 23.2× |
| LightningArena | 718 | 2524.81 MB/s | 0 | 0 | 23.0× |
| LightningDestructive | 760 | 2384.10 MB/s | 0 | 0 | 21.7× |
| Easyjson | 2978 | 608.51 MB/s | 24 | 1 | 5.5× |
| Goccy | 3176 | 570.44 MB/s | 2608 | 4 | 5.2× |
| LightningDecodeAny | 4685 | 386.58 MB/s | 4497 | 19 | 3.5× |
| SonicFastest | 6166 | 293.85 MB/s | 3344 | 38 | 2.7× |
| Sonic | 6795 | 266.65 MB/s | 3345 | 38 | 2.4× |
| JSONV2 | 8045 | 225.24 MB/s | 640 | 6 | 2.0× |
| Stdlib | 16490 | 109.89 MB/s | 928 | 16 | 1.0× |

## bench/cloudflare — 1812 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 962 | 1883.38 MB/s | 144 | 10 | 17.3× |
| Lightning | 980 | 1849.56 MB/s | 144 | 10 | 17.0× |
| LightningDestructive | 1005 | 1803.52 MB/s | 144 | 10 | 16.6× |
| Easyjson | 3341 | 542.38 MB/s | 144 | 10 | 5.0× |
| Goccy | 3439 | 526.96 MB/s | 2600 | 5 | 4.8× |
| LightningDecodeAny | 4676 | 387.29 MB/s | 4497 | 19 | 3.6× |
| SonicFastest | 6482 | 279.55 MB/s | 3371 | 40 | 2.6× |
| Sonic | 6682 | 271.18 MB/s | 3374 | 40 | 2.5× |
| JSONV2 | 8484 | 213.58 MB/s | 632 | 7 | 2.0× |
| Stdlib | 16672 | 108.68 MB/s | 920 | 17 | 1.0× |

## bench/float-array-slow — 494 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 677 | 729.89 MB/s | 160 | 1 | 10.1× |
| LightningDestructive | 681 | 724.97 MB/s | 160 | 1 | 10.0× |
| LightningDecodeAny | 1166 | 422.72 MB/s | 850 | 4 | 5.9× |
| SonicFastest | 1272 | 388.40 MB/s | 1076 | 8 | 5.4× |
| Sonic | 1277 | 386.84 MB/s | 1076 | 8 | 5.4× |
| LightningArena | 1639 | 301.33 MB/s | 4120 | 2 | 4.2× |
| Goccy | 2498 | 197.76 MB/s | 856 | 23 | 2.7× |
| Easyjson | 2525 | 195.65 MB/s | 448 | 3 | 2.7× |
| JSONV2 | 3369 | 146.61 MB/s | 528 | 7 | 2.0× |
| Stdlib | 6845 | 72.17 MB/s | 760 | 12 | 1.0× |

## bench/float-array — 230 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 276 | 834.20 MB/s | 160 | 1 | 18.0× |
| Lightning | 279 | 823.96 MB/s | 160 | 1 | 17.8× |
| LightningDecodeAny | 746 | 307.06 MB/s | 850 | 4 | 6.7× |
| SonicFastest | 918 | 250.59 MB/s | 800 | 8 | 5.4× |
| Sonic | 918 | 250.48 MB/s | 801 | 8 | 5.4× |
| LightningArena | 1198 | 191.92 MB/s | 4120 | 2 | 4.2× |
| Easyjson | 1635 | 140.69 MB/s | 448 | 3 | 3.0× |
| Goccy | 1729 | 133.06 MB/s | 584 | 23 | 2.9× |
| JSONV2 | 2673 | 86.06 MB/s | 528 | 7 | 1.9× |
| Stdlib | 4975 | 46.23 MB/s | 760 | 12 | 1.0× |

## bench/github_events — 65132 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 59247 | 1099.32 MB/s | 103336 | 56 | 11.6× |
| Lightning | 59851 | 1088.24 MB/s | 103246 | 56 | 11.5× |
| LightningDestructive | 63131 | 1031.69 MB/s | 96596 | 54 | 10.9× |
| LightningDecodeAny | 125874 | 423.67 MB/s | 140370 | 661 | 5.4× |
| Sonic | 144927 | 449.41 MB/s | 235622 | 65 | 4.7× |
| SonicFastest | 148851 | 437.56 MB/s | 235714 | 65 | 4.6× |
| Goccy | 186925 | 348.44 MB/s | 228531 | 134 | 3.7× |
| JSONV2 | 270446 | 240.83 MB/s | 206661 | 607 | 2.5× |
| Stdlib | 685726 | 94.98 MB/s | 214617 | 842 | 1.0× |

## bench/golang_source — 1940472 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 2076149 | 934.65 MB/s | 2185297 | 1350 | 13.7× |
| LightningArena | 2114028 | 917.90 MB/s | 2185297 | 1350 | 13.5× |
| Lightning | 2140232 | 906.66 MB/s | 2185297 | 1350 | 13.3× |
| SonicFastest | 4917247 | 394.63 MB/s | 4882481 | 1736 | 5.8× |
| Sonic | 4935623 | 393.16 MB/s | 4881551 | 1736 | 5.8× |
| Goccy | 5065775 | 383.06 MB/s | 4063290 | 13509 | 5.6× |
| LightningDecodeAny | 7269235 | 266.94 MB/s | 5603215 | 28383 | 3.9× |
| Easyjson | 8494880 | 228.43 MB/s | 3871265 | 15043 | 3.4× |
| JSONV2 | 13379784 | 145.03 MB/s | 3237188 | 13947 | 2.1× |
| Stdlib | 28491473 | 68.11 MB/s | 3551317 | 27166 | 1.0× |

## bench/gsoc_2018 — 3327831 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 912172 | 3648.25 MB/s | 351704 | 1286 | 26.6× |
| Lightning | 1351830 | 2461.72 MB/s | 2434797 | 1413 | 18.0× |
| LightningArena | 1363785 | 2440.14 MB/s | 2434888 | 1413 | 17.8× |
| SonicFastest | 2032042 | 1637.68 MB/s | 5896519 | 4263 | 11.9× |
| Sonic | 2072502 | 1605.71 MB/s | 5892400 | 4263 | 11.7× |
| LightningDecodeAny | 2638164 | 1165.12 MB/s | 4563292 | 15483 | 9.2× |
| Goccy | 6099353 | 545.60 MB/s | 3948914 | 3817 | 4.0× |
| JSONV2 | 7658610 | 434.52 MB/s | 5364506 | 13243 | 3.2× |
| Stdlib | 24270746 | 137.11 MB/s | 5565607 | 20690 | 1.0× |

## bench/instruments — 220346 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 170172 | 1294.84 MB/s | 111483 | 208 | 14.7× |
| Lightning | 176381 | 1249.26 MB/s | 111480 | 208 | 14.2× |
| LightningDestructive | 177575 | 1240.86 MB/s | 111367 | 207 | 14.1× |
| Sonic | 479792 | 459.25 MB/s | 350294 | 262 | 5.2× |
| SonicFastest | 479882 | 459.17 MB/s | 350284 | 262 | 5.2× |
| Goccy | 481565 | 457.56 MB/s | 363754 | 1066 | 5.2× |
| Easyjson | 633593 | 347.77 MB/s | 130512 | 245 | 4.0× |
| LightningDecodeAny | 642756 | 168.51 MB/s | 607072 | 2992 | 3.9× |
| JSONV2 | 706158 | 312.04 MB/s | 129748 | 470 | 3.5× |
| Stdlib | 2506507 | 87.91 MB/s | 131240 | 619 | 1.0× |

## bench/large-json — 8100039 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 7891156 | 1026.47 MB/s | 8109649 | 20809 | 13.8× |
| Lightning | 8047278 | 1006.56 MB/s | 8109652 | 20809 | 13.5× |
| LightningArena | 8782607 | 922.28 MB/s | 8109648 | 20809 | 12.4× |
| SonicFastest | 18821332 | 430.36 MB/s | 19862536 | 41640 | 5.8× |
| Sonic | 18946436 | 427.52 MB/s | 19862366 | 41640 | 5.7× |
| LightningDecodeAny | 23945238 | 217.29 MB/s | 24907017 | 194759 | 4.5× |
| Goccy | 26178941 | 309.41 MB/s | 19185157 | 107155 | 4.2× |
| Easyjson | 38203396 | 212.02 MB/s | 15059618 | 41643 | 2.9× |
| JSONV2 | 50304277 | 161.02 MB/s | 15233722 | 78972 | 2.2× |
| Stdlib | 108941182 | 74.35 MB/s | 15665071 | 150647 | 1.0× |

## bench/marine_ik — 2983466 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 3351459 | 890.20 MB/s | 3780456 | 1514 | 17.1× |
| LightningDestructive | 3574239 | 834.71 MB/s | 3758856 | 29356 | 16.0× |
| Lightning | 3779619 | 789.36 MB/s | 3758857 | 29356 | 15.2× |
| SonicFastest | 9813332 | 304.02 MB/s | 9131198 | 57804 | 5.8× |
| Sonic | 9818777 | 303.85 MB/s | 9132385 | 57804 | 5.8× |
| LightningDecodeAny | 12324379 | 148.83 MB/s | 15778510 | 61764 | 4.7× |
| Goccy | 18638609 | 160.07 MB/s | 9948217 | 273624 | 3.1× |
| Easyjson | 19263267 | 154.88 MB/s | 9479440 | 30115 | 3.0× |
| JSONV2 | 28132293 | 106.05 MB/s | 9257038 | 86278 | 2.0× |
| Stdlib | 57312818 | 52.06 MB/s | 9258084 | 86317 | 1.0× |

## bench/mesh — 723597 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 635677 | 1138.31 MB/s | 713296 | 3610 | 22.2× |
| LightningArena | 641090 | 1128.70 MB/s | 721952 | 29 | 22.0× |
| Lightning | 666091 | 1086.33 MB/s | 713289 | 3610 | 21.2× |
| LightningDecodeAny | 1778946 | 365.71 MB/s | 1993475 | 4796 | 7.9× |
| SonicFastest | 2059427 | 351.36 MB/s | 2370834 | 3683 | 6.8× |
| Sonic | 2073251 | 349.02 MB/s | 2370457 | 3683 | 6.8× |
| Easyjson | 5352441 | 135.19 MB/s | 2847905 | 3698 | 2.6× |
| Goccy | 5430276 | 133.25 MB/s | 2738768 | 80269 | 2.6× |
| JSONV2 | 6253109 | 115.72 MB/s | 2704704 | 7318 | 2.3× |
| Stdlib | 14091651 | 51.35 MB/s | 2704547 | 7324 | 1.0× |

## bench/mesh_pretty — 1577353 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 899991 | 1752.63 MB/s | 721952 | 29 | 21.6× |
| LightningDestructive | 935125 | 1686.78 MB/s | 713296 | 3610 | 20.8× |
| Lightning | 947981 | 1663.91 MB/s | 713289 | 3610 | 20.5× |
| LightningDecodeAny | 1742722 | 432.31 MB/s | 1993320 | 4807 | 11.2× |
| SonicFastest | 2414433 | 653.30 MB/s | 3221314 | 3683 | 8.1× |
| Sonic | 2423107 | 650.96 MB/s | 3221958 | 3683 | 8.0× |
| Easyjson | 6493514 | 242.91 MB/s | 2847904 | 3698 | 3.0× |
| Goccy | 6751992 | 233.61 MB/s | 3505778 | 80262 | 2.9× |
| JSONV2 | 6992183 | 225.59 MB/s | 2704551 | 7318 | 2.8× |
| Stdlib | 19459776 | 81.06 MB/s | 2704548 | 7324 | 1.0× |

## bench/numbers — 150124 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 78441 | 1913.85 MB/s | 81920 | 1 | 27.6× |
| Lightning | 78814 | 1904.79 MB/s | 81920 | 1 | 27.5× |
| LightningDestructive | 82804 | 1813.01 MB/s | 81920 | 1 | 26.1× |
| LightningDecodeAny | 190800 | 786.80 MB/s | 243977 | 158 | 11.3× |
| Sonic | 390404 | 384.53 MB/s | 408145 | 16 | 5.5× |
| SonicFastest | 411336 | 364.97 MB/s | 408597 | 16 | 5.3× |
| Goccy | 997450 | 150.51 MB/s | 331020 | 10005 | 2.2× |
| JSONV2 | 1233017 | 121.75 MB/s | 357725 | 20 | 1.8× |
| Stdlib | 2164185 | 69.37 MB/s | 357800 | 22 | 1.0× |

## bench/payload_large — 28117 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 28860 | 974.26 MB/s | 29281 | 101 | 12.1× |
| LightningArena | 29455 | 954.57 MB/s | 29282 | 101 | 11.9× |
| LightningDestructive | 29612 | 949.50 MB/s | 29088 | 101 | 11.8× |
| SonicFastest | 61322 | 458.51 MB/s | 59462 | 83 | 5.7× |
| Sonic | 61556 | 456.77 MB/s | 59476 | 83 | 5.7× |
| Goccy | 78828 | 356.69 MB/s | 59212 | 188 | 4.4× |
| Easyjson | 81807 | 343.70 MB/s | 32304 | 138 | 4.3× |
| LightningDecodeAny | 99913 | 281.41 MB/s | 93283 | 438 | 3.5× |
| JSONV2 | 134644 | 208.82 MB/s | 36897 | 242 | 2.6× |
| Stdlib | 349880 | 80.36 MB/s | 43968 | 513 | 1.0× |

## bench/payload_medium — 2328 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 1534 | 1518.09 MB/s | 32 | 1 | 17.1× |
| Lightning | 1599 | 1456.06 MB/s | 32 | 1 | 16.4× |
| LightningDestructive | 1628 | 1430.15 MB/s | 32 | 1 | 16.1× |
| Sonic | 4733 | 491.83 MB/s | 3707 | 4 | 5.5× |
| SonicFastest | 4806 | 484.44 MB/s | 3704 | 4 | 5.4× |
| Goccy | 4869 | 478.11 MB/s | 3649 | 4 | 5.4× |
| Easyjson | 5525 | 421.38 MB/s | 192 | 2 | 4.7× |
| LightningDecodeAny | 7585 | 222.14 MB/s | 8133 | 45 | 3.4× |
| JSONV2 | 8629 | 269.78 MB/s | 1000 | 6 | 3.0× |
| Stdlib | 26165 | 88.97 MB/s | 2288 | 46 | 1.0× |

## bench/payload_small — 189 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 157 | 1204.78 MB/s | 0 | 0 | 18.1× |
| LightningDestructive | 160 | 1183.36 MB/s | 0 | 0 | 17.7× |
| Lightning | 161 | 1170.83 MB/s | 0 | 0 | 17.6× |
| Goccy | 445 | 424.64 MB/s | 304 | 2 | 6.4× |
| Easyjson | 617 | 306.51 MB/s | 0 | 0 | 4.6× |
| Sonic | 638 | 296.05 MB/s | 341 | 3 | 4.4× |
| SonicFastest | 638 | 296.02 MB/s | 341 | 3 | 4.4× |
| LightningDecodeAny | 842 | 159.06 MB/s | 830 | 4 | 3.4× |
| JSONV2 | 1059 | 178.45 MB/s | 112 | 1 | 2.7× |
| Stdlib | 2834 | 66.69 MB/s | 416 | 9 | 1.0× |

## bench/pretty — 2191 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 985 | 2224.23 MB/s | 0 | 0 | 19.7× |
| Lightning | 990 | 2212.74 MB/s | 0 | 0 | 19.6× |
| LightningDestructive | 1024 | 2139.33 MB/s | 0 | 0 | 18.9× |
| Goccy | 3590 | 610.36 MB/s | 2864 | 4 | 5.4× |
| Easyjson | 3656 | 599.26 MB/s | 24 | 1 | 5.3× |
| LightningDecodeAny | 4667 | 388.06 MB/s | 4497 | 19 | 4.2× |
| SonicFastest | 7154 | 306.27 MB/s | 3601 | 38 | 2.7× |
| Sonic | 7428 | 294.95 MB/s | 3603 | 38 | 2.6× |
| JSONV2 | 8294 | 264.17 MB/s | 640 | 6 | 2.3× |
| Stdlib | 19389 | 113.00 MB/s | 928 | 16 | 1.0× |

## bench/random — 510476 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 478366 | 1067.12 MB/s | 318400 | 1005 | 14.8× |
| Lightning | 502717 | 1015.43 MB/s | 318400 | 1005 | 14.1× |
| LightningArena | 516930 | 987.51 MB/s | 318400 | 1005 | 13.7× |
| SonicFastest | 1236010 | 413.00 MB/s | 1308878 | 2014 | 5.7× |
| Sonic | 1237077 | 412.65 MB/s | 1308240 | 2014 | 5.7× |
| Goccy | 1364307 | 374.16 MB/s | 1139519 | 5006 | 5.2× |
| Easyjson | 1819445 | 280.57 MB/s | 863778 | 3012 | 3.9× |
| LightningDecodeAny | 2354970 | 195.95 MB/s | 2261458 | 11609 | 3.0× |
| JSONV2 | 3504303 | 145.67 MB/s | 1075954 | 12645 | 2.0× |
| Stdlib | 7099949 | 71.90 MB/s | 1162117 | 16023 | 1.0× |

## bench/skip-heavy — 19789 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 387 | 51110.07 MB/s | 0 | 0 | 429.8× |
| Lightning | 389 | 50913.84 MB/s | 0 | 0 | 428.1× |
| LightningDestructive | 652 | 30342.55 MB/s | 0 | 0 | 255.1× |
| SonicFastest | 6299 | 3141.66 MB/s | 21092 | 3 | 26.4× |
| LightningDecodeAny | 26699 | 741.14 MB/s | 49181 | 35 | 6.2× |
| Goccy | 29413 | 672.81 MB/s | 20492 | 2 | 5.7× |
| Sonic | 32450 | 609.83 MB/s | 20612 | 3 | 5.1× |
| JSONV2 | 33304 | 594.19 MB/s | 8 | 1 | 5.0× |
| Easyjson | 104891 | 188.66 MB/s | 0 | 0 | 1.6× |
| Stdlib | 166407 | 118.92 MB/s | 240 | 6 | 1.0× |

## bench/string_unicode — 18124 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 1809 | 10020.61 MB/s | 405 | 0 | 69.8× |
| LightningArena | 1817 | 9976.89 MB/s | 405 | 0 | 69.5× |
| LightningDestructive | 1940 | 9341.43 MB/s | 0 | 0 | 65.1× |
| Easyjson | 4815 | 3764.15 MB/s | 432 | 2 | 26.2× |
| Sonic | 8423 | 2151.80 MB/s | 20457 | 5 | 15.0× |
| SonicFastest | 8596 | 2108.45 MB/s | 20449 | 5 | 14.7× |
| LightningDecodeAny | 13613 | 1313.62 MB/s | 23934 | 135 | 9.3× |
| Goccy | 21904 | 827.44 MB/s | 19460 | 2 | 5.8× |
| JSONV2 | 50615 | 358.08 MB/s | 16499 | 50 | 2.5× |
| Stdlib | 126322 | 143.48 MB/s | 19320 | 67 | 1.0× |

## bench/synthea_fhir — 2008494 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 2062966 | 973.60 MB/s | 3089565 | 6821 | 10.6× |
| LightningArena | 2160195 | 929.77 MB/s | 3100434 | 6700 | 10.1× |
| Lightning | 2190089 | 917.08 MB/s | 3097364 | 6823 | 10.0× |
| SonicFastest | 4175307 | 481.04 MB/s | 5155347 | 7085 | 5.2× |
| Sonic | 4350601 | 461.66 MB/s | 5152664 | 7085 | 5.0× |
| Goccy | 4836684 | 415.26 MB/s | 5412052 | 15831 | 4.5× |
| LightningDecodeAny | 5606765 | 203.73 MB/s | 6682029 | 45053 | 3.9× |
| Easyjson | 5674671 | 353.94 MB/s | 2981482 | 7439 | 3.8× |
| JSONV2 | 7744416 | 259.35 MB/s | 3173675 | 14563 | 2.8× |
| Stdlib | 21823168 | 92.03 MB/s | 3589316 | 29340 | 1.0× |

## bench/time-array — 549 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 804 | 682.55 MB/s | 480 | 1 | 8.6× |
| Lightning | 810 | 677.49 MB/s | 480 | 1 | 8.6× |
| LightningArena | 821 | 668.96 MB/s | 480 | 1 | 8.5× |
| LightningDecodeAny | 1042 | 525.82 MB/s | 1482 | 4 | 6.7× |
| Easyjson | 2299 | 238.78 MB/s | 1616 | 5 | 3.0× |
| Sonic | 2378 | 230.91 MB/s | 2262 | 8 | 2.9× |
| SonicFastest | 2437 | 225.23 MB/s | 2262 | 8 | 2.8× |
| Goccy | 3373 | 162.75 MB/s | 2129 | 43 | 2.1× |
| JSONV2 | 3485 | 157.53 MB/s | 1664 | 7 | 2.0× |
| Stdlib | 6940 | 79.10 MB/s | 1896 | 12 | 1.0× |

## bench/twitter_status — 631514 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 434524 | 1453.35 MB/s | 399845 | 478 | 14.8× |
| Lightning | 481603 | 1311.27 MB/s | 446995 | 482 | 13.4× |
| LightningArena | 482408 | 1309.09 MB/s | 451064 | 338 | 13.3× |
| SonicFastest | 1010054 | 625.23 MB/s | 1068024 | 814 | 6.4× |
| Sonic | 1015110 | 622.11 MB/s | 1067985 | 814 | 6.3× |
| Goccy | 1394257 | 452.94 MB/s | 985556 | 1200 | 4.6× |
| Easyjson | 1413600 | 446.74 MB/s | 422504 | 936 | 4.6× |
| LightningDecodeAny | 1489654 | 313.43 MB/s | 1306547 | 7411 | 4.3× |
| JSONV2 | 2290194 | 275.75 MB/s | 571591 | 3144 | 2.8× |
| Stdlib | 6433988 | 98.15 MB/s | 654666 | 6472 | 1.0× |

## bench/twitterescaped — 562408 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 607732 | 925.42 MB/s | 390603 | 329 | 10.2× |
| LightningArena | 709532 | 792.65 MB/s | 510660 | 192 | 8.7× |
| Lightning | 715372 | 786.18 MB/s | 507222 | 338 | 8.6× |
| Sonic | 1293658 | 434.74 MB/s | 1349734 | 1185 | 4.8× |
| SonicFastest | 1340890 | 419.43 MB/s | 1351478 | 1185 | 4.6× |
| Goccy | 1624652 | 346.17 MB/s | 1038990 | 1028 | 3.8× |
| LightningDecodeAny | 1723959 | 326.23 MB/s | 1307554 | 7559 | 3.6× |
| Easyjson | 2186206 | 257.25 MB/s | 775153 | 1254 | 2.8× |
| JSONV2 | 3183790 | 176.65 MB/s | 927405 | 3482 | 1.9× |
| Stdlib | 6170574 | 91.14 MB/s | 1011669 | 6763 | 1.0× |

## bench/update_center — 533178 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 541310 | 984.98 MB/s | 333416 | 2084 | 11.7× |
| Lightning | 586800 | 908.62 MB/s | 367890 | 2086 | 10.8× |
| LightningArena | 593496 | 898.37 MB/s | 367903 | 2086 | 10.7× |
| Sonic | 1135928 | 469.38 MB/s | 981064 | 3082 | 5.6× |
| SonicFastest | 1147497 | 464.64 MB/s | 981252 | 3082 | 5.5× |
| Easyjson | 1311668 | 406.49 MB/s | 428362 | 3273 | 4.8× |
| Goccy | 1513574 | 352.26 MB/s | 1167113 | 5409 | 4.2× |
| LightningDecodeAny | 2062775 | 258.48 MB/s | 1895174 | 10200 | 3.1× |
| JSONV2 | 2829695 | 188.42 MB/s | 745421 | 13288 | 2.2× |
| Stdlib | 6351074 | 83.95 MB/s | 798692 | 17133 | 1.0× |
