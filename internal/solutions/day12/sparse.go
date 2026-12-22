package day12

import "container/heap"

type sparseMatrix map[int]map[int]int64

func denseToSparse(matrix []int64) sparseMatrix {
	result := make(sparseMatrix)
	for source := range 4 {
		for target := range 4 {
			distance := matrix[source*4+target]
			if source == target || distance >= infiniteDistance {
				continue
			}
			if result[source] == nil {
				result[source] = make(map[int]int64)
			}
			result[source][target] = distance
		}
	}
	return result
}

func composeSparseMatrix(template []string, children map[byte]sparseMatrix, childSide int) sparseMatrix {
	graph, boundary := composeSparseGraph(template, children, childSide)
	result := make(sparseMatrix)
	for sourceNode, source := range boundary {
		distances := sparseDijkstra(graph, sourceNode)
		for node, distance := range distances {
			target, found := boundary[node]
			if !found || target == source {
				continue
			}
			if result[source] == nil {
				result[source] = make(map[int]int64)
			}
			result[source][target] = distance
		}
	}
	return result
}

func composeSparseGraph(template []string, children map[byte]sparseMatrix, childSide int) (map[int][]weightedEdge, map[int]int) {
	size := len(template)
	outputSide := size * childSide
	graph := make(map[int][]weightedEdge)
	boundary := make(map[int]int)
	active := make([]map[int]bool, size*size)
	for row := range size {
		for col := range size {
			cell := row*size + col
			active[cell] = make(map[int]bool)
			for source, targets := range children[template[row][col]] {
				active[cell][source] = true
				for target := range targets {
					active[cell][target] = true
				}
			}
		}
	}

	node := func(row, col, portal int) int {
		return ((row*size+col)*4)*childSide + portal
	}
	addEdge := func(from, to int, weight int64) {
		graph[from] = append(graph[from], weightedEdge{to, weight})
	}
	for row := range size {
		for col := range size {
			cell := row*size + col
			matrix := children[template[row][col]]
			base := cell * 4 * childSide
			for source, targets := range matrix {
				for target, weight := range targets {
					addEdge(base+source, base+target, weight)
				}
			}

			for portal := range active[cell] {
				side, index := portal/childSide, portal%childSide
				if side == 1 && col+1 < size && active[cell+1][3*childSide+index] {
					other := node(row, col+1, 3*childSide+index)
					addEdge(node(row, col, portal), other, 1)
					addEdge(other, node(row, col, portal), 1)
				}
				if side == 2 && row+1 < size && active[cell+size][index] {
					other := node(row+1, col, index)
					addEdge(node(row, col, portal), other, 1)
					addEdge(other, node(row, col, portal), 1)
				}

				globalIndex := col*childSide + index
				switch {
				case row == 0 && side == 0:
					boundary[node(row, col, portal)] = globalIndex
				case col == size-1 && side == 1:
					boundary[node(row, col, portal)] = outputSide + row*childSide + index
				case row == size-1 && side == 2:
					boundary[node(row, col, portal)] = 2*outputSide + globalIndex
				case col == 0 && side == 3:
					boundary[node(row, col, portal)] = 3*outputSide + row*childSide + index
				}
			}
		}
	}
	return graph, boundary
}

func sparseLeftRight(matrix sparseMatrix, side int) int64 {
	best := infiniteDistance
	for source, targets := range matrix {
		if source < 3*side {
			continue
		}
		for target, distance := range targets {
			if target >= side && target < 2*side {
				best = min(best, distance)
			}
		}
	}
	return best
}

func sparseDijkstra(graph map[int][]weightedEdge, source int) map[int]int64 {
	distances := map[int]int64{source: 0}
	queue := &distancePriorityQueue{{node: source}}
	for queue.Len() > 0 {
		item := heap.Pop(queue).(distanceQueueItem)
		if item.distance != distances[item.node] {
			continue
		}
		for _, edge := range graph[item.node] {
			distance := item.distance + edge.weight
			old, found := distances[edge.to]
			if !found || distance < old {
				distances[edge.to] = distance
				heap.Push(queue, distanceQueueItem{edge.to, distance})
			}
		}
	}
	return distances
}
