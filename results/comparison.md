# Blood optimization comparison

Each ratio is baseline median ns/block divided by optimized median ns/block. Values above 1 mean the optimized decoder was faster. Each median uses 20 independent process observations.

| Workload | Block size | Normal speedup | Strict speedup |
|---|---:|---:|---:|
| zeroes | 64 B | 3.595× | 3.218× |
| zeroes | 1 KiB | 35.305× | 37.231× |
| zeroes | 4 KiB | 61.614× | 60.410× |
| zeroes | 64 KiB | 136.750× | 134.299× |
| zeroes | 1 MiB | 118.592× | 118.748× |
| zeroes | 16 MiB | 109.341× | 101.125× |
| repetitive | 64 B | 0.754× | 0.798× |
| repetitive | 1 KiB | 1.738× | 1.589× |
| repetitive | 4 KiB | 1.610× | 1.636× |
| repetitive | 64 KiB | 1.802× | 1.757× |
| repetitive | 1 MiB | 1.528× | 1.525× |
| repetitive | 16 MiB | 2.004× | 1.898× |
| random | 64 B | 0.806× | 0.752× |
| random | 1 KiB | 1.455× | 1.589× |
| random | 4 KiB | 1.278× | 1.114× |
| random | 64 KiB | 1.078× | 1.079× |
| random | 1 MiB | 1.092× | 1.144× |
| random | 16 MiB | 1.352× | 1.443× |
| json | 64 B | 0.560× | 0.544× |
| json | 1 KiB | 2.649× | 2.347× |
| json | 4 KiB | 2.888× | 2.738× |
| json | 64 KiB | 2.207× | 2.796× |
| json | 1 MiB | 4.562× | 4.318× |
| json | 16 MiB | 3.569× | 3.891× |
| logs | 64 B | 0.818× | 0.871× |
| logs | 1 KiB | 1.981× | 1.928× |
| logs | 4 KiB | 3.273× | 2.891× |
| logs | 64 KiB | 1.195× | 1.210× |
| logs | 1 MiB | 1.755× | 1.840× |
| logs | 16 MiB | 2.585× | 2.436× |
| silesia | 64 B | 1.023× | 1.004× |
| silesia | 1 KiB | 0.720× | 0.629× |
| silesia | 4 KiB | 1.237× | 1.302× |
| silesia | 64 KiB | 0.963× | 0.993× |
| silesia | 1 MiB | 2.273× | 2.475× |
| silesia | 16 MiB | 2.619× | 2.339× |
| literal-heavy | 64 B | 0.708× | 0.728× |
| literal-heavy | 1 KiB | 0.930× | 0.818× |
| literal-heavy | 4 KiB | 1.244× | 1.156× |
| literal-heavy | 64 KiB | 1.133× | 1.199× |
| literal-heavy | 1 MiB | 1.151× | 1.156× |
| literal-heavy | 16 MiB | 1.190× | 1.186× |
| match-heavy | 64 B | 5.842× | 5.813× |
| match-heavy | 1 KiB | 43.302× | 41.234× |
| match-heavy | 4 KiB | 80.707× | 76.833× |
| match-heavy | 64 KiB | 142.213× | 143.926× |
| match-heavy | 1 MiB | 90.965× | 101.208× |
| match-heavy | 16 MiB | 13.113× | 10.597× |

| Mode | Min | Median | Max | Geometric mean |
|---|---:|---:|---:|---:|
| Normal | 0.560× | 1.778× | 142.213× | 3.414× |
| Strict | 0.544× | 1.799× | 143.926× | 3.363× |
