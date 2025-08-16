package knowlege

import (
	"errors"
	"fmt"
	"math"
)

// 自定义错误类型
type CustomError struct {
	Message string
	Code    int
}

// 实现 Error 接口
func (e *CustomError) Error() string {
	return fmt.Sprintf("错误 %d: %s", e.Code, e.Message)
}

// 显式错误处理方法
func divideWithCustomError(a, b float64) (float64, error) {
	if b == 0 {
		return 0, &CustomError{
			Message: "除数不能为零",
			Code:    1001,
		}
	}
	return a / b, nil
}

// 模拟需要恢复的危险操作
func dangerousOperation() {
	// 模拟一个可能导致 panic 的操作
	panic("发生了严重错误")
}

// 使用 recover 捕获 panic
func recoverFromPanic() {
	// defer 确保 recover 在 panic 发生后立即执行
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("捕获到 panic:", r)
			// 可以进行一些恢复或清理操作
		}
	}()

	// 调用可能导致 panic 的函数
	dangerousOperation()
}

func main() {
	// 方法1：显式错误处理（推荐）
	fmt.Println("=== 显式错误处理 ===")
	result, err := divideWithCustomError(10, 2)
	if err != nil {
		// 检查特定的错误类型
		if customErr, ok := err.(*CustomError); ok {
			fmt.Printf("自定义错误: %s (错误码: %d)\n", customErr.Message, customErr.Code)
		} else {
			fmt.Println("普通错误:", err)
		}
	} else {
		fmt.Println("除法结果:", result)
	}

	// 方法2：处理除零错误
	result, err = divideWithCustomError(10, 0)
	if err != nil {
		fmt.Println("除零错误:", err)
	}

	// 方法3：使用 panic 和 recover 处理严重错误
	fmt.Println("\n=== Panic 和 Recover ===")
	// 调用可能导致 panic 的函数，但使用 recover 捕获
	recoverFromPanic()

	// 演示多种错误处理方式
	fmt.Println("\n=== 多种错误处理方式 ===")

	// 错误处理示例1：平方根
	sqrt, err := math.Sqrt(-4), errors.New("负数不能开平方")
	if err != nil {
		fmt.Println("平方根错误:", err)
	} else {
		fmt.Println("平方根结果:", sqrt)
	}

	// 错误处理示例2：错误检查
	numbers := []int{1, 2, 0, 4, 5}
	for _, num := range numbers {
		if num == 0 {
			fmt.Println("警告：发现零值")
			continue
		}
		result := 10 / num
		fmt.Printf("10 除以 %d 的结果: %d\n", num, result)
	}
}
