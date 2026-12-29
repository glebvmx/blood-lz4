# Reproduce on Linux x86-64

Use a machine with AVX2, BMI2, glibc, Clang 19 with compiler-rt, Go 1.25.5, Git,
curl, dpkg-deb, coreutils, tar, taskset and GNU Time. Run commands from
the project root. Use a fresh working directory per revision. The comparison
needs network access during setup and disk space for Bazel. The Blood library
has no dependency on any of the comparison tools.

## Native Blood

```sh
set -eu
mkdir -p .work/blood bin
curl -fLsS --retry 3 https://github.com/anomalyco/blood/releases/download/v0.0.26/blood-0.0.26-linux-x86_64.tar.gz -o .work/blood.tgz
echo '48d8559540831112ae35d5699db990eec5176566eee8e3ac29505fd34e62c1e6  .work/blood.tgz' | sha256sum -c -
tar xzf .work/blood.tgz -C .work/blood
export PATH="$PWD/.work/blood:$PATH"
blood version
blood build --release --opt 3 driver.main -o bin/blood
blood check
blood test --release
blood test --release --seeds 64
blood test --asan
```

The unfiltered run includes deterministic tests. The second invocation
selects parameterized tests. On Debian, install the matching compiler-rt
package for ASan and set BLOOD_CC to the Clang binary if required.

## Comparison runners

```sh
mkdir -p .work/lz4
curl -fLsS --retry 3 https://codeload.github.com/lz4/lz4/tar.gz/36f36d0f3e59668936da3d2b3a48e85cd1613062 -o .work/lz4.tgz
echo 'b72b59238b072c7d74a0f041e268debdd7f7b1d9fd76ca3b104d8e33a52b2396  .work/lz4.tgz' | sha256sum -c -
tar xzf .work/lz4.tgz --strip-components=1 -C .work/lz4
clang -O3 -DNDEBUG -I.work/lz4/lib bench/c/main.c .work/lz4/lib/lz4.c -o bin/cdec
go mod download
go mod verify
go build -trimpath -o bin/godec ./cmd/godec
go build -trimpath -o bin/check ./cmd/check
go build -trimpath -o bin/bench ./cmd/bench
go run ./cmd/rattlesetup
bin/check
```

The Rattle setup command checks the library archive, Rattle source archive,
compiler package, compiler executable and Bazel binary before use. Bazel
works in an extracted tree in `.work` with the release module lock.
A cold build checks the standard library and can take several minutes.
The runner calls the release library directly. The source repository
of rattle-rnd is never used as a build directory.
[Setup and digest pins](../cmd/rattlesetup/main.go) · [Rattle v0.1.5](https://github.com/glebvmx/rattle-rnd/releases/tag/v0.1.5)

For extended differential checks, use `bin/check -seed 71221 -trials 512`.
The exact output oracle covers hand-coded goldens, generated sequences and
the Strict tail predicate. For arbitrary input the two Blood modes must agree
with Rattle on acceptance and bytes. Valid common-format blocks must also
agree with Go and C. Other differences are printed for inspection.
A separate Blood-only check shortens the destination by one byte. The
correctness adapter checks guard regions even when decoding fails.

## Profiling

The baseline source is commit `0dc7e562bac3124ded805a09e9d50f6bef4ab483`.
To profile that revision, copy the release's `cmd/profile` directory into
its checkout. Use the built-in Blood sampling profiler with the official
SIGPROF helper. Keep this run separate from throughput measurements.

```sh
mkdir -p .work/prof
curl -fLsS https://raw.githubusercontent.com/anomalyco/blood/5e39bf1df33b6f948a10ad29dc8060682bf0233d/tools/prof/prof_auto.c -o .work/prof/prof_auto.c
echo '2f2f80b0048e7fc4dce74d8ba2e467da29dd52c0459d31c6e599000398816bd3  .work/prof/prof_auto.c' | sha256sum -c -
clang -std=c11 -O2 -Wall -Wextra -Werror -shared -fPIC -o .work/prof/libprof.so .work/prof/prof_auto.c -ldl
export PROF_DIR="$PWD/.work/prof"
go run ./cmd/profile
blood profile block.decode_into --prove
blood profile block.expand --prove   # optimized revisions only
blood profile block.length --prove
blood profile driver.main --release --fn decode_into --asm
```

Follow the [measurement procedure](benchmark.md) for the matrix and
the independent sample statistics. To compare two complete runs from
the release checkout, execute the following command.

```sh
go run ./cmd/compare results/baseline results/optimized
```

## Check the ASan driver

For the 263-case run with an instrumented Blood driver, use a separate
working directory to retain the release runners for measurements.

```sh
mkdir -p .work/guard/bin
blood build --asan driver.main -o .work/guard/bin/blood
cp bin/rattle bin/godec bin/cdec bin/check .work/guard/bin/
(cd .work/guard && bin/check)
```
