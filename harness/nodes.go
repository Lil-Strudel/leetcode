package harness

import "encoding/json"

type ListNode struct {
	Val  int
	Next *ListNode
}

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func buildList(raw []byte) (*ListNode, error) {
	var values []int
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil, err
	}
	var head *ListNode
	for i := len(values) - 1; i >= 0; i-- {
		head = &ListNode{Val: values[i], Next: head}
	}
	return head, nil
}

func listValues(head *ListNode) []any {
	values := []any{}
	seen := map[*ListNode]bool{}
	for node := head; node != nil; node = node.Next {
		if seen[node] {
			panic("the returned list has a cycle")
		}
		seen[node] = true
		values = append(values, node.Val)
	}
	return values
}

func buildTree(raw []byte) (*TreeNode, error) {
	var values []*int
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil, err
	}
	if len(values) == 0 || values[0] == nil {
		return nil, nil
	}
	root := &TreeNode{Val: *values[0]}
	parents := []*TreeNode{root}
	for i := 1; i < len(values); i++ {
		if values[i] == nil {
			continue
		}
		node := &TreeNode{Val: *values[i]}
		parent := parents[(i-1)/2]
		if i%2 == 1 {
			parent.Left = node
		} else {
			parent.Right = node
		}
		parents = append(parents, node)
	}
	return root, nil
}

func treeValues(root *TreeNode) []any {
	values := []any{}
	seen := map[*TreeNode]bool{}
	level := []*TreeNode{root}
	for len(level) > 0 {
		node := level[0]
		level = level[1:]
		if node == nil {
			values = append(values, nil)
			continue
		}
		if seen[node] {
			panic("the returned tree has a cycle")
		}
		seen[node] = true
		values = append(values, node.Val)
		level = append(level, node.Left, node.Right)
	}
	for len(values) > 0 && values[len(values)-1] == nil {
		values = values[:len(values)-1]
	}
	return values
}
