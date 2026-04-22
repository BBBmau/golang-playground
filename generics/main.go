package main

import "fmt"

// Number constrains map values to int64 or float64 (reusable constraint).
type Number interface {
	int64 | float64
}

func main() {
	ints := map[string]int64{
		"first":  34,
		"second": 12,
	}
	floats := map[string]float64{
		"first":  35.98,
		"second": 26.99,
	}

	fmt.Printf("Non-generic: %v, %v\n", SumInts(ints), SumFloats(floats))

	// Explicit type args [K, V].
	fmt.Printf("Generic explicit: %v, %v\n",
		SumIntsOrFloats[string, int64](ints),
		SumIntsOrFloats[string, float64](floats))

	// Inference from argument types.
	fmt.Printf("Generic inferred: %v, %v\n",
		SumIntsOrFloats(ints),
		SumIntsOrFloats(floats))

	fmt.Printf("SumNumbers (Number constraint): %v, %v\n",
		SumNumbers(ints),
		SumNumbers(floats))

	// One generic entrypoint → two concrete helpers (distinct signatures).
	fmt.Println(Process(7))
	fmt.Println(Process("hello"))

	// Same generic method definition; type checker sees different signatures
	// for Formatter[int] vs Formatter[string].
	var fi Formatter[int]
	var fs Formatter[string]
	fmt.Println(fi.Format(42))
	fmt.Println(fs.Format("world"))

	// Same-shaped structs in ds vs ephem packages → adapters + shared MetadataConsumer.
	runCrossPackageMetadataDemo()
}

// IntOrString is a small type set for "split dispatch" demo.
type IntOrString interface {
	int | string
}

// Process is one generic function. Body delegates to non-generic funcs
// with specific parameter types (int-only vs string-only).
func Process[T IntOrString](x T) string {
	switch v := any(x).(type) {
	case int:
		return processInt(v)
	case string:
		return processString(v)
	default:
		return ""
	}
}

func processInt(n int) string { return fmt.Sprintf("int branch: %d", n) }

func processString(s string) string { return fmt.Sprintf("string branch: %q", s) }

// Formatter carries T; Format(x T) only accepts that T — effectively "two methods"
// at call sites: Format(int) on Formatter[int], Format(string) on Formatter[string].
type Formatter[T IntOrString] struct{}

func (Formatter[T]) Format(x T) string {
	return Process(x)
}

func SumInts(m map[string]int64) int64 {
	var s int64
	for _, v := range m {
		s += v
	}
	return s
}

func SumFloats(m map[string]float64) float64 {
	var s float64
	for _, v := range m {
		s += v
	}
	return s
}

// SumIntsOrFloats: K must be comparable (valid map key); V is int64|float64.
func SumIntsOrFloats[K comparable, V int64 | float64](m map[K]V) V {
	var s V
	for _, v := range m {
		s += v
	}
	return s
}

func SumNumbers[K comparable, V Number](m map[K]V) V {
	var s V
	for _, v := range m {
		s += v
	}
	return s
}
