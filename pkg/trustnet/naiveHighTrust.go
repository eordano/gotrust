// Copyright (C) 2026 Esteban Ordano
// Copyright (C) 2020 Alexander Cobleigh — original TrustNet implementation
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package trustnet

import (
	"math"
	"sort"
)

// rankedID pairs a participant with its trust rank so that clustering can
// carry identity along with the value. Clustering bare floats would force a
// value -> id reverse lookup afterwards, which is both quadratic and lossy
// whenever two participants land on near-identical ranks.
type rankedID struct {
	id   string
	rank float64
}

// naiveHighTrustStrategy keeps the participants in the top two clusters of a
// 1-D optimal partition of the rankings.
//
// A synthetic zero-rank sentinel is added before clustering: without it a set
// of uniformly high ranks has no low group to contrast against, and the split
// degenerates. The sentinel carries an empty id and is dropped on the way out.
func naiveHighTrustStrategy(rankings map[string]float64) map[string]float64 {
	if len(rankings) == 0 {
		return map[string]float64{}
	}

	ranked := make([]rankedID, 0, len(rankings)+1)
	for id, rank := range rankings {
		ranked = append(ranked, rankedID{id: id, rank: rank})
	}
	ranked = append(ranked, rankedID{rank: 0}) // sentinel

	groups := getBreaks(ranked, 3)
	if len(groups) == 0 {
		return map[string]float64{}
	}

	// Merge the two highest groups. The sentinel and any zero-trust
	// participants sort into the lowest group, which is discarded.
	highest := groups[len(groups)-1]
	if len(groups) > 1 {
		lower := groups[len(groups)-2]
		merged := make([]rankedID, 0, len(highest)+len(lower))
		highest = append(append(merged, highest...), lower...)
	}

	result := make(map[string]float64, len(highest))
	for _, r := range highest {
		if r.id != "" && r.rank > 0 {
			result[r.id] = r.rank
		}
	}
	return result
}

func getBreaks(ranked []rankedID, k int) [][]rankedID {
	if len(ranked) < k {
		k = len(ranked)
	}
	return ckmeans(ranked, k)
}

// ckmeans partitions ranked into k contiguous clusters minimising the total
// within-cluster sum of squared deviations — the exact 1-D k-means / Jenks
// natural-breaks solution, via dynamic programming.
//
// Prefix sums reduce the sum of squared deviations of any range to O(1)
// arithmetic, so the DP costs O(k*n^2) instead of the O(k*n^3) that
// recomputing each range from scratch would cost.
func ckmeans(ranked []rankedID, k int) [][]rankedID {
	n := len(ranked)
	if n == 0 {
		return nil
	}
	if k <= 1 {
		return [][]rankedID{ranked}
	}
	if k > n {
		k = n
	}

	sort.Slice(ranked, func(i, j int) bool { return ranked[i].rank < ranked[j].rank })

	sum := make([]float64, n+1)
	sumSq := make([]float64, n+1)
	for i, r := range ranked {
		sum[i+1] = sum[i] + r.rank
		sumSq[i+1] = sumSq[i] + r.rank*r.rank
	}
	// ssq returns the sum of squared deviations of ranked[start : end+1].
	ssq := func(start, end int) float64 {
		s := sum[end+1] - sum[start]
		sq := sumSq[end+1] - sumSq[start]
		return sq - s*s/float64(end-start+1)
	}

	cost := make([][]float64, k)
	split := make([][]int, k)
	for j := range cost {
		cost[j] = make([]float64, n)
		split[j] = make([]int, n)
	}

	for i := 0; i < n; i++ {
		cost[0][i] = ssq(0, i)
	}
	for j := 1; j < k; j++ {
		for i := j; i < n; i++ {
			cost[j][i] = math.Inf(1)
			// h is the last index of cluster j-1, so it needs at least j
			// elements behind it to fill the j preceding clusters.
			for h := j - 1; h < i; h++ {
				if v := cost[j-1][h] + ssq(h+1, i); v < cost[j][i] {
					cost[j][i] = v
					split[j][i] = h
				}
			}
		}
	}

	clusters := make([][]rankedID, k)
	end := n
	for j := k - 1; j > 0; j-- {
		h := split[j][end-1]
		clusters[j] = ranked[h+1 : end]
		end = h + 1
	}
	clusters[0] = ranked[:end]
	return clusters
}
