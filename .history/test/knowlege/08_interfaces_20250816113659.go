package knowlege

import (
	"fmt"
	"math"
)

// Shape 接口示例，展示多态
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Circle 结构体实现 Shape
type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}
func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

// Rectangle 结构体实现 Shape
type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}
func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// printShapeInfo: 接受接口并打印通用信息（多态）
func printShapeInfo(s Shape) {
	fmt.Printf("面积: %.2f, 周长: %.2f\n", s.Area(), s.Perimeter())
}

// ----------------- 接口用于 CRUD 的示例 -----------------

// UserRepo 定义用户仓库的接口（增删改查方法）
type UserRepo interface {
	Create(u User) error
	Read(id int) (User, error)
	Update(u User) error
	Delete(id int) error
}

// InMemoryUserRepo: 基于 map 的内存实现
type InMemoryUserRepo struct {
	store map[int]User // map[id]User
}

// NewInMemoryUserRepo: 构造函数，初始化 map
func NewInMemoryUserRepo() *InMemoryUserRepo {
	return &InMemoryUserRepo{store: make(map[int]User)}
}

func (r *InMemoryUserRepo) Create(u User) error {
	// 如果存在相同 ID，认为冲突（可根据需要改为自动分配 ID）
	if _, ok := r.store[u.ID]; ok {
		return fmt.Errorf("用户已存在 ID=%d", u.ID)
	}
	r.store[u.ID] = u
	return nil
}

func (r *InMemoryUserRepo) Read(id int) (User, error) {
	if u, ok := r.store[id]; ok {
		return u, nil
	}
	return User{}, fmt.Errorf("未找到用户 ID=%d", id)
}

func (r *InMemoryUserRepo) Update(u User) error {
	if _, ok := r.store[u.ID]; !ok {
		return fmt.Errorf("更新失败，未找到 ID=%d", u.ID)
	}
	r.store[u.ID] = u
	return nil
}

func (r *InMemoryUserRepo) Delete(id int) error {
	if _, ok := r.store[id]; !ok {
		return fmt.Errorf("删除失败，未找到 ID=%d", id)
	}
	delete(r.store, id)
	return nil
}

// F8: 演示接口多态和 UserRepo 的使用（逐行注释）
func F8() {
	// 多态示例：不同具体类型都实现 Shape 接口
	c := Circle{Radius: 3}
	r := Rectangle{Width: 4, Height: 5}
	printShapeInfo(c)
	printShapeInfo(r)

	// 使用 UserRepo 接口与内存实现做 CRUD
	repo := NewInMemoryUserRepo()
	_ = repo.Create(User{ID: 1, Name: "Alice", Age: 25})
	u, err := repo.Read(1)
	fmt.Println("读取用户:", u, "错误:", err)
	_ = repo.Update(User{ID: 1, Name: "Alice Updated", Age: 26})
	_ = repo.Delete(1)
	_, err = repo.Read(1)
	fmt.Println("删除后再读，错误应不为空:", err)
}
