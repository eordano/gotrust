// Copyright (C) 2026 Esteban Ordano
// Copyright (C) 2020 Alexander Cobleigh — original TrustNet implementation
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package trustnet

import (
	"fmt"
	"io"
	"sort"
)

// Dupe creates a safe, reference-less duplicate of the input map
func Dupe(o map[string]float64) map[string]float64 {
	result := make(map[string]float64, len(o))
	for k, v := range o {
		result[k] = v
	}
	return result
}

// FprintRankings writes the rankings to w in descending order, omitting the
// source (whose rank is 0 by definition). It does not modify d.
func FprintRankings(w io.Writer, d map[string]float64, source string) error {
	ranked := make([]rankedID, 0, len(d))
	for id, rank := range d {
		if id == source {
			continue
		}
		ranked = append(ranked, rankedID{id: id, rank: rank})
	}
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].rank != ranked[j].rank {
			return ranked[i].rank > ranked[j].rank
		}
		return ranked[i].id < ranked[j].id
	})

	for _, r := range ranked {
		if _, err := fmt.Fprintf(w, "%s: %f\n", r.id, r.rank); err != nil {
			return err
		}
	}
	return nil
}

// EdgesToRankedForm reduces a set of edges to a destination -> weight map.
func EdgesToRankedForm(edges []*Edge) map[string]float64 {
	rankings := make(map[string]float64, len(edges))
	for _, e := range edges {
		rankings[e.Dst] = e.Weight
	}
	return rankings
}
