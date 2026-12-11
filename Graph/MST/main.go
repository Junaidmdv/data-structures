package main

import (
	"container/heap"
	"fmt"
)

type Item struct {
	vertex int
	weight int
}

type PriorityQueue []Item

func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].weight < pq[j].weight
}

func (pq PriorityQueue) Len() int {
	return len(pq)
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *PriorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	x := old[n-1]
	*pq = old[:n-1]

	return x
}

func (pq *PriorityQueue) Push(val interface{}) {
	*pq = append(*pq, val.(Item))
}

type Edge struct {
	to     int
	weight int
}

func MST(graph [][]Edge, source int) int {
	visited := make(map[int]bool)
	n:=len(graph)
	mstTotal := 0
	vertexcount := 0

	pq := PriorityQueue{}
	heap.Init(&pq)
	heap.Push(&pq, Item{source, 0})

	for pq.Len() > 0 {

		cur := heap.Pop(&pq).(Item)

		if visited[cur.vertex] {
			continue
		} 

		visited[cur.vertex] = true
		mstTotal += cur.weight
		vertexcount++

		for _, edge := range graph[cur.vertex] { 
			if !visited[edge.to] { 
				heap.Push(&pq, Item{edge.to, edge.weight})
			}
		}
	}

	   if n != vertexcount{
		  fmt.Print("graph is not valid mst because disconnected")
		  return -1
	   }

	return mstTotal

}

func main() {

	graph := make([][]Edge, 4)

	graph[0] = append(graph[0], Edge{1, 10})
	graph[0] = append(graph[0], Edge{2, 2})
	graph[2] = append(graph[2], Edge{1, 3})
	graph[1] = append(graph[1], Edge{3, 1})
	graph[2] = append(graph[2], Edge{3, 8})

	fmt.Println(MST(graph, 0))

}
