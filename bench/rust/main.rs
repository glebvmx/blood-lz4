// SPDX-License-Identifier: Apache-2.0
#![forbid(unsafe_code)]

use lz4_flex::block::decompress_into;
use std::env;
use std::ffi::{OsStr, OsString};
use std::fs;
use std::hint::black_box;
use std::io::{self, Write};
use std::path::Path;
use std::process::ExitCode;
use std::time::Instant;

const MAX_CAPACITY: usize = 0x7e000000;
const GUARD_BYTES: usize = 64;
const CANARY: u8 = 0xa5;

fn main() -> ExitCode {
    let args: Vec<_> = env::args_os().skip(1).collect();
    ExitCode::from(run(&args).err().unwrap_or(0))
}

fn run(args: &[OsString]) -> Result<(), u8> {
    let [action, mode, source, capacity, tail @ ..] = args else {
        return usage();
    };
    if mode.as_os_str() != OsStr::new("normal") {
        return usage();
    }
    let Some(capacity) = capacity.to_str().and_then(|s| s.parse::<usize>().ok()) else {
        eprintln!("invalid capacity");
        return Err(1);
    };
    if capacity > MAX_CAPACITY {
        eprintln!("invalid capacity");
        return Err(1);
    }

    match (action.to_str(), tail) {
        (Some("decode"), [output]) => {
            let src = read_input(source)?;
            decode(&src, capacity, Path::new(output))
        }
        (Some("bench"), [warmup, iterations]) => {
            let numbers = parse_iterations(warmup).zip(parse_iterations(iterations));
            let Some((warmup, iterations)) = numbers else {
                eprintln!("invalid benchmark iteration count");
                return Err(1);
            };
            if capacity == 0 || iterations == 0 {
                eprintln!("benchmark requires positive capacity and iteration count");
                return Err(1);
            }
            let src = read_input(source)?;
            benchmark(&src, capacity, warmup, iterations)
        }
        _ => usage(),
    }
}

fn usage() -> Result<(), u8> {
    eprintln!(
        "usage rustdec decode normal SRC SIZE DST | rustdec bench normal SRC SIZE WARMUP ITERS"
    );
    Err(1)
}

fn parse_iterations(value: &OsStr) -> Option<u64> {
    value.to_str()?.parse().ok()
}

fn read_input(path: &OsStr) -> Result<Vec<u8>, u8> {
    fs::read(Path::new(path)).map_err(|err| {
        eprintln!("could not read input ({err})");
        1u8
    })
}

fn buffer(length: usize, value: u8) -> Result<Vec<u8>, u8> {
    let mut dst = Vec::new();
    dst.try_reserve_exact(length).map_err(|err| {
        eprintln!("could not allocate destination ({err})");
        1u8
    })?;
    dst.resize(length, value);
    Ok(dst)
}

fn decode(src: &[u8], capacity: usize, output: &Path) -> Result<(), u8> {
    let end = GUARD_BYTES + capacity;
    let mut guarded = buffer(end + GUARD_BYTES, CANARY)?;
    let result = decompress_into(src, &mut guarded[GUARD_BYTES..end]);

    if guarded[..GUARD_BYTES]
        .iter()
        .chain(&guarded[end..])
        .any(|&byte| byte != CANARY)
    {
        eprintln!("destination canary changed");
        return Err(3);
    }
    let written = result.map_err(|err| {
        eprintln!("lz4_flex rejected the block ({err:?})");
        2u8
    })?;
    if written > capacity {
        eprintln!("decoder returned a length outside the destination");
        return Err(3);
    }
    fs::write(output, &guarded[GUARD_BYTES..GUARD_BYTES + written]).map_err(|err| {
        eprintln!("could not write output ({err})");
        1u8
    })
}

fn benchmark(src: &[u8], capacity: usize, warmup: u64, iterations: u64) -> Result<(), u8> {
    let mut dst = buffer(capacity, 0)?;
    let Some(warm_sink) = decode_loop(src, &mut dst, warmup) else {
        eprintln!("warmup decode returned an error or an unexpected size");
        return Err(2);
    };
    black_box(warm_sink);

    let start = Instant::now();
    let timed = decode_loop(src, &mut dst, iterations);
    let elapsed = start.elapsed().as_nanos();
    let Some(sink) = timed else {
        eprintln!("timed decode returned an error or an unexpected size");
        return Err(2);
    };
    // The three-field protocol represents unavailable allocation counts.
    writeln!(io::stdout().lock(), "{elapsed} {capacity} {sink}").map_err(|err| {
        eprintln!("could not write benchmark output ({err})");
        1u8
    })
}

fn decode_loop(src: &[u8], dst: &mut [u8], iterations: u64) -> Option<u64> {
    let size = dst.len();
    let mut sink = 0u64;
    for iteration in 0..iterations {
        let written = decompress_into(src, dst).ok()?;
        if written != size {
            return None;
        }
        let index = (iteration % size as u64) as usize;
        sink = sink.wrapping_add(size as u64 + u64::from(dst[index]));
    }
    Some(sink)
}
