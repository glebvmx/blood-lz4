# PMU profile summaries

Samples counts the stacks read by perf script. Perf report may abbreviate its sample count. Lost is the value perf report exposed. Leaf symbol overhead comes from the flat perf report at a 0.5% threshold. Offset shares use all observed samples for the input. Flame graphs retain samples with at least one frame from the named runner.

| Decoder | Workload | Samples | Perf report samples | Lost | Runner leaves | Stacks |
| --- | --- | ---: | ---: | ---: | ---: | --- |
| blood | json | 1205 | 1K | 0 | 1183 (98.174%) | [SVG](flame/blood-json.svg) · [Folded](flame/blood-json.folded) |
| blood | logs | 1114 | 1K | 0 | 1092 (98.025%) | [SVG](flame/blood-logs.svg) · [Folded](flame/blood-logs.folded) |
| blood | repetitive | 1244 | 1K | 0 | 1213 (97.508%) | [SVG](flame/blood-repetitive.svg) · [Folded](flame/blood-repetitive.folded) |
| blood | silesia | 1070 | 1K | 0 | 993 (92.804%) | [SVG](flame/blood-silesia.svg) · [Folded](flame/blood-silesia.folded) |

## blood · json

| Runner leaf symbol | Self overhead |
| --- | ---: |
| block.decode_into | 99.78% |

| Runner leaf symbol | Offset | Samples | Share of total |
| --- | ---: | ---: | ---: |
| block.decode_into | `0x1ad` | 229 | 19.004% |
| block.decode_into | `0x1b3` | 138 | 11.452% |
| block.decode_into | `0x9b` | 92 | 7.635% |
| block.decode_into | `0x6c` | 72 | 5.975% |
| block.decode_into | `0x51` | 62 | 5.145% |
| block.decode_into | `0xbc` | 60 | 4.979% |
| block.decode_into | `0x169` | 45 | 3.734% |
| block.decode_into | `0x175` | 42 | 3.485% |
| block.decode_into | `0x1a1` | 39 | 3.237% |
| block.decode_into | `0x17b` | 37 | 3.071% |
| block.decode_into | `0x4b` | 36 | 2.988% |
| block.decode_into | `0xc4` | 35 | 2.905% |
| block.decode_into | `0xc0` | 28 | 2.324% |
| block.decode_into | `0x14a` | 27 | 2.241% |
| block.decode_into | `0xc8` | 20 | 1.660% |

## blood · logs

| Runner leaf symbol | Self overhead |
| --- | ---: |
| block.decode_into | 99.90% |

| Runner leaf symbol | Offset | Samples | Share of total |
| --- | ---: | ---: | ---: |
| block.decode_into | `0x1ad` | 209 | 18.761% |
| block.decode_into | `0x1b3` | 116 | 10.413% |
| block.decode_into | `0x9b` | 86 | 7.720% |
| block.decode_into | `0x14a` | 75 | 6.732% |
| block.decode_into | `0x17b` | 71 | 6.373% |
| block.decode_into | `0x51` | 57 | 5.117% |
| block.decode_into | `0xbc` | 51 | 4.578% |
| block.decode_into | `0x175` | 45 | 4.039% |
| block.decode_into | `0x6c` | 42 | 3.770% |
| block.decode_into | `0x5f` | 22 | 1.975% |
| block.decode_into | `0x4b` | 20 | 1.795% |
| block.decode_into | `0x6e` | 20 | 1.795% |
| block.decode_into | `0x14d` | 20 | 1.795% |
| block.decode_into | `0x1f6` | 18 | 1.616% |
| block.decode_into | `0x71` | 17 | 1.526% |

## blood · repetitive

| Runner leaf symbol | Self overhead |
| --- | ---: |
| block.expand | 88.46% |
| block.decode_into | 11.11% |

| Runner leaf symbol | Offset | Samples | Share of total |
| --- | ---: | ---: | ---: |
| block.expand | `0x236` | 581 | 46.704% |
| block.expand | `0x23c` | 465 | 37.379% |
| block.decode_into | `0x364` | 40 | 3.215% |
| block.decode_into | `0x33f` | 31 | 2.492% |
| block.decode_into | `0x34e` | 25 | 2.010% |
| block.decode_into | `0x351` | 22 | 1.768% |
| block.expand | `0x243` | 19 | 1.527% |
| block.decode_into | `0x349` | 9 | 0.723% |
| block.expand | `0x187` | 4 | 0.322% |
| block.decode_into | `0x4b` | 2 | 0.161% |
| block.decode_into | `0x333` | 2 | 0.161% |
| block.expand | `0x12c5` | 2 | 0.161% |
| block.decode_into | `0x35a` | 1 | 0.080% |
| block.decode_into | `0x3b7` | 1 | 0.080% |
| block.decode_into | `0x3db` | 1 | 0.080% |

## blood · silesia

| Runner leaf symbol | Self overhead |
| --- | ---: |
| block.decode_into | 91.20% |
| block.expand | 2.97% |

| Runner leaf symbol | Offset | Samples | Share of total |
| --- | ---: | ---: | ---: |
| block.decode_into | `0x1ad` | 210 | 19.626% |
| block.decode_into | `0x1b3` | 74 | 6.916% |
| block.decode_into | `0xbc` | 59 | 5.514% |
| block.decode_into | `0x17b` | 56 | 5.234% |
| block.decode_into | `0x9b` | 51 | 4.766% |
| block.decode_into | `0x14a` | 51 | 4.766% |
| block.decode_into | `0x51` | 41 | 3.832% |
| block.decode_into | `0x6c` | 34 | 3.178% |
| block.decode_into | `0x399` | 29 | 2.710% |
| block.decode_into | `0xd4` | 24 | 2.243% |
| block.decode_into | `0x4b` | 23 | 2.150% |
| block.decode_into | `0x175` | 16 | 1.495% |
| block.decode_into | `0x5c` | 15 | 1.402% |
| block.decode_into | `0x5f` | 15 | 1.402% |
| block.decode_into | `0x76` | 15 | 1.402% |
