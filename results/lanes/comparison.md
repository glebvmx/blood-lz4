# Blood optimization comparison

Each ratio is baseline median ns/block divided by optimized median ns/block. Values above 1 mean the optimized decoder was faster. Each median uses 20 independent process observations.

| Workload | Block size | Normal speedup | Strict speedup |
|---|---:|---:|---:|
| zeroes | 64 B | 3.536× | 3.313× |
| zeroes | 1 KiB | 43.962× | 45.986× |
| zeroes | 4 KiB | 104.597× | 101.377× |
| zeroes | 64 KiB | 130.481× | 138.085× |
| zeroes | 1 MiB | 109.642× | 100.056× |
| zeroes | 16 MiB | 122.320× | 87.169× |
| repetitive | 64 B | 1.118× | 1.099× |
| repetitive | 1 KiB | 1.797× | 1.793× |
| repetitive | 4 KiB | 1.627× | 1.673× |
| repetitive | 64 KiB | 1.787× | 1.773× |
| repetitive | 1 MiB | 1.592× | 1.587× |
| repetitive | 16 MiB | 1.591× | 1.622× |
| random | 64 B | 1.369× | 1.209× |
| random | 1 KiB | 1.476× | 1.444× |
| random | 4 KiB | 1.436× | 1.182× |
| random | 64 KiB | 1.128× | 0.996× |
| random | 1 MiB | 1.051× | 1.157× |
| random | 16 MiB | 0.870× | 1.235× |
| json | 64 B | 0.904× | 0.838× |
| json | 1 KiB | 0.754× | 0.703× |
| json | 4 KiB | 0.940× | 0.914× |
| json | 64 KiB | 0.539× | 0.611× |
| json | 1 MiB | 0.769× | 0.757× |
| json | 16 MiB | 0.723× | 0.730× |
| logs | 64 B | 1.280× | 1.355× |
| logs | 1 KiB | 1.361× | 1.165× |
| logs | 4 KiB | 0.735× | 0.662× |
| logs | 64 KiB | 0.591× | 0.697× |
| logs | 1 MiB | 0.975× | 1.009× |
| logs | 16 MiB | 0.945× | 0.816× |
| silesia | 64 B | 1.104× | 1.280× |
| silesia | 1 KiB | 0.562× | 0.493× |
| silesia | 4 KiB | 1.678× | 1.729× |
| silesia | 64 KiB | 0.586× | 0.614× |
| silesia | 1 MiB | 0.863× | 1.003× |
| silesia | 16 MiB | 0.949× | 1.030× |
| literal-heavy | 64 B | 0.845× | 0.821× |
| literal-heavy | 1 KiB | 0.981× | 1.100× |
| literal-heavy | 4 KiB | 0.923× | 0.932× |
| literal-heavy | 64 KiB | 1.008× | 1.233× |
| literal-heavy | 1 MiB | 1.191× | 1.184× |
| literal-heavy | 16 MiB | 1.455× | 1.761× |
| match-heavy | 64 B | 6.405× | 6.392× |
| match-heavy | 1 KiB | 69.348× | 70.878× |
| match-heavy | 4 KiB | 103.356× | 121.742× |
| match-heavy | 64 KiB | 97.226× | 95.294× |
| match-heavy | 1 MiB | 110.382× | 106.985× |
| match-heavy | 16 MiB | 113.432× | 89.836× |

| Mode | Min | Median | Max | Geometric mean |
|---|---:|---:|---:|---:|
| Normal | 0.539× | 1.236× | 130.481× | 2.845× |
| Strict | 0.493× | 1.221× | 138.085× | 2.850× |
