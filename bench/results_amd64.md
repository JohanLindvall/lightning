# JSON Deserialization Benchmarks

- generated 2027-01-01T16:07:41Z
- go version go1.26.12 linux/amd64
- cpu: Intel(R) Xeon(R) 6975P-C (4 cores)

Lower ns/op is better; throughput (MB/s) and allocations are reported by `-benchmem`. **Speedup** is relative to the `encoding/json` (Stdlib) baseline.

## bench/apache_builds — 127275 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 68893 | 1847.42 MB/s | 49901 | 2 | 12.9× |
| LightningArena | 69086 | 1842.26 MB/s | 49899 | 2 | 12.8× |
| LightningDestructive | 69211 | 1838.95 MB/s | 49280 | 2 | 12.8× |
| Sonic | 137970 | 922.48 MB/s | 214101 | 15 | 6.4× |
| SonicFastest | 139213 | 914.25 MB/s | 214239 | 15 | 6.4× |
| Easyjson | 170563 | 746.21 MB/s | 122864 | 14 | 5.2× |
| Goccy | 188930 | 673.66 MB/s | 225080 | 884 | 4.7× |
| LightningDecodeAny | 243849 | 388.16 MB/s | 423586 | 1892 | 3.6× |
| JSONV2 | 331828 | 383.56 MB/s | 195130 | 1805 | 2.7× |
| Stdlib | 885594 | 143.72 MB/s | 199696 | 2661 | 1.0× |

## bench/canada — 2251051 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 1845627 | 1219.67 MB/s | 2532849 | 1143 | 11.6× |
| Lightning | 1848799 | 1217.57 MB/s | 2532850 | 1143 | 11.6× |
| LightningDestructive | 2033542 | 1106.96 MB/s | 2532848 | 1143 | 10.5× |
| Sonic | 3577931 | 629.15 MB/s | 4879622 | 2584 | 6.0× |
| SonicFastest | 3602052 | 624.94 MB/s | 4881612 | 2584 | 5.9× |
| LightningDecodeAny | 4031363 | 558.38 MB/s | 5646616 | 58759 | 5.3× |
| Goccy | 9711700 | 231.79 MB/s | 4237411 | 56537 | 2.2× |
| Easyjson | 10903555 | 206.45 MB/s | 3099808 | 2120 | 2.0× |
| JSONV2 | 13010539 | 173.02 MB/s | 3123192 | 3083 | 1.6× |
| Stdlib | 21392069 | 105.23 MB/s | 3123392 | 3095 | 1.0× |

## bench/canada_geometry — 270403 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 283791 | 952.82 MB/s | 397296 | 567 | 10.1× |
| LightningDestructive | 289122 | 935.25 MB/s | 397296 | 567 | 10.0× |
| LightningArena | 308796 | 875.67 MB/s | 397296 | 567 | 9.3× |
| Sonic | 551851 | 489.99 MB/s | 641464 | 1147 | 5.2× |
| SonicFastest | 554187 | 487.93 MB/s | 641448 | 1147 | 5.2× |
| LightningDecodeAny | 652024 | 414.71 MB/s | 747150 | 8124 | 4.4× |
| Goccy | 1333025 | 202.85 MB/s | 539494 | 8121 | 2.2× |
| Easyjson | 1423712 | 189.93 MB/s | 330272 | 749 | 2.0× |
| JSONV2 | 1765629 | 153.15 MB/s | 348160 | 1628 | 1.6× |
| Stdlib | 2876990 | 93.99 MB/s | 348544 | 1641 | 1.0× |

## bench/citm_catalog — 1727204 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 694577 | 2486.70 MB/s | 768031 | 2798 | 14.6× |
| LightningArena | 694756 | 2486.06 MB/s | 775177 | 2444 | 14.6× |
| LightningDestructive | 943331 | 1830.96 MB/s | 765560 | 2798 | 10.8× |
| Sonic | 1847927 | 934.67 MB/s | 2702751 | 5547 | 5.5× |
| SonicFastest | 1861881 | 927.67 MB/s | 2702842 | 5547 | 5.5× |
| Goccy | 2080225 | 830.30 MB/s | 2582375 | 14604 | 4.9× |
| LightningDecodeAny | 2291174 | 218.36 MB/s | 4165877 | 26053 | 4.4× |
| Easyjson | 3263759 | 529.21 MB/s | 972032 | 5389 | 3.1× |
| JSONV2 | 3382727 | 510.60 MB/s | 1011614 | 7594 | 3.0× |
| Stdlib | 10162147 | 169.96 MB/s | 1234448 | 17027 | 1.0× |

## bench/cloudflare-compact — 1812 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 680 | 2663.24 MB/s | 0 | 0 | 16.5× |
| Lightning | 685 | 2646.28 MB/s | 0 | 0 | 16.3× |
| LightningDestructive | 692 | 2618.34 MB/s | 0 | 0 | 16.2× |
| Easyjson | 1918 | 944.53 MB/s | 24 | 1 | 5.8× |
| Goccy | 2375 | 763.08 MB/s | 2608 | 4 | 4.7× |
| LightningDecodeAny | 3188 | 568.04 MB/s | 4497 | 19 | 3.5× |
| SonicFastest | 4126 | 439.15 MB/s | 3353 | 38 | 2.7× |
| Sonic | 4268 | 424.60 MB/s | 3352 | 38 | 2.6× |
| JSONV2 | 5572 | 325.19 MB/s | 640 | 6 | 2.0× |
| Stdlib | 11194 | 161.88 MB/s | 928 | 16 | 1.0× |

## bench/cloudflare-nocopy — 1812 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 684 | 2651.15 MB/s | 0 | 0 | 16.7× |
| LightningArena | 684 | 2648.92 MB/s | 0 | 0 | 16.6× |
| LightningDestructive | 700 | 2588.16 MB/s | 0 | 0 | 16.3× |
| Easyjson | 1954 | 927.38 MB/s | 24 | 1 | 5.8× |
| Goccy | 2477 | 731.39 MB/s | 2608 | 4 | 4.6× |
| LightningDecodeAny | 3309 | 547.22 MB/s | 4497 | 19 | 3.4× |
| SonicFastest | 4078 | 444.29 MB/s | 3351 | 38 | 2.8× |
| Sonic | 4323 | 419.12 MB/s | 3351 | 38 | 2.6× |
| JSONV2 | 5524 | 328.03 MB/s | 640 | 6 | 2.1× |
| Stdlib | 11382 | 159.20 MB/s | 928 | 16 | 1.0× |

## bench/cloudflare — 1812 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 786 | 2306.71 MB/s | 144 | 10 | 14.4× |
| LightningArena | 788 | 2299.09 MB/s | 144 | 10 | 14.3× |
| LightningDestructive | 828 | 2188.58 MB/s | 144 | 10 | 13.6× |
| Easyjson | 2217 | 817.37 MB/s | 144 | 10 | 5.1× |
| Goccy | 2521 | 718.72 MB/s | 2600 | 5 | 4.5× |
| LightningDecodeAny | 3288 | 550.74 MB/s | 4497 | 19 | 3.4× |
| SonicFastest | 4201 | 431.32 MB/s | 3373 | 40 | 2.7× |
| Sonic | 4401 | 411.75 MB/s | 3372 | 40 | 2.6× |
| JSONV2 | 6151 | 294.59 MB/s | 632 | 7 | 1.8× |
| Stdlib | 11291 | 160.48 MB/s | 920 | 17 | 1.0× |

## bench/float-array-slow — 494 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 434 | 1138.25 MB/s | 160 | 1 | 10.2× |
| LightningDestructive | 444 | 1113.05 MB/s | 160 | 1 | 10.0× |
| LightningDecodeAny | 784 | 629.00 MB/s | 850 | 4 | 5.7× |
| Sonic | 928 | 532.31 MB/s | 1080 | 8 | 4.8× |
| SonicFastest | 931 | 530.71 MB/s | 1080 | 8 | 4.8× |
| LightningArena | 1265 | 390.38 MB/s | 4120 | 2 | 3.5× |
| Easyjson | 1762 | 280.40 MB/s | 448 | 3 | 2.5× |
| Goccy | 2014 | 245.32 MB/s | 856 | 23 | 2.2× |
| JSONV2 | 2312 | 213.64 MB/s | 528 | 7 | 1.9× |
| Stdlib | 4435 | 111.39 MB/s | 760 | 12 | 1.0× |

## bench/float-array — 230 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 206 | 1116.26 MB/s | 160 | 1 | 15.2× |
| LightningDestructive | 211 | 1089.99 MB/s | 160 | 1 | 14.9× |
| LightningDecodeAny | 538 | 426.01 MB/s | 850 | 4 | 5.8× |
| Sonic | 641 | 358.97 MB/s | 804 | 8 | 4.9× |
| SonicFastest | 642 | 358.25 MB/s | 805 | 8 | 4.9× |
| Easyjson | 1086 | 211.79 MB/s | 448 | 3 | 2.9× |
| LightningArena | 1093 | 210.41 MB/s | 4120 | 2 | 2.9× |
| Goccy | 1275 | 180.36 MB/s | 584 | 23 | 2.5× |
| JSONV2 | 1689 | 136.14 MB/s | 528 | 7 | 1.9× |
| Stdlib | 3141 | 73.22 MB/s | 760 | 12 | 1.0× |

## bench/github_events — 65132 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 46002 | 1415.84 MB/s | 103151 | 55 | 9.9× |
| LightningArena | 46230 | 1408.88 MB/s | 103193 | 56 | 9.9× |
| LightningDestructive | 46873 | 1389.54 MB/s | 96553 | 54 | 9.7× |
| LightningDecodeAny | 87886 | 606.80 MB/s | 140379 | 661 | 5.2× |
| Sonic | 99664 | 653.52 MB/s | 236168 | 65 | 4.6× |
| SonicFastest | 100875 | 645.67 MB/s | 236280 | 65 | 4.5× |
| Goccy | 136042 | 478.76 MB/s | 228218 | 134 | 3.4× |
| JSONV2 | 191336 | 340.41 MB/s | 206673 | 607 | 2.4× |
| Stdlib | 456316 | 142.73 MB/s | 214616 | 842 | 1.0× |

## bench/golang_source — 1940472 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 1521891 | 1275.04 MB/s | 2185297 | 1350 | 12.1× |
| LightningArena | 1523893 | 1273.36 MB/s | 2185296 | 1350 | 12.1× |
| LightningDestructive | 1682695 | 1153.19 MB/s | 2185296 | 1350 | 10.9× |
| Sonic | 3264469 | 594.42 MB/s | 4883911 | 1736 | 5.6× |
| SonicFastest | 3345259 | 580.07 MB/s | 4885246 | 1736 | 5.5× |
| Goccy | 3937878 | 492.77 MB/s | 4064509 | 13509 | 4.7× |
| LightningDecodeAny | 4903648 | 395.72 MB/s | 5603234 | 28383 | 3.7× |
| Easyjson | 6155008 | 315.27 MB/s | 3871264 | 15043 | 3.0× |
| JSONV2 | 8594939 | 225.77 MB/s | 3237188 | 13947 | 2.1× |
| Stdlib | 18371284 | 105.63 MB/s | 3551316 | 27166 | 1.0× |

## bench/gsoc_2018 — 3327831 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 907855 | 3665.60 MB/s | 351704 | 1286 | 17.9× |
| LightningArena | 1100622 | 3023.59 MB/s | 2434894 | 1413 | 14.8× |
| Lightning | 1111331 | 2994.45 MB/s | 2434929 | 1413 | 14.7× |
| SonicFastest | 1722594 | 1931.87 MB/s | 5891465 | 4263 | 9.5× |
| Sonic | 1733229 | 1920.02 MB/s | 5890306 | 4263 | 9.4× |
| LightningDecodeAny | 1998112 | 1538.34 MB/s | 4563297 | 15483 | 8.2× |
| Goccy | 4022453 | 827.31 MB/s | 3948912 | 3816 | 4.0× |
| JSONV2 | 5861573 | 567.74 MB/s | 5364508 | 13243 | 2.8× |
| Stdlib | 16286151 | 204.34 MB/s | 5565607 | 20690 | 1.0× |

## bench/instruments — 220346 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 130676 | 1686.20 MB/s | 111398 | 207 | 11.8× |
| LightningArena | 130762 | 1685.09 MB/s | 111497 | 208 | 11.8× |
| Lightning | 130933 | 1682.89 MB/s | 111491 | 208 | 11.8× |
| Sonic | 261670 | 842.07 MB/s | 350618 | 262 | 5.9× |
| SonicFastest | 262413 | 839.69 MB/s | 350655 | 262 | 5.9× |
| Goccy | 363286 | 606.54 MB/s | 365486 | 1067 | 4.2× |
| Easyjson | 409588 | 537.97 MB/s | 130512 | 245 | 3.8× |
| LightningDecodeAny | 446499 | 242.58 MB/s | 607080 | 2992 | 3.5× |
| JSONV2 | 520143 | 423.63 MB/s | 129747 | 470 | 3.0× |
| Stdlib | 1541668 | 142.93 MB/s | 131240 | 619 | 1.0× |

## bench/large-json — 8100039 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 6635719 | 1220.67 MB/s | 8109652 | 20809 | 10.9× |
| LightningArena | 6636290 | 1220.57 MB/s | 8109648 | 20809 | 10.9× |
| LightningDestructive | 7193732 | 1125.99 MB/s | 8109648 | 20809 | 10.1× |
| Sonic | 13358830 | 606.34 MB/s | 19861985 | 41640 | 5.4× |
| SonicFastest | 13493165 | 600.31 MB/s | 19861614 | 41640 | 5.4× |
| LightningDecodeAny | 16223765 | 320.70 MB/s | 24905645 | 194759 | 4.5× |
| Goccy | 21561475 | 375.67 MB/s | 17798602 | 107150 | 3.4× |
| Easyjson | 27583621 | 293.65 MB/s | 15059616 | 41643 | 2.6× |
| JSONV2 | 36828651 | 219.94 MB/s | 15233718 | 78972 | 2.0× |
| Stdlib | 72540955 | 111.66 MB/s | 15665070 | 150647 | 1.0× |

## bench/marine_ik — 2983466 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 2524872 | 1181.63 MB/s | 3780457 | 1514 | 14.1× |
| LightningDestructive | 2720569 | 1096.63 MB/s | 3758856 | 29356 | 13.1× |
| Lightning | 2733402 | 1091.48 MB/s | 3758857 | 29356 | 13.1× |
| Sonic | 6954281 | 429.01 MB/s | 9130580 | 57804 | 5.1× |
| SonicFastest | 6978275 | 427.54 MB/s | 9130849 | 57804 | 5.1× |
| LightningDecodeAny | 7790294 | 235.45 MB/s | 15778518 | 61764 | 4.6× |
| Easyjson | 14160255 | 210.69 MB/s | 9479441 | 30115 | 2.5× |
| Goccy | 14478958 | 206.06 MB/s | 9890408 | 273620 | 2.5× |
| JSONV2 | 18724820 | 159.33 MB/s | 9257037 | 86278 | 1.9× |
| Stdlib | 35706632 | 83.55 MB/s | 9258084 | 86317 | 1.0× |

## bench/mesh — 723597 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 478886 | 1511.00 MB/s | 721953 | 29 | 18.5× |
| LightningDestructive | 502452 | 1440.13 MB/s | 713296 | 3610 | 17.6× |
| Lightning | 512512 | 1411.86 MB/s | 713288 | 3610 | 17.3× |
| LightningDecodeAny | 1229293 | 529.23 MB/s | 1988464 | 4796 | 7.2× |
| SonicFastest | 1444814 | 500.82 MB/s | 2379551 | 3683 | 6.1× |
| Sonic | 1445829 | 500.47 MB/s | 2380088 | 3683 | 6.1× |
| Easyjson | 3987757 | 181.45 MB/s | 2847906 | 3698 | 2.2× |
| Goccy | 4153665 | 174.21 MB/s | 2750083 | 80269 | 2.1× |
| JSONV2 | 4572622 | 158.25 MB/s | 2704711 | 7318 | 1.9× |
| Stdlib | 8858511 | 81.68 MB/s | 2704550 | 7324 | 1.0× |

## bench/mesh_pretty — 1577353 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 699554 | 2254.80 MB/s | 721952 | 29 | 16.9× |
| Lightning | 736737 | 2141.00 MB/s | 713289 | 3610 | 16.1× |
| LightningDestructive | 843526 | 1869.95 MB/s | 713296 | 3610 | 14.0× |
| LightningDecodeAny | 1181074 | 637.89 MB/s | 1993210 | 4807 | 10.0× |
| Sonic | 1972888 | 799.51 MB/s | 3248181 | 3683 | 6.0× |
| SonicFastest | 1989265 | 792.93 MB/s | 3249726 | 3683 | 5.9× |
| Easyjson | 4952070 | 318.52 MB/s | 2847906 | 3698 | 2.4× |
| Goccy | 5200302 | 303.32 MB/s | 3545182 | 80265 | 2.3× |
| JSONV2 | 5267734 | 299.44 MB/s | 2704555 | 7318 | 2.2× |
| Stdlib | 11832828 | 133.30 MB/s | 2704549 | 7324 | 1.0× |

## bench/numbers — 150124 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 79733 | 1882.83 MB/s | 81920 | 1 | 18.9× |
| LightningArena | 81238 | 1847.94 MB/s | 81920 | 1 | 18.6× |
| LightningDestructive | 84546 | 1775.64 MB/s | 81921 | 1 | 17.9× |
| LightningDecodeAny | 149417 | 1004.71 MB/s | 244075 | 158 | 10.1× |
| SonicFastest | 290452 | 516.86 MB/s | 409170 | 16 | 5.2× |
| Sonic | 290880 | 516.10 MB/s | 409090 | 16 | 5.2× |
| Goccy | 826773 | 181.58 MB/s | 323559 | 10004 | 1.8× |
| JSONV2 | 854510 | 175.68 MB/s | 357727 | 20 | 1.8× |
| Stdlib | 1509240 | 99.47 MB/s | 357801 | 22 | 1.0× |

## bench/payload_large — 28117 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 22371 | 1256.84 MB/s | 29295 | 101 | 10.4× |
| Lightning | 22494 | 1249.95 MB/s | 29298 | 101 | 10.3× |
| LightningDestructive | 22677 | 1239.89 MB/s | 29088 | 101 | 10.2× |
| SonicFastest | 38127 | 737.47 MB/s | 59491 | 83 | 6.1× |
| Sonic | 39386 | 713.89 MB/s | 59652 | 83 | 5.9× |
| Easyjson | 55132 | 510.00 MB/s | 32304 | 138 | 4.2× |
| Goccy | 55146 | 509.86 MB/s | 59307 | 188 | 4.2× |
| LightningDecodeAny | 69131 | 406.72 MB/s | 93297 | 438 | 3.4× |
| JSONV2 | 94685 | 296.95 MB/s | 36898 | 242 | 2.5× |
| Stdlib | 232280 | 121.05 MB/s | 43968 | 513 | 1.0× |

## bench/payload_medium — 2328 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 1243 | 1873.00 MB/s | 32 | 1 | 13.9× |
| LightningArena | 1248 | 1864.80 MB/s | 32 | 1 | 13.8× |
| LightningDestructive | 1276 | 1824.42 MB/s | 32 | 1 | 13.5× |
| Sonic | 2996 | 776.92 MB/s | 3725 | 4 | 5.8× |
| SonicFastest | 3013 | 772.55 MB/s | 3729 | 4 | 5.7× |
| Goccy | 3494 | 666.35 MB/s | 3649 | 4 | 4.9× |
| Easyjson | 3889 | 598.67 MB/s | 192 | 2 | 4.4× |
| LightningDecodeAny | 5062 | 332.84 MB/s | 8133 | 45 | 3.4× |
| JSONV2 | 5921 | 393.21 MB/s | 1000 | 6 | 2.9× |
| Stdlib | 17232 | 135.09 MB/s | 2288 | 46 | 1.0× |

## bench/payload_small — 189 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 130 | 1458.67 MB/s | 0 | 0 | 14.4× |
| Lightning | 136 | 1394.73 MB/s | 0 | 0 | 13.7× |
| LightningArena | 138 | 1370.99 MB/s | 0 | 0 | 13.5× |
| Goccy | 306 | 618.65 MB/s | 304 | 2 | 6.1× |
| Sonic | 364 | 519.43 MB/s | 343 | 3 | 5.1× |
| SonicFastest | 364 | 518.47 MB/s | 344 | 3 | 5.1× |
| Easyjson | 374 | 504.89 MB/s | 0 | 0 | 5.0× |
| LightningDecodeAny | 556 | 240.92 MB/s | 830 | 4 | 3.3× |
| JSONV2 | 684 | 276.38 MB/s | 112 | 1 | 2.7× |
| Stdlib | 1860 | 101.61 MB/s | 416 | 9 | 1.0× |

## bench/pretty — 2191 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 937 | 2337.54 MB/s | 0 | 0 | 13.6× |
| Lightning | 940 | 2330.13 MB/s | 0 | 0 | 13.5× |
| LightningDestructive | 954 | 2296.55 MB/s | 0 | 0 | 13.3× |
| Easyjson | 2374 | 923.01 MB/s | 24 | 1 | 5.4× |
| Goccy | 2738 | 800.25 MB/s | 2864 | 4 | 4.6× |
| LightningDecodeAny | 3272 | 553.42 MB/s | 4497 | 19 | 3.9× |
| SonicFastest | 4279 | 512.04 MB/s | 3604 | 38 | 3.0× |
| Sonic | 4562 | 480.25 MB/s | 3606 | 38 | 2.8× |
| JSONV2 | 5698 | 384.50 MB/s | 640 | 6 | 2.2× |
| Stdlib | 12714 | 172.33 MB/s | 928 | 16 | 1.0× |

## bench/random — 510476 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 352658 | 1447.51 MB/s | 318400 | 1005 | 13.6× |
| LightningArena | 376025 | 1357.56 MB/s | 318400 | 1005 | 12.7× |
| Lightning | 376648 | 1355.31 MB/s | 318400 | 1005 | 12.7× |
| Sonic | 782007 | 652.78 MB/s | 1307682 | 2014 | 6.1× |
| SonicFastest | 788338 | 647.53 MB/s | 1309344 | 2014 | 6.1× |
| Goccy | 902460 | 565.65 MB/s | 1140262 | 5006 | 5.3× |
| Easyjson | 1229586 | 415.16 MB/s | 863776 | 3012 | 3.9× |
| LightningDecodeAny | 1548524 | 298.00 MB/s | 2261450 | 11609 | 3.1× |
| JSONV2 | 2529065 | 201.84 MB/s | 1075949 | 12645 | 1.9× |
| Stdlib | 4786566 | 106.65 MB/s | 1162117 | 16023 | 1.0× |

## bench/skip-heavy — 19789 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 183 | 108313.33 MB/s | 0 | 0 | 441.6× |
| Lightning | 183 | 108094.71 MB/s | 0 | 0 | 440.6× |
| LightningDestructive | 228 | 86793.42 MB/s | 0 | 0 | 353.8× |
| SonicFastest | 4990 | 3965.53 MB/s | 21131 | 3 | 16.2× |
| Goccy | 16499 | 1199.38 MB/s | 20492 | 2 | 4.9× |
| LightningDecodeAny | 22567 | 876.85 MB/s | 49182 | 35 | 3.6× |
| Sonic | 25394 | 779.29 MB/s | 20620 | 3 | 3.2× |
| JSONV2 | 26785 | 738.82 MB/s | 8 | 1 | 3.0× |
| Easyjson | 55274 | 358.02 MB/s | 0 | 0 | 1.5× |
| Stdlib | 80675 | 245.29 MB/s | 240 | 6 | 1.0× |

## bench/string_unicode — 18124 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| Lightning | 1456 | 12444.05 MB/s | 405 | 0 | 53.9× |
| LightningArena | 1481 | 12240.37 MB/s | 405 | 0 | 53.0× |
| LightningDestructive | 1528 | 11860.04 MB/s | 0 | 0 | 51.4× |
| Easyjson | 3352 | 5406.85 MB/s | 432 | 2 | 23.4× |
| Sonic | 5857 | 3094.21 MB/s | 20459 | 5 | 13.4× |
| SonicFastest | 6026 | 3007.74 MB/s | 20453 | 5 | 13.0× |
| LightningDecodeAny | 9931 | 1800.70 MB/s | 23943 | 135 | 7.9× |
| Goccy | 13918 | 1302.21 MB/s | 19460 | 2 | 5.6× |
| JSONV2 | 33551 | 540.20 MB/s | 16500 | 50 | 2.3× |
| Stdlib | 78490 | 230.91 MB/s | 19320 | 67 | 1.0× |

## bench/synthea_fhir — 2008494 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 1615840 | 1243.00 MB/s | 3100649 | 6700 | 8.9× |
| Lightning | 1616236 | 1242.70 MB/s | 3097494 | 6823 | 8.9× |
| LightningDestructive | 1642254 | 1223.01 MB/s | 3089565 | 6821 | 8.8× |
| SonicFastest | 3184471 | 630.72 MB/s | 5168867 | 7085 | 4.5× |
| Sonic | 3234679 | 620.93 MB/s | 5169672 | 7085 | 4.5× |
| Goccy | 3710522 | 541.30 MB/s | 5411835 | 15834 | 3.9× |
| Easyjson | 3991878 | 503.15 MB/s | 2981483 | 7439 | 3.6× |
| LightningDecodeAny | 4139849 | 275.93 MB/s | 6683394 | 45054 | 3.5× |
| JSONV2 | 5319083 | 377.60 MB/s | 3173681 | 14563 | 2.7× |
| Stdlib | 14441760 | 139.08 MB/s | 3589317 | 29340 | 1.0× |

## bench/time-array — 549 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningArena | 546 | 1006.23 MB/s | 480 | 1 | 8.0× |
| Lightning | 549 | 1000.01 MB/s | 480 | 1 | 8.0× |
| LightningDestructive | 555 | 988.83 MB/s | 480 | 1 | 7.9× |
| LightningDecodeAny | 736 | 744.69 MB/s | 1482 | 4 | 6.0× |
| Easyjson | 1567 | 350.32 MB/s | 1616 | 5 | 2.8× |
| SonicFastest | 1661 | 330.57 MB/s | 2265 | 8 | 2.6× |
| Sonic | 1693 | 324.23 MB/s | 2266 | 8 | 2.6× |
| Goccy | 2323 | 236.34 MB/s | 2129 | 43 | 1.9× |
| JSONV2 | 2473 | 222.01 MB/s | 1664 | 7 | 1.8× |
| Stdlib | 4390 | 125.05 MB/s | 1896 | 12 | 1.0× |

## bench/twitter_status — 631514 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 321685 | 1963.14 MB/s | 399999 | 478 | 13.3× |
| LightningArena | 354607 | 1780.89 MB/s | 451305 | 338 | 12.1× |
| Lightning | 358156 | 1763.24 MB/s | 447249 | 482 | 12.0× |
| Sonic | 677929 | 931.53 MB/s | 1069851 | 814 | 6.3× |
| SonicFastest | 684082 | 923.16 MB/s | 1070136 | 814 | 6.3× |
| Easyjson | 900666 | 701.16 MB/s | 422504 | 936 | 4.8× |
| Goccy | 913842 | 691.05 MB/s | 985630 | 1201 | 4.7× |
| LightningDecodeAny | 1019218 | 458.10 MB/s | 1306645 | 7411 | 4.2× |
| JSONV2 | 1581696 | 399.26 MB/s | 571593 | 3144 | 2.7× |
| Stdlib | 4287561 | 147.29 MB/s | 654665 | 6472 | 1.0× |

## bench/twitterescaped — 562408 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 428541 | 1312.38 MB/s | 390675 | 329 | 9.9× |
| LightningArena | 500482 | 1123.73 MB/s | 510869 | 192 | 8.5× |
| Lightning | 500486 | 1123.72 MB/s | 507375 | 338 | 8.5× |
| Sonic | 858976 | 654.74 MB/s | 1349560 | 1185 | 5.0× |
| SonicFastest | 870901 | 645.78 MB/s | 1350809 | 1185 | 4.9× |
| Goccy | 1146752 | 490.44 MB/s | 1027856 | 1028 | 3.7× |
| LightningDecodeAny | 1170928 | 480.31 MB/s | 1307910 | 7559 | 3.6× |
| Easyjson | 1521719 | 369.59 MB/s | 775152 | 1254 | 2.8× |
| JSONV2 | 2289414 | 245.66 MB/s | 927408 | 3482 | 1.9× |
| Stdlib | 4260578 | 132.00 MB/s | 1011667 | 6763 | 1.0× |

## bench/update_center — 533178 byte input

| Decoder | ns/op | Throughput | B/op | allocs/op | Speedup |
|---|--:|--:|--:|--:|--:|
| LightningDestructive | 407827 | 1307.36 MB/s | 333416 | 2084 | 10.6× |
| Lightning | 442727 | 1204.30 MB/s | 367929 | 2086 | 9.8× |
| LightningArena | 444060 | 1200.69 MB/s | 367951 | 2086 | 9.7× |
| SonicFastest | 709779 | 751.19 MB/s | 982884 | 3082 | 6.1× |
| Sonic | 710687 | 750.23 MB/s | 982648 | 3082 | 6.1× |
| Easyjson | 923636 | 577.26 MB/s | 428362 | 3273 | 4.7× |
| Goccy | 1032821 | 516.23 MB/s | 1167091 | 5409 | 4.2× |
| LightningDecodeAny | 1397183 | 381.61 MB/s | 1895699 | 10200 | 3.1× |
| JSONV2 | 1944392 | 274.21 MB/s | 745425 | 13288 | 2.2× |
| Stdlib | 4319362 | 123.44 MB/s | 798693 | 17133 | 1.0× |
