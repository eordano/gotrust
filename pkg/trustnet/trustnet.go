// Copyright (C) 2026 Esteban Ordano
// Copyright (C) 2020 Alexander Cobleigh — original TrustNet implementation
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package trustnet

import (
	"errors"
	"fmt"
	"sort"
)

// Defaults applied to zero-valued TrustNetOpts fields.
const (
	DefaultInitialEnergy   = 1.0
	DefaultSpreadingFactor = 0.85
	DefaultConvergence     = 0.0001
)

// NewTrustNet creates a new TrustNet instance
func NewTrustNet(opts TrustNetOpts) *TrustNet {
	if opts.InitialEnergy == 0 {
		opts.InitialEnergy = DefaultInitialEnergy
	}
	if opts.SpreadingFactor == 0 {
		opts.SpreadingFactor = DefaultSpreadingFactor
	}
	if opts.Convergence == 0 {
		opts.Convergence = DefaultConvergence
	}
	if opts.MaxIterations == 0 {
		opts.MaxIterations = DefaultMaxIterations
	}
	return &TrustNet{
		Rankings:       make(map[string]float64),
		IsFirstOrder:   true,
		TrustThreshold: opts.Threshold,
		opts:           opts,
	}
}

// Load initializes the TrustNet with the given data
func (tn *TrustNet) Load(rootID string, assignments []TrustAssignment, distrusted []string) error {
	if rootID == "" {
		return errors.New("trustnet: root id must not be empty")
	}
	tn.RootID = rootID

	// Filter out distrusted nodes
	trustAssignments := filterDistrustAssignments(assignments, distrusted)

	// One graph serves the first-order test, the first-order rankings, and the
	// GetMostTrusted queries. Trust() deliberately builds its own copy, since
	// it mutates the graph with back-propagating edges.
	tn.Graph = CreateFromAssignments(trustAssignments)
	tn.IsFirstOrder = graphIsFirstOrder(tn.Graph, rootID)

	if tn.IsFirstOrder {
		tn.Rankings = EdgesToRankedForm(tn.Graph.OutEdges(rootID))
		return nil
	}

	rankings, _, _, err := TrustWithLimit(
		rootID,
		trustAssignments,
		tn.opts.InitialEnergy,
		tn.opts.SpreadingFactor,
		tn.opts.Convergence,
		tn.opts.MaxIterations,
	)
	if err != nil {
		return fmt.Errorf("trustnet: running Appleseed: %w", err)
	}

	tn.Rankings = rankings

	return nil
}

// GetMostTrusted returns the most trusted nodes
func (tn *TrustNet) GetMostTrusted() []string {
	if tn.RootID == "" || tn.Rankings == nil {
		return nil
	}
	return tn.highOnlyStrategy()
}

// GetRankings returns all non-zero rankings
func (tn *TrustNet) GetRankings() map[string]float64 {
	if tn.Rankings == nil {
		return nil
	}
	nonzeroRankings := make(map[string]float64, len(tn.Rankings))
	for key, rank := range tn.Rankings {
		if rank > 0 {
			nonzeroRankings[key] = rank
		}
	}
	return nonzeroRankings
}

// GetAllTrusted returns all entries with non-zero trust and the root ID
func (tn *TrustNet) GetAllTrusted() []string {
	if tn.Rankings == nil {
		return nil
	}
	trusted := make([]string, 1, len(tn.Rankings)+1)
	trusted[0] = tn.RootID
	for id, rank := range tn.Rankings {
		if rank > 0 {
			trusted = append(trusted, id)
		}
	}
	return trusted
}

func (tn *TrustNet) highOnlyStrategy() []string {
	firstOrderEdges := tn.Graph.OutEdges(tn.RootID)

	if tn.IsFirstOrder || !tn.hasHighTrustEdge() {
		return getFirstOrderNodes(firstOrderEdges)
	}

	result := naiveHighTrustStrategy(tn.Rankings)
	// Direct trust from the root always counts, even when clustering placed
	// the node in a lower group.
	for _, edge := range firstOrderEdges {
		if _, exists := result[edge.Dst]; !exists {
			result[edge.Dst] = tn.Rankings[edge.Dst]
		}
	}

	return getSortedKeys(result)
}

func filterDistrustAssignments(assignments []TrustAssignment, distrusted []string) []TrustAssignment {
	if len(distrusted) == 0 {
		return assignments
	}
	// A set keeps the filter O(n + m) rather than O(n*m).
	blocked := make(map[string]struct{}, len(distrusted))
	for _, id := range distrusted {
		blocked[id] = struct{}{}
	}

	filtered := make([]TrustAssignment, 0, len(assignments))
	for _, a := range assignments {
		if _, ok := blocked[a.Src]; ok {
			continue
		}
		if _, ok := blocked[a.Dst]; ok {
			continue
		}
		filtered = append(filtered, a)
	}
	return filtered
}

// isFirstOrderGraph reports whether assignments reduce to direct edges from
// root. Callers that already hold a graph should use graphIsFirstOrder.
func isFirstOrderGraph(root string, assignments []TrustAssignment) bool {
	return graphIsFirstOrder(CreateFromAssignments(assignments), root)
}

// graphIsFirstOrder reports whether the graph reduces to direct edges from
// root, i.e. nobody the root trusts extends trust onward to anyone else.
func graphIsFirstOrder(g *Graph, root string) bool {
	for _, node := range getFirstOrderNodes(g.OutEdges(root)) {
		for _, edge := range g.OutEdges(node) {
			if edge.Weight > 0 && edge.Dst != root {
				return false
			}
		}
	}
	return true
}

func (tn *TrustNet) hasHighTrustEdge() bool {
	for _, edge := range tn.Graph.OutEdges(tn.RootID) {
		if edge.Weight >= tn.TrustThreshold {
			return true
		}
	}
	return false
}

func getFirstOrderNodes(edges []*Edge) []string {
	nodes := make([]string, 0, len(edges))
	for _, edge := range edges {
		if edge.Weight > 0 {
			nodes = append(nodes, edge.Dst)
		}
	}
	return nodes
}

// getSortedKeys returns the keys of m ordered by descending rank, breaking
// ties on the key so the result is stable across runs.
func getSortedKeys(m map[string]float64) []string {
	ranked := make([]rankedID, 0, len(m))
	for id, rank := range m {
		ranked = append(ranked, rankedID{id: id, rank: rank})
	}
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].rank != ranked[j].rank {
			return ranked[i].rank > ranked[j].rank
		}
		return ranked[i].id < ranked[j].id
	})

	keys := make([]string, len(ranked))
	for i, r := range ranked {
		keys[i] = r.id
	}
	return keys
}

func contains(slice []string, item string) bool {
	for _, a := range slice {
		if a == item {
			return true
		}
	}
	return false
}
