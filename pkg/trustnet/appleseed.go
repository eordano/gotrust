package trustnet

import (
	"fmt"
)

func CreateGraph(assignments []TrustAssignment) *Graph {
	return CreateFromAssignments(assignments)
}

func Trust(source string, trustAssignments []TrustAssignment, initialEnergy, spreadingFactor, threshold float64) (map[string]float64, *Graph, int, error) {
	graph := CreateGraph(trustAssignments)
	realSpreadingFactor := spreadingFactor

	// Setup trust graph
	const PREV, CURR = 0, 1
	trust := [2]map[string]float64{{}, {}}
	incoming := [2]map[string]float64{{}, {}}
	nodes := [2]map[string]bool{{}, {}}

	// Initialize state
	incoming[PREV][source] = initialEnergy
	trust[PREV][source] = 0
	nodes[PREV][source] = true

	// Start Appleseed algorithm
	for i := 0; i < 1000; i++ {
		// Make a safe copy of the set
		for node := range nodes[PREV] {
			nodes[CURR][node] = true
		}

		// Clear state for new iteration
		incoming[CURR] = InitialiseObject(nodes[PREV], 0)

		for node := range nodes[PREV] {
			// Source shall not pool up trust & it shall distribute *all* incoming trust
			spreadingFactor := realSpreadingFactor
			if node == source {
				spreadingFactor = 1
			}

			// Give `node` a portion of the incoming trust
			reservedTrust := (1 - spreadingFactor) * incoming[PREV][node]
			trust[CURR][node] = trust[PREV][node] + reservedTrust

			outEdges := graph.OutEdges(node)
			totalWeight := 0.0
			for _, edge := range outEdges {
				totalWeight += edge.Weight
			}

			for _, edge := range outEdges {
				dst := edge.Dst
				// We have a new node, add it
				if _, exists := nodes[CURR][dst]; !exists {
					// Initialize new node
					nodes[CURR][dst] = true
					trust[CURR][dst] = 0
					incoming[CURR][dst] = 0
					// Add back-propagating edge
					graph.AddEdge(dst, source, 1.0)
				}

				weightedIncoming := incoming[PREV][node] * (edge.Weight / totalWeight)
				incoming[CURR][dst] += weightedIncoming * spreadingFactor
			}
		}

		if i > 1 {
			maxDelta := 0.0
			for y := range nodes[CURR] {
				// Check if anyone in the trust graph has changed significantly this iteration
				currMax := trust[CURR][y]
				prevMax := trust[PREV][y]
				delta := currMax - prevMax
				if delta > maxDelta {
					maxDelta = delta
				}
			}
			// If nobody changed significantly, terminate iteration
			if maxDelta <= threshold {
				fmt.Printf("convergence took %d iterations\n", i)
				break
			}
		}

		// Prepare for next iteration
		trust[PREV] = Dupe(trust[CURR])
		incoming[PREV] = Dupe(incoming[CURR])
		nodes[PREV] = make(map[string]bool)
		for node := range nodes[CURR] {
			nodes[PREV][node] = true
		}
	}

	rankings := Dupe(trust[CURR])
	delete(rankings, source) // source will by definition always be 0; it is unnecessary

	return rankings, graph, len(trust[CURR]), nil
}
