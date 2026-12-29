# v0.1.0 build and environment record

For the v0.1.1 runner digests, PMU environment and follow-up measurements, see the [measurement procedure](perf-method.md) and [profiling notes](perf-counters.md). The wall times below are historical.

The benchmark used one Linux x86-64 host with an AMD Ryzen 9 5900X, 12 cores
and 24 hardware threads, kernel `6.12.122+deb13-amd64`, glibc 2.41 and
Debian Clang 19.1.7 (3+b1). All measured child processes ran on logical
CPU 21, SMT sibling 9, scaling governor `powersave`, boost enabled.
The machine was shared with other builds. The CPU was pinned but
its sibling and the rest of the machine were busy. Load average includes
runnable and uninterruptible tasks. Its values were high throughout all three
runs. Read the dispersion and rerun on an idle host before extrapolating
small differences. [Baseline load](../results/baseline/load.txt) · [Lane optimization load](../results/lanes/load.txt) · [Optimized load](../results/optimized/load.txt)

## Wall time in seconds

| Runner | First build | Incremental with edits | No-op with cache |
|---|---:|---:|---:|
| Blood | 1.389 | 0.898, 0.972 | N/A |
| Go | 8.402 | N/A | 0.188 |
| C | 2.012 | N/A | N/A |
| Rattle | 367.543 | N/A | 1.761 |

These are single observations on a shared host with distinct build systems.
The first column means a cold project build, with toolchains already
unpacked and normal filesystem caches. It includes different work.

* Blood used the distributed standard library store. The 0.898 s build
  followed the match algorithm edit and its tests, with a warm project
  store. The 0.972 s build added the checked short probe after its tests. No LTO, PGO or overflow overrides were used.
* Go used a fresh `GOCACHE` and `-trimpath`. The first build included
  fetching the Go module. The second used the same source and cache.
* Clang compiled the wrapper and `lz4.c` together at `-O3 -DNDEBUG`,
  without LTO. Both translation units are included in the runner.
* Bazel reported elapsed time including dependency resolution, compilation
  and Rattle verification (65 actions, critical path 320.14 s). Its warm
  invocation reported 63 cache hits. The initial setup downloader and Go
  wrapper build are outside Bazel's stopwatch. The Rattle binary target
  specifies `o3`, `whole_program` and `fallback = False`.

Bash `time` measured the first three commands. N/A marks measurements
unavailable in the recorded runs. Each JSON environment contains executable
byte sizes and SHA-256 values. These are complete individual runners including
their runtimes and CLI code. System shared libraries and build tools are
excluded. All timed binaries were kept between runs except the updated
Blood runner. [Raw baseline](../results/baseline/raw.json) · [Raw optimized](../results/optimized/raw.json)

## Input pins

| Input | Version or commit | SHA-256 or module source |
|---|---|---|
| Blood compiler | v0.0.26, `5e39bf1df33b6f948a10ad29dc8060682bf0233d` | [Archive, compiler and store](blood.md) |
| Rattle LZ4 | v0.1.5, `5fdfae7de9def70c0ff9131015d52b8feb4e4057` | `bf1fa61d833a95829ea82f4f4b0f98b2a9881d53ee5d7588972c68b6361b1b0c` |
| Rattle sources | `3237c1496bb7566637d2bacf51c67d8c984d4e56` | `4e5d430bc3da0ac290af65d97899923e08cb2941e95258d198666c8b752446f0` |
| Rattle compiler | 0.1.0+git3237c1496-1 | `f33002fbf311d44a0c1d4df229dbcbed5bdb06e401a992fb12f615fdc35747e0` |
| Bazel | 9.3.1 | `7f775b54bbec487efaf0f49ccda1d2ed02cd34f582edfdd6aeeec76e39ef585c` |
| Go linux-amd64 | 1.25.5 | `9e9b755d63b36acf30c12a9a3fc379243714c1c6d3dd72861da637f336ebb35b` |
| pierrec/lz4/v4 | v4.2.0, `cfe76d53e0b97945ca29f44db14a7bf72d2238fc` | [Go module sums](../go.sum) |
| liblz4 | v1.12.0, `36f36d0f3e59668936da3d2b3a48e85cd1613062` | `b72b59238b072c7d74a0f041e268debdd7f7b1d9fd76ca3b104d8e33a52b2396` |
| GNU Time Debian amd64 | 1.9-0.2 | `10257c6fe888e6578550b1f20705d282dd630b76f8df0c006aec3031fefe5e23` |
| Debian compiler-rt amd64 | 1:19.1.7-3+b1 | `0c03a0a8fa37228e2de6c36d02ff0806643885c515a8137d1bcd22e248497cd6` |
| Silesia mirror | `3f3fa2cdbbb3795c903b74e774acb309e1360337` | `c214c03af8eaacbaa560e3dcd92cb1ce6598a6e28a27c33911ad2e7c9f5708ae` |

The [Rattle installer](../cmd/rattlesetup/main.go) also pins the compiler
package and reuses the module lock distributed with the upstream release.
The [workflow](../.github/workflows/correctness.yml) pins its GitHub actions.
The [reproduction guide](reproduce.md) includes the official sampler source
and its digest.
