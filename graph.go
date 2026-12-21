package main

import "fmt"

type Node struct {
	Identifier            string
	Calls                 []*Node
	ExpressionStatements  []string
	Arguments             []Argument
}

type Argument struct {
	Name         string
	TypeHint     string
	DefaultValue string
}

type Graph struct {
	Nodes []*Node
}

func CreateGraph() *Graph {
	return &Graph{
		Nodes: []*Node{},
	}
}

func CreateNode(identifier string) *Node {
	return &Node{
		Identifier:           identifier,
		Calls:                []*Node{},
		ExpressionStatements: []string{},
		Arguments:            []Argument{},
	}
}

func (g *Graph) AddNode(node *Node) {
	g.Nodes = append(g.Nodes, node)
}

func (g *Graph) LinkNode(from, to *Node) {
	if from == nil || to == nil {
		return
	}

	for _, existing := range from.Calls {
		if existing == to {
			return
		}
	}

	from.Calls = append(from.Calls, to)
}

func (g *Graph) BFS(start *Node) {
	if start == nil {
		return
	}

	visited := make(map[*Node]bool)
	queue := []*Node{start}

	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]

		if visited[n] {
			continue
		}

		visited[n] = true
		fmt.Println(n.Identifier)

		for _, next := range n.Calls {
			if !visited[next] {
				queue = append(queue, next)
			}
		}
	}
}

func (g *Graph) DFS(start *Node) {
	visited := make(map[*Node]bool)

	var dfs func(*Node)

	dfs = func(n *Node) {
		if n == nil || visited[n] {
			return
		}

		visited[n] = true
		fmt.Println(n.Identifier)

		for _, next := range n.Calls {
			dfs(next)
		}
	}

	dfs(start)
}