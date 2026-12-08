package graph

import "slices"

type Graph[T comparable] struct {
	Adj map[T][]T
}

func NewGraph[T comparable]() *Graph[T] {
	return &Graph[T]{Adj: make(map[T][]T)}
}

func NewGraphWithAdjMatrix[T comparable](adjMatrix map[T][]T) *Graph[T] {
	graph := &Graph[T]{Adj: make(map[T][]T)}

	for k, v := range adjMatrix {
		graph.Adj[k] = v
	}

	return graph
}

func (g *Graph[T]) SetDoubleDirectionLinks() {
	for k, v := range g.Adj {
		for _, x := range v {
			if slices.Contains(g.Adj[x], k) == false {
				g.Adj[x] = append(g.Adj[x], k)
			}
		}
	}
}

func (g *Graph[T]) Eccentricity(srcNode T) (int, bool) {
	dist := map[T]int{srcNode: 0}
	queue := []T{srcNode}

	maxDist := 0

	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]

		for _, v := range g.Adj[u] {
			if _, seen := dist[v]; !seen {
				dist[v] = dist[u] + 1
				if dist[v] > maxDist {
					maxDist = dist[v]
				}
				queue = append(queue, v)
			}
		}
	}

	return maxDist, len(dist) == len(g.Adj)
}

func (g *Graph[T]) BFS(start T) map[T]int {
	distances := make(map[T]int)
	distances[start] = 0

	queue := []T{start}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, neighbour := range g.Adj[current] {
			if _, visited := distances[neighbour]; visited {
				continue
			}

			distances[neighbour] = distances[current] + 1
			queue = append(queue, neighbour)
		}
	}
	return distances
}

func (g *Graph[T]) AllEccentricities() map[T]int {
	result := make(map[T]int, len(g.Adj))

	for v := range g.Adj {
		e, _ := g.Eccentricity(v)
		result[v] = e
	}

	return result
}
