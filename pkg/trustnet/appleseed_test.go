// Copyright (C) 2026 Esteban Ordano
// Copyright (C) 2020 Alexander Cobleigh — original TrustNet implementation
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package trustnet

import (
	"testing"
)

func TestAppleseedInstantiation(t *testing.T) {
	trust := []TrustAssignment{
		{Src: "a", Dst: "b", Weight: 0.80},
		{Src: "a", Dst: "c", Weight: 0.80},
		{Src: "b", Dst: "d", Weight: 0.80},
		{Src: "x", Dst: "y", Weight: 0.80},
	}
	source := "a"

	rankings, _, _, err := Trust(source, trust, 200, 0.85, 0.01)
	if err != nil {
		t.Fatalf("Error running Trust: %v", err)
	}

	if _, exists := rankings["b"]; !exists {
		t.Error("node b should exist in rankings")
	}
	if _, exists := rankings["c"]; !exists {
		t.Error("node c should exist in rankings")
	}
	if _, exists := rankings["d"]; !exists {
		t.Error("node d should exist in rankings")
	}
	if _, exists := rankings["a"]; exists {
		t.Error("source should not be in rankings")
	}
	if _, exists := rankings["x"]; exists {
		t.Error("node x should not be in rankings")
	}
	if _, exists := rankings["y"]; exists {
		t.Error("node y should not be in rankings")
	}
}

func TestSimpleOneHopSameWeights(t *testing.T) {
	trust := []TrustAssignment{
		{Src: "a", Dst: "b", Weight: 0.80},
		{Src: "b", Dst: "c", Weight: 0.80},
		{Src: "b", Dst: "d", Weight: 0.80},
	}
	source := "a"

	rankings, _, _, err := Trust(source, trust, 200, 0.85, 0.01)
	if err != nil {
		t.Fatalf("Error running Trust: %v", err)
	}

	rankB, exists := rankings["b"]
	if !exists {
		t.Fatal("node b should exist in rankings")
	}

	if rankB <= rankings["c"] {
		t.Error("node b should have higher rank than c")
	}
	if rankB <= rankings["d"] {
		t.Error("node b should have higher rank than d")
	}
}

func TestSimpleOneHopLowerWeight(t *testing.T) {
	trust := []TrustAssignment{
		{Src: "a", Dst: "b", Weight: 0.80},
		{Src: "b", Dst: "c", Weight: 0.80},
		{Src: "b", Dst: "d", Weight: 0.40}, // lower
	}
	source := "a"

	rankings, _, _, err := Trust(source, trust, 200, 0.85, 0.01)
	if err != nil {
		t.Fatalf("Error running Trust: %v", err)
	}

	rankB, exists := rankings["b"]
	if !exists {
		t.Fatal("node b should exist in rankings")
	}

	if rankB <= rankings["c"] {
		t.Error("node b should have higher rank than c")
	}
	if rankB <= rankings["d"] {
		t.Error("node b should have higher rank than d")
	}
	if rankings["c"] <= rankings["d"] {
		t.Error("node c should have higher rank than d")
	}
}

func TestTwoTrustees(t *testing.T) {
	trust := []TrustAssignment{
		{Src: "a", Dst: "b", Weight: 0.80},
		{Src: "a", Dst: "c", Weight: 0.80},
		{Src: "b", Dst: "d", Weight: 0.80},
		{Src: "b", Dst: "e", Weight: 0.80},
		{Src: "c", Dst: "d", Weight: 0.80},
	}
	source := "a"

	rankings, _, _, err := Trust(source, trust, 200, 0.85, 0.01)
	if err != nil {
		t.Fatalf("Error running Trust: %v", err)
	}

	if rankings["d"] <= rankings["e"] {
		t.Error("node d should have higher rank than e")
	}
}
