package knowlege

import (
	"errors"
	"fmt"
	"math"
)

// CustomError 自定义错误类型示例
type CustomError struct {
	Message string
	Code    int
}

func (e *CustomError) Error() string {
	return fmt.Sprintf("错误 %d: %s", e.Code, e.Message)
}

// divideWithCustomError 示例：如果除数为 0，返回自定义错误
func divideWithCustomError(a, b float64) (float64, error) {
	if b == 0 {
		return 0, &CustomError{Message: "除数不能为零", Code: 1001}
	}
	return a / b, nil
}

// dangerousOperation 将触发 panic（示例）
func dangerousOperation() {
	panic("模拟 panic：发生了严重错误")
}

// recoverFromPanic 使用 defer + recover 捕获 panic 并恢复
func recoverFromPanic() {
	defer func() {
		if r := recover(); r != nil {
			// 捕获到 panic 后可以记录日志或做清理
			fmt.Println("捕获到 panic:", r)
		}
	}()
	dangerousOperation() // 此调用会 panic，但上面的 defer 会捕获
}

// F9: 演示各种错误处理方式
func F9() {
	// 显式错误处理（优先推荐）
	res, err := divideWithCustomError(10, 2)
	if err != nil {
		fmt.Println("错误:", err)
	} else {
		fmt.Println("结果:", res)
	}

	// 处理除零
	_, err = divideWithCustomError(10, 0)
	if err != nil {
		fmt.Println("除零错误:", err)
	}

	// panic/recover 示例
	recoverFromPanic()

	// 使用标准库错误
	val := -4.0
	sqrt := math.Sqrt(val)
	// math.Sqrt 对负数会返回 NaN，这里演示自定义错误包装
	if math.IsNaN(sqrt) {
		fmt.Println("平方根为 NaN，对负数进行错误提示")
	}

	// 手动创建与返回错误
	_, err = 0, errors.New("示例普通错误")
	if err != nil {
		fmt.Println("示例普通错误:", err)
	}
}
