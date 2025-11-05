# Binary Search Trees with Right-Root-Left Traversal

## Mô tả (Description)
Chương trình Go này tạo ra 4 Binary Search Trees (BSTs) và thực hiện việc sắp xếp theo thứ tự giảm dần bằng cách sử dụng phương pháp duyệt Right-Root-Left.

This Go program creates 4 Binary Search Trees (BSTs) and performs descending order sorting using Right-Root-Left traversal.

## Tính năng chính (Main Features)

### 1. Cấu trúc Binary Search Tree
- **TreeNode**: Đại diện cho một node trong cây với giá trị và con trái/phải
- **BinarySearchTree**: Đại diện cho toàn bộ cây BST với root và tên

### 2. Chức năng chính
- **Insert**: Thêm giá trị mới vào BST
- **Right-Root-Left Traversal**: Duyệt cây theo thứ tự Phải-Gốc-Trái để có kết quả giảm dần
- **PrintTree**: In cấu trúc cây dưới dạng hình cây
- **GetHeight**: Tính chiều cao của cây
- **GetNodeCount**: Đếm số lượng nodes trong cây

### 3. So sánh 4 cây (4 Trees Comparison)
Chương trình tạo 4 BSTs với các bộ dữ liệu khác nhau:
1. **Tree 1**: Số tuần tự (Sequential numbers): [5, 3, 7, 2, 4, 6, 8, 1, 9]
2. **Tree 2**: Số ngẫu nhiên (Random numbers): [15, 10, 20, 8, 12, 25, 6, 11, 22, 27]
3. **Tree 3**: Số giảm dần (Descending numbers): [50, 40, 30, 20, 10, 45, 35, 25, 15, 5]
4. **Tree 4**: Mẫu hỗn hợp (Mixed pattern): [100, 150, 75, 125, 175, 50, 90, 110, 140, 160, 200]

## Right-Root-Left Traversal

### Nguyên lý hoạt động:
1. **Duyệt cây con bên phải** (Right subtree)
2. **Thăm node gốc** (Root node)
3. **Duyệt cây con bên trái** (Left subtree)

### Tại sao cho kết quả giảm dần?
Trong Binary Search Tree:
- Cây con trái chứa các giá trị nhỏ hơn node gốc
- Cây con phải chứa các giá trị lớn hơn node gốc
- Khi duyệt Phải-Gốc-Trái, ta sẽ thăm các giá trị từ lớn đến nhỏ

## Cách chạy chương trình

### Yêu cầu:
- Go 1.21 hoặc cao hơn
- GoLand IDE (khuyến nghị)

### Lệnh chạy:
```bash
cd c:\VTC\k24wd01-go-main\ex4
go run main.go
```

### Hoặc build và chạy:
```bash
go build -o binary-trees.exe
./binary-trees.exe
```

## Kết quả mẫu (Sample Output)

```
Binary Search Trees with Right-Root-Left Traversal (Descending Order)
=====================================================================

=== Tree 1 ===
└── 5
    ├── 3
    │   ├── 2
    │   │   └── 1
    │   └── 4
    └── 7
        ├── 6
        └── 8
            └── 9

============================================================
                 TREE COMPARISON
============================================================
Tree 1         : [9 8 7 6 5 4 3 2 1]
Tree 2         : [27 25 22 20 15 12 11 10 8 6]
Tree 3         : [50 45 40 35 30 25 20 15 10 5]
Tree 4         : [200 175 160 150 140 125 110 100 90 75 50]

------------------------------------------------------------
                 STATISTICS
------------------------------------------------------------
Tree Name       Height   Nodes    Sorted Result
------------------------------------------------------------
Tree 1          4        9        [9 8 7 6 5 4 3 2 1]
Tree 2          4        10       [27 25 22 20 15 12 11 10 8 6]
Tree 3          6        10       [50 45 40 35 30 25 20 15 10 5]
Tree 4          4        11       [200 175 160 150 140 125 110 100 90 75 50]

------------------------------------------------------------
Tallest Tree: Tree 3 (Height: 6)
Largest Tree: Tree 4 (Nodes: 11)
------------------------------------------------------------
```

## Cấu trúc thư mục (Directory Structure)
```
ex4/
├── main.go        # File chính chứa code BST
├── go.mod         # Go module file
└── README.md      # File documentation này
```

## Thuật toán phức tạp (Algorithm Complexity)

### Thao tác Insert:
- **Best case**: O(log n) - cây cân bằng
- **Worst case**: O(n) - cây thoái hóa thành danh sách liên kết

### Thao tác Traversal:
- **Time complexity**: O(n) - phải thăm tất cả các nodes
- **Space complexity**: O(h) - h là chiều cao cây (do đệ quy)

## Ưu điểm của Right-Root-Left Traversal:
1. **Đơn giản**: Chỉ cần thay đổi thứ tự duyệt từ Left-Root-Right thành Right-Root-Left
2. **Hiệu quả**: O(n) time complexity
3. **Trực quan**: Kết quả sắp xếp giảm dần trực tiếp từ BST mà không cần sắp xếp bổ sung
4. **Tận dụng tính chất BST**: Sử dụng tính chất có thứ tự của BST để có kết quả mong muốn