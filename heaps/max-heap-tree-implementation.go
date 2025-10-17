package main

func main() {

}

// implement max heap using tree structure

type Node struct {
	leftChild  *Node
	rightChild *Node
	parent     *Node
	value      int
}

type MaxHeap struct {
	root *Node
}

func (h *MaxHeap) Insert(value int) {
	newNode := &Node{value: value}
	if h.root == nil {
		h.root = newNode
		return
	}
	h.root.insert(newNode)
}

func (h *MaxHeap) Delete() {

}

func (h *MaxHeap) Peek() int {
	return h.root.value
}

func (h *MaxHeap) Swap(node1, node2 *Node) {
	temp := node1.value
	node1.value = node2.value
	node2.value = temp
}

func (h *MaxHeap) HeapifyUp(node *Node) {
	for node.parent != nil && node.value > node.parent.value {
		h.Swap(node, node.parent)
		node = node.parent
	}
}

func (h *MaxHeap) HeapifyDown(node *Node) {
	for node.leftChild != nil || node.rightChild != nil {
		if node.leftChild != nil && node.rightChild != nil {
			if node.leftChild.value > node.rightChild.value {
				h.Swap(node, node.leftChild)
				node = node.leftChild
			} else {
				h.Swap(node, node.rightChild)
				node = node.rightChild
			}
		} else if node.leftChild != nil {
			h.Swap(node, node.leftChild)
			node = node.leftChild
		}
	}
}

func (n *Node) insert(newNode *Node) *Node {
	if n == nil {
		return newNode
	}
	if n.leftChild == nil {
		n.leftChild = newNode
		newNode.parent = n
	} else if n.rightChild == nil {
		n.rightChild = newNode
		newNode.parent = n
	} else {
		// If both children exist, try to insert in the left subtree
		n.leftChild = n.leftChild.insert(newNode)
	}
	return n
}
