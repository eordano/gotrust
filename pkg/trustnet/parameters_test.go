// Copyright (C) 2026 Esteban Ordano
// Copyright (C) 2020 Alexander Cobleigh — original TrustNet implementation
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package trustnet

import (
	"math"
	"testing"
)

func paramGraph() []TrustAssignment {
	return []TrustAssignment{
		{Src: "a", Dst: "b", Weight: 0.75},
		{Src: "a", Dst: "c", Weight: 0.50},
		{Src: "b", Dst: "d", Weight: 0.75},
		{Src: "b", Dst: "e", Weight: 0.50},
		{Src: "c", Dst: "e", Weight: 0.50},
		{Src: "c", Dst: "f", Weight: 0.50},
		{Src: "d", Dst: "g", Weight: 0.50},
		{Src: "f", Dst: "h", Weight: 0.50},
	}
}

// TestEnergyIsAUnitChoice records that propagation is exactly linear in the
// initial energy: scaling it and the convergence threshold together rescales
// every rank by the same factor and nothing else. The energy is therefore a
// choice of units, and only InitialEnergy/Convergence affects the outcome.
func TestEnergyIsAUnitChoice(t *testing.T) {
	base, _, _, err := Trust("a", paramGraph(), 1.0, 0.85, 0.0001)
	if err != nil {
		t.Fatal(err)
	}

	for _, k := range []float64{2, 200, 1000} {
		got, _, _, err := Trust("a", paramGraph(), 1.0*k, 0.85, 0.0001*k)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != len(base) {
			t.Fatalf("k=%v: reached %d nodes, want %d", k, len(got), len(base))
		}
		for id, want := range base {
			scaled := want * k
			if d := math.Abs(got[id] - scaled); d > 1e-9*math.Max(1, scaled) {
				t.Errorf("k=%v: %s = %v, want %v (delta %.3e)", k, id, got[id], scaled, d)
			}
		}
	}
}

// TestConvergenceRatioGovernsAccuracy pins the coupling the absolute threshold
// creates. A ratio too small stops the iteration early, and the shares are
// visibly off; the fix is always to move the threshold with the energy.
func TestConvergenceRatioGovernsAccuracy(t *testing.T) {
	reference := shares(t, 1, 1e-9) // effectively fully converged

	cases := []struct {
		energy, tc  float64
		maxDeviance float64
	}{
		{1, 0.01, 0.10},    // ratio 100   — coarse
		{1, 0.001, 0.02},   // ratio 1e3
		{1, 0.0001, 0.001}, // ratio 1e4   — library default
		{200, 0.01, 0.001}, // ratio 2e4   — the paper's pairing
	}

	for _, c := range cases {
		got := shares(t, c.energy, c.tc)
		var worst float64
		for id, ref := range reference {
			if d := math.Abs(got[id] - ref); d > worst {
				worst = d
			}
		}
		t.Logf("energy=%-5g Tc=%-8g ratio=%-7.0f worst share error %.4f",
			c.energy, c.tc, c.energy/c.tc, worst)
		if worst > c.maxDeviance {
			t.Errorf("ratio %.0f: worst share error %.4f exceeds %.4f",
				c.energy/c.tc, worst, c.maxDeviance)
		}
	}
}

// shares returns each node's rank as a fraction of the injected energy, so
// runs at different energies can be compared directly.
func shares(t *testing.T, energy, tc float64) map[string]float64 {
	t.Helper()
	got, _, _, err := Trust("a", paramGraph(), energy, 0.85, tc)
	if err != nil {
		t.Fatal(err)
	}
	out := make(map[string]float64, len(got))
	for id, v := range got {
		out[id] = v / energy
	}
	return out
}

// TestSpreadingFactorBounds guards the degenerate setting: at d = 1 no node
// retains any trust, so every rank is zero. That has to be an error rather
// than an empty-looking result.
func TestSpreadingFactorBounds(t *testing.T) {
	for _, d := range []float64{0, -0.1, 1, 1.5} {
		if _, _, _, err := Trust("a", paramGraph(), 200, d, 0.01); err == nil {
			t.Errorf("spreading factor %v should be rejected", d)
		}
	}
	for _, d := range []float64{0.01, 0.5, 0.85, 0.99} {
		got, _, _, err := Trust("a", paramGraph(), 200, d, 0.01)
		if err != nil {
			t.Errorf("spreading factor %v should be accepted: %v", d, err)
			continue
		}
		var sum float64
		for _, v := range got {
			sum += v
		}
		if sum <= 0 {
			t.Errorf("spreading factor %v produced no trust at all", d)
		}
	}
}

// TestThresholdComparesAssignments records what the high-trust threshold is
// measured against. It is compared with the root's direct edge weights, which
// live in (0,1] — never with the ranks, which are on the energy scale. Once it
// exceeds the strongest direct assignment, the cluster-based selection is
// skipped and only the root's direct neighbours are returned.
func TestThresholdComparesAssignments(t *testing.T) {
	strongest := 0.75 // a -> b

	below := mostTrustedAt(t, strongest-0.01)
	above := mostTrustedAt(t, strongest+0.01)

	if len(below) <= len(above) {
		t.Errorf("expected clustering below the strongest assignment to select more than the first-order fallback: below=%v above=%v", below, above)
	}
	for _, id := range above {
		if id != "b" && id != "c" {
			t.Errorf("above the strongest assignment only direct neighbours should remain, got %v", above)
		}
	}
	// A threshold beyond any possible edge weight can only ever disable
	// clustering; it never filters the ranking further.
	if got := mostTrustedAt(t, 50); len(got) != len(above) {
		t.Errorf("threshold past the weight range changed the result: %v vs %v", got, above)
	}
}

func mostTrustedAt(t *testing.T, threshold float64) []string {
	t.Helper()
	tn := NewTrustNet(TrustNetOpts{
		Threshold:       threshold,
		InitialEnergy:   200,
		SpreadingFactor: 0.85,
		Convergence:     0.01,
	})
	if err := tn.Load("a", paramGraph(), nil); err != nil {
		t.Fatal(err)
	}
	return tn.GetMostTrusted()
}
