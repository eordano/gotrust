// Copyright (C) 2026 Esteban Ordano
// Copyright (C) 2020 Alexander Cobleigh — original TrustNet implementation
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package trustnet

import (
	"math"
	"testing"
)

// Fig. 6.3 from Cobleigh's thesis: trust source a, plus an unconnected
// component x -> y that must not appear in the rankings.
func paperFig63() []TrustAssignment {
	return []TrustAssignment{
		{Src: "a", Dst: "b", Weight: 0.8},
		{Src: "a", Dst: "c", Weight: 0.8},
		{Src: "b", Dst: "d", Weight: 0.8},
		{Src: "x", Dst: "y", Weight: 0.8},
	}
}

// TestAgainstPublishedRanks checks our output against Table 6.3, computed with
// the paper's recommended parameters in0=200, d=0.85, Tc=0.01.
func TestAgainstPublishedRanks(t *testing.T) {
	want := map[string]float64{
		"b": 84.01307849395832,
		"c": 84.01307849395832,
		"d": 31.73478305618708,
	}

	got, _, _, err := Trust("a", paperFig63(), 200, 0.85, 0.01)
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("got rankings: %v", got)

	for id, w := range want {
		g, ok := got[id]
		if !ok {
			t.Errorf("%s missing from rankings", id)
			continue
		}
		if math.Abs(g-w) > 1e-9 {
			t.Errorf("%s: got %.14f, paper says %.14f (delta %.3e)", id, g, w, math.Abs(g-w))
		}
	}
	for _, id := range []string{"a", "x", "y"} {
		if _, ok := got[id]; ok {
			t.Errorf("%s should not appear in rankings", id)
		}
	}
}

// TestEnergyConservation checks the invariant the thesis calls out explicitly:
// after convergence the produced ranks must sum back to the initial energy,
// and a shortfall beyond the convergence threshold indicates a bug.
func TestEnergyConservation(t *testing.T) {
	for _, tc := range []struct {
		name        string
		assignments []TrustAssignment
		root        string
		energy      float64
	}{
		{"fig63", paperFig63(), "a", 200},
		{"chain", []TrustAssignment{
			{Src: "a", Dst: "b", Weight: 0.8},
			{Src: "b", Dst: "c", Weight: 0.8},
			{Src: "b", Dst: "d", Weight: 0.4},
		}, "a", 200},
		{"synthetic", syntheticAssignments(300, 3), "n0", 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, _, _, err := Trust(tc.root, tc.assignments, tc.energy, 0.85, 0.01)
			if err != nil {
				t.Fatal(err)
			}
			var sum float64
			for _, v := range got {
				sum += v
			}
			shortfall := tc.energy - sum
			t.Logf("initial=%v  distributed=%.6f  shortfall=%.6f (%.3f%%)",
				tc.energy, sum, shortfall, 100*shortfall/tc.energy)

			if shortfall < -1e-9 {
				t.Errorf("energy created from nothing: distributed %.6f > initial %v", sum, tc.energy)
			}
			// The only permitted loss is the residue left when iteration stops.
			if shortfall > 0.01*tc.energy {
				t.Errorf("lost %.6f of %v energy (%.3f%%), beyond convergence residue",
					shortfall, tc.energy, 100*shortfall/tc.energy)
			}
		})
	}
}
