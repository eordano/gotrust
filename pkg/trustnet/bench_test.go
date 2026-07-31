// Copyright (C) 2026 Esteban Ordano
// Copyright (C) 2020 Alexander Cobleigh — original TrustNet implementation
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package trustnet

import (
	"fmt"
	"math/rand"
	"testing"
)

// syntheticAssignments builds a deterministic scale-free-ish trust graph:
// every node trusts `fanout` earlier nodes, so the graph is connected, acyclic
// from the root's perspective, and definitively not first-order.
func syntheticAssignments(nodes, fanout int) []TrustAssignment {
	rng := rand.New(rand.NewSource(42))
	assignments := make([]TrustAssignment, 0, nodes*fanout)
	for i := 1; i < nodes; i++ {
		for j := 0; j < fanout; j++ {
			src := rng.Intn(i)
			assignments = append(assignments, TrustAssignment{
				Src:    fmt.Sprintf("n%d", src),
				Dst:    fmt.Sprintf("n%d", i),
				Weight: 0.1 + rng.Float64()*0.9,
			})
		}
	}
	return assignments
}

func BenchmarkTrust(b *testing.B) {
	for _, nodes := range []int{100, 1000} {
		assignments := syntheticAssignments(nodes, 3)
		b.Run(fmt.Sprintf("nodes=%d", nodes), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, _, _, err := Trust("n0", assignments, 1.0, 0.85, 0.0001); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkCkmeans(b *testing.B) {
	for _, n := range []int{100, 500, 2000} {
		rng := rand.New(rand.NewSource(7))
		base := make([]rankedID, n)
		for i := range base {
			base[i] = rankedID{id: fmt.Sprintf("n%d", i), rank: rng.Float64()}
		}
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			buf := make([]rankedID, n)
			for i := 0; i < b.N; i++ {
				copy(buf, base)
				ckmeans(buf, 3)
			}
		})
	}
}

func BenchmarkLoad(b *testing.B) {
	assignments := syntheticAssignments(500, 3)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		tn := NewTrustNet(TrustNetOpts{Threshold: 0.5})
		if err := tn.Load("n0", assignments, nil); err != nil {
			b.Fatal(err)
		}
		tn.GetMostTrusted()
	}
}
