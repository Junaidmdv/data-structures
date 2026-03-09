package main

import (
	"container/heap"
	"fmt"
	"math"
)

type Node struct {
	Index int
	wgt   int
}

type PriorityQ []*Node

func (pq PriorityQ) Swap(i, j int) { pq[i], pq[j] = pq[j], pq[i] }

func (pq PriorityQ) Less(i, j int) bool { return pq[i].wgt < pq[j].wgt }

func (pq PriorityQ) Len() int { return len(pq) }

func (pq *PriorityQ) Push(val interface{}) {
	*pq = append(*pq, val.(*Node))
}

func (pq *PriorityQ) Pop() interface{} {
	old := *pq
	n := len(old)
	val := old[n-1]
	old = old[:n-1]
	*pq = old
	return val

}

func Dijkstra(graph [][]Node, start, end int) []int {
	visited := make(map[int]bool)
	n := len(graph)
	dest := make([]int, n)

	for i := 0; i < n; i++ {
		dest[i] = math.MaxInt
		visited[i] = false
	}
	dest[start] = 0
	pq := &PriorityQ{}
	heap.Init(pq)
	heap.Push(pq, &Node{start, 0})

	for pq.Len() > 0 {
		u := heap.Pop(pq).(*Node)

		if visited[u.Index] {
			continue
		}

		visited[u.Index] = true

		for _, v := range graph[u.Index] {
			if !visited[v.Index] && dest[u.Index]+v.wgt < dest[v.Index] {
				dest[v.Index] = dest[u.Index] + v.wgt
				heap.Push(pq, &Node{v.Index, dest[u.Index] + v.wgt})

			}
		}

	}
	return dest
}

func main() {
	graph := [][]Node{
		{{1, 5}, {3, 9}},
		{{0, 5}, {2, 2}},
		{{1, 2}, {3, 3}, {4, 7}},
		{{0, 9}, {2, 3}},
		{{2, 7}},
	}
	fmt.Println("The given nodes are:", graph)
	start := 0
	end := 4
	dist := Dijkstra(graph, start, end)
	fmt.Printf("Shortest path from node %d to %d: %d\n", start, end, dist[end])

}


// You can edit this code!
// // Click here and start typing.
// package main

// import (
// 	"container/heap"
// 	"fmt"
// 	"math"
// )

// type MinHeap []Item

// type Item struct {
// 	Node int
// 	Wt   int
// }

// func (m *MinHeap) Push(val interface{}) {
// 	*m = append(*m, val.(Item))
// }

// func (m *MinHeap) Pop() interface{} {
// 	old := *m
// 	n := len(old) - 1
// 	val := old[n]
// 	old = old[:n]
// 	*m = old
// 	return val
// }

// func (m MinHeap) Less(i, j int) bool {
// 	return m[i].Wt < m[j].Wt
// }

// func (m MinHeap) Swap(i, j int) {
// 	m[i], m[j] = m[j], m[i]
// }

// func (m MinHeap) Len() int {
// 	return len(m)
// }

// type Edge struct {
// 	Node int
// 	Wt   int
// }

// func Dijkstra(graph [][]Edge, start int) {
// 	dist := make([]int, len(graph))

// 	for vertex := range graph {
// 		dist[vertex] = math.MaxInt
// 	}

// 	dist[start] = 0

// 	mh := MinHeap{}

// 	heap.Init(&mh)
// 	heap.Push(&mh, Item{start, 0})

// 	for len(mh) > 0 {
// 		cur := heap.Pop(&mh).(Item)

// 		for _, edge := range graph[cur.Node] {
// 			newdist := dist[cur.Node] + edge.Wt

// 			if newdist < dist[edge.Node] {
// 				dist[edge.Node] = newdist
// 				heap.Push(&mh, Item{Node: edge.Node, Wt: edge.Wt})
// 			}

// 		}

// 	}

// 	fmt.Println(dist)
// }

// func main() {

// 	graph := make([][]Edge, 5)

// 	graph[0] = append(graph[0], Edge{1, 5})
// 	graph[0] = append(graph[0], Edge{3, 9})

// 	graph[1] = append(graph[1], Edge{0, 5})
// 	graph[1] = append(graph[1], Edge{2, 2})

// 	graph[2] = append(graph[2], Edge{1, 2})
// 	graph[2] = append(graph[2], Edge{3, 3})
// 	graph[2] = append(graph[2], Edge{4, 7})

// 	graph[3] = append(graph[3], Edge{0, 9})
// 	graph[3] = append(graph[3], Edge{2, 3})

// 	graph[4] = append(graph[4], Edge{2, 7})

// 	Dijkstra(graph, 0)

// }