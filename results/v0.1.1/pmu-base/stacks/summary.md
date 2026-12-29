# PMU profile summaries

Samples counts the stacks read by perf script. Perf report may abbreviate its sample count. Lost is the value perf report exposed. Leaf symbol overhead comes from the flat perf report at a 0.5% threshold. Offset shares use all observed samples for the input. Flame graphs retain samples with at least one frame from the named runner.

| Decoder | Workload | Samples | Perf report samples | Lost | Runner leaves | Stacks |
| --- | --- | ---: | ---: | ---: | ---: | --- |
| blood | json | 901 | 901 | 0 | 870 (96.559%) | [SVG](flame/blood-json.svg) · [Folded](flame/blood-json.folded) |
| blood | logs | 964 | 964 | 0 | 927 (96.162%) | [SVG](flame/blood-logs.svg) · [Folded](flame/blood-logs.folded) |
| blood | repetitive | 928 | 928 | 0 | 903 (97.306%) | [SVG](flame/blood-repetitive.svg) · [Folded](flame/blood-repetitive.folded) |
| blood | silesia | 905 | 905 | 0 | 829 (91.602%) | [SVG](flame/blood-silesia.svg) · [Folded](flame/blood-silesia.folded) |
| cdec | json | 1084 | 1K | 0 | 1064 (98.155%) | [SVG](flame/cdec-json.svg) · [Folded](flame/cdec-json.folded) |
| cdec | logs | 923 | 923 | 0 | 897 (97.183%) | [SVG](flame/cdec-logs.svg) · [Folded](flame/cdec-logs.folded) |
| cdec | repetitive | 943 | 943 | 0 | 918 (97.349%) | [SVG](flame/cdec-repetitive.svg) · [Folded](flame/cdec-repetitive.folded) |
| cdec | silesia | 1135 | 1K | 0 | 1111 (97.885%) | [SVG](flame/cdec-silesia.svg) · [Folded](flame/cdec-silesia.folded) |
| godec | json | 649 | 649 | 0 | 626 (96.456%) | [SVG](flame/godec-json.svg) · [Folded](flame/godec-json.folded) |
| godec | logs | 960 | 960 | 0 | 929 (96.771%) | [SVG](flame/godec-logs.svg) · [Folded](flame/godec-logs.folded) |
| godec | repetitive | 783 | 783 | 0 | 768 (98.084%) | [SVG](flame/godec-repetitive.svg) · [Folded](flame/godec-repetitive.folded) |
| godec | silesia | 730 | 730 | 0 | 706 (96.712%) | [SVG](flame/godec-silesia.svg) · [Folded](flame/godec-silesia.folded) |
| gopure | json | 852 | 852 | 0 | 835 (98.005%) | [SVG](flame/gopure-json.svg) · [Folded](flame/gopure-json.folded) |
| gopure | logs | 1024 | 1K | 0 | 1004 (98.047%) | [SVG](flame/gopure-logs.svg) · [Folded](flame/gopure-logs.folded) |
| gopure | repetitive | 1083 | 1K | 0 | 1063 (98.153%) | [SVG](flame/gopure-repetitive.svg) · [Folded](flame/gopure-repetitive.folded) |
| gopure | silesia | 935 | 935 | 0 | 918 (98.182%) | [SVG](flame/gopure-silesia.svg) · [Folded](flame/gopure-silesia.folded) |
| rattle | json | 1007 | 1K | 0 | 989 (98.213%) | [SVG](flame/rattle-json.svg) · [Folded](flame/rattle-json.folded) |
| rattle | logs | 1352 | 1K | 0 | 1327 (98.151%) | [SVG](flame/rattle-logs.svg) · [Folded](flame/rattle-logs.folded) |
| rattle | repetitive | 894 | 894 | 0 | 878 (98.210%) | [SVG](flame/rattle-repetitive.svg) · [Folded](flame/rattle-repetitive.folded) |
| rattle | silesia | 860 | 860 | 0 | 830 (96.512%) | [SVG](flame/rattle-silesia.svg) · [Folded](flame/rattle-silesia.folded) |

## blood · json

| Runner leaf symbol | Self overhead |
| --- | ---: |
| block.decode_into | 99.65% |

| Runner leaf symbol | Offset | Samples | Share of total |
| --- | ---: | ---: | ---: |
| block.decode_into | `0x244` | 144 | 15.982% |
| block.decode_into | `0x20f` | 89 | 9.878% |
| block.decode_into | `0x24a` | 76 | 8.435% |
| block.decode_into | `0x135` | 63 | 6.992% |
| block.decode_into | `0x15d` | 54 | 5.993% |
| block.decode_into | `0x159` | 39 | 4.329% |
| block.decode_into | `0x209` | 36 | 3.996% |
| block.decode_into | `0xeb` | 33 | 3.663% |
| block.decode_into | `0x105` | 33 | 3.663% |
| block.decode_into | `0x165` | 33 | 3.663% |
| block.decode_into | `0x205` | 31 | 3.441% |
| block.decode_into | `0x108` | 20 | 2.220% |
| block.decode_into | `0x22b` | 19 | 2.109% |
| block.decode_into | `0x1f4` | 17 | 1.887% |
| block.decode_into | `0xe2` | 16 | 1.776% |

## blood · logs

| Runner leaf symbol | Self overhead |
| --- | ---: |
| block.decode_into | 97.68% |

| Runner leaf symbol | Offset | Samples | Share of total |
| --- | ---: | ---: | ---: |
| block.decode_into | `0x20f` | 80 | 8.299% |
| block.decode_into | `0x244` | 79 | 8.195% |
| block.decode_into | `0x135` | 57 | 5.913% |
| block.decode_into | `0x1303` | 54 | 5.602% |
| block.decode_into | `0x209` | 49 | 5.083% |
| block.decode_into | `0x24a` | 39 | 4.046% |
| block.decode_into | `0x12b8` | 33 | 3.423% |
| block.decode_into | `0x1e5` | 28 | 2.905% |
| block.decode_into | `0xe2` | 27 | 2.801% |
| block.decode_into | `0x159` | 26 | 2.697% |
| block.decode_into | `0x105` | 24 | 2.490% |
| block.decode_into | `0x12be` | 20 | 2.075% |
| block.decode_into | `0x108` | 19 | 1.971% |
| block.decode_into | `0x1df` | 18 | 1.867% |
| block.decode_into | `0xeb` | 17 | 1.763% |

## blood · repetitive

| Runner leaf symbol | Self overhead |
| --- | ---: |
| block.decode_into | 99.70% |

| Runner leaf symbol | Offset | Samples | Share of total |
| --- | ---: | ---: | ---: |
| block.decode_into | `0x12b8` | 750 | 80.819% |
| block.decode_into | `0x12be` | 81 | 8.728% |
| block.decode_into | `0x1288` | 50 | 5.388% |
| block.decode_into | `0x36d` | 6 | 0.647% |
| block.decode_into | `0x350` | 5 | 0.539% |
| block.decode_into | `0x36a` | 4 | 0.431% |
| block.decode_into | `0x353` | 2 | 0.216% |
| block.decode_into | `0x35f` | 2 | 0.216% |
| block.decode_into | `0x376` | 2 | 0.216% |
| block.decode_into | `0x12ac` | 1 | 0.108% |

## blood · silesia

| Runner leaf symbol | Self overhead |
| --- | ---: |
| block.decode_into | 92.36% |

| Runner leaf symbol | Offset | Samples | Share of total |
| --- | ---: | ---: | ---: |
| block.decode_into | `0x1303` | 120 | 13.260% |
| block.decode_into | `0x244` | 108 | 11.934% |
| block.decode_into | `0x20f` | 53 | 5.856% |
| block.decode_into | `0x1312` | 39 | 4.309% |
| block.decode_into | `0x159` | 37 | 4.088% |
| block.decode_into | `0x24a` | 33 | 3.646% |
| block.decode_into | `0xe2` | 31 | 3.425% |
| block.decode_into | `0x135` | 31 | 3.425% |
| block.decode_into | `0x209` | 29 | 3.204% |
| block.decode_into | `0x105` | 25 | 2.762% |
| block.decode_into | `0x174` | 20 | 2.210% |
| block.decode_into | `0x205` | 16 | 1.768% |
| block.decode_into | `0x12ef` | 16 | 1.768% |
| block.decode_into | `0x12e3` | 15 | 1.657% |
| block.decode_into | `0x1df` | 14 | 1.547% |

## cdec · json

| Runner leaf symbol | Self overhead |
| --- | ---: |
| LZ4_decompress_safe | 99.87% |

| Runner leaf symbol | Offset | Samples | Share of total |
| --- | ---: | ---: | ---: |
| LZ4_decompress_safe | `0x28c` | 183 | 16.882% |
| LZ4_decompress_safe | `0x286` | 109 | 10.055% |
| LZ4_decompress_safe | `0x292` | 98 | 9.041% |
| LZ4_decompress_safe | `0x2a4` | 51 | 4.705% |
| LZ4_decompress_safe | `0x2a0` | 50 | 4.613% |
| LZ4_decompress_safe | `0x298` | 48 | 4.428% |
| LZ4_decompress_safe | `0x29c` | 46 | 4.244% |
| LZ4_decompress_safe | `0x1bb` | 39 | 3.598% |
| LZ4_decompress_safe | `0x1ed` | 38 | 3.506% |
| LZ4_decompress_safe | `0x1b6` | 36 | 3.321% |
| LZ4_decompress_safe | `0x1c9` | 36 | 3.321% |
| LZ4_decompress_safe | `0x11d` | 34 | 3.137% |
| LZ4_decompress_safe | `0x1e2` | 32 | 2.952% |
| LZ4_decompress_safe | `0x2a8` | 28 | 2.583% |
| LZ4_decompress_safe | `0x209` | 18 | 1.661% |

## cdec · logs

| Runner leaf symbol | Self overhead |
| --- | ---: |
| LZ4_decompress_safe | 99.84% |

| Runner leaf symbol | Offset | Samples | Share of total |
| --- | ---: | ---: | ---: |
| LZ4_decompress_safe | `0xf3` | 156 | 16.901% |
| LZ4_decompress_safe | `0x102` | 75 | 8.126% |
| LZ4_decompress_safe | `0x1c9` | 60 | 6.501% |
| LZ4_decompress_safe | `0x286` | 44 | 4.767% |
| LZ4_decompress_safe | `0x28c` | 40 | 4.334% |
| LZ4_decompress_safe | `0x1bb` | 38 | 4.117% |
| LZ4_decompress_safe | `0x292` | 34 | 3.684% |
| LZ4_decompress_safe | `0x1b6` | 30 | 3.250% |
| LZ4_decompress_safe | `0x11d` | 28 | 3.034% |
| LZ4_decompress_safe | `0xfa` | 25 | 2.709% |
| LZ4_decompress_safe | `0x123` | 25 | 2.709% |
| LZ4_decompress_safe | `0x1d3` | 25 | 2.709% |
| LZ4_decompress_safe | `0x1e2` | 20 | 2.167% |
| LZ4_decompress_safe | `0x106` | 17 | 1.842% |
| LZ4_decompress_safe | `0x1cd` | 16 | 1.733% |

## cdec · repetitive

| Runner leaf symbol | Self overhead |
| --- | ---: |
| LZ4_decompress_safe | 99.68% |

| Runner leaf symbol | Offset | Samples | Share of total |
| --- | ---: | ---: | ---: |
| LZ4_decompress_safe | `0x86d` | 752 | 79.745% |
| LZ4_decompress_safe | `0x87a` | 79 | 8.378% |
| LZ4_decompress_safe | `0x867` | 43 | 4.560% |
| LZ4_decompress_safe | `0x874` | 29 | 3.075% |
| LZ4_decompress_safe | `0x32f` | 8 | 0.848% |
| LZ4_decompress_safe | `0x339` | 3 | 0.318% |
| LZ4_decompress_safe | `0x33f` | 3 | 0.318% |
| LZ4_decompress_safe | `0x33c` | 1 | 0.106% |

## cdec · silesia

| Runner leaf symbol | Self overhead |
| --- | ---: |
| LZ4_decompress_safe | 99.82% |

| Runner leaf symbol | Offset | Samples | Share of total |
| --- | ---: | ---: | ---: |
| LZ4_decompress_safe | `0xf3` | 223 | 19.648% |
| LZ4_decompress_safe | `0xfa` | 105 | 9.251% |
| LZ4_decompress_safe | `0x1e2` | 55 | 4.846% |
| LZ4_decompress_safe | `0x102` | 51 | 4.493% |
| LZ4_decompress_safe | `0x1c9` | 44 | 3.877% |
| LZ4_decompress_safe | `0x11d` | 36 | 3.172% |
| LZ4_decompress_safe | `0x286` | 34 | 2.996% |
| LZ4_decompress_safe | `0x1bb` | 26 | 2.291% |
| LZ4_decompress_safe | `0x1be` | 24 | 2.115% |
| LZ4_decompress_safe | `0x1d3` | 24 | 2.115% |
| LZ4_decompress_safe | `0x131` | 23 | 2.026% |
| LZ4_decompress_safe | `0x29c` | 21 | 1.850% |
| LZ4_decompress_safe | `0x1b6` | 20 | 1.762% |
| LZ4_decompress_safe | `0x28c` | 20 | 1.762% |
| LZ4_decompress_safe | `0x110` | 18 | 1.586% |

## godec · json

| Runner leaf symbol | Self overhead |
| --- | ---: |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | 99.33% |

| Runner leaf symbol | Offset | Samples | Share of total |
| --- | ---: | ---: | ---: |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x2e7` | 94 | 14.484% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x89` | 56 | 8.629% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x80` | 54 | 8.320% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x2f6` | 50 | 7.704% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x2ed` | 44 | 6.780% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x2f1` | 43 | 6.626% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x2ad` | 35 | 5.393% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x2c4` | 26 | 4.006% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x7c` | 24 | 3.698% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x285` | 21 | 3.236% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x68` | 20 | 3.082% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x2c0` | 17 | 2.619% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x55` | 16 | 2.465% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x63` | 14 | 2.157% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x2ca` | 12 | 1.849% |

## godec · logs

| Runner leaf symbol | Self overhead |
| --- | ---: |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | 99.32% |

| Runner leaf symbol | Offset | Samples | Share of total |
| --- | ---: | ---: | ---: |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0xc1` | 133 | 13.854% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x89` | 72 | 7.500% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x80` | 59 | 6.146% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0xd1` | 54 | 5.625% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0xc8` | 34 | 3.542% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0xa3` | 33 | 3.438% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0xb8` | 31 | 3.229% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x63` | 27 | 2.812% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x346` | 22 | 2.292% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x7c` | 20 | 2.083% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0xc4` | 20 | 2.083% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x369` | 20 | 2.083% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x55` | 19 | 1.979% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0xaf` | 18 | 1.875% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x51` | 17 | 1.771% |

## godec · repetitive

| Runner leaf symbol | Self overhead |
| --- | ---: |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | 99.10% |

| Runner leaf symbol | Offset | Samples | Share of total |
| --- | ---: | ---: | ---: |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0xacc` | 169 | 21.584% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0xad6` | 153 | 19.540% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0xad2` | 152 | 19.413% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0xadb` | 137 | 17.497% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x2ad` | 42 | 5.364% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x2b3` | 39 | 4.981% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0xac7` | 24 | 3.065% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0xae3` | 12 | 1.533% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0xaeb` | 12 | 1.533% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0xadf` | 7 | 0.894% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0xae7` | 5 | 0.639% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x2b0` | 2 | 0.255% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x720` | 2 | 0.255% |
| main.decodeLoop | `0x68` | 2 | 0.255% |
| github.com/pierrec/lz4/v4/internal/lz4block.UncompressBlock | `0x67` | 1 | 0.128% |

## godec · silesia

| Runner leaf symbol | Self overhead |
| --- | ---: |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | 97.98% |
| runtime.memmove | 1.54% |

| Runner leaf symbol | Offset | Samples | Share of total |
| --- | ---: | ---: | ---: |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0xc1` | 116 | 15.890% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x2e7` | 36 | 4.932% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0xc8` | 34 | 4.658% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x89` | 31 | 4.247% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x80` | 29 | 3.973% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0xd1` | 23 | 3.151% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0xe3` | 22 | 3.014% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x285` | 22 | 3.014% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0xa3` | 21 | 2.877% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0xb8` | 20 | 2.740% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0xaf` | 17 | 2.329% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x2ed` | 14 | 1.918% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x58` | 13 | 1.781% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x63` | 12 | 1.644% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlock.abi0 | `0x7c` | 12 | 1.644% |

## gopure · json

| Runner leaf symbol | Self overhead |
| --- | ---: |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | 67.94% |
| runtime.memmove | 31.31% |

| Runner leaf symbol | Offset | Samples | Share of total |
| --- | ---: | ---: | ---: |
| runtime.memmove | `0x169` | 80 | 9.390% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x3ee` | 49 | 5.751% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x3d1` | 44 | 5.164% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x140` | 32 | 3.756% |
| runtime.memmove | `0x16f` | 32 | 3.756% |
| runtime.memmove | `0x173` | 28 | 3.286% |
| runtime.memmove | `0x179` | 26 | 3.052% |
| runtime.memmove | `0x2c` | 22 | 2.582% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x327` | 19 | 2.230% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x37c` | 18 | 2.113% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x320` | 17 | 1.995% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x66e` | 17 | 1.995% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x593` | 15 | 1.761% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x12d` | 14 | 1.643% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x308` | 14 | 1.643% |

## gopure · logs

| Runner leaf symbol | Self overhead |
| --- | ---: |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | 80.37% |
| runtime.memmove | 18.95% |

| Runner leaf symbol | Offset | Samples | Share of total |
| --- | ---: | ---: | ---: |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x1d2` | 76 | 7.422% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x140` | 46 | 4.492% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x3d1` | 39 | 3.809% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x1d6` | 36 | 3.516% |
| runtime.memmove | `0x17e` | 34 | 3.320% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x3ee` | 33 | 3.223% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x66e` | 32 | 3.125% |
| runtime.memmove | `0x169` | 32 | 3.125% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x143` | 27 | 2.637% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x123` | 26 | 2.539% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0xe3` | 24 | 2.344% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x100` | 18 | 1.758% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x19e` | 17 | 1.660% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x319` | 16 | 1.562% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x1ca` | 15 | 1.465% |

## gopure · repetitive

| Runner leaf symbol | Self overhead |
| --- | ---: |
| runtime.memmove | 90.76% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | 8.92% |

| Runner leaf symbol | Offset | Samples | Share of total |
| --- | ---: | ---: | ---: |
| runtime.memmove | `0x465` | 260 | 24.007% |
| runtime.memmove | `0x44f` | 227 | 20.960% |
| runtime.memmove | `0x45b` | 155 | 14.312% |
| runtime.memmove | `0x445` | 149 | 13.758% |
| runtime.memmove | `0x460` | 58 | 5.355% |
| runtime.memmove | `0x456` | 46 | 4.247% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x59a` | 41 | 3.786% |
| runtime.memmove | `0x44a` | 27 | 2.493% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x597` | 17 | 1.570% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x593` | 15 | 1.385% |
| runtime.memmove | `0x440` | 14 | 1.293% |
| runtime.memmove | `0x452` | 14 | 1.293% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x58c` | 6 | 0.554% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x5a7` | 5 | 0.462% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x3c4` | 2 | 0.185% |

## gopure · silesia

| Runner leaf symbol | Self overhead |
| --- | ---: |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | 83.25% |
| runtime.memmove | 15.95% |

| Runner leaf symbol | Offset | Samples | Share of total |
| --- | ---: | ---: | ---: |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x1d2` | 119 | 12.727% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x1d6` | 45 | 4.813% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x117` | 38 | 4.064% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x140` | 36 | 3.850% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x100` | 31 | 3.316% |
| runtime.memmove | `0x169` | 26 | 2.781% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0xe3` | 23 | 2.460% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x66e` | 21 | 2.246% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x1ca` | 18 | 1.925% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x19e` | 17 | 1.818% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x1cd` | 17 | 1.818% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x10f` | 16 | 1.711% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x60b` | 16 | 1.711% |
| runtime.memmove | `0x54` | 16 | 1.711% |
| github.com/pierrec/lz4/v4/internal/lz4block.decodeBlockGo | `0x176` | 15 | 1.604% |

## rattle · json

| Runner leaf symbol | Self overhead |
| --- | ---: |
| lz4::decode_into | 99.75% |

| Runner leaf symbol | Offset | Samples | Share of total |
| --- | ---: | ---: | ---: |
| lz4::decode_into | `0x13b` | 75 | 7.448% |
| lz4::decode_into | `0x141` | 72 | 7.150% |
| lz4::decode_into | `0x200` | 59 | 5.859% |
| lz4::decode_into | `0x1f9` | 53 | 5.263% |
| lz4::decode_into | `0x1ea` | 52 | 5.164% |
| lz4::decode_into | `0x12d` | 51 | 5.065% |
| lz4::decode_into | `0x20d` | 44 | 4.369% |
| lz4::decode_into | `0xbb` | 39 | 3.873% |
| lz4::decode_into | `0x147` | 35 | 3.476% |
| lz4::decode_into | `0x1a8` | 32 | 3.178% |
| lz4::decode_into | `0x206` | 32 | 3.178% |
| lz4::decode_into | `0x14e` | 31 | 3.078% |
| lz4::decode_into | `0x11f` | 28 | 2.781% |
| lz4::decode_into | `0xd9` | 26 | 2.582% |
| lz4::decode_into | `0x4f` | 22 | 2.185% |

## rattle · logs

| Runner leaf symbol | Self overhead |
| --- | ---: |
| lz4::decode_into | 99.72% |

| Runner leaf symbol | Offset | Samples | Share of total |
| --- | ---: | ---: | ---: |
| lz4::decode_into | `0xaec` | 82 | 6.065% |
| lz4::decode_into | `0x12d` | 66 | 4.882% |
| lz4::decode_into | `0x200` | 55 | 4.068% |
| lz4::decode_into | `0x141` | 52 | 3.846% |
| lz4::decode_into | `0x1f9` | 52 | 3.846% |
| lz4::decode_into | `0x105` | 48 | 3.550% |
| lz4::decode_into | `0x13b` | 42 | 3.107% |
| lz4::decode_into | `0x1ea` | 42 | 3.107% |
| lz4::decode_into | `0x20d` | 42 | 3.107% |
| lz4::decode_into | `0xaf8` | 37 | 2.737% |
| lz4::decode_into | `0xaff` | 35 | 2.589% |
| lz4::decode_into | `0x147` | 32 | 2.367% |
| lz4::decode_into | `0x128` | 30 | 2.219% |
| lz4::decode_into | `0xaf2` | 30 | 2.219% |
| lz4::decode_into | `0x14e` | 28 | 2.071% |

## rattle · repetitive

| Runner leaf symbol | Self overhead |
| --- | ---: |
| lz4::decode_into | 99.86% |

| Runner leaf symbol | Offset | Samples | Share of total |
| --- | ---: | ---: | ---: |
| lz4::decode_into | `0xaec` | 405 | 45.302% |
| lz4::decode_into | `0xaf8` | 372 | 41.611% |
| lz4::decode_into | `0xaf2` | 47 | 5.257% |
| lz4::decode_into | `0xaff` | 33 | 3.691% |
| lz4::decode_into | `0x518` | 8 | 0.895% |
| lz4::decode_into | `0x51b` | 5 | 0.559% |
| lz4::decode_into | `0x528` | 4 | 0.447% |
| lz4::decode_into | `0x50c` | 2 | 0.224% |
| _table_21 | `0x9` | 1 | 0.112% |
| lz4::decode_into | `0x9d2` | 1 | 0.112% |

## rattle · silesia

| Runner leaf symbol | Self overhead |
| --- | ---: |
| lz4::decode_into | 98.78% |
| lz4::expand | 0.97% |

| Runner leaf symbol | Offset | Samples | Share of total |
| --- | ---: | ---: | ---: |
| lz4::decode_into | `0x141` | 58 | 6.744% |
| lz4::decode_into | `0x1f9` | 49 | 5.698% |
| lz4::decode_into | `0x13b` | 40 | 4.651% |
| lz4::decode_into | `0x200` | 35 | 4.070% |
| lz4::decode_into | `0x2f7` | 32 | 3.721% |
| lz4::decode_into | `0x12d` | 26 | 3.023% |
| lz4::decode_into | `0x14e` | 19 | 2.209% |
| lz4::decode_into | `0x147` | 17 | 1.977% |
| lz4::decode_into | `0x108` | 16 | 1.860% |
| lz4::decode_into | `0x20d` | 16 | 1.860% |
| lz4::decode_into | `0xa3` | 14 | 1.628% |
| lz4::decode_into | `0x105` | 14 | 1.628% |
| lz4::decode_into | `0x78` | 12 | 1.395% |
| lz4::decode_into | `0xbb` | 12 | 1.395% |
| lz4::decode_into | `0x188` | 12 | 1.395% |
