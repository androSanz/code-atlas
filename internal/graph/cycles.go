package graph

import "sort"

type Cycle struct {
	Nodes []string `json:"nodes"`
	Edges []string `json:"edges"`
}

// Cycles returns strongly connected components with a cycle. It uses an
// iterative two-pass traversal to avoid recursion on large graphs.
func (i *Index) Cycles(filter Filter) ([]Cycle, error) {
	if err := filter.Validate(); err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(i.nodes))
	for id := range i.nodes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	seen := map[string]bool{}
	order := make([]string, 0, len(ids))
	type frame struct {
		node string
		next int
	}
	for _, start := range ids {
		if seen[start] {
			continue
		}
		seen[start] = true
		stack := []frame{{node: start}}
		for len(stack) > 0 {
			top := &stack[len(stack)-1]
			edges := i.out[top.node]
			if top.next == len(edges) {
				order = append(order, top.node)
				stack = stack[:len(stack)-1]
				continue
			}
			edge := i.edges[edges[top.next]]
			top.next++
			if filter.allows(edge) && !seen[edge.Target] {
				seen[edge.Target] = true
				stack = append(stack, frame{node: edge.Target})
			}
		}
	}
	seen = map[string]bool{}
	component := map[string]int{}
	var components []Cycle
	for p := len(order) - 1; p >= 0; p-- {
		start := order[p]
		if seen[start] {
			continue
		}
		c := Cycle{Nodes: []string{}, Edges: []string{}}
		stack := []string{start}
		seen[start] = true
		for len(stack) > 0 {
			n := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			component[n] = len(components)
			c.Nodes = append(c.Nodes, n)
			for _, id := range i.in[n] {
				edge := i.edges[id]
				if filter.allows(edge) && !seen[edge.Source] {
					seen[edge.Source] = true
					stack = append(stack, edge.Source)
				}
			}
		}
		sort.Strings(c.Nodes)
		components = append(components, c)
	}
	for id, edge := range i.edges {
		if filter.allows(edge) && component[edge.Source] == component[edge.Target] {
			c := &components[component[edge.Source]]
			c.Edges = append(c.Edges, id)
		}
	}
	out := []Cycle{}
	for _, c := range components {
		if len(c.Nodes) > 1 || len(c.Edges) > 0 {
			sort.Strings(c.Edges)
			out = append(out, c)
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Nodes[0] < out[b].Nodes[0] })
	return out, nil
}
