package object

import (
	"image/color"

	"github.com/wada1001/go_game/internal/lib"
)

type (
	UINodeID uint
	UIKey    uint
	UIType   uint

	UI struct {
		State           UIState
		Visible, Enable bool
	}

	UIState struct {
		Key      UIKey
		Type     UIType
		Text     string
		TextSize float64
		Rect     lib.Rect
		Fill     bool
		Color    color.Color
		Order    uint
	}

	UIContainer struct {
		AI       UINodeID
		RootNode *UINode
		UIs      map[UINodeID]*UI
	}

	UINode struct {
		ID       UINodeID
		Children []*UINode
	}
)

const (
	UITypeRect UIType = iota
	UITypeText

	UINodeIDInvalid UINodeID = iota

	UIKeyTitle UIKey = iota
	UIKeyTitleStartButton
	UIKeyGame
	UIKeyGameScore
)

func NewUIContainer() *UIContainer {
	return &UIContainer{
		AI:       UINodeIDInvalid,
		RootNode: &UINode{ID: UINodeIDInvalid},
		UIs:      map[UINodeID]*UI{},
	}
}

func (c *UIContainer) Make(
	parent UINodeID,
	state UIState,
) UINodeID {
	c.AI = c.AI + 1

	u := &UI{
		State:   state,
		Visible: true,
		Enable:  true,
	}

	c.UIs[c.AI] = u

	if node := c.RootNode.Find(parent); node != nil {
		node.Children = append(node.Children, &UINode{
			ID: c.AI,
		})
	}

	return c.AI
}

func (c *UIContainer) HitTest(pos lib.Vec2) UINodeID {
	return c.RootNode.HitTest(pos, c.UIs)
}

func (c *UIContainer) FindUI(nodeID UINodeID) *UI {
	return c.UIs[nodeID]
}

func (c *UIContainer) FindUIByKey(key UIKey) *UI {
	for _, ui := range c.UIs {
		if ui.State.Key == key {
			return ui
		}
	}

	return nil
}

func (n *UINode) Find(key UINodeID) *UINode {
	if n.ID == key {
		return n
	}

	if len(n.Children) == 0 {
		return nil
	}

	for _, child := range n.Children {
		if node := child.Find(key); node != nil {
			return node
		}
	}

	return nil
}

func (n *UINode) HitTest(pos lib.Vec2, uiMap map[UINodeID]*UI) UINodeID {
	if n == nil {
		return UINodeIDInvalid
	}

	self := uiMap[n.ID]
	if self != nil && (!self.Enable || !self.Visible) {
		return UINodeIDInvalid
	}

	if len(n.Children) > 0 {
		for i := len(n.Children) - 1; i >= 0; i-- {
			child := n.Children[i]
			if key := child.HitTest(pos, uiMap); key != UINodeIDInvalid {
				return key
			}
		}
	}

	if self.IsHit(pos) {
		return n.ID
	}

	return UINodeIDInvalid
}

func (u *UI) IsHit(pos lib.Vec2) bool {
	if u == nil {
		return false
	}

	if !u.Enable || !u.Visible {
		return false
	}

	return u.State.Rect.Contains(pos)
}
