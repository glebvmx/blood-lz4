#define _POSIX_C_SOURCE 200809L

#include <errno.h>
#include <inttypes.h>
#include <limits.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>

#include "lz4.h"

static int read_input(const char *path, char **buffer, int *length)
{
    FILE *file = fopen(path, "rb");
    if (file == NULL)
        return 0;
    if (fseek(file, 0, SEEK_END) != 0) {
        fclose(file);
        return 0;
    }
    long size = ftell(file);
    if (size < 0 || size > INT_MAX || fseek(file, 0, SEEK_SET) != 0) {
        fclose(file);
        return 0;
    }
    char *input = malloc(size == 0 ? 1 : (size_t)size);
    if (input == NULL) {
        fclose(file);
        return 0;
    }
    size_t count = fread(input, 1, (size_t)size, file);
    int close_status = fclose(file);
    if (count != (size_t)size || close_status != 0) {
        free(input);
        return 0;
    }
    *buffer = input;
    *length = (int)size;
    return 1;
}

static int write_output(const char *path, const char *output, int length)
{
    FILE *file = fopen(path, "wb");
    if (file == NULL)
        return 0;
    size_t count = fwrite(output, 1, (size_t)length, file);
    int close_status = fclose(file);
    return count == (size_t)length && close_status == 0;
}

static int parse_u64(const char *text, uint64_t *value)
{
    if (text[0] < '0' || text[0] > '9')
        return 0;
    errno = 0;
    char *end;
    uintmax_t parsed = strtoumax(text, &end, 10);
    if (errno != 0 || *end != '\0')
        return 0;
#if UINTMAX_MAX > UINT64_MAX
    if (parsed > UINT64_MAX)
        return 0;
#endif
    *value = (uint64_t)parsed;
    return 1;
}

static int decode_loop(const char *src, int size, char *dst, int capacity,
                       uint64_t iterations, uint64_t *sink)
{
    uint64_t total = 0;
    for (uint64_t i = 0; i < iterations; ++i) {
        int decoded = LZ4_decompress_safe(src, dst, size, capacity);
        if (decoded != capacity)
            return 0;
        total += (uint64_t)decoded + (unsigned char)dst[i % (uint64_t)decoded];
    }
    *sink = total;
    return 1;
}

static int monotonic_ns(uint64_t *value)
{
    struct timespec now;
    if (clock_gettime(CLOCK_MONOTONIC, &now) != 0)
        return 0;
    *value = (uint64_t)now.tv_sec * UINT64_C(1000000000) + (uint64_t)now.tv_nsec;
    return 1;
}

static int benchmark(const char *src, int size, char *dst, int capacity,
                     uint64_t warmup, uint64_t iterations)
{
    uint64_t warm_sink, sink, start, end;
    if (!decode_loop(src, size, dst, capacity, warmup, &warm_sink)) {
        fputs("warmup decode returned an error or an unexpected size\n", stderr);
        return 2;
    }
    if (!monotonic_ns(&start)) {
        perror("clock_gettime");
        return 1;
    }
    if (!decode_loop(src, size, dst, capacity, iterations, &sink)) {
        fputs("timed decode returned an error or an unexpected size\n", stderr);
        return 2;
    }
    if (!monotonic_ns(&end)) {
        perror("clock_gettime");
        return 1;
    }
    printf("%" PRIu64 " %d %" PRIu64 " 0\n", end - start, capacity, sink);
    return 0;
}

int main(int argc, char **argv)
{
    int decode = argc == 6 && strcmp(argv[1], "decode") == 0;
    int bench = argc == 7 && strcmp(argv[1], "bench") == 0;
    if ((!decode && !bench) || strcmp(argv[2], "normal") != 0) {
        fputs("usage: cdec decode normal SRC SIZE DST | cdec bench normal SRC SIZE WARMUP ITERS\n", stderr);
        return 1;
    }
    uint64_t capacity, warmup = 0, iterations = 0;
    if (!parse_u64(argv[4], &capacity) || capacity > LZ4_MAX_INPUT_SIZE ||
        (bench && (!parse_u64(argv[5], &warmup) || !parse_u64(argv[6], &iterations) ||
                   capacity == 0 || iterations == 0))) {
        fputs("invalid capacity or iteration count\n", stderr);
        return 1;
    }
    char *src;
    int size;
    if (!read_input(argv[3], &src, &size)) {
        fputs("could not read input\n", stderr);
        return 1;
    }
    char *dst = malloc(capacity == 0 ? 1 : (size_t)capacity);
    if (dst == NULL) {
        fputs("could not allocate destination\n", stderr);
        free(src);
        return 1;
    }
    int status = 0;
    if (bench) {
        status = benchmark(src, size, dst, (int)capacity, warmup, iterations);
    } else {
        int decoded = LZ4_decompress_safe(src, dst, size, (int)capacity);
        if (decoded < 0) {
            fprintf(stderr, "LZ4_decompress_safe rejected the block (%d)\n", decoded);
            status = 2;
        } else if (!write_output(argv[5], dst, decoded)) {
            fputs("could not write output\n", stderr);
            status = 1;
        }
    }
    free(dst);
    free(src);
    return status;
}
