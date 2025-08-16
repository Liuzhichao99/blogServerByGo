package knowlege

import "fmt"

// F6: map 的创建与增删改查示例，逐行注释
func F6() {
	// 创建并初始化 map（键为 string，值为 int）
	ages := map[string]int{
		"Alice": 25,
		"Bob":   30,
	}
	fmt.Println("初始 map:", ages) // 读

	// Create: 新增键值对
	ages["Charlie"] = 35 // 写（新增）
	fmt.Println("新增 Charlie:", ages)

	// Read: 访问某个键，带存在性检测
	if v, ok := ages["Alice"]; ok {
		fmt.Println("Alice 的年龄:", v) // 存在则打印
	} else {
		fmt.Println("Alice 不存在")
	}

	// Update: 修改键值
	ages["Bob"] = 31
	fmt.Println("修改 Bob 年龄:", ages)

	// Delete: 删除键
	delete(ages, "Alice")
	fmt.Println("删除 Alice 后:", ages)

	// 遍历 map（读取所有条目）
	for name, age := range ages {
		fmt.Printf("%s: %d\n", name, age)
	}
}
