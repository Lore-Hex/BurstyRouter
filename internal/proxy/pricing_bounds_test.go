package proxy

import (
	"encoding/json"
	"math"
	"testing"
)

// Catalog prices are untrusted input from an HTTP response, and they reach an
// int64 spend accumulator. ParseFloat accepts NaN/Inf/hex-floats, and
// float64->int64 saturates rather than erroring, so a negative price makes
// accumulated spend go DOWN on every request and a spend ceiling never trips.
//
// The law: a price is usable only if it is finite, non-negative, and small
// enough that the arithmetic downstream stays representable.

func TestNumericFieldRejectsUnusablePrices(t *testing.T) {
	for _, raw := range []any{
		math.NaN(), math.Inf(1), math.Inf(-1), -0.000001, -1.0,
		"NaN", "Inf", "-Inf", "infinity", "-5", "0x1p1000",
		json.Number("NaN"), json.Number("-1"),
	} {
		if _, ok := numericField(map[string]any{"p": raw}, "p"); ok {
			t.Fatalf("price %v (%T) was accepted; it must fall back to unknown", raw, raw)
		}
	}
}

func TestNumericFieldStillAcceptsRealPrices(t *testing.T) {
	for raw, want := range map[any]float64{
		0.0: 0, 0.0000025: 0.0000025, 3.5: 3.5,
		int(7): 7, int64(11): 11, "0.000002": 0.000002, " 1.5 ": 1.5,
		json.Number("2.5"): 2.5,
	} {
		got, ok := numericField(map[string]any{"p": raw}, "p")
		if !ok || got != want {
			t.Fatalf("price %v (%T): got (%v, %v), want (%v, true)", raw, raw, got, ok, want)
		}
	}
}

func TestUsableTokenPriceNeverReturnsSomethingUnspendable(t *testing.T) {
	for _, v := range []float64{
		0, 1, 1e-9, 1e9, math.MaxFloat64, -0.0,
		math.NaN(), math.Inf(1), math.Inf(-1), -1, -math.MaxFloat64,
	} {
		got, ok := usableTokenPrice(v)
		if ok && (math.IsNaN(got) || math.IsInf(got, 0) || got < 0 || got > maxTokenPriceUSD) {
			t.Fatalf("usableTokenPrice(%v) returned (%v, true)", v, got)
		}
	}
}
