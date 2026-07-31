// Copyright (C) 2026 Esteban Ordano
// Copyright (C) 2020 Alexander Cobleigh — original TrustNet implementation
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package trustnet

import (
	"math"
	"math/rand"
	"sort"
	"testing"
)

// sumSquaredDeviations is a deliberately naive reference implementation, used
// to check the prefix-sum arithmetic in ckmeans.
func sumSquaredDeviations(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	var mean float64
	for _, x := range xs {
		mean += x
	}
	mean /= float64(len(xs))

	var total float64
	for _, x := range xs {
		total += (x - mean) * (x - mean)
	}
	return total
}

// bruteForceOptimalCost exhaustively finds the cheapest contiguous k-partition,
// independent of the DP under test.
func bruteForceOptimalCost(sorted []float64, k int) float64 {
	n := len(sorted)
	best := math.Inf(1)

	var recurse func(start, remaining int, acc float64)
	recurse = func(start, remaining int, acc float64) {
		if acc >= best {
			return
		}
		if remaining == 1 {
			if c := acc + sumSquaredDeviations(sorted[start:]); c < best {
				best = c
			}
			return
		}
		// Leave at least one element for each remaining cluster.
		for end := start + 1; end <= n-(remaining-1); end++ {
			recurse(end, remaining-1, acc+sumSquaredDeviations(sorted[start:end]))
		}
	}
	recurse(0, k, 0)
	return best
}

func clusterCost(clusters [][]rankedID) float64 {
	var total float64
	for _, c := range clusters {
		vals := make([]float64, len(c))
		for i, r := range c {
			vals[i] = r.rank
		}
		total += sumSquaredDeviations(vals)
	}
	return total
}

// TestCkmeansIsOptimal is the regression guard for the clustering: an earlier
// version scanned split points from index 0, reading dynamic-programming cells
// that had never been filled in, and so settled on partitions that were merely
// plausible rather than optimal.
func TestCkmeansIsOptimal(t *testing.T) {
	rng := rand.New(rand.NewSource(1))

	for _, n := range []int{2, 3, 5, 9, 14} {
		for trial := 0; trial < 25; trial++ {
			ranked := make([]rankedID, n)
			sorted := make([]float64, n)
			for i := range ranked {
				v := rng.Float64()
				ranked[i] = rankedID{id: string(rune('a' + i)), rank: v}
				sorted[i] = v
			}
			sort.Float64s(sorted)

			k := 3
			if n < k {
				k = n
			}

			clusters := ckmeans(ranked, k)
			if len(clusters) != k {
				t.Fatalf("n=%d: got %d clusters, want %d", n, len(clusters), k)
			}

			// Every input must appear exactly once across the clusters.
			var count int
			for _, c := range clusters {
				count += len(c)
			}
			if count != n {
				t.Fatalf("n=%d: clusters hold %d elements, want %d", n, count, n)
			}

			// Clusters must be contiguous and ascending.
			var flat []float64
			for _, c := range clusters {
				for _, r := range c {
					flat = append(flat, r.rank)
				}
			}
			if !sort.Float64sAreSorted(flat) {
				t.Fatalf("n=%d: clusters are not in ascending order: %v", n, flat)
			}

			got := clusterCost(clusters)
			want := bruteForceOptimalCost(sorted, k)
			if got > want+1e-9 {
				t.Errorf("n=%d trial=%d: ckmeans cost %.12g exceeds optimal %.12g", n, trial, got, want)
			}
		}
	}
}

// TestNaiveHighTrustStrategyDropsSentinel guards the invariant that the
// synthetic zero-rank entry used to anchor the clustering never leaks into the
// result, and that zero-trust participants are excluded.
func TestNaiveHighTrustStrategyDropsSentinel(t *testing.T) {
	result := naiveHighTrustStrategy(map[string]float64{
		"high": 0.9, "mid": 0.5, "low": 0.01, "none": 0,
	})

	if _, ok := result[""]; ok {
		t.Error("sentinel leaked into the result")
	}
	if _, ok := result["none"]; ok {
		t.Error("zero-trust participant should not be selected")
	}
	if _, ok := result["high"]; !ok {
		t.Error("highest-ranked participant should be selected")
	}
	for id, rank := range result {
		if rank <= 0 {
			t.Errorf("%s selected with non-positive rank %v", id, rank)
		}
	}
}

func TestNaiveHighTrustStrategyEmpty(t *testing.T) {
	if got := naiveHighTrustStrategy(nil); len(got) != 0 {
		t.Errorf("expected empty result, got %v", got)
	}
}
