package main

import (
	"maps"
	"testing"
)

func TestRustMatrixRequiresAllReferenceBinaries(t *testing.T) {
	reference := run{environment: environment{Binaries: map[string]binary{
		"blood": {"blood", 1, "blood pin"}, "rattle": {"rattle", 2, "rattle pin"},
		"godec": {"godec", 3, "Go pin"}, "cdec": {"cdec", 4, "C pin"},
	}}}
	matrix := reference
	matrix.environment.Binaries = maps.Clone(reference.environment.Binaries)
	matrix.environment.Binaries["rustdec"] = binary{"rustdec", 5, "Rust pin"}
	if err := validatePair(reference, matrix, false); err != nil {
		t.Fatal(err)
	}
	for name, pin := range reference.environment.Binaries {
		replacement := pin
		replacement.SHA256 = "different pin"
		matrix.environment.Binaries[name] = replacement
		if err := validatePair(reference, matrix, false); err == nil {
			t.Errorf("Rust matrix accepted a changed %s binary", name)
		}
		matrix.environment.Binaries[name] = pin
	}
	if err := validatePair(reference, reference, true); err == nil {
		t.Fatal("legacy study accepted an unchanged Blood binary")
	}
}
