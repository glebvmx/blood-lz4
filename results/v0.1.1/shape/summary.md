# Raw LZ4 block composition

All 48 raw and compressed SHA-256 pairs matched the benchmark manifest. The tables show the four 1 MiB inputs.

| Workload | Sequences | Matches | Short / long matches | Literal bytes | Short match bytes | Long match bytes | Overlap matches / match bytes | Most frequent offsets |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | --- |
| repetitive | 2 | 1 | 0 / 1 | 0.007% | 0.000% | 99.993% | 100.000% / 100.000% | 56 (1 matches) |
| silesia | 53171 | 53170 | 50790 / 2380 | 38.253% | 47.212% | 14.535% | 0.288% / 0.326% | 24 (552 matches), 70 (245 matches), 248 (228 matches) |
| logs | 59737 | 59736 | 47850 / 11886 | 2.392% | 57.735% | 39.873% | 0.000% / 0.000% | 8822 (5095 matches), 8722 (4192 matches), 8823 (3885 matches) |
| json | 35848 | 35847 | 35712 / 135 | 0.878% | 98.694% | 0.428% | 0.008% / 0.003% | 5950 (5069 matches), 59012 (3759 matches), 5850 (3555 matches) |

Short matches have lengths 4 through 32. The next table gives each probe's modeled hit percentage over all sequences and over all decoded bytes, in that order. The byte numerator includes the literals and match from each hit.

| Workload | Current | Exact headroom | Short overlap | Exact headroom and short overlap |
| --- | ---: | ---: | ---: | ---: |
| repetitive | 0.000% / 0.000% | 0.000% / 0.000% | 0.000% / 0.000% | 0.000% / 0.000% |
| silesia | 84.729% / 52.517% | 84.729% / 52.517% | 84.960% / 52.654% | 84.960% / 52.654% |
| logs | 80.094% / 59.804% | 80.096% / 59.806% | 80.094% / 59.804% | 80.096% / 59.806% |
| json | 99.604% / 99.554% | 99.604% / 99.554% | 99.604% / 99.554% | 99.607% / 99.556% |

Current requires 17 input bytes after the token and 46 destination bytes at the output cursor, at most 14 literals, and a non-overlapping match of at most 32 bytes. Exact headroom preserves both snapshot widths and requires the larger of 16 input bytes and the bytes through the offset and optional first extension. Its output bound is the literal count plus 32. Short overlap assumes a short-copy routine that generates repeated bytes from the initialized period and preserves the selected physical bounds. The variants model eligibility.

| Workload | Short snapshot | Offset-1 fill | Period seed | 32-byte expansion lanes | Scalar tail |
| --- | ---: | ---: | ---: | ---: | ---: |
| repetitive | 0.000% | 0.000% | 0.000% | 99.998% | 0.002% |
| silesia | 69.316% | 0.009% | 0.009% | 18.336% | 12.331% |
| logs | 59.145% | 0.000% | 0.000% | 37.162% | 3.692% |
| json | 99.561% | 0.002% | 0.000% | 0.416% | 0.021% |

Copy-stage percentages use logical match bytes. Sequence counts per copy stage in the CSV can overlap. Each short-probe hit performs one 16-byte literal store and one 32-byte match store. Physical store bytes for this path include any scratch bytes within the destination slice. The probe outcome CSV uses the first failed condition in guard order.
