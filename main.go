package main

import (
	"fmt"
	"strings"
)

// TreeNode đại diện cho một nút trong cây tìm kiếm nhị phân
type TreeNode struct {
	Value int
	Left  *TreeNode
	Right *TreeNode
}

// BinarySearchTree đại diện cho một cây tìm kiếm nhị phân
type BinarySearchTree struct {
	Root *TreeNode
	Name string
}

// Insert thêm một giá trị mới vào BST
func (bst *BinarySearchTree) Insert(value int) {
	bst.Root = bst.insertNode(bst.Root, value)
}

// insertNode là hàm trợ giúp để chèn nút một cách đệ quy
func (bst *BinarySearchTree) insertNode(node *TreeNode, value int) *TreeNode {
	if node == nil {
		return &TreeNode{Value: value}
	}

	if value < node.Value {
		node.Left = bst.insertNode(node.Left, value)
	} else if value > node.Value {
		node.Right = bst.insertNode(node.Right, value)
	}
	// Nếu giá trị bằng node.Value, không chèn (không trùng lặp)

	return node
}

// RightRootLeft thực hiện duyệt Phải-Gốc-Trái (thứ tự giảm dần)
func (bst *BinarySearchTree) RightRootLeft() []int {
	var result []int
	bst.rightRootLeftTraversal(bst.Root, &result)
	return result
}

// rightRootLeftTraversal là hàm trợ giúp cho duyệt Phải-Gốc-Trái
func (bst *BinarySearchTree) rightRootLeftTraversal(node *TreeNode, result *[]int) {
	if node != nil {
		// Duyệt cây con phải trước
		bst.rightRootLeftTraversal(node.Right, result)
		// Duyệt nút gốc
		*result = append(*result, node.Value)
		// Duyệt cây con trái cuối cùng
		bst.rightRootLeftTraversal(node.Left, result)
	}
}

// PrintTree in cấu trúc cây
func (bst *BinarySearchTree) PrintTree() {
	fmt.Printf("\n=== %s ===\n", bst.Name)
	bst.printNode(bst.Root, "", true)
}

// printNode là hàm trợ giúp để in cấu trúc cây
func (bst *BinarySearchTree) printNode(node *TreeNode, prefix string, isLast bool) {
	if node != nil {
		fmt.Print(prefix)
		if isLast {
			fmt.Print("└── ")
			prefix += "    "
		} else {
			fmt.Print("├── ")
			prefix += "│   "
		}
		fmt.Println(node.Value)

		children := []*TreeNode{}
		if node.Left != nil {
			children = append(children, node.Left)
		}
		if node.Right != nil {
			children = append(children, node.Right)
		}

		for i, child := range children {
			bst.printNode(child, prefix, i == len(children)-1)
		}
	}
}

// GetHeight trả về chiều cao của cây
func (bst *BinarySearchTree) GetHeight() int {
	return bst.getNodeHeight(bst.Root)
}

// getNodeHeight là hàm trợ giúp để tính chiều cao nút
func (bst *BinarySearchTree) getNodeHeight(node *TreeNode) int {
	if node == nil {
		return 0
	}
	leftHeight := bst.getNodeHeight(node.Left)
	rightHeight := bst.getNodeHeight(node.Right)
	if leftHeight > rightHeight {
		return leftHeight + 1
	}
	return rightHeight + 1
}

// GetNodeCount trả về tổng số nút trong cây
func (bst *BinarySearchTree) GetNodeCount() int {
	return bst.countNodes(bst.Root)
}

// countNodes là hàm trợ giúp để đếm số nút
func (bst *BinarySearchTree) countNodes(node *TreeNode) int {
	if node == nil {
		return 0
	}
	return 1 + bst.countNodes(node.Left) + bst.countNodes(node.Right)
}

// CompareTrees so sánh nhiều BST và hiển thị thống kê của chúng
func CompareTrees(trees []*BinarySearchTree) {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("                 SO SÁNH CÂY")
	fmt.Println(strings.Repeat("=", 60))

	// Hiển thị kết quả sắp xếp của mỗi cây
	for _, tree := range trees {
		sorted := tree.RightRootLeft()
		fmt.Printf("%-15s: %v\n", tree.Name, sorted)
	}

	fmt.Println("\n" + strings.Repeat("-", 60))
	fmt.Println("                 THỐNG KÊ")
	fmt.Println(strings.Repeat("-", 60))

	// Hiển thị thống kê
	fmt.Printf("%-15s %-8s %-8s %-12s\n", "Tên Cây", "Chiều Cao", "Số Nút", "Kết Quả Sắp Xếp")
	fmt.Println(strings.Repeat("-", 60))

	for _, tree := range trees {
		sorted := tree.RightRootLeft()
		fmt.Printf("%-15s %-8d %-8d %v\n",
			tree.Name,
			tree.GetHeight(),
			tree.GetNodeCount(),
			sorted)
	}

	// Tìm cây có chiều cao lớn nhất
	maxHeight := 0
	var tallestTree *BinarySearchTree
	for _, tree := range trees {
		if height := tree.GetHeight(); height > maxHeight {
			maxHeight = height
			tallestTree = tree
		}
	}

	// Tìm cây có nhiều nút nhất
	maxNodes := 0
	var largestTree *BinarySearchTree
	for _, tree := range trees {
		if nodes := tree.GetNodeCount(); nodes > maxNodes {
			maxNodes = nodes
			largestTree = tree
		}
	}

	fmt.Println("\n" + strings.Repeat("-", 60))
	fmt.Printf("Cây Cao Nhất: %s (Chiều Cao: %d)\n", tallestTree.Name, maxHeight)
	fmt.Printf("Cây Lớn Nhất: %s (Số Nút: %d)\n", largestTree.Name, maxNodes)
	fmt.Println(strings.Repeat("-", 60))
}

func main() {
	fmt.Println("Cây Tìm Kiếm Nhị Phân với Duyệt Phải-Gốc-Trái (Thứ Tự Giảm Dần)")
	fmt.Println("==================================================================")

	// Tạo 4 Cây Tìm Kiếm Nhị Phân
	trees := []*BinarySearchTree{
		{Name: "Cây 1"},
		{Name: "Cây 2"},
		{Name: "Cây 3"},
		{Name: "Cây 4"},
	}

	// Dữ liệu 1: Số tuần tự
	fmt.Println("\n--- Chèn Số Tuần Tự ---")
	values1 := []int{5, 3, 7, 2, 4, 6, 8, 1, 9}
	for _, value := range values1 {
		trees[0].Insert(value)
	}

	// Dữ liệu 2: Số ngẫu nhiên
	fmt.Println("--- Chèn Số Ngẫu Nhiên ---")
	values2 := []int{15, 10, 20, 8, 12, 25, 6, 11, 22, 27}
	for _, value := range values2 {
		trees[1].Insert(value)
	}

	// Dữ liệu 3: Số giảm dần
	fmt.Println("--- Chèn Số Giảm Dần ---")
	values3 := []int{50, 40, 30, 20, 10, 45, 35, 25, 15, 5}
	for _, value := range values3 {
		trees[2].Insert(value)
	}

	// Dữ liệu 4: Mẫu hỗn hợp
	fmt.Println("--- Chèn Mẫu Hỗn Hợp ---")
	values4 := []int{100, 150, 75, 125, 175, 50, 90, 110, 140, 160, 200}
	for _, value := range values4 {
		trees[3].Insert(value)
	}

	// In tất cả cấu trúc cây
	for _, tree := range trees {
		tree.PrintTree()
	}

	// So sánh tất cả các cây
	CompareTrees(trees)

	// Minh họa duyệt Phải-Gốc-Trái từng bước cho Cây 1
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("        DUYỆT PHẢI-GỐC-TRÁI CHI TIẾT (Cây 1)")
	fmt.Println(strings.Repeat("=", 60))

	fmt.Println("Duyệt Phải-Gốc-Trái thăm các nút theo thứ tự:")
	fmt.Println("1. Thăm cây con PHẢI")
	fmt.Println("2. Thăm nút GỐC")
	fmt.Println("3. Thăm cây con TRÁI")
	fmt.Println("\nĐiều này cho chúng ta thứ tự GIẢM DẦN cho BST!")

	result := trees[0].RightRootLeft()
	fmt.Printf("\nKết quả: %v\n", result)

	// Xác minh nó theo thứ tự giảm dần
	isDescending := true
	for i := 1; i < len(result); i++ {
		if result[i] > result[i-1] {
			isDescending = false
			break
		}
	}

	fmt.Printf("Có theo thứ tự giảm dần: %t\n", isDescending)

	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("                    CHƯƠNG TRÌNH HOÀN THÀNH")
	fmt.Println(strings.Repeat("=", 60))
}
