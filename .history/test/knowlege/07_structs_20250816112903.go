package knowlege

import "fmt"

// 定义结构体
type Person struct {
	Name string
	Age  int
}

// 为结构体定义方法
func (p Person) Introduce() string {
	return fmt.Sprintf("我是 %s, 今年 %d 岁", p.Name, p.Age)
}

// 指针接收者方法
func (p *Person) HaveBirthday() {
	p.Age++
}

func F7() {
	// 创建结构体实例
	alice := Person{Name: "Alice", Age: 25}
	fmt.Println(alice.Introduce())

	// 使用指针接收者方法
	alice.HaveBirthday()
	fmt.Println(alice.Introduce())

	// 匿名结构体
	student := struct {
		Name  string
		Grade int
	}{
		Name:  "Bob",
		Grade: 10,
	}
	fmt.Printf("匿名结构体: %+v\n", student)
}
