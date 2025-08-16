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

	// 类型推断
	shortIntVar := 100

	//shortIntVar := 100 是 Go 里的短变量声明（short variable declaration），含义如下：
	//
	//声明并初始化变量：创建名为 shortIntVar 的新变量，并赋值为 100。
	//
	//类型自动推断：右侧是整数字面量 100（无类型常量，untyped integer constant）。Go 会根据上下文推断类型。这里没有显式类型，因此编译器会把它推断为 int（而不是根据变量名“shortIntVar”推断；名字不起作用）。
	//
	//作用域限制：:= 只能在函数内部使用；在包级（全局）不能这么写。
	//
	//首次出现：:= 要求左侧至少有一个是新变量；否则会报错（例如与已有变量混用时要注意）。

	// 短变量声明（类型由编译器推断）
	// shortIntVar := 100 // := 仅能在函数体内使用

	// // 打印所有变量，说明它们的值
	// fmt.Printf("整数变量: %d, %d, %d\n", intVar, int8Var, int64Var)
	// fmt.Printf("浮点数变量: %f, %f\n", float32Var, float64Var)
	// fmt.Printf("布尔变量: %t\n", boolVar)
	// fmt.Printf("字符串变量: %s\n", stringVar)
	// fmt.Printf("短变量类型推断: %d\n", shortIntVar)

	// 打印变量
	fmt.Printf("整数变量: %d, %d, %d\n", intVar, int8Var, int64Var)
	fmt.Printf("浮点数变量: %f, %f\n", float32Var, float64Var)
	fmt.Printf("布尔变量: %t\n", boolVar)
	fmt.Printf("字符串变量: %s\n", stringVar)
	fmt.Printf("类型推断变量: %d\n", shortIntVar)
}
