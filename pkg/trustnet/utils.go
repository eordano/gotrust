package trustnet

import (
	"fmt"
	"math"
	"sort"
)

// Debug prints debug information for a node
func Debug(node string, arr []interface{}, label string) {
	var prev, curr interface{}
	if m, ok := arr[0].(map[string]interface{}); ok {
		prev = m[node]
		if prev == nil {
			prev = "N/A"
		}
	} else {
		prev = arr[0]
	}

	if m, ok := arr[1].(map[string]interface{}); ok {
		curr = m[node]
		if curr == nil {
			curr = "N/A"
		}
	} else {
		curr = arr[1]
	}

	fmt.Printf("%s (%s)\n", label, node)
	fmt.Printf("previous: %v\n", prev)
	fmt.Printf("current: %v\n\n", curr)
}

// Dupe creates a safe, reference-less duplicate of the input map
func Dupe(o map[string]float64) map[string]float64 {
	result := make(map[string]float64)
	for k, v := range o {
		result[k] = v
	}
	return result
}

// Rank2ID finds the ID corresponding to a given rank in the rankings map
func Rank2ID(rank float64, rankings map[string]float64) string {
	for id, r := range rankings {
		if math.Abs(r-rank) < 0.005 {
			return id
		}
	}
	return ""
}

func InitialiseObject(keys map[string]bool, initVal float64) map[string]float64 {
	o := make(map[string]float64)
	for k := range keys {
		o[k] = initVal
	}
	return o
}

// PrintRankings prints the rankings, sorted by value
func PrintRankings(d map[string]float64, source string) {
	delete(d, source) // remove source from trust rankings (it will be 0)

	type kv struct {
		Key   string
		Value float64
	}

	var ss []kv
	for k, v := range d {
		ss = append(ss, kv{k, v})
	}

	sort.Slice(ss, func(i, j int) bool {
		return ss[i].Value > ss[j].Value
	})

	for _, kv := range ss {
		fmt.Printf("%s: %f\n", kv.Key, kv.Value)
	}
}

func EdgesToRankedForm(edges []*Edge) map[string]float64 {
	rankings := make(map[string]float64)
	for _, e := range edges {
		rankings[e.Dst] = e.Weight
	}
	return rankings
}
