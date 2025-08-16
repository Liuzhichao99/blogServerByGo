package knowlege

import "fmt"

// User: 示例结构体，表示用户实体
type User struct {
	ID   int    // 唯一 ID
	Name string // 用户名
	Age  int    // 年龄
}

// 下面演示一个非常简单的基于 slice 的内存 CRUD 实现（示例用途）

// CreateUser: 向 slice 中添加用户并返回新切片
func CreateUser(users []User, u User) []User {
	// append 会返回新的切片（或同一切片）
	return append(users, u)
}

// GetUserByID: 根据 ID 查找用户，返回索引和值，找不到返回 -1, zero-value
func GetUserByID(users []User, id int) (int, User) {
	for i, u := range users {
		if u.ID == id {
			return i, u
		}
	}
	return -1, User{}
}

// UpdateUser: 更新指定索引的用户（如果存在），返回是否成功
func UpdateUser(users []User, id int, newUser User) ([]User, bool) {
	i, _ := GetUserByID(users, id) // 查找索引
	if i == -1 {
		return users, false // 未找到
	}
	users[i] = newUser // 更新
	return users, true
}

// DeleteUser: 从 slice 中删除指定 ID 的用户，返回新的切片与是否成功
func DeleteUser(users []User, id int) ([]User, bool) {
	i, _ := GetUserByID(users, id)
	if i == -1 {
		return users, false
	}
	// 从 slice 中删除元素（保持顺序）
	users = append(users[:i], users[i+1:]...)
	return users, true
}

// F7: 使用上面函数演示增删改查并打印结果
func F7() {
	// 初始空 slice
	users := []User{}

	// Create
	users = CreateUser(users, User{ID: 1, Name: "Alice", Age: 25})
	users = CreateUser(users, User{ID: 2, Name: "Bob", Age: 30})
	fmt.Println("创建后:", users)

	// Read
	_, user := GetUserByID(users, 1)
	fmt.Println("读取 ID=1:", user)

	// Update
	users, ok := UpdateUser(users, 2, User{ID: 2, Name: "Bob Updated", Age: 31})
	fmt.Println("更新成功:", ok, "结果:", users)

	// Delete
	users, ok = DeleteUser(users, 1)
	fmt.Println("删除 ID=1 成功:", ok, "结果:", users)
}
