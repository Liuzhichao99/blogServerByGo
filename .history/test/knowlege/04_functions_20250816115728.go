package knowlege

import "fmt"

// add: 简单函数，返回两个整数之和
func add(a, b int) int {
	return a + b
}

// 多返回值函数
// 这表示 a 和 b 都是 int 类型的。如果参数类型相同，可以合并写。后面(int, int)表示返回值是两个，都是Int类型
func divideAndRemainder(a, b int) (int, int) {
	return a / b, a % b
}

//(a int, b float64) 分别设置入参的类型

// 可变参数函数
func sum(numbers ...int) int {
	total := 0
	//_表示不要这个索引的返回值，一般用i，这里不接收， range用来遍历集合
	for _, num := range numbers {
		total += num
	}
	return total
}

// 使用命名返回值的函数
func divideAndRemainderName(a, b int) (quotient int, remainder int) {
	if b == 0 {
		fmt.Println("除数不能为零")
		return // quotient 和 remainder 默认都是 0
	}
	quotient = a / b
	remainder = a % b
	return // 隐式返回 quotient 和 remainder
}

// 函数作为参数和返回值
func applyOperation(operation func(int, int) int, a, b int) int {
	return operation(a, b)
}

// F4: 调用上述函数并打印结果（逐行注释在代码处）
func F4() {
	// 调用简单函数
	res := add(5, 3) // 5 + 3
	fmt.Printf("5 + 3 = %d\n", res)

	// 多返回值
	q, r := divideAndRemainder(10, 3)
	fmt.Printf("10 / 3 = %d, 余数 = %d\n", q, r)

	// 可变参数
	tot := sum(1, 2, 3, 4)
	fmt.Printf("1+2+3+4 = %d\n", tot)

	// 函数作为参数
	prod := applyOperation(func(a, b int) int { return a * b }, 4, 5)
	fmt.Printf("4 * 5 = %d\n", prod)
}
	fmt.Printf("5 + 3 = %d\n", result)

	// 多返回值函数
	quotient, remainder := divideAndRemainder(10, 3)
	fmt.Printf("10 / 3 = %d, 余数 = %d\n", quotient, remainder)

	quotient2, remainder2 := divideAndRemainderName(10, 3)
	fmt.Printf("10 / 3 = %d, 余数 = %d\n", quotient2, remainder2)

	// 可变参数函数
	total := sum(1, 2, 3, 4, 5)
	fmt.Printf("1 到 5 的和: %d\n", total)

	// 函数作为参数
	multiplyResult := applyOperation(func(a, b int) int {
		return a * b
	}, 4, 5)
	fmt.Printf("4 * 5 = %d\n", multiplyResult)
}
