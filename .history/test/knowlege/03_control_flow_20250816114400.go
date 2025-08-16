package knowlege

import "fmt"

// F3: 展示 if/switch/for 三种常见控制流结构，带注释。
func F3() {
	// if-else 示例
	x := 10 // 变量赋值
	if x > 5 { // 条件判断
		fmt.Println("x 大于 5")
	} else if x < 5 {
		fmt.Println("x 小于 5")
	} else {
		fmt.Println("x 等于 5")
	}

	// switch 示例，包含 fallthrough 用法说明
	switch x {
	case 10:
		fmt.Println("x 是 10")
		// fallthrough 会继续执行下一个 case（谨慎使用）
		fallthrough
	case 5:
		fmt.Println("case 5 被执行（来自 fallthrough.继续 执行下一个case）")
	default:
		fmt.Println("x 是其他值")
	}

	// for 循环
	// 传统循环
	for i := 0; i < 5; i++ {
		fmt.Printf("传统循环: %d\n", i)
	}

	// for 作为 while 风格
	j := 0
	for j < 2 {
		fmt.Printf("while 风格 for: %d\n", j)
		j++
	}

	// 无限循环与 break
	k := 0
	for {
		if k >= 2 {
			break // 退出循环
		}
		fmt.Printf("无限循环计数: %d\n", k)
		k++
	}
}
