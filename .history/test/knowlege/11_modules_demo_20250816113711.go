package knowlege

import "fmt"

// F11: 说明 Go modules 的基本概念与演示如何在代码中使用（不依赖外部不可用包）
// 这里仅用注释说明，避免导入仓库内不存在的包导致编译错误。
func F11() {
	// Go modules 基本点：
	// 1) 项目根目录下的 go.mod 指定 module 名称（例如 module github.com/you/project）。
	// 2) 在代码里用完整的 module 路径 import，例如：
	//    import "github.com/you/project/pkg"
	// 3) 使用 go mod tidy / go get 管理依赖。
	// 下面是一个假想的示例（注释掉，避免无法编译）：
	//
	// // 假设项目内有 calculator 包：
	// // import "yourmodule/test/calculator"
	// // sum := calculator.Add(1,2)
	// // fmt.Println("sum:", sum)
	//
	// 实际上，上面 import 路径必须与 go.mod 中的 module 前缀和包路径相匹配。
	fmt.Println("模块演示：请查看注释中的说明，示例代码已注释以防编译错误。")
}
	power := calculator.Power(2, 3)
	sqrt := calculator.SquareRoot(16)

	fmt.Printf("2的3次方 = %.0f\n", power)
	fmt.Printf("16的平方根 = %.0f\n", sqrt)
}
