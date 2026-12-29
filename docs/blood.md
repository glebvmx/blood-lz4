# Blood implementation and verification

## Toolchain and standard library

The project pins Blood 0.0.26 in [package.blood](../package.blood). The
upstream release tag resolves to source commit
`5e39bf1df33b6f948a10ad29dc8060682bf0233d`. The official Linux x86-64
archive has SHA-256
`48d8559540831112ae35d5699db990eec5176566eee8e3ac29505fd34e62c1e6`.
The verified unpacked compiler binary has SHA-256
`f6f1c44da629d35f7fc79dfb3fe16bbc4ed8aaeaba0877659229b579e2413f40`.
Its version output reports `#9278c48e` and store vintage `#33f2e756`.
Keep the archive's version-matched standard library store beside the binary. The Linux x86-64
distribution targets x86-64-v3 and requires glibc 2.27 or newer. The
documented minimum Clang version for native builds is 16. [Release](https://github.com/anomalyco/blood/releases/tag/v0.0.26) · [Assets and digests](https://github.com/anomalyco/blood/releases/expanded_assets/v0.0.26) · [Pinned tooling guide](https://github.com/anomalyco/blood/blob/5e39bf1df33b6f948a10ad29dc8060682bf0233d/skills/blood/SKILL.md)

The self-hosted compiler performs type and ownership checks before passing
its intermediate representation through verification and code generation.
It keeps a definition-addressed store for incremental work and has a VM for
compile-time evaluation and tests. The native release workflow supports
LLVM IR output, optimization levels, LTO and PGO. The profiling CLI can
inspect generated assembly, allocation calls and proof coverage before LLVM.
Blood retains checked integer arithmetic in release builds. The project
keeps the default trapping arithmetic while using explicit guards for expected
input errors. [Compiler stages](https://github.com/anomalyco/blood/blob/5e39bf1df33b6f948a10ad29dc8060682bf0233d/compiler/README.md) · [Build flags and cache](https://github.com/anomalyco/blood/blob/5e39bf1df33b6f948a10ad29dc8060682bf0233d/docs/compiler-workflow.md) · [Profiling guide](https://github.com/anomalyco/blood/blob/5e39bf1df33b6f948a10ad29dc8060682bf0233d/docs/guide/perf.md)

## Memory and the output contract

The decoder takes a borrowed `[u8]` input and a mutable `[u8]` output.
Blood checks the exclusive mutable borrow and the lifetimes of views. The
caller owns both buffers and can reuse the same output after each call.
Vectors have uniquely owned storage without a garbage collector or hidden
reference count. A slice lends the storage without cloning it. The decoder
has no host capability requirements, imports no compression package and
allocates neither a dictionary nor an intermediate output. The separate
driver owns file I/O and allocation. [Decoder](../src/block.blood) · [Driver](../src/driver.blood) · [Ownership](https://github.com/anomalyco/blood/blob/5e39bf1df33b6f948a10ad29dc8060682bf0233d/docs/guide/ownership.md) · [Byte and slice APIs](https://github.com/anomalyco/blood/blob/5e39bf1df33b6f948a10ad29dc8060682bf0233d/docs/guide/bytes.md)

On `.Some(n)`, consume exactly the first `n` bytes. The unused suffix can
change. On `.None`, discard any partial output and reuse the buffer for
another call. Each call starts with an empty logical dictionary regardless
of the bytes already in the destination. A bounded Blood slice can reject a valid block whose expansion
would exceed the window. The Rattle comparison accepts a mutable vector and
permits it to grow. [Decoder](../src/block.blood) · [Pinned Rattle API](https://github.com/glebvmx/rattle-rnd/blob/5fdfae7de9def70c0ff9131015d52b8feb4e4057/docs/API.md)

## Decoder invariants

The following source-level argument uses integer arithmetic over mathematical
indices. The explicit checks keep the machine calculations inside their
valid ranges.

| State or operation | Invariant used by the decoder |
| --- | --- |
| Sequence boundary | `pos <= src.len` and `used <= dst.len`. Bytes before `used` belong to this call. |
| Token, lengths and offset | The token and each extension byte require a remaining input byte. The little-endian offset requires two. An extension has a running length `n <= limit` and rejects each part larger than `limit - n` before addition. Each extension consumes a byte and must end with a value below 255. |
| Literals | The count must fit both `src.len - pos` and `dst.len - used`. The two cursors can then advance without overflow or crossing a slice boundary. |
| Match | The distance must be in `1..=used` and the match length must fit `dst.len - used`. For match byte `j`, the required dictionary byte is at `used + j - distance`, strictly before the output index `used + j`. It belongs either to the preceding prefix or to an earlier byte of this match. This is what allows a match to extend past the size of its initial dictionary segment. |
| Termination | Success requires a literal-only final sequence that consumes the entire input. Its low token nibble has no effect. Every continuing sequence consumes input, so bounded input gives termination. |

With a last match, let `S` be its output start, `M` its length and `L`
the length of the final literals. Then the result length is `S + M + L`.
Strict requires `L >= 5` and `M + L >= 12`. The implementation can test
the second condition with `L >= 12` or `M >= 12 - L` in the branch
where the subtraction is safe. Literal-only blocks skip both conditions.
For a fixed input and output window, each Strict success implies Normal
success with the same length and bytes. A difference in acceptance can occur
even between two encodings that produce the same bytes. [Decoder](../src/block.blood) · [Rattle trace and Strict rationale](https://github.com/glebvmx/rattle-rnd/blob/5fdfae7de9def70c0ff9131015d52b8feb4e4057/docs/STRICT_LZ4.md)

### v0.1.1 copy paths

Every path commits a logical prefix ending at `used`. A wide store may
touch initialized scratch bytes beyond that prefix, within the caller's
slice. The next sequence can use only bytes in the committed prefix as
its dictionary. These rules apply in both decoding modes. [Decoder](../src/block.blood)

The short-sequence probe reserves 17 input bytes after the token and
78 output bytes from `used`. At most 14 literals, two offset bytes and
one extension byte fit inside that input reservation. A match of at most
64 bytes can use the extension only when its value is at most 45, so
that byte terminates the extension. The probe also requires the match
distance to be at least the run length and at most the match start. A
miss leaves the cursors and output at the state immediately after reading
the token. [Short probe](../src/block.blood#L88)

On a hit, a 16-byte literal snapshot is followed by a 32-byte dictionary
snapshot at the start of the match. A run of 33 through 64 bytes needs a
second 32-byte snapshot ending exactly at the match boundary. Both
snapshots use the validated distance to address the same dictionary.
Their writes may overlap and agree on the intersection. For a run
shorter than 32, only the first `run` bytes of the dictionary snapshot
become output. The furthest store ends after 14 literal positions plus
64 match positions. [Short probe](../src/block.blood#L91)

The general parser first checks that the logical literal run fits both
slices. It can then use a 32-byte literal snapshot for a run of at most
32 bytes when the full lane fits both slices. Its 32-byte match snapshot
similarly requires a logical run of at most 32 bytes, a distance at least
as large as the run and room for the full lane in the destination. The
match snapshot starts within the dictionary and only the requested run
becomes part of the output. Exact-width copies or the bounded expansion
handle the remaining cases. [General parser](../src/block.blood#L119)

The outlined expansion writes only inside the requested match. A distance
of one reduces to filling that range. For a non-unit distance and a run of
at least 256 bytes, the expansion starts at the origin of the source period.
While the initialized span from the origin is below 512, each step copies
up to that span into an adjacent, disjoint region, clipped to the remaining
match. Complete steps double the span and preserve its phase as a
multiple of the original distance. A clipped step ends the match. If any
bytes remain after seeding, a forward copy uses the established span as
its look-back, reading each byte from before its destination. [Long expansion](../src/block.blood#L23)

For runs from 32 through 255 bytes, seed copies grow a short look-back
until a full 32-byte lane fits in the initialized history. Each lane
stays inside the requested match. For a distance of at least 32, the
last lane can move back to end at the match boundary. Its source ends at
or before the start of that lane and any overwritten output bytes receive
the same values. Scalar copying handles the remaining short runs and
tails. [Lane expansion](../src/block.blood#L51)

## What each check establishes

- **Source types and compiler verification.** The ownership checker covers
  access and lifetimes for slices. The compiler's BIR verifier uses
  abstract interpretation to discharge numeric checks it can establish,
  including bounds and overflow. Remaining guards stay checked. The
  compiler's result depends on the soundness of the checker, standard
  library, runtime and backend. Upstream documents known gaps in the
  pre-alpha ownership checker. [BIR verifier](https://github.com/anomalyco/blood/blob/5e39bf1df33b6f948a10ad29dc8060682bf0233d/compiler/prove/README.md) · [Upstream trust boundary](https://github.com/anomalyco/blood/blob/5e39bf1df33b6f948a10ad29dc8060682bf0233d/.github/SECURITY.md)
- **Runtime contracts and tests.** Blood evaluates `requires` and
  `ensures` at runtime. The decoder performs its own malformed-input
  checks and returns an `Option`. Unit cases cover destination reuse,
  overlap and extension bounds. The differential harness checks success,
  rejection and output bytes on fixed and generated inputs. The driver
  checks guard bytes on both sides of the supplied slice, including after
  rejection. These observations apply to the tested executions. ASan and
  native tests are complementary checks, while the VM supports replay
  and shrinking of generated counterexamples. [Unit cases](../src/block_tests.blood) · [Differential harness](../cmd/check) · [Testing guide](https://github.com/anomalyco/blood/blob/5e39bf1df33b6f948a10ad29dc8060682bf0233d/docs/guide/testing.md)
- **Finite models and implementation proofs.** Blood's optional `verify`
  package can explore a finite decoder state model. A model can represent
  token, extension, literal, offset, match and terminal steps and check
  cursor monotonicity, capacity, dictionary freshness and the Strict rule.
  Include a small window large enough to exercise the 12-byte threshold.
  Exhaustive exploration with no violations yields `.Proved` for that
  model and scope.
  `.Bounded` means exploration stopped early and `.Sampled` records
  successful trials. A machine-checked functional proof would also need
  to relate model transitions to the compiled `decode_into`. This remains
  an open proof obligation for the Blood port. The original AnTT proofs
  describe the pinned Rattle implementation and model. [Blood model checker](https://github.com/anomalyco/blood/blob/5e39bf1df33b6f948a10ad29dc8060682bf0233d/pkg/verify/README.md) · [Rattle verification](https://github.com/glebvmx/rattle-rnd/blob/5fdfae7de9def70c0ff9131015d52b8feb4e4057/docs/VERIFICATION.md)

## Compiler limitations and reports

The v0.1.1 capture of `blood profile FUNCTION --prove` reports the
compiler's BIR checks for the selected decoder implementation at
`6894b21`. `PROVED` marks an obligation discharged before LLVM.
`CHECKED` marks a check that BIR retains. The two fallback snapshot
guards allow BIR to prove their SIMD bounds. The short probe's SIMD
loads and stores remain checked, as do several copy-loop indices in
`expand`. The counts describe BIR obligations. Final instruction
selection and the cost of those paths depend on the native backend.
[Proof report](../results/v0.1.1/codegen/prove.txt) · [Generated assembly](../results/v0.1.1/codegen/final-blood.txt)

| Function | Proved | Checked |
| --- | ---: | ---: |
| `block.decode_into` | 35 | 13 |
| `block.expand` | 15 | 23 |
| `block.length` | 3 | 1 |

Blood 0.0.26 accepts `--prove` as a standalone profiling mode.
`blood profile driver.main --static --prove` exits 2 because the modes
are mutually exclusive. Use `blood profile block.decode_into --prove`
to inspect this function. The SIGPROF sampler measures self-time at
function granularity. Assembly and the saved PMU profiles supply
instruction-level evidence for the native build. [Proof report](../results/v0.1.1/codegen/prove.txt) · [PMU results](../results/v0.1.1/pmu-after/summary.md)

On the Debian test environment, selecting Clang 19 through `BLOOD_CC`
and installing its matching compiler-rt were needed for the ASan run.
The seed sweep selects the test with a seed parameter, so the unfiltered
release and ASan runs are needed to exercise the other unit tests. No
compiler defect has been confirmed in these runs. [Correctness workflow](../.github/workflows/correctness.yml) · [Pinned test runner flags](https://github.com/anomalyco/blood/blob/5e39bf1df33b6f948a10ad29dc8060682bf0233d/docs/guide/testing.md)

The upstream release is pre-alpha and changes syntax, standard library
interfaces and store formats across releases. The VM supports replay and
tracing features that cannot be assumed on the native test runner. A
project-specific compiler bug requires a reproducible discrepancy on the
pinned toolchain. Record the smallest `.blood` example, the exact
compiler version and binary digest, the platform, the command, the
expected result and the observed result. Where applicable, record the
VM and native release results separately. Follow the upstream reporting
policy for safety defects. [Release changes](https://github.com/anomalyco/blood/releases/tag/v0.0.26) · [Testing guide](https://github.com/anomalyco/blood/blob/5e39bf1df33b6f948a10ad29dc8060682bf0233d/docs/guide/testing.md) · [Reporting policy](https://github.com/anomalyco/blood/blob/5e39bf1df33b6f948a10ad29dc8060682bf0233d/.github/SECURITY.md)

## Test evidence

For v0.1.1, unfiltered release and ASan runs each passed all seven Blood
unit tests. The seed sweep passed 128 seeds. Differential checks passed
2,423 cases with the release build and 263 with ASan. The native cases
cover dirty output reuse, exact capacity and short windows, malformed
lengths, Strict endings and overlap. The lane grid compares distances
1 through 65 and lengths 4 through 129 against the periodic definition.
The long-copy grid exercises lengths 255, 256, 257, 511, 512 and 4,097
and distances 1 through 128. The short-probe grid checks match lengths
31 through 33 and 63 through 65, distances on both sides of the
independence boundary and output capacity at the 78-byte reservation.
The targeted grids check adjacent canaries. [Native tests](../src/block_tests.blood) · [Differential harness](../cmd/check)

## v0.1.0 history

The original baseline expanded matches byte by byte. Periodic lanes
added the distance-one fill, period doubling, exact 32-byte lanes and a
forward scalar tail. The v0.1.0 short probe used the same 17-byte input
reservation and a 46-byte destination reservation. It took a 16-byte
literal snapshot and a single 32-byte dictionary snapshot for a
non-overlapping run of at most 32. The three implementations each
passed their unfiltered release and ASan test suites, with three tests
at baseline, four after lane expansion and five with the short probe.
The `--seeds 64` sweep selected the seeded test. [v0.1.0 results](results.md) · [v0.1.0 short probe](https://github.com/glebvmx/blood-lz4/blob/f4f19d3373f94718e5b6b1ebfd7d8bbae5f361e1/src/block.blood) · [Original Rattle direct copy](https://github.com/glebvmx/rattle-rnd/blob/5fdfae7de9def70c0ff9131015d52b8feb4e4057/src/lib.rt#L297)
