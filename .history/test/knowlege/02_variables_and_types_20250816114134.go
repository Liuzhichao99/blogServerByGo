package knowlege

import (
	"fmt"
)
// import "fmt"

// F2: 变量声明与基本类型示例，带逐行注释。
func F2() {
	// 显式声明并初始化整型变量
	var intVar int = 42 // 整数，默认 int
	// 声明并初始化不同大小整数
	var int8Var int8 = 127
	var int64Var int64 = 9223372036854775807 // 注意：超出范围会编译错误

	// 浮点数类型示例
	var float32Var float32 = 3.14
	var float64Var float64 = 3.14159265359

	// 布尔类型
	var boolVar bool = true

	// 字符串类型
	var stringVar string = "Golang Learning"

	// 短变量声明（类型由编译器推断）
	shortIntVar := 100 // := 仅能在函数体内使用

	// 打印所有变量，说明它们的值
	fmt.Printf("整数变量: %d, %d, %d\n", intVar, int8Var, int64Var)
	fmt.Printf("浮点数变量: %f, %f\n", float32Var, float64Var)
	fmt.Printf("布尔变量: %t\n", boolVar)
	fmt.Printf("字符串变量: %s\n", stringVar)
	fmt.Printf("短变量类型推断: %d\n", shortIntVar)
}
	//作用域限制：:= 只能在函数内部使用；在包级（全局）不能这么写。
	//
	//首次出现：:= 要求左侧至少有一个是新变量；否则会报错（例如与已有变量混用时要注意）。

	// 打印变量
	fmt.Printf("整数变量: %d, %d, %d\n", intVar, int8Var, int64Var)
	fmt.Printf("浮点数变量: %f, %f\n", float32Var, float64Var)
	fmt.Printf("布尔变量: %t\n", boolVar)
	fmt.Printf("字符串变量: %s\n", stringVar)
	fmt.Printf("类型推断变量: %d\n", shortIntVar)
}
