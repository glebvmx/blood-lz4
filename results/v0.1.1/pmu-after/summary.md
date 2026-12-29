# PMU counter summary

Whole-process user-space counts include startup, fixture I/O in user space, warmup and the timed loop. Per-byte denominators are `1048576 × (warmup + iterations)`. Values are medians of per-process ratios within each event set. `N/A` indicates that a required counter was unavailable or a ratio denominator was zero in at least one repeat.

Counter values use the scaling already applied by `perf stat`. `Min running %` is the lowest reported running percentage across supported counters and repeats. `Runtime ms` is the median of each repeat's shortest reported supported counter runtime, using repeats with an available runtime.

## Core and branches

| Workload | Decoder | CPU | Repeats | Cycles/B | Instructions/B | IPC | Branches/B | Branch misses/B | Branch misses % | Min running % | Runtime ms |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| json | blood | 19 | 3 | 0.44934 | 2.2234 | 4.9481 | 0.54776 | 0.00014371 | 0.026235 | 100 | 354.71 |
| logs | blood | 19 | 3 | 0.81332 | 3.7886 | 4.6582 | 0.95713 | 0.0026027 | 0.27193 | 100 | 351.41 |
| repetitive | blood | 19 | 3 | 0.086539 | 0.20891 | 2.4141 | 0.047379 | 3.1163e-06 | 0.0065775 | 100 | 357.12 |
| silesia | blood | 19 | 3 | 1.0215 | 3.6187 | 3.5427 | 0.94094 | 0.013582 | 1.4434 | 100 | 333.21 |

## Cache and stalls

| Workload | Decoder | CPU | Repeats | Cache references/B | Cache misses/B | Cache misses % | Frontend stalled cycles/B | Backend stalled cycles/B | STLI other/B | Min running % | Runtime ms |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| json | blood | 19 | 3 | 0.053933 | 0.00064973 | 1.2173 | 0.0035126 | N/A | 0.0043159 | 100 | 379.86 |
| logs | blood | 19 | 3 | 0.057691 | 0.00066053 | 1.1478 | 0.011007 | N/A | 0.0032379 | 100 | 317.33 |
| repetitive | blood | 19 | 3 | 0.031736 | 0.00045395 | 1.4285 | 0.0065886 | N/A | 4.529e-05 | 100 | 359.7 |
| silesia | blood | 19 | 3 | 0.063404 | 0.0013587 | 2.1429 | 0.065678 | N/A | 0.0083758 | 100 | 351.3 |

STLI other is the raw event `ls_bad_status2.stli_other`.
