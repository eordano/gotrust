package trustnet

// TrustNet represents the main structure for trust network computations
type TrustNet struct {
	RootID         string
	Rankings       map[string]float64
	Graph          *Graph
	IsFirstOrder   bool
	TrustThreshold float64
}

// TrustNetOpts represents options for creating a new TrustNet
type TrustNetOpts struct {
	Threshold float64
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
