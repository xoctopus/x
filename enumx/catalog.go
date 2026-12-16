package enumx

import (
	"fmt"
	"reflect"
)

// Catalog represents an enum node mounted in a catalog tree.
type Catalog interface {
	// Catalog returns the direct parent node, or nil for a root or unknown value.
	Catalog() any
}

func isComparable(v any) bool {
	return v != nil && reflect.TypeOf(v).Comparable()
}

// Path walks upward from v along Catalog() to the root and returns [v, parent, ..., root].
// It returns nil if v is nil, and stops early if a cycle is encountered.
func Path(v any) []any {
	if v == nil {
		return nil
	}
	path := []any{v}
	if !isComparable(v) {
		return path
	}

	visited := map[any]struct{}{v: {}}
	cur := v
	for {
		c, ok := cur.(Catalog)
		if !ok {
			break
		}
		parent := c.Catalog()
		if parent == nil {
			break
		}
		if !isComparable(parent) {
			path = append(path, parent)
			break
		}
		if _, seen := visited[parent]; seen {
			break
		}
		visited[parent] = struct{}{}
		path = append(path, parent)
		cur = parent
	}
	return path
}

// Ancestor walks upward along v's ancestors (excluding v itself) and returns
// the first node that can be type-asserted to T.
func Ancestor[T any](v any) (T, bool) {
	var zero T
	if path := Path(v); len(path) > 1 {
		for _, cur := range path[1:] {
			if matched, ok := cur.(T); ok {
				return matched, true
			}
		}
	}
	return zero, false
}

// IsDescendantOf reports whether ancestor is in v's ancestor chain (excluding v itself).
func IsDescendantOf(v, ancestor any) bool {
	if !isComparable(ancestor) {
		return false
	}
	if path := Path(v); len(path) > 1 {
		for _, cur := range path[1:] {
			if isComparable(cur) && cur == ancestor {
				return true
			}
		}
	}
	return false
}

// Node represents a node in a catalog tree.
type Node struct {
	Value    any
	Parent   *Node
	Children []*Node
}

// Tree represents a forest of catalog trees built from enum values.
type Tree struct {
	roots []*Node
	nodes map[any]*Node
}

// BuildTree constructs a catalog Tree from the given enums.
// It deduplicates nodes by value, automatically fills missing ancestors up to the root,
// preserves EnumValues() declaration order for children, and returns an error on cycles.
func BuildTree(enums ...CanBeEnum) (*Tree, error) {
	nodes := make(map[any]*Node)
	order := make([]*Node, 0)

	addNode := func(v any) (*Node, bool, error) {
		if !isComparable(v) {
			return nil, false, fmt.Errorf("enumx: catalog value %T is not comparable", v)
		}
		if n, ok := nodes[v]; ok {
			return n, false, nil
		}
		n := &Node{Value: v}
		nodes[v] = n
		order = append(order, n)
		return n, true, nil
	}

	for _, e := range enums {
		if e == nil {
			continue
		}
		for _, v := range e.EnumValues() {
			if v == nil {
				continue
			}
			if _, _, err := addNode(v); err != nil {
				return nil, err
			}
		}
	}

	roots := make([]*Node, 0)
	linked := make(map[*Node]bool, len(order))
	initial := order
	for _, start := range initial {
		for cur := start; cur != nil && !linked[cur]; {
			linked[cur] = true
			c, ok := cur.Value.(Catalog)
			if !ok {
				roots = append(roots, cur)
				break
			}
			parentVal := c.Catalog()
			if parentVal == nil {
				roots = append(roots, cur)
				break
			}
			parentNode, created, err := addNode(parentVal)
			if err != nil {
				return nil, err
			}
			cur.Parent = parentNode
			parentNode.Children = append(parentNode.Children, cur)
			if !created {
				break
			}
			cur = parentNode
		}
	}

	// Detect cycles via 3-color traversal along Parent pointers (0=unvisited, 1=visiting, 2=safe).
	state := make(map[*Node]uint8, len(order))
	for _, n := range order {
		if state[n] != 0 {
			continue
		}
		var trail []*Node
		for cur := n; cur != nil; cur = cur.Parent {
			switch state[cur] {
			case 1:
				return nil, fmt.Errorf("enumx: catalog cycle detected at %v", cur.Value)
			case 2:
				cur = nil
			default:
				state[cur] = 1
				trail = append(trail, cur)
			}
			if cur == nil {
				break
			}
		}
		for _, visited := range trail {
			state[visited] = 2
		}
	}

	return &Tree{
		roots: roots,
		nodes: nodes,
	}, nil
}

// Roots returns all root nodes in the tree.
func (t *Tree) Roots() []*Node {
	if t == nil {
		return nil
	}
	return t.roots
}

// Node returns the tree node for v, if present.
func (t *Tree) Node(v any) (*Node, bool) {
	if t == nil || !isComparable(v) {
		return nil, false
	}
	n, ok := t.nodes[v]
	return n, ok
}

// Children returns the direct children of v, or nil if v is not in the tree.
func (t *Tree) Children(v any) []*Node {
	n, ok := t.Node(v)
	if !ok {
		return nil
	}
	return n.Children
}

// Leaves returns all leaf node values in the subtree rooted at v in stable order.
// If v itself is a leaf, it returns [v]. If v is not in the tree, it returns nil.
func (t *Tree) Leaves(v any) []any {
	n, ok := t.Node(v)
	if !ok {
		return nil
	}
	var leaves []any
	var walk func(*Node)
	walk = func(cur *Node) {
		if len(cur.Children) == 0 {
			leaves = append(leaves, cur.Value)
			return
		}
		for _, child := range cur.Children {
			walk(child)
		}
	}
	walk(n)
	return leaves
}
