package res

import (
	"slices"

	"github.com/yohamta/donburi"
)

type (
	NodeID uint32

	Node struct {
		Parent   NodeID
		Children []NodeID

		Entity donburi.Entity
	}

	NodeTree struct {
		Root          NodeID
		Nodes         []Node
		NodeEntityMap map[donburi.Entity]NodeID
	}
)

const (
	InvalidNode NodeID = ^NodeID(0)
)

func NewNodeTree(root donburi.Entity) *NodeTree {
	tree := &NodeTree{
		Nodes:         make([]Node, 0),
		NodeEntityMap: map[donburi.Entity]NodeID{},
	}

	tree.Root = tree.Add(root, InvalidNode)
	return tree
}

func (t *NodeTree) Add(entity donburi.Entity, parent NodeID) NodeID {
	nid := NodeID(len(t.Nodes))

	t.Nodes = append(t.Nodes, Node{
		Parent:   parent,
		Children: nil,
		Entity:   entity,
	})

	t.NodeEntityMap[entity] = nid

	if parent != InvalidNode {
		t.Nodes[parent].Children = append(t.Nodes[parent].Children, nid)
	}

	return nid
}

func (t *NodeTree) FindNodeByEntity(entity donburi.Entity) (NodeID, bool) {
	nid, ok := t.NodeEntityMap[entity]
	return nid, ok
}

func (t *NodeTree) FindNodeByNodeID(nid NodeID) *Node {
	if nid >= NodeID(len(t.Nodes)) {
		return nil
	}

	return &t.Nodes[nid]
}

func (t *NodeTree) SetParent(nid, newParent NodeID) {
	if t.IsAncestor(nid, newParent) {
		return
	}

	node := &t.Nodes[nid]

	if node.Parent != InvalidNode {
		parent := &t.Nodes[node.Parent]
		parent.RemoveChild(nid)
	}

	node.Parent = newParent

	if newParent == InvalidNode {
		return
	}

	t.Nodes[newParent].Children = append(
		t.Nodes[newParent].Children,
		nid,
	)
}

func (t *NodeTree) Remove(nid NodeID) {
	node := &t.Nodes[nid]

	if node.Parent != InvalidNode {
		parent := &t.Nodes[node.Parent]
		parent.RemoveChild(nid)
	}

	delete(t.NodeEntityMap, node.Entity)

	last := NodeID(len(t.Nodes) - 1)
	if nid == last {
		t.Nodes = t.Nodes[:last]
		return
	}

	// swap
	moved := t.Nodes[last]
	t.Nodes[nid] = moved
	t.NodeEntityMap[moved.Entity] = nid

	if moved.Parent != InvalidNode {
		parent := &t.Nodes[moved.Parent]
		parent.SwapChild(last, nid)
	}

	t.Nodes = t.Nodes[:last]
}

func (t *NodeTree) IsAncestor(ancestor, nid NodeID) bool {
	if ancestor == InvalidNode || nid == InvalidNode {
		return false
	}

	cur := t.Nodes[nid].Parent
	for cur != InvalidNode {
		if cur == ancestor {
			return true
		}
		cur = t.Nodes[cur].Parent
	}
	return false
}

func (n *Node) RemoveChild(nid NodeID) {
	children := n.Children
	index := slices.Index(children, nid)
	if index < 0 {
		return
	}

	children[index] = children[len(children)-1]
	children = children[:len(children)-1]

	n.Children = children
}

func (n *Node) SwapChild(tar, swap NodeID) {
	children := n.Children
	index := slices.Index(children, tar)
	if index < 0 {
		return
	}

	children[index] = swap
	n.Children = children
}
