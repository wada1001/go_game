package lib

import "slices"

type (
	Node struct {
		Children []InstanceID
	}

	NodeTree map[InstanceID]*Node
)

func NewNodes(root InstanceID) NodeTree {
	return map[InstanceID]*Node{
		root: {
			Children: []InstanceID{},
		},
	}
}

func (n NodeTree) AddChild(parentID, childID InstanceID) {
	parent, ok := n[parentID]
	if !ok {
		return
	}

	parent.Children = append(parent.Children, childID)
}

func (n NodeTree) RemoveChild(parentID, childID InstanceID) {
	parent, ok := n[parentID]
	if !ok {
		return
	}

	index := slices.Index(parent.Children, childID)
	if index < 0 {
		return
	}

	parent.Children = slices.Delete(parent.Children, index, index+1)
}

// func Render[T comparable](nodes map[T]*Node[T], data map[T]*NodeData, nodeID T) {
// 	node := nodes[nodeID]
// 	d := data[nodeID]
// 	if !d.Visible {
// 		return
// 	}
// 	// 描画処理
// 	for _, childID := range node.Children {
// 		Render(nodes, data, childID)
// 	}
// }

// func HandleClick[T comparable](nodes map[T]*Node[T], data map[T]*NodeData, nodeID T, pos Vector2) bool {
// 	node := nodes[nodeID]
// 	d := data[nodeID]
// 	if !d.Visible || !d.Enabled {
// 		return false
// 	}

// 	// グローバル位置計算はNodeData.Transformに追加する
// 	if posInNode(d.Transform, pos) {
// 		if d.OnClick != nil {
// 			d.OnClick(nodeID)
// 		}
// 		return true
// 	}

// 	for _, childID := range node.Children {
// 		if HandleClick(nodes, data, childID, pos) {
// 			return true
// 		}
// 	}
// 	return false
// }
