// Copyright (C) 2026 Esteban Ordano
// Copyright (C) 2020 Alexander Cobleigh — original TrustNet implementation
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package trustnet

import (
	"fmt"
)

// NewGraph creates a new Graph
func NewGraph() *Graph {
	return &Graph{
		Nodes: make(map[string]*Node),
	}
}

// AddNode adds a new node to the graph
func (g *Graph) AddNode(id string) *Node {
	if _, exists := g.Nodes[id]; !exists {
		g.Nodes[id] = &Node{
			ID:       id,
			OutEdges: make(map[string]*Edge),
			InEdges:  make(map[string]*Edge),
		}
	}
	return g.Nodes[id]
}

// AddEdge adds a new edge to the graph
func (g *Graph) AddEdge(src, dst string, weight float64) *Edge {
	srcNode := g.AddNode(src)
	dstNode := g.AddNode(dst)

	edge := &Edge{
		Src:    src,
		Dst:    dst,
		Weight: weight,
	}

	srcNode.OutEdges[dst] = edge
	dstNode.InEdges[src] = edge

	return edge
}

// RemoveEdge removes an edge from the graph
func (g *Graph) RemoveEdge(src, dst string) {
	if srcNode, exists := g.Nodes[src]; exists {
		delete(srcNode.OutEdges, dst)
	}
	if dstNode, exists := g.Nodes[dst]; exists {
		delete(dstNode.InEdges, src)
	}
}

// GetEdge returns the edge between src and dst, if it exists
func (g *Graph) GetEdge(src, dst string) (*Edge, bool) {
	if srcNode, exists := g.Nodes[src]; exists {
		if edge, exists := srcNode.OutEdges[dst]; exists {
			return edge, true
		}
	}
	return nil, false
}

// OutEdges returns all outgoing edges from a node
func (g *Graph) OutEdges(nodeID string) []*Edge {
	if node, exists := g.Nodes[nodeID]; exists {
		edges := make([]*Edge, 0, len(node.OutEdges))
		for _, edge := range node.OutEdges {
			edges = append(edges, edge)
		}
		return edges
	}
	return nil
}

// InEdges returns all incoming edges to a node
func (g *Graph) InEdges(nodeID string) []*Edge {
	if node, exists := g.Nodes[nodeID]; exists {
		edges := make([]*Edge, 0, len(node.InEdges))
		for _, edge := range node.InEdges {
			edges = append(edges, edge)
		}
		return edges
	}
	return nil
}

// Print prints the graph structure
func (g *Graph) Print() {
	for _, node := range g.Nodes {
		fmt.Printf("Node %s:\n", node.ID)
		fmt.Println("  Outgoing edges:")
		for _, edge := range node.OutEdges {
			fmt.Printf("    -> %s (weight: %f)\n", edge.Dst, edge.Weight)
		}
		fmt.Println("  Incoming edges:")
		for _, edge := range node.InEdges {
			fmt.Printf("    <- %s (weight: %f)\n", edge.Src, edge.Weight)
		}
		fmt.Println()
	}
}

// CreateFromAssignments creates a graph from a list of trust assignments
func CreateFromAssignments(assignments []TrustAssignment) *Graph {
	g := NewGraph()
	for _, assignment := range assignments {
		g.AddEdge(assignment.Src, assignment.Dst, assignment.Weight)
	}
	return g
}
