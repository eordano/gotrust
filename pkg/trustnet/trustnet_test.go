// Copyright (C) 2026 Esteban Ordano
// Copyright (C) 2020 Alexander Cobleigh — original TrustNet implementation
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package trustnet

import (
	"testing"
)

func TestPasses(t *testing.T) {
	t.Log("this test passes")
}

func TestInstantiation(t *testing.T) {
	trust := NewTrustNet(TrustNetOpts{})
	if trust == nil {
		t.Fatal("Failed to create TrustNet instance")
	}
	t.Log("smoke test doesn't crash :^)")
}

func TestDetectFirstOrderGraph(t *testing.T) {
	trustAssignments := []TrustAssignment{
		{Src: "a", Dst: "b", Weight: 0.75},
		{Src: "a", Dst: "c", Weight: 0.50},
		{Src: "b", Dst: "d", Weight: 0.75},
		{Src: "b", Dst: "e", Weight: 0.50},
		{Src: "c", Dst: "e", Weight: 0.50},
		{Src: "c", Dst: "f", Weight: 0.50},
		{Src: "d", Dst: "g", Weight: 0.50},
		{Src: "f", Dst: "h", Weight: 0.50},
	}

	if isFirstOrderGraph("a", trustAssignments) {
		t.Error("Graph should not be a first order graph")
	}

	trustAssignments = []TrustAssignment{
		{Src: "a", Dst: "b", Weight: 0.75},
		{Src: "a", Dst: "c", Weight: 0.50},
	}

	if !isFirstOrderGraph("a", trustAssignments) {
		t.Error("Graph should be a first order graph (consist only of direct edges from root)")
	}

	trustAssignments = []TrustAssignment{
		{Src: "a", Dst: "b", Weight: 0.75},
		{Src: "c", Dst: "d", Weight: 0.50},
		{Src: "c", Dst: "e", Weight: 0.50},
		{Src: "d", Dst: "f", Weight: 0.50},
	}

	if !isFirstOrderGraph("a", trustAssignments) {
		t.Error("Graph should be a first order graph (disjoint edges)")
	}
}

func TestTrustCalculationMoreThanThreeNodes(t *testing.T) {
	trustAssignments := []TrustAssignment{
		{Src: "a", Dst: "b", Weight: 0.75},
		{Src: "a", Dst: "c", Weight: 0.50},
		{Src: "b", Dst: "d", Weight: 0.75},
		{Src: "b", Dst: "e", Weight: 0.50},
		{Src: "c", Dst: "e", Weight: 0.50},
		{Src: "c", Dst: "f", Weight: 0.50},
		{Src: "d", Dst: "g", Weight: 0.50},
		{Src: "f", Dst: "h", Weight: 0.50},
	}

	trust := NewTrustNet(TrustNetOpts{})
	err := trust.Load("a", trustAssignments, nil)
	if err != nil {
		t.Fatalf("Failed to load trust network: %v", err)
	}

	mostTrusted := trust.GetMostTrusted()
	if !contains(mostTrusted, "b") || !contains(mostTrusted, "d") || !contains(mostTrusted, "c") {
		t.Error("Most trusted nodes should include 'b', 'd', and 'c'")
	}
}

func TestTrustCalculationFewerThanThreeNodes(t *testing.T) {
	trustAssignments := []TrustAssignment{
		{Src: "a", Dst: "b", Weight: 0.75},
		{Src: "a", Dst: "c", Weight: 0.75},
		{Src: "a", Dst: "d", Weight: 0.25},
	}

	trust := NewTrustNet(TrustNetOpts{})
	err := trust.Load("a", trustAssignments, nil)
	if err != nil {
		t.Fatalf("Failed to load trust network: %v", err)
	}

	mostTrusted := trust.GetMostTrusted()
	if len(mostTrusted) != 3 {
		t.Errorf("Expected 3 most trusted peers, got %d", len(mostTrusted))
	}
	if !contains(mostTrusted, "b") || !contains(mostTrusted, "c") || !contains(mostTrusted, "d") {
		t.Error("Most trusted nodes should include 'b', 'c', and 'd'")
	}
}

func TestGetAllFirstOrderTrustedNodes(t *testing.T) {
	trustAssignments := []TrustAssignment{
		{Src: "a", Dst: "b", Weight: 0.75},
		{Src: "a", Dst: "c", Weight: 0.75},
		{Src: "a", Dst: "d", Weight: 0.25},
		{Src: "b", Dst: "c", Weight: 0.25},
	}

	NewTrustNet(TrustNetOpts{})
	graph := CreateFromAssignments(trustAssignments)
	firstOrder := getFirstOrderNodes(graph.OutEdges("a"))

	if len(firstOrder) != 3 {
		t.Errorf("Expected 3 first order nodes, got %d", len(firstOrder))
	}
	if !contains(firstOrder, "b") || !contains(firstOrder, "c") || !contains(firstOrder, "d") {
		t.Error("First order nodes should include 'b', 'c', and 'd'")
	}
}
