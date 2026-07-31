package trustnet

import (
	"fmt"
	"sort"
)

// NewTrustNet creates a new TrustNet instance
func NewTrustNet(opts TrustNetOpts) *TrustNet {
	return &TrustNet{
		Rankings:       make(map[string]float64),
		IsFirstOrder:   true,
		TrustThreshold: opts.Threshold,
	}
}

// Load initializes the TrustNet with the given data
func (tn *TrustNet) Load(rootID string, assignments []TrustAssignment, distrusted []string) error {
	tn.RootID = rootID

	// Filter out distrusted nodes
	trustAssignments := filterDistrustAssignments(assignments, distrusted)

	tn.IsFirstOrder = isFirstOrderGraph(rootID, trustAssignments)
	tn.Graph = CreateFromAssignments(trustAssignments)

	if tn.IsFirstOrder {
		tn.Rankings = firstOrderRankings(rootID, trustAssignments)
		return nil
	}

	// Replace placeholder with Appleseed algorithm
	initialEnergy := 1.0    // You might want to make this configurable
	spreadingFactor := 0.85 // You might want to make this configurable
	threshold := 0.0001     // You might want to make this configurable

	rankings, _, _, err := Trust(rootID, trustAssignments, initialEnergy, spreadingFactor, threshold)
	if err != nil {
		return fmt.Errorf("error running Appleseed algorithm: %v", err)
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
	nonzeroRankings := make(map[string]float64)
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
	trusted := []string{tn.RootID}
	for id, rank := range tn.Rankings {
		if rank > 0 {
			trusted = append(trusted, id)
		}
	}
	return trusted
}

func (tn *TrustNet) highOnlyStrategy() []string {
	highTrustEdges := tn.getHighTrustEdges()
	firstOrderEdges := tn.Graph.OutEdges(tn.RootID)

	if len(highTrustEdges) == 0 {
		return getFirstOrderNodes(firstOrderEdges)
	} else if tn.IsFirstOrder {
		return getFirstOrderNodes(firstOrderEdges)
	}

	result := naiveHighTrustStrategy(tn.Rankings)
	missingFirstOrderNodes := getMissingFirstOrderNodes(result, firstOrderEdges)

	for _, node := range missingFirstOrderNodes {
		result[node] = tn.Rankings[node]
	}

	return getSortedKeys(result)
}

func filterDistrustAssignments(assignments []TrustAssignment, distrusted []string) []TrustAssignment {
	var filtered []TrustAssignment
	for _, a := range assignments {
		if !contains(distrusted, a.Src) && !contains(distrusted, a.Dst) {
			filtered = append(filtered, a)
		}
	}
	return filtered
}

func isFirstOrderGraph(root string, assignments []TrustAssignment) bool {
	g := CreateFromAssignments(assignments)
	outgoingNodes := getFirstOrderNodes(g.OutEdges(root))

	for _, node := range outgoingNodes {
		edges := g.OutEdges(node)
		for _, edge := range edges {
			if edge.Weight > 0 && edge.Dst != root {
				return false
			}
		}
	}
	return true
}

func firstOrderRankings(rootID string, assignments []TrustAssignment) map[string]float64 {
	g := CreateFromAssignments(assignments)
	outEdges := g.OutEdges(rootID)
	edges := make([]*Edge, len(outEdges))
	for i, e := range outEdges {
		edges[i] = e // outEdges already contains pointers, so no need to take the address
	}
	return EdgesToRankedForm(edges)
}

func placeholderAppleseed(rootID string, assignments []TrustAssignment) map[string]float64 {
	// This is a placeholder implementation
	// TODO: Implement the actual Appleseed algorithm
	rankings := make(map[string]float64)
	for _, a := range assignments {
		if a.Src == rootID {
			rankings[a.Dst] = a.Weight
		}
	}
	return rankings
}

func (tn *TrustNet) getHighTrustEdges() []*Edge {
	var highTrustEdges []*Edge
	for _, edge := range tn.Graph.OutEdges(tn.RootID) {
		if edge.Weight >= tn.TrustThreshold {
			highTrustEdges = append(highTrustEdges, edge)
		}
	}
	return highTrustEdges
}

func getFirstOrderNodes(edges []*Edge) []string {
	var nodes []string
	for _, edge := range edges {
		if edge.Weight > 0 {
			nodes = append(nodes, edge.Dst)
		}
	}
	return nodes
}

func getMissingFirstOrderNodes(result map[string]float64, firstOrderEdges []*Edge) []string {
	var missing []string
	for _, edge := range firstOrderEdges {
		if _, exists := result[edge.Dst]; !exists {
			missing = append(missing, edge.Dst)
		}
	}
	return missing
}

func getSortedKeys(m map[string]float64) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		return m[keys[i]] > m[keys[j]]
	})
	return keys
}

func getSortedRankings(rankings map[string]float64) []struct {
	Key   string
	Value float64
} {
	var sorted []struct {
		Key   string
		Value float64
	}
	for k, v := range rankings {
		sorted = append(sorted, struct {
			Key   string
			Value float64
		}{k, v})
	}
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Value > sorted[j].Value
	})
	return sorted
}

func contains(slice []string, item string) bool {
	for _, a := range slice {
		if a == item {
			return true
		}
	}
	return false
}
