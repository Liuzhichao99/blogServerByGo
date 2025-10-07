package database



type QueryTest struct {

	Id   uint   `json:"id"`   // Id: 查詢的唯一標識符
	Name string `json:"name"` // Name: 查詢的名稱
}