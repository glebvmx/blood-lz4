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

On `.Some(n)`, consume exactly the first `n` bytes. On `.None`, discard
any partial output and reuse the buffer for another call. Each call starts
with an empty logical dictionary regardless of the bytes already in the
destination. A bounded Blood slice can reject a valid block whose expansion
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
  successful trials. Relating the model transitions to compiled
  `decode_into` is a separate obligation. This port does not have an
  end-to-end machine-checked functional proof. The original AnTT proofs
  describe the pinned Rattle implementation and model. [Blood model checker](https://github.com/anomalyco/blood/blob/5e39bf1df33b6f948a10ad29dc8060682bf0233d/pkg/verify/README.md) · [Rattle verification](https://github.com/glebvmx/rattle-rnd/blob/5fdfae7de9def70c0ff9131015d52b8feb4e4057/docs/VERIFICATION.md)

## Compiler limitations and reports

On the Debian test environment, selecting Clang 19 through `BLOOD_CC`
and installing its matching compiler-rt were needed for the ASan run.
The unfiltered `blood test --release` and `blood test --asan` invocations
each ran and passed all three unit tests. The `--seeds 64` invocation
selected only the test with a seed parameter, so the seeded sweep is an
additional check. No compiler defect has been confirmed in these runs. [Correctness workflow](../.github/workflows/correctness.yml) · [Pinned test runner flags](https://github.com/anomalyco/blood/blob/5e39bf1df33b6f948a10ad29dc8060682bf0233d/docs/guide/testing.md)

The upstream release is pre-alpha and changes syntax, standard library
interfaces and store formats across releases. The VM supports replay and
tracing features that cannot be assumed on the native test runner. A
project-specific compiler bug requires a reproducible discrepancy on the
pinned toolchain. Record the smallest `.blood` example, the exact
compiler version and binary digest, the platform, the command, the
expected result and the observed result. Where applicable, record the
VM and native release results separately. Follow the upstream reporting
policy for safety defects. [Release changes](https://github.com/anomalyco/blood/releases/tag/v0.0.26) · [Testing guide](https://github.com/anomalyco/blood/blob/5e39bf1df33b6f948a10ad29dc8060682bf0233d/docs/guide/testing.md) · [Reporting policy](https://github.com/anomalyco/blood/blob/5e39bf1df33b6f948a10ad29dc8060682bf0233d/.github/SECURITY.md)
