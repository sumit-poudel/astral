package main

import (
	"fmt"
	"sort"

	"gonum.org/v1/gonum/floats"
	"gonum.org/v1/gonum/mat"
)

type Item struct {
	ID   string
	Tags map[string]float64
}

type Rating struct {
	UserID string
	ItemID string
	Score  float64
}

// Cosine similarity between two vectors using gonum
func cosineSimilarity(a, b *mat.VecDense) float64 {
	dot := mat.Dot(a, b)
	normA := floats.Norm(a.RawVector().Data, 2)
	normB := floats.Norm(b.RawVector().Data, 2)
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (normA * normB)
}

func main() {
	// --- Content-based example: items with tag vectors ---
	items := []Item{
		{ID: "item-1", Tags: map[string]float64{"sci-fi": 1, "space": 1, "action": 0.5}},
		{ID: "item-2", Tags: map[string]float64{"sci-fi": 1, "space": 0.8, "action": 0.2}},
		{ID: "item-3", Tags: map[string]float64{"romance": 1, "drama": 1, "space": 0}},
		{ID: "item-4", Tags: map[string]float64{"action": 1, "sci-fi": 0.3, "drama": 0}},
		{ID: "item-5", Tags: map[string]float64{"romance": 0.8, "comedy": 1, "space": 0}},
	}

	tags := []string{"sci-fi", "space", "action", "romance", "drama", "comedy"}

	// Build item vectors
	itemVecs := make(map[string]*mat.VecDense)
	for _, it := range items {
		vec := make([]float64, len(tags))
		for i, t := range tags {
			vec[i] = it.Tags[t]
		}
		itemVecs[it.ID] = mat.NewVecDense(len(tags), vec)
	}

	fmt.Println("=== Content-Based Recommendations ===")
	target := "item-1"
	targetVec := itemVecs[target]

	type sim struct {
		itemID string
		score  float64
	}
	var sims []sim
	for _, it := range items {
		if it.ID == target {
			continue
		}
		s := cosineSimilarity(targetVec, itemVecs[it.ID])
		sims = append(sims, sim{itemID: it.ID, score: s})
	}
	sort.Slice(sims, func(i, j int) bool { return sims[i].score > sims[j].score })

	fmt.Printf("Items similar to %s:\n", target)
	for _, s := range sims {
		fmt.Printf("  %s: %.4f\n", s.itemID, s.score)
	}

	// --- Collaborative filtering example: user-item ratings ---
	users := []string{"alice", "bob", "carol", "dave", "eve"}
	itemsCF := []string{"movie-a", "movie-b", "movie-c", "movie-d", "movie-e"}

	ratings := []Rating{
		{"alice", "movie-a", 5}, {"alice", "movie-b", 3}, {"alice", "movie-c", 4}, {"alice", "movie-d", 0}, {"alice", "movie-e", 0},
		{"bob", "movie-a", 4}, {"bob", "movie-b", 0}, {"bob", "movie-c", 0}, {"bob", "movie-d", 5}, {"bob", "movie-e", 1},
		{"carol", "movie-a", 1}, {"carol", "movie-b", 5}, {"carol", "movie-c", 4}, {"carol", "movie-d", 0}, {"carol", "movie-e", 0},
		{"dave", "movie-a", 0}, {"dave", "movie-b", 3}, {"dave", "movie-c", 0}, {"dave", "movie-d", 4}, {"dave", "movie-e", 5},
		{"eve", "movie-a", 0}, {"eve", "movie-b", 0}, {"eve", "movie-c", 2}, {"eve", "movie-d", 4}, {"eve", "movie-e", 3},
	}

	// Build user-item matrix (rows = users, cols = items)
	matData := make([]float64, len(users)*len(itemsCF))
	ratingMap := make(map[string]map[string]float64)
	for _, u := range users {
		ratingMap[u] = make(map[string]float64)
	}
	for _, r := range ratings {
		ratingMap[r.UserID][r.ItemID] = r.Score
	}
	for i := range users {
		for j := range itemsCF {
			matData[i*len(itemsCF)+j] = ratingMap[users[i]][itemsCF[j]]
		}
	}

	// Compute user-user cosine similarity
	userSims := make([][]float64, len(users))
	for i := range users {
		userSims[i] = make([]float64, len(users))
		ui := mat.NewVecDense(len(itemsCF), matData[i*len(itemsCF):(i+1)*len(itemsCF)])
		for j := range users {
			if i == j {
				userSims[i][j] = 1
				continue
			}
			uj := mat.NewVecDense(len(itemsCF), matData[j*len(itemsCF):(j+1)*len(itemsCF)])
			userSims[i][j] = cosineSimilarity(ui, uj)
		}
	}

	// Recommend for "eve" (last user)
	targetUser := "eve"
	targetIdx := -1
	for i, u := range users {
		if u == targetUser {
			targetIdx = i
			break
		}
	}

	type pred struct {
		itemID string
		score  float64
	}
	var preds []pred
	for _, item := range itemsCF {
		// Skip already rated items
		if ratingMap[targetUser][item] > 0 {
			continue
		}

		weightedSum := 0.0
		simSum := 0.0
		for i := range users {
			if i == targetIdx {
				continue
			}
			r := ratingMap[users[i]][item]
			if r <= 0 {
				continue
			}
			sim := userSims[targetIdx][i]
			if sim > 0 {
				weightedSum += sim * r
				simSum += sim
			}
		}
		if simSum > 0 {
			preds = append(preds, pred{itemID: item, score: weightedSum / simSum})
		}
	}
	sort.Slice(preds, func(i, j int) bool { return preds[i].score > preds[j].score })

	fmt.Println("\n=== Collaborative Filtering Recommendations ===")
	fmt.Printf("Recommended for %s:\n", targetUser)
	for _, p := range preds {
		fmt.Printf("  %s: %.4f\n", p.itemID, p.score)
	}
}
