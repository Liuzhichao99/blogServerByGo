package knowlege

import "fmt"

// F5: 演示数组、切片、切片操作与 make 的用法，行内注释说明
func F5() {
	// 数组：固定长度
	var arr [5]int // 长度固定为5
	arr[0] = 1     // 赋值
	arr[1] = 2

	// 打印数组
	fmt.Println("数组:", arr)

	// 切片：动态长度
	slice := []string{"apple", "banana", "orange"} // 字面量创建
	fmt.Println("切片:", slice)

	// 访问与长度、容量
	fmt.Println("第一个元素:", slice[0])
	fmt.Println("长度:", len(slice), "容量:", cap(slice))

	// 追加元素
	slice = append(slice, "grape")
	fmt.Println("append 后:", slice)

	// 切片切割（[start:end], 包含 start, 不包含 end）
	sub := slice[1:3] // 包含 index 1 和 2
	fmt.Println("子切片:", sub)

	// 使用 make 创建切片（长度与容量）
	nums := make([]int, 3, 5) // len=3, cap=5，初始元素为 0
	fmt.Printf("make 切片: %v len=%d cap=%d\n", nums, len(nums), cap(nums))
}
