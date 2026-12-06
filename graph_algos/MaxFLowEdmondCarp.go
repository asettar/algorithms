package main

import (
	"fmt"
	"math"
)


type Edge struct {
	from, to int 
	reverseIdx int    // idx of reverse edge in adj[to]
	flow int
	capacity int    // 0 for residual edges 
}

func newEdge(from, to, capacity, reverseIdx int) Edge {
	return Edge{from: from,	
				 to : to, 
				 capacity: capacity,
				 reverseIdx: reverseIdx,
				}
} 

func (e Edge) remainingCapacity() int {
	return e.capacity - e.flow
}


type Graph struct {
	adj  [][]Edge
	N int    // num of nodes
	src, target int 
}

type Parent struct {
	vertex int
	edgeIdx int
}

func newGraph(n, src, target int) *Graph {
	return &Graph{N: n,
				src: src,
				target: target,
				adj: make([][]Edge, n),
			}
}

func (g *Graph) len() int {
	return len(g.adj)
}

func (g *Graph) addEdge(from, to, capacity int) {
	forwardEdge := newEdge(from, to, capacity, len(g.adj[to]))
	reverseEdge := newEdge(to, from, 0, len(g.adj[from]))

	g.adj[from] = append(g.adj[from], forwardEdge)
	g.adj[to] = append(g.adj[to], reverseEdge)
}


func (g *Graph) findAugmetingPath() (bool, []Parent) {
	visited := make([]bool, g.len())
	queue := []int{g.src}
	visited[g.src] = true
	head := 0
	parent := make([]Parent, g.len())
	for head < len(queue) {
		currentNode := queue[head]
		if currentNode == g.target {
			return true, parent
		}
		head++
		for idx, e := range g.adj[currentNode] {
			to, remainingCapacity := e.to, e.remainingCapacity()
			if remainingCapacity <= 0 || visited[to] {
				continue
			}
			queue = append(queue, to)
			visited[to] = true
			parent[to] = Parent{vertex: currentNode, edgeIdx: idx}   
		} 
	}
	return false, nil
}

func (g Graph) getBottleNeck(parent []Parent) int {
	currentNode := g.target
	bottleNeck := math.MaxInt64
	for currentNode != g.src {
		parVertex, edgeIdx := parent[currentNode].vertex, parent[currentNode].edgeIdx
		edge := &g.adj[parVertex][edgeIdx]
		remainingCapacity := edge.capacity - edge.flow
		bottleNeck = min(bottleNeck, remainingCapacity)
		currentNode = parVertex
	}
	return bottleNeck
}


func (g *Graph) updateCapacities(bottleNeck int, parent []Parent) {
	currentNode := g.target
	for currentNode != g.src {
		parVertex, edgeIdx := parent[currentNode].vertex, parent[currentNode].edgeIdx
		edge := &g.adj[parVertex][edgeIdx]
		edge.flow += bottleNeck  
		reversedEdge := &g.adj[currentNode][edge.reverseIdx]
		reversedEdge.flow -= bottleNeck
		currentNode = parVertex
	}
}

func (g *Graph) getMaximumFlowEdmondCarp() int {
	maxFlow := 0
	for {
		found, parent := g.findAugmetingPath()
		if !found {
			break
		}
		// find bottleNeck
		bottleNeck := g.getBottleNeck(parent)
		// updateCapacities
		g.updateCapacities(bottleNeck, parent)
		maxFlow += bottleNeck
	}
	return maxFlow
}

func (g *Graph)	printGraph() {
	for i := 1; i < g.N; i++ {
		fmt.Println("==============================\nnode = ", i)
		fmt.Println("edges: ")
		for _, e := range g.adj[i] {
			fmt.Println("from: ", e.from, " | to: ", e.to, " | capacity: ", e.capacity)
		}
	}
}

func main() {
	var n, m int 
	fmt.Scan(&n, &m)
	g := newGraph(n + 1, 1, n)
	for i := 0; i < m; i++ {
		var from, to, capacity int  
		fmt.Scan(&from, &to, &capacity)
		g.addEdge(from, to, capacity)
		// fmt.Println("here: ", i)
	}
	// g.printGraph()
	fmt.Println(g.getMaximumFlowEdmondCarp())
}
