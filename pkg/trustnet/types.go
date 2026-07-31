// Copyright (C) 2026 Esteban Ordano
// Copyright (C) 2020 Alexander Cobleigh — original TrustNet implementation
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package trustnet

// TrustNet represents the main structure for trust network computations
type TrustNet struct {
	RootID         string
	Rankings       map[string]float64
	Graph          *Graph
	IsFirstOrder   bool
	TrustThreshold float64

	opts TrustNetOpts
}

// TrustNetOpts represents options for creating a new TrustNet.
// Zero-valued fields fall back to the Default* constants.
type TrustNetOpts struct {
	// Threshold is the edge weight at or above which a first-order edge
	// counts as high trust.
	Threshold float64
	// InitialEnergy is the trust injected at the root before propagation.
	InitialEnergy float64
	// SpreadingFactor is the share of incoming trust a node passes on
	// rather than retains. Must be in (0, 1].
	SpreadingFactor float64
	// Convergence is the maximum per-node change below which propagation
	// is considered settled.
	Convergence float64
	// MaxIterations caps the propagation rounds.
	MaxIterations int
}

// Graph represents a trust graph
type Graph struct {
	Nodes map[string]*Node
}

// Node represents a node in the trust graph
type Node struct {
	ID       string
	OutEdges map[string]*Edge
	InEdges  map[string]*Edge
}

// Edge represents an edge in the trust graph
type Edge struct {
	Src    string
	Dst    string
	Weight float64
}

// TrustAssignment represents a trust assignment between two nodes
type TrustAssignment struct {
	Src    string
	Dst    string
	Weight float64
}

// TrustHandler manages multiple trust areas
type TrustHandler struct {
	TrustAreas map[string]*TrustNet
}

// TrustAreaMapping represents the mapping of trust areas to their configurations
type TrustAreaMapping struct {
	RootID      string
	Assignments []TrustAssignment
	Distrusted  []string
}
