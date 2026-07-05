package main

import (
	"container/list"
	"fmt"
	"sort"
)

// ========================================
// 1. 基础数据结构：图的邻接表表示
// ========================================

// Graph 用邻接表表示有向图
type Graph struct {
	V   int
	Adj [][]int
}

// NewGraph 创建一个有 V 个顶点的图
func NewGraph(V int) *Graph {
	adj := make([][]int, V)
	for i := range adj {
		adj[i] = []int{}
	}
	return &Graph{V: V, Adj: adj}
}

// AddEdge 添加一条有向边 u -> v
func (g *Graph) AddEdge(u, v int) {
	g.Adj[u] = append(g.Adj[u], v)
}

// AddUndirectedEdge 添加一条无向边
func (g *Graph) AddUndirectedEdge(u, v int) {
	g.Adj[u] = append(g.Adj[u], v)
	g.Adj[v] = append(g.Adj[v], u)
}

// ========================================
// 2. 递归 DFS：遍历与标记
// ========================================

// DFSRecursive 递归深度优先遍历
func (g *Graph) DFSRecursive(start int) []int {
	visited := make([]bool, g.V)
	order := []int{}
	g.dfsHelper(start, visited, &order)
	return order
}

func (g *Graph) dfsHelper(v int, visited []bool, order *[]int) {
	visited[v] = true
	*order = append(*order, v)
	for _, neighbor := range g.Adj[v] {
		if !visited[neighbor] {
			g.dfsHelper(neighbor, visited, order)
		}
	}
}

// ========================================
// 3. 迭代 DFS：显式栈实现
// ========================================

// DFSIterative 使用显式栈的迭代 DFS
func (g *Graph) DFSIterative(start int) []int {
	visited := make([]bool, g.V)
	order := []int{}
	stack := []int{start}

	for len(stack) > 0 {
		v := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if visited[v] {
			continue
		}
		visited[v] = true
		order = append(order, v)

		// 逆序压入邻接顶点，保证与递归版顺序一致
		for i := len(g.Adj[v]) - 1; i >= 0; i-- {
			neighbor := g.Adj[v][i]
			if !visited[neighbor] {
				stack = append(stack, neighbor)
			}
		}
	}
	return order
}

// ========================================
// 4. DFS 路径查找：从起点到终点的所有路径
// ========================================

// AllPaths 返回从 start 到 end 的所有简单路径
func (g *Graph) AllPaths(start, end int) [][]int {
	visited := make([]bool, g.V)
	path := []int{}
	result := [][]int{}
	g.dfsPaths(start, end, visited, path, &result)
	return result
}

func (g *Graph) dfsPaths(v, target int, visited []bool, path []int, result *[][]int) {
	visited[v] = true
	path = append(path, v)

	if v == target {
		tmp := make([]int, len(path))
		copy(tmp, path)
		*result = append(*result, tmp)
	} else {
		for _, neighbor := range g.Adj[v] {
			if !visited[neighbor] {
				g.dfsPaths(neighbor, target, visited, path, result)
			}
		}
	}

	visited[v] = false
}

// ========================================
// 5. DFS 检测有向图中的环
// ========================================

// HasCycle 使用三色标记法检测图中是否存在环
// 0=未访问, 1=访问中(在当前递归栈), 2=已完成
func (g *Graph) HasCycle() bool {
	color := make([]int, g.V)
	for v := 0; v < g.V; v++ {
		if color[v] == 0 {
			if g.dfsCycle(v, color) {
				return true
			}
		}
	}
	return false
}

func (g *Graph) dfsCycle(v int, color []int) bool {
	color[v] = 1
	for _, neighbor := range g.Adj[v] {
		if color[neighbor] == 1 {
			return true
		}
		if color[neighbor] == 0 {
			if g.dfsCycle(neighbor, color) {
				return true
			}
		}
	}
	color[v] = 2
	return false
}

// FindCycle 返回一个具体环上的顶点序列
func (g *Graph) FindCycle() []int {
	color := make([]int, g.V)
	parent := make([]int, g.V)
	for v := 0; v < g.V; v++ {
		if color[v] == 0 {
			cycle := g.dfsFindCycle(v, -1, color, parent)
			if cycle != nil {
				return cycle
			}
		}
	}
	return nil
}

func (g *Graph) dfsFindCycle(v, p int, color, parent []int) []int {
	color[v] = 1
	parent[v] = p
	for _, neighbor := range g.Adj[v] {
		if color[neighbor] == 1 {
			cycle := []int{neighbor}
			for cur := v; cur != neighbor; cur = parent[cur] {
				cycle = append(cycle, cur)
			}
			cycle = append(cycle, neighbor)
			for i, j := 0, len(cycle)-1; i < j; i, j = i+1, i-1 {
				cycle[i], cycle[j] = cycle[j], cycle[i]
			}
			return cycle
		}
		if color[neighbor] == 0 {
			result := g.dfsFindCycle(neighbor, v, color, parent)
			if result != nil {
				return result
			}
		}
	}
	color[v] = 2
	return nil
}

// ========================================
// 6. 拓扑排序 (DFS 后序)
// ========================================

// TopologicalSort 返回拓扑排序结果，如果有环则返回 nil
func (g *Graph) TopologicalSort() []int {
	if g.HasCycle() {
		return nil
	}
	visited := make([]bool, g.V)
	order := []int{}
	for v := 0; v < g.V; v++ {
		if !visited[v] {
			g.dfsTopo(v, visited, &order)
		}
	}
	for i, j := 0, len(order)-1; i < j; i, j = i+1, i-1 {
		order[i], order[j] = order[j], order[i]
	}
	return order
}

func (g *Graph) dfsTopo(v int, visited []bool, order *[]int) {
	visited[v] = true
	for _, neighbor := range g.Adj[v] {
		if !visited[neighbor] {
			g.dfsTopo(neighbor, visited, order)
		}
	}
	*order = append(*order, v)
}

// ========================================
// 7. 无向图连通分量
// ========================================

// ConnectedComponents 返回所有连通分量
func (g *Graph) ConnectedComponents() [][]int {
	visited := make([]bool, g.V)
	components := [][]int{}
	for v := 0; v < g.V; v++ {
		if !visited[v] {
			comp := []int{}
			g.dfsComponent(v, visited, &comp)
			components = append(components, comp)
		}
	}
	return components
}

func (g *Graph) dfsComponent(v int, visited []bool, comp *[]int) {
	visited[v] = true
	*comp = append(*comp, v)
	for _, neighbor := range g.Adj[v] {
		if !visited[neighbor] {
			g.dfsComponent(neighbor, visited, comp)
		}
	}
}

// ========================================
// 8. 矩阵/网格 DFS (洪水填充 Flood Fill)
// ========================================

var dirs = [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

// Grid 表示二维网格
type Grid struct {
	Data [][]int
	Rows int
	Cols int
}

// NewGrid 创建网格
func NewGrid(data [][]int) *Grid {
	if len(data) == 0 {
		return &Grid{Data: data, Rows: 0, Cols: 0}
	}
	return &Grid{Data: data, Rows: len(data), Cols: len(data[0])}
}

// DFSFloodFill 递归洪水填充
func (g *Grid) DFSFloodFill(r, c, target, replace int) {
	if r < 0 || r >= g.Rows || c < 0 || c >= g.Cols {
		return
	}
	if g.Data[r][c] != target || g.Data[r][c] == replace {
		return
	}
	g.Data[r][c] = replace
	for _, d := range dirs {
		g.DFSFloodFill(r+d[0], c+d[1], target, replace)
	}
}

// DFSFloodFillIterative 迭代洪水填充
func (g *Grid) DFSFloodFillIterative(r, c, target, replace int) {
	if r < 0 || r >= g.Rows || c < 0 || c >= g.Cols {
		return
	}
	if g.Data[r][c] != target {
		return
	}
	stack := [][2]int{{r, c}}
	for len(stack) > 0 {
		top := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		cr, cc := top[0], top[1]
		if cr < 0 || cr >= g.Rows || cc < 0 || cc >= g.Cols {
			continue
		}
		if g.Data[cr][cc] != target || g.Data[cr][cc] == replace {
			continue
		}
		g.Data[cr][cc] = replace
		for _, d := range dirs {
			stack = append(stack, [2]int{cr + d[0], cc + d[1]})
		}
	}
}

// CountIslands 计算网格中岛屿数量
func CountIslands(grid [][]int) int {
	g := NewGrid(grid)
	count := 0
	for i := 0; i < g.Rows; i++ {
		for j := 0; j < g.Cols; j++ {
			if g.Data[i][j] == 1 {
				count++
				g.DFSFloodFill(i, j, 1, 0)
			}
		}
	}
	return count
}

// ========================================
// 9. 二叉树 DFS（前序、中序、后序）
// ========================================

// TreeNode 二叉树节点
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// PreOrder 前序遍历：根 -> 左 -> 右
func PreOrder(root *TreeNode) []int {
	result := []int{}
	var dfs func(*TreeNode)
	dfs = func(node *TreeNode) {
		if node == nil {
			return
		}
		result = append(result, node.Val)
		dfs(node.Left)
		dfs(node.Right)
	}
	dfs(root)
	return result
}

// InOrder 中序遍历：左 -> 根 -> 右
func InOrder(root *TreeNode) []int {
	result := []int{}
	var dfs func(*TreeNode)
	dfs = func(node *TreeNode) {
		if node == nil {
			return
		}
		dfs(node.Left)
		result = append(result, node.Val)
		dfs(node.Right)
	}
	dfs(root)
	return result
}

// PostOrder 后序遍历：左 -> 右 -> 根
func PostOrder(root *TreeNode) []int {
	result := []int{}
	var dfs func(*TreeNode)
	dfs = func(node *TreeNode) {
		if node == nil {
			return
		}
		dfs(node.Left)
		dfs(node.Right)
		result = append(result, node.Val)
	}
	dfs(root)
	return result
}

// TreeHeight 计算树的高度（DFS应用）
func TreeHeight(root *TreeNode) int {
	if root == nil {
		return 0
	}
	leftH := TreeHeight(root.Left)
	rightH := TreeHeight(root.Right)
	if leftH > rightH {
		return leftH + 1
	}
	return rightH + 1
}

// ========================================
// 10. DFS 应用：单词搜索（回溯）
// ========================================

// WordSearch 在字母网格中搜索单词
func WordSearch(board [][]byte, word string) bool {
	rows := len(board)
	if rows == 0 {
		return false
	}
	cols := len(board[0])

	var dfs func(r, c, idx int) bool
	dfs = func(r, c, idx int) bool {
		if idx == len(word) {
			return true
		}
		if r < 0 || r >= rows || c < 0 || c >= cols {
			return false
		}
		if board[r][c] != word[idx] {
			return false
		}
		// 标记已访问
		tmp := board[r][c]
		board[r][c] = '#'
		found := dfs(r+1, c, idx+1) ||
			dfs(r-1, c, idx+1) ||
			dfs(r, c+1, idx+1) ||
			dfs(r, c-1, idx+1)
		board[r][c] = tmp
		return found
	}

	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			if dfs(i, j, 0) {
				return true
			}
		}
	}
	return false
}

// ========================================
// 11. DFS 应用：排列生成
// ========================================

// Permutations 生成数组的所有排列
func Permutations(nums []int) [][]int {
	result := [][]int{}
	used := make([]bool, len(nums))
	perm := make([]int, 0, len(nums))

	var dfs func()
	dfs = func() {
		if len(perm) == len(nums) {
			tmp := make([]int, len(perm))
			copy(tmp, perm)
			result = append(result, tmp)
			return
		}
		for i := 0; i < len(nums); i++ {
			if used[i] {
				continue
			}
			used[i] = true
			perm = append(perm, nums[i])
			dfs()
			perm = perm[:len(perm)-1]
			used[i] = false
		}
	}
	dfs()
	return result
}

// ========================================
// 12. DFS 应用：子集生成
// ========================================

// Subsets 生成数组的所有子集
func Subsets(nums []int) [][]int {
	result := [][]int{}
	subset := []int{}

	var dfs func(idx int)
	dfs = func(idx int) {
		if idx == len(nums) {
			tmp := make([]int, len(subset))
			copy(tmp, subset)
			result = append(result, tmp)
			return
		}
		// 不选 nums[idx]
		dfs(idx + 1)
		// 选 nums[idx]
		subset = append(subset, nums[idx])
		dfs(idx + 1)
		subset = subset[:len(subset)-1]
	}
	dfs(0)
	return result
}

// ========================================
// 13. DFS 迭代器模式（Channel）
// ========================================

// DFSChan 返回一个channel，依次产出DFS遍历的顶点
func (g *Graph) DFSChan(start int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		visited := make([]bool, g.V)
		stack := list.New()
		stack.PushBack(start)
		for stack.Len() > 0 {
			elem := stack.Back()
			stack.Remove(elem)
			v := elem.Value.(int)
			if visited[v] {
				continue
			}
			visited[v] = true
			ch <- v
			for i := len(g.Adj[v]) - 1; i >= 0; i-- {
				if !visited[g.Adj[v][i]] {
					stack.PushBack(g.Adj[v][i])
				}
			}
		}
	}()
	return ch
}

// ========================================
// 辅助函数
// ========================================

func intSliceToString(s []int) string {
	if len(s) == 0 {
		return "[]"
	}
	str := fmt.Sprint(s)
	return str
}

func cloneGrid(data [][]int) [][]int {
	result := make([][]int, len(data))
	for i := range data {
		result[i] = make([]int, len(data[i]))
		copy(result[i], data[i])
	}
	return result
}

func printGrid(grid [][]int) {
	for _, row := range grid {
		for _, v := range row {
			fmt.Printf("%d ", v)
		}
		fmt.Println()
	}
}

// ========================================
// 主函数：演示所有 DFS 变体
// ========================================

func main() {
	fmt.Println("╔══════════════════════════════════════════╗")
	fmt.Println("║   深度优先搜索 (DFS) — Go 语言示例      ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	// ---------- 1. 递归 DFS ----------
	fmt.Println("\n━━━ 1. 递归 DFS 遍历 ━━━")
	g1 := NewGraph(7)
	g1.AddEdge(0, 1)
	g1.AddEdge(0, 2)
	g1.AddEdge(1, 3)
	g1.AddEdge(1, 4)
	g1.AddEdge(2, 5)
	g1.AddEdge(2, 6)
	fmt.Printf("图结构: 0->{1,2} 1->{3,4} 2->{5,6}\n")
	fmt.Printf("递归 DFS 从 0 开始: %s\n", intSliceToString(g1.DFSRecursive(0)))

	// ---------- 2. 迭代 DFS ----------
	fmt.Println("\n━━━ 2. 迭代 DFS（显式栈）━━━")
	g2 := NewGraph(7)
	g2.AddEdge(0, 1)
	g2.AddEdge(0, 2)
	g2.AddEdge(1, 3)
	g2.AddEdge(1, 4)
	g2.AddEdge(2, 5)
	g2.AddEdge(2, 6)
	fmt.Printf("迭代 DFS 从 0 开始: %s\n", intSliceToString(g2.DFSIterative(0)))
	fmt.Println("(与递归版顺序一致，因为邻接顶点逆序入栈)")

	// ---------- 3. 所有路径 ----------
	fmt.Println("\n━━━ 3. 查找两点间的所有简单路径 ━━━")
	g3 := NewGraph(5)
	g3.AddEdge(0, 1)
	g3.AddEdge(0, 2)
	g3.AddEdge(1, 3)
	g3.AddEdge(2, 3)
	g3.AddEdge(0, 3)
	g3.AddEdge(3, 4)
	paths := g3.AllPaths(0, 4)
	fmt.Printf("图: 0->{1,2,3} 1->{3} 2->{3} 3->{4}\n")
	fmt.Printf("从 0 到 4 的所有路径 (%d 条):\n", len(paths))
	for i, p := range paths {
		fmt.Printf("  路径 %d: %s\n", i+1, intSliceToString(p))
	}

	// ---------- 4. 环检测 ----------
	fmt.Println("\n━━━ 4. 有向图环检测（三色标记法）━━━")
	g4Cycle := NewGraph(4)
	g4Cycle.AddEdge(0, 1)
	g4Cycle.AddEdge(1, 2)
	g4Cycle.AddEdge(2, 3)
	g4Cycle.AddEdge(3, 1)
	fmt.Printf("图: 0->{1} 1->{2} 2->{3} 3->{1}\n")
	fmt.Printf("有环图, HasCycle=%v\n", g4Cycle.HasCycle())
	cycle := g4Cycle.FindCycle()
	if cycle != nil {
		fmt.Printf("  检测到的环: %s\n", intSliceToString(cycle))
	}

	g4NoCycle := NewGraph(4)
	g4NoCycle.AddEdge(0, 1)
	g4NoCycle.AddEdge(0, 2)
	g4NoCycle.AddEdge(1, 3)
	g4NoCycle.AddEdge(2, 3)
	fmt.Printf("\n图: 0->{1,2} 1->{3} 2->{3}\n")
	fmt.Printf("无环图, HasCycle=%v\n", g4NoCycle.HasCycle())

	// ---------- 5. 拓扑排序 ----------
	fmt.Println("\n━━━ 5. 拓扑排序（DFS后序）━━━")
	g5 := NewGraph(6)
	g5.AddEdge(5, 2)
	g5.AddEdge(5, 0)
	g5.AddEdge(4, 0)
	g5.AddEdge(4, 1)
	g5.AddEdge(2, 3)
	g5.AddEdge(3, 1)
	topo := g5.TopologicalSort()
	fmt.Printf("课程依赖图: 5->{2,0} 4->{0,1} 2->{3} 3->{1}\n")
	fmt.Printf("拓扑排序: %s\n", intSliceToString(topo))
	fmt.Printf("(这个顺序可以保证先修课在前)\n")
	fmt.Printf("有环图拓扑排序结果: %v (nil=有环,无法拓扑排序)\n", g4Cycle.TopologicalSort())

	// ---------- 6. 连通分量 ----------
	fmt.Println("\n━━━ 6. 无向图连通分量 ━━━")
	g6 := NewGraph(7)
	g6.AddUndirectedEdge(0, 1)
	g6.AddUndirectedEdge(1, 2)
	g6.AddUndirectedEdge(3, 4)
	g6.AddUndirectedEdge(5, 6)
	comps := g6.ConnectedComponents()
	fmt.Printf("边: {0-1, 1-2} {3-4} {5-6}\n")
	fmt.Printf("连通分量 (%d 个):\n", len(comps))
	for i, comp := range comps {
		sort.Ints(comp)
		fmt.Printf("  分量 %d: %s\n", i+1, intSliceToString(comp))
	}

	// ---------- 7. 洪水填充 ----------
	fmt.Println("\n━━━ 7. 网格 DFS / 洪水填充 ━━━")
	gridData := [][]int{
		{1, 1, 0, 0, 0},
		{1, 1, 0, 1, 1},
		{0, 0, 0, 1, 1},
		{0, 1, 1, 0, 0},
		{0, 1, 1, 0, 0},
	}
	fmt.Println("原始网格:")
	printGrid(gridData)

	gridCopy := cloneGrid(gridData)
	grid := NewGrid(gridCopy)
	grid.DFSFloodFill(0, 0, 1, 9)
	fmt.Println("\n洪水填充 (0,0) 将 1 替换为 9 后:")
	printGrid(grid.Data)

	islandGrid := cloneGrid(gridData)
	fmt.Printf("\n原始网格中岛屿数量: %d\n", CountIslands(islandGrid))

	// ---------- 8. 二叉树遍历 ----------
	fmt.Println("\n━━━ 8. 二叉树 DFS 遍历 ━━━")
	root := &TreeNode{Val: 1}
	root.Left = &TreeNode{Val: 2}
	root.Right = &TreeNode{Val: 3}
	root.Left.Left = &TreeNode{Val: 4}
	root.Left.Right = &TreeNode{Val: 5}
	root.Right.Right = &TreeNode{Val: 6}
	fmt.Println("树结构:")
	fmt.Println("        1")
	fmt.Println("       / \\")
	fmt.Println("      2   3")
	fmt.Println("     / \\   \\")
	fmt.Println("    4   5   6")
	fmt.Printf("\n前序 (根-左-右): %s\n", intSliceToString(PreOrder(root)))
	fmt.Printf("中序 (左-根-右): %s\n", intSliceToString(InOrder(root)))
	fmt.Printf("后序 (左-右-根): %s\n", intSliceToString(PostOrder(root)))
	fmt.Printf("树的高度: %d\n", TreeHeight(root))

	// ---------- 9. 单词搜索 ----------
	fmt.Println("\n━━━ 9. 单词搜索（回溯 DFS）━━━")
	board := [][]byte{
		{'A', 'B', 'C', 'E'},
		{'S', 'F', 'C', 'S'},
		{'A', 'D', 'E', 'E'},
	}
	fmt.Println("字母网格:")
	for _, row := range board {
		for _, ch := range row {
			fmt.Printf("%c ", ch)
		}
		fmt.Println()
	}
	fmt.Printf("搜索 'ABCCED': %v\n", WordSearch(board, "ABCCED"))
	fmt.Printf("搜索 'SEE': %v\n", WordSearch(board, "SEE"))
	fmt.Printf("搜索 'ABCB': %v\n", WordSearch(board, "ABCB"))

	// ---------- 10. 排列生成 ----------
	fmt.Println("\n━━━ 10. 排列生成（回溯 DFS）━━━")
	nums := []int{1, 2, 3}
	perms := Permutations(nums)
	fmt.Printf("[1,2,3] 的全排列 (%d 个):\n", len(perms))
	for _, p := range perms {
		fmt.Printf("  %s\n", intSliceToString(p))
	}

	// ---------- 11. 子集生成 ----------
	fmt.Println("\n━━━ 11. 子集生成（选/不选 DFS）━━━")
	nums2 := []int{1, 2, 3}
	subsets := Subsets(nums2)
	fmt.Printf("[1,2,3] 的所有子集 (%d 个):\n", len(subsets))
	for _, s := range subsets {
		fmt.Printf("  %s\n", intSliceToString(s))
	}

	// ---------- 12. 迭代器模式 ----------
	fmt.Println("\n━━━ 12. DFS 迭代器（Channel 模式）━━━")
	g12 := NewGraph(6)
	g12.AddEdge(0, 1)
	g12.AddEdge(0, 2)
	g12.AddEdge(1, 3)
	g12.AddEdge(2, 4)
	g12.AddEdge(2, 5)
	fmt.Printf("图: 0->{1,2} 1->{3} 2->{4,5}\n")
	fmt.Print("Channel DFS 从 0 开始: ")
	for v := range g12.DFSChan(0) {
		fmt.Printf("%d ", v)
	}
	fmt.Println()

	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║             示例演示完毕                ║")
	fmt.Println("╚══════════════════════════════════════════╝")
}
