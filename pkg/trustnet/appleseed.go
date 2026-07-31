// Copyright (C) 2026 Esteban Ordano
// Copyright (C) 2020 Alexander Cobleigh — original TrustNet implementation
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package trustnet

import (
	"errors"
	"fmt"
)

// CreateGraph builds a trust graph from a list of assignments.
func CreateGraph(assignments []TrustAssignment) *Graph {
	return CreateFromAssignments(assignments)
}

// DefaultMaxIterations bounds the Appleseed propagation when it fails to
// settle within the convergence threshold.
const DefaultMaxIterations = 1000

// Trust runs the Appleseed trust metric (Ziegler & Lausen) from source over
// the given assignments and returns the trust rank of every reachable node.
//
// Energy is injected at source and flows along weighted edges: each node keeps
// a (1 - spreadingFactor) share as trust and passes the rest on, split in
// proportion to its outgoing edge weights. The source itself pools nothing and
// forwards everything. Every newly reached node gains a back-propagating edge
// to the source, which bounds the energy in circulation and lets the iteration
// converge.
//
// It returns the rankings (excluding source, whose rank is 0 by definition),
// the graph as mutated by back-propagation, and the number of nodes reached.
func Trust(source string, trustAssignments []TrustAssignment, initialEnergy, spreadingFactor, threshold float64) (map[string]float64, *Graph, int, error) {
	return TrustWithLimit(source, trustAssignments, initialEnergy, spreadingFactor, threshold, DefaultMaxIterations)
}

// TrustWithLimit is Trust with an explicit cap on propagation rounds.
func TrustWithLimit(source string, trustAssignments []TrustAssignment, initialEnergy, spreadingFactor, threshold float64, maxIterations int) (map[string]float64, *Graph, int, error) {
	if source == "" {
		return nil, nil, 0, errors.New("trustnet: source must not be empty")
	}
	if initialEnergy <= 0 {
		return nil, nil, 0, fmt.Errorf("trustnet: initial energy must be positive, got %v", initialEnergy)
	}
	// The interval is open at 1 on purpose. Each node accrues (1-d) of its
	// incoming energy, so at d = 1 nobody retains anything: the energy
	// circulates forever and every rank converges to zero. That is a valid
	// reading of the paper's [0,1] range but a useless ranking, and silently
	// returning all zeros is worse than refusing.
	if spreadingFactor <= 0 || spreadingFactor >= 1 {
		return nil, nil, 0, fmt.Errorf(
			"trustnet: spreading factor must be in (0, 1), got %v; at 1 no node retains any trust and every rank is 0",
			spreadingFactor)
	}
	if threshold < 0 {
		return nil, nil, 0, fmt.Errorf("trustnet: convergence threshold must not be negative, got %v", threshold)
	}
	if maxIterations <= 0 {
		return nil, nil, 0, fmt.Errorf("trustnet: max iterations must be positive, got %d", maxIterations)
	}

	graph := CreateGraph(trustAssignments)

	// Total outgoing weight per node, maintained incrementally. Recomputing it
	// per node per round would add an O(edges) pass to every iteration.
	totalOut := make(map[string]float64, len(graph.Nodes))
	for id, node := range graph.Nodes {
		var total float64
		for _, edge := range node.OutEdges {
			total += edge.Weight
		}
		totalOut[id] = total
	}

	// order is the propagation frontier in discovery order. Ranging a slice
	// rather than a set lets nodes be appended mid-round without copying the
	// node set on every iteration.
	seen := map[string]bool{source: true}
	order := []string{source}

	trustPrev := map[string]float64{source: 0}
	trustCurr := make(map[string]float64, len(graph.Nodes)+1)
	incomingPrev := map[string]float64{source: initialEnergy}
	incomingCurr := make(map[string]float64, len(graph.Nodes)+1)

	for i := 0; i < maxIterations; i++ {
		// Swapping at the top of the round (rather than the bottom) keeps the
		// freshest values in trustCurr on every exit path, so the result does
		// not depend on whether the loop broke early or ran to the cap.
		if i > 0 {
			trustPrev, trustCurr = trustCurr, trustPrev
			incomingPrev, incomingCurr = incomingCurr, incomingPrev
		}
		clear(incomingCurr)

		// Nodes discovered during this round join the frontier in the next.
		frontier := len(order)
		for _, node := range order[:frontier] {
			// The source pools no trust and distributes all of its energy.
			factor := spreadingFactor
			if node == source {
				factor = 1
			}
			trustCurr[node] = trustPrev[node] + (1-factor)*incomingPrev[node]

			total := totalOut[node]
			if total == 0 {
				continue
			}
			incoming := incomingPrev[node]
			for _, edge := range graph.Nodes[node].OutEdges {
				dst := edge.Dst
				if !seen[dst] {
					seen[dst] = true
					order = append(order, dst)
					trustCurr[dst] = 0
					// Back-propagating edge: returns energy to the source.
					if existing, ok := graph.GetEdge(dst, source); ok {
						totalOut[dst] += 1 - existing.Weight
					} else {
						totalOut[dst] += 1
					}
					graph.AddEdge(dst, source, 1)
				}
				incomingCurr[dst] += incoming * (edge.Weight / total) * factor
			}
		}

		if i > 1 {
			var maxDelta float64
			for _, node := range order {
				if delta := trustCurr[node] - trustPrev[node]; delta > maxDelta {
					maxDelta = delta
				}
			}
			if maxDelta <= threshold {
				break
			}
		}
	}

	reached := len(trustCurr)
	rankings := make(map[string]float64, reached)
	for id, rank := range trustCurr {
		if id != source { // the source's own rank is 0 by definition
			rankings[id] = rank
		}
	}

	return rankings, graph, reached, nil
}
