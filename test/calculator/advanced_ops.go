package calculator

import "math"

// Power 计算a的b次方
func Power(a, b float64) float64 {
	return math.Pow(a, b)
}

// SquareRoot 计算数字的平方根
func SquareRoot(a float64) float64 {
	return math.Sqrt(a)
}
