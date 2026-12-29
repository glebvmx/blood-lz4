# Reproducing the seven-configuration study

The v0.1.2 harness adds a Rust control to the [v0.1.1 protocol](perf-method.md). The four original binaries come from the final v0.1.1 matrix. The decoder and its API are unchanged. The [Rust runner](../bench/rust/main.rs) uses [lz4_flex::block::decompress_into](https://docs.rs/lz4_flex/1.0.1/lz4_flex/block/fn.decompress_into.html) with caller-allocated storage and the raw compressed slice. There is no size prefix or frame decoder. Only Blood and Rattle have a Strict series.

## Exact inputs

The adapter, benchmark and differential harness are from [d00296d](https://github.com/glebvmx/blood-lz4/commit/d00296da7ee42b5d25e6b50693b152c3c0bcff38). The Rust compiler and target standard library came from the official [Linux x86-64 release manifest](https://static.rust-lang.org/dist/channel-rust-1.101.0.toml). The benchmark host ran Rust 1.101.0, LLVM 23.1.8, host triple `x86_64-unknown-linux-gnu`. The crate contains a [source revision](https://github.com/PSeitz/lz4_flex/tree/3985f3d17268feb6894f5c313b6012d428af1454) in `.cargo_vcs_info.json`. Its [published package](https://crates.io/crates/lz4_flex/1.0.1) and the adapter both forbid unsafe Rust. Only std and alloc were enabled. Frame support and its optional hashing dependency were omitted.

| Input | SHA-256 or Git revision |
|---|---|
| rustc commit | `4fe83d837d4fb63f0c49e9bf5c74ea07cb8ced25` |
| rustc archive, .tar.xz | `e4b015cbd2cc8abd44ab79e97f813e9f6053069ef1cb3093829d2f25e1a6baed` |
| rust-std archive, .tar.xz | `6114df92459b012144a6cdefd7779549344a115cb145d55541a51cba7719b3b4` |
| lz4_flex crate 1.0.1 | `8c3c60ef283d6bf3869b85affecc9245a1ea7ca0c428df9a4e201c2a8bf06d8c` |
| Rust runner on this host | `6611befd7b3b0c39d07719fe6c1e9e021b2bfa7b6d425fd38153f0bbb36edee6` |

The two Rust compiler invocations together took 0.711 s wall time on this host with tools and dependencies already unpacked. Incremental build time and heap allocation counts are N/A. The runner occupied 4,638,896 bytes with its runtime and symbols. The different linking and stripping policies preclude inferring library size from executable size.

## Prepare a fresh experiment

Use the [original setup](reproduce.md) for toolchains and the [v0.1.1 procedure](perf-method.md) for the four measured runners in `.work/pe/final`, `.work/silesia.tgz` and the 48 files in `.work/blocks`. The following uses rustup for convenience. The same compiler can be installed from the two pinned tarballs. Compare the [recorded hashes](../results/v0.1.2/runners.sha256) when replaying the experiment. New toolchains or link environments can produce different binaries. Record those runs separately. The Go orchestration commands use Go 1.25.5.

```sh
set -eu
rustup toolchain install 1.101.0 --profile minimal
export RUSTUP_TOOLCHAIN=1.101.0
rustc -vV | grep -Fx 'commit-hash: 4fe83d837d4fb63f0c49e9bf5c74ea07cb8ced25'
dir=.work/rust
out=.work/v012
mkdir -p "$dir" "$out/bin"
curl -fLsS --retry 3 https://static.crates.io/crates/lz4_flex/lz4_flex-1.0.1.crate -o "$dir/lz4.crate"
echo '8c3c60ef283d6bf3869b85affecc9245a1ea7ca0c428df9a4e201c2a8bf06d8c  .work/rust/lz4.crate' | sha256sum -c -
tar xzf "$dir/lz4.crate" -C "$dir"
rustc --crate-name lz4_flex --crate-type=rlib --edition=2021 -C opt-level=3 -C codegen-units=1 --cfg 'feature="std"' --cfg 'feature="alloc"' "$dir/lz4_flex-1.0.1/src/lib.rs" -o "$dir/liblz4_flex.rlib"
rustc --crate-name rustdec --edition=2021 -C opt-level=3 -C codegen-units=1 --extern "lz4_flex=$dir/liblz4_flex.rlib" bench/rust/main.rs -o "$out/bin/rustdec"

for runner in blood rattle godec cdec; do
  cp -p ".work/pe/final/$runner" "$out/bin/$runner"
done
go build -trimpath -o "$out/bin" ./cmd/bench ./cmd/check ./cmd/offsets
go build -trimpath -o "$out/pair" ./cmd/pair
(cd "$out" && bin/check -rust -trials 1024)
```

The check requires common valid blocks to decode byte for byte. It compares Rust and Blood output whenever both accept, and reports acceptance differences for cases outside the common contract. Two 64-byte canaries surround the Rust destination in correctness mode. The benchmark uses a fresh process per observation, a reusable destination, length checks and a rotating checksum returned to the harness. Warmup and I/O stay outside the timed section. Rust uses `Instant` around the loop.

## Run all three series

Use an available logical CPU in place of 21 as necessary. The reference comparison checks machine metadata, 48 fixture pairs, prior executable identities and observation counts, so a new machine needs a matching six-series reference collected there. The benchmark defaults to the original six series. An explicit list adds Rust.

```sh
d=.work/repro-v012
mkdir "$d"
"$out/bin/bench" -cpu 21 -samples 30 -bin-dir "$out/bin" \
  -silesia .work/silesia.tgz -revision d00296da7ee42b5d25e6b50693b152c3c0bcff38 \
  -only blood,rattle,godec,cdec,rustdec -out "$d/matrix"
"$out/pair" -a "$out/bin/blood" -b "$out/bin/rustdec" -blocks .work/blocks \
  -out "$d/paired" -cpu 21 -samples 30 -batch 8ms -mode normal \
  -sizes 64,1024,4096,65536,1048576,16777216 \
  -kinds zeroes,repetitive,random,json,logs,silesia,literal-heavy,match-heavy
"$out/bin/offsets" -cpu 21 -out "$d/offsets" -samples 30 -bin-dir "$out/bin" \
  -decoders blood/normal,rustdec/normal -offsets 1-128 \
  -lengths 16,64,256,4096,65536 -batch 1ms
go run ./cmd/studyreport -rust results/v0.1.1/optimized "$d/matrix" "$d/report"
```

To verify only the archived results, run the commands below from a clean checkout.

```sh
go test ./...
go vet ./...
go run ./cmd/studyreport -rust results/v0.1.1/optimized results/v0.1.2/matrix .work/rust-report
diff -ru results/v0.1.2/report .work/rust-report
```

All rates use decompressed bytes. The seven-way matrix records 10,080 process averages. Each separate pair uses the ratio of Blood ns/block to Rust ns/block. Values above 1 favor Rust. The paired runs randomize the starting decoder with 15 pairs in each order for each fixture. The offset sweep has 38,400 observations. No hardware counters were collected for Rust. The [v0.1.1 PMU runs](perf-counters.md) cover the original decoders.
