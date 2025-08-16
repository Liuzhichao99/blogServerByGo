package knowlege

import (
	"fmt"
	"server/test/calculator" // 导入我们自定义的模块
)

func F11() {
	// 基本运算
	fmt.Println("基本运算:")
	sum := calculator.Add(10, 20)
	diff := calculator.Subtract(30, 15)
	product := calculator.Multiply(4, 5)
	quotient, remainder := calculator.Divide(17, 5)

	fmt.Printf("10 + 20 = %d\n", sum)
	fmt.Printf("30 - 15 = %d\n", diff)
	fmt.Printf("4 * 5 = %d\n", product)
	fmt.Printf("17 ÷ 5 = %d 余 %d\n", quotient, remainder)

	// 高级运算
	fmt.Println("\n高级运算:")
	power := calculator.Power(2, 3)
	sqrt := calculator.SquareRoot(16)

	fmt.Printf("2的3次方 = %.0f\n", power)
	fmt.Printf("16的平方根 = %.0f\n", sqrt)
}
