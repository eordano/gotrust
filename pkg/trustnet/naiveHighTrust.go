package trustnet

import (
	"fmt"
	"math"
	"sort"
	"time"
)

func naiveHighTrustStrategy(rankings map[string]float64) map[string]float64 {
	// Add a sentinel with a ranking of 0
	sentinel := fmt.Sprintf("sentinel-%d", time.Now().UnixNano())
	tweakedRankings := make(map[string]float64)
	for k, v := range rankings {
		tweakedRankings[k] = v
	}
	tweakedRankings[sentinel] = 0

	groups := getBreaks(tweakedRankings, 3)

	// Filter out sentinel and participants with no trust
	groups[0] = filter(groups[0], func(v float64) bool {
		return v > 0
	})

	// Merge the two highest groups
	highestGroup := append(groups[len(groups)-1], groups[len(groups)-2]...)

	result := make(map[string]float64)
	rankingsCopy := make(map[string]float64)
	for k, v := range rankings {
		rankingsCopy[k] = v
	}

	for _, rank := range highestGroup {
		id := rank2id(rank, rankingsCopy)
		if id != "" {
			result[id] = rank
			delete(rankingsCopy, id)
		}
	}

	return result
}

func getBreaks(rankings map[string]float64, k int) [][]float64 {
	scores := make([]float64, 0, len(rankings))
	for _, v := range rankings {
		scores = append(scores, v)
	}

	if len(scores) < k {
		k = len(scores)
	}

	return ckmeans(scores, k)
}

func ckmeans(x []float64, k int) [][]float64 {
	n := len(x)
	if n == 0 {
		return nil
	}
	if k <= 1 {
		return [][]float64{x}
	}
	if k > n {
		k = n
	}

	sort.Float64s(x)

	mat := make([][]float64, k)
	for i := range mat {
		mat[i] = make([]float64, n)
	}
	d := make([][]int, k)
	for i := range d {
		d[i] = make([]int, n)
	}

	for i := 0; i < n; i++ {
		mat[0][i] = ssq(x, 0, i)
		d[0][i] = 0
	}

	for j := 1; j < k; j++ {
		for i := j; i < n; i++ {
			mat[j][i] = math.Inf(1)
			for h := 0; h < i; h++ {
				v := mat[j-1][h] + ssq(x, h+1, i)
				if v < mat[j][i] {
					mat[j][i] = v
					d[j][i] = h
				}
			}
		}
	}

	clusters := make([][]float64, k)
	for j := k - 1; j >= 0; j-- {
		id := d[j][n-1]
		clusters[j] = x[id+1 : n]
		n = id + 1
	}

	return clusters
}

func ssq(x []float64, start, end int) float64 {
	sum := 0.0
	sumSq := 0.0
	for i := start; i <= end; i++ {
		sum += x[i]
		sumSq += x[i] * x[i]
	}
	n := float64(end - start + 1)
	return sumSq - sum*sum/n
}

func filter(slice []float64, f func(float64) bool) []float64 {
	var result []float64
	for _, v := range slice {
		if f(v) {
			result = append(result, v)
		}
	}
	return result
}

func rank2id(rank float64, rankings map[string]float64) string {
	for id, r := range rankings {
		if math.Abs(r-rank) < 0.005 {
			return id
		}
	}
	return ""
}
