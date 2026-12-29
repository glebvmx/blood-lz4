# PMU counter summary

Whole-process user-space counts include startup, fixture I/O in user space, warmup and the timed loop. Per-byte denominators are `1048576 × (warmup + iterations)`. Values are medians of per-process ratios within each event set. `N/A` indicates that a required counter was unavailable or a ratio denominator was zero in at least one repeat.

Counter values use the scaling already applied by `perf stat`. `Min running %` is the lowest reported running percentage across supported counters and repeats. `Runtime ms` is the median of each repeat's shortest reported supported counter runtime, using repeats with an available runtime.

## Core and branches

| Workload | Decoder | CPU | Repeats | Cycles/B | Instructions/B | IPC | Branches/B | Branch misses/B | Branch misses % | Min running % | Runtime ms |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| json | blood | 19 | 3 | 0.56913 | 2.2343 | 3.9259 | 0.55167 | 0.00012619 | 0.022874 | 100 | 288.57 |
| json | cdec | 19 | 3 | 0.72921 | 2.0014 | 2.7447 | 0.47303 | 0.00011568 | 0.024455 | 100 | 352.28 |
| json | godec | 19 | 3 | 0.5277 | 1.7657 | 3.3461 | 0.47438 | 0.00012451 | 0.026248 | 100 | 213.93 |
| json | gopure | 19 | 3 | 1.4161 | 4.2347 | 2.9903 | 1.0835 | 0.00178 | 0.16428 | 100 | 296.9 |
| json | rattle | 19 | 3 | 0.48635 | 1.3924 | 2.8631 | 0.2587 | 0.00010639 | 0.041126 | 100 | 325.07 |
| logs | blood | 19 | 3 | 1.4938 | 5.0409 | 3.3745 | 1.3998 | 0.0045912 | 0.32798 | 100 | 316.68 |
| logs | cdec | 19 | 3 | 0.86822 | 2.5062 | 2.8866 | 0.49817 | 0.0020678 | 0.41508 | 100 | 299.62 |
| logs | godec | 19 | 3 | 0.76299 | 2.3431 | 3.071 | 0.57504 | 0.0013265 | 0.23069 | 100 | 324.01 |
| logs | gopure | 19 | 3 | 1.5674 | 5.4551 | 3.4804 | 1.2786 | 0.0049221 | 0.38495 | 100 | 325.98 |
| logs | rattle | 19 | 3 | 1.0278 | 2.7792 | 2.704 | 0.5834 | 0.0025219 | 0.43228 | 100 | 437.89 |
| repetitive | blood | 19 | 3 | 0.67697 | 0.73571 | 1.0868 | 0.23471 | 1.4121e-05 | 0.0060166 | 100 | 306.84 |
| repetitive | cdec | 19 | 3 | 0.6126 | 0.247 | 0.40321 | 0.039262 | 1.2418e-05 | 0.031628 | 100 | 309.45 |
| repetitive | godec | 19 | 3 | 0.075169 | 0.18414 | 2.4497 | 0.023563 | 3.6541e-06 | 0.015508 | 100 | 268.33 |
| repetitive | gopure | 19 | 3 | 0.093831 | 0.13865 | 1.4777 | 0.019954 | 1.0271e-05 | 0.05147 | 100 | 361.59 |
| repetitive | rattle | 19 | 3 | 0.67035 | 0.14549 | 0.21704 | 0.027575 | 1.2781e-05 | 0.04635 | 100 | 296.09 |
| silesia | blood | 19 | 3 | 1.8358 | 4.6553 | 2.5358 | 1.2921 | 0.022014 | 1.7037 | 100 | 308.52 |
| silesia | cdec | 19 | 3 | 0.97089 | 2.2998 | 2.3688 | 0.43589 | 0.010544 | 2.4189 | 100 | 344.59 |
| silesia | godec | 19 | 3 | 0.93905 | 2.1062 | 2.2429 | 0.51953 | 0.012024 | 2.3145 | 100 | 255.65 |
| silesia | gopure | 19 | 3 | 1.9931 | 5.0357 | 2.5266 | 1.1642 | 0.032777 | 2.8153 | 100 | 319.16 |
| silesia | rattle | 19 | 3 | 1.0879 | 2.404 | 2.2099 | 0.49025 | 0.014417 | 2.9407 | 100 | 279.65 |

## Cache and stalls

| Workload | Decoder | CPU | Repeats | Cache references/B | Cache misses/B | Cache misses % | Frontend stalled cycles/B | Backend stalled cycles/B | STLI other/B | Min running % | Runtime ms |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| json | blood | 19 | 3 | 0.057792 | 0.00073111 | 1.2651 | 0.017813 | N/A | 0.0034403 | 100 | 306.83 |
| json | cdec | 19 | 3 | 0.058044 | 0.00072145 | 1.2262 | 0.030826 | N/A | 0.0087884 | 100 | 374.39 |
| json | godec | 19 | 3 | 0.061298 | 0.00058005 | 0.94582 | 0.0068529 | N/A | 0.0046296 | 100 | 208.57 |
| json | gopure | 19 | 3 | 0.067887 | 0.00067594 | 1.0069 | 0.084176 | N/A | 0.0076667 | 100 | 306.24 |
| json | rattle | 19 | 3 | 0.0545 | 0.00068574 | 1.2539 | 0.0096051 | N/A | 0.0059102 | 100 | 316.33 |
| logs | blood | 19 | 3 | 0.06819 | 0.00096286 | 1.412 | 0.079052 | N/A | 0.0023299 | 100 | 354.7 |
| logs | cdec | 19 | 3 | 0.064283 | 0.00075255 | 1.1657 | 0.032224 | N/A | 0.0026436 | 100 | 302.88 |
| logs | godec | 19 | 3 | 0.074649 | 0.00056156 | 0.74743 | 0.01315 | N/A | 0.0022332 | 100 | 315.86 |
| logs | gopure | 19 | 3 | 0.078938 | 0.0006974 | 0.88348 | 0.075051 | N/A | 0.007086 | 100 | 346.15 |
| logs | rattle | 19 | 3 | 0.063257 | 0.0007481 | 1.1826 | 0.047393 | N/A | 0.0044848 | 100 | 401.19 |
| repetitive | blood | 19 | 3 | 0.031721 | 0.0004655 | 1.4703 | 0.0030981 | N/A | 0.037375 | 100 | 306.51 |
| repetitive | cdec | 19 | 3 | 0.031573 | 0.00053179 | 1.6843 | 0.001743 | N/A | 0.132 | 100 | 309.87 |
| repetitive | godec | 19 | 3 | 0.024426 | 0.0071594 | 29.311 | 0.0013991 | N/A | 0.0024095 | 100 | 273.04 |
| repetitive | gopure | 19 | 3 | 0.053736 | 0.0044584 | 8.2968 | 0.0025637 | N/A | 4.2218e-05 | 100 | 354.19 |
| repetitive | rattle | 19 | 3 | 0.031671 | 0.0005586 | 1.7659 | 0.0046549 | N/A | 0.090413 | 100 | 302.36 |
| silesia | blood | 19 | 3 | 0.068627 | 0.0012522 | 1.8326 | 0.16621 | N/A | 0.0066651 | 100 | 314.82 |
| silesia | cdec | 19 | 3 | 0.062621 | 0.00059919 | 0.9579 | 0.064983 | N/A | 0.013523 | 100 | 342.92 |
| silesia | godec | 19 | 3 | 0.065151 | 0.0005969 | 0.91618 | 0.074803 | N/A | 0.010915 | 100 | 254.34 |
| silesia | gopure | 19 | 3 | 0.067399 | 0.00084008 | 1.2464 | 0.21187 | N/A | 0.0043455 | 100 | 335.08 |
| silesia | rattle | 19 | 3 | 0.066517 | 0.0010235 | 1.5964 | 0.094062 | N/A | 0.015017 | 100 | 310.93 |

STLI other is the raw event `ls_bad_status2.stli_other`.
