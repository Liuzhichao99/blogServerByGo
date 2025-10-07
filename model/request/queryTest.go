package request

// QueryTestRequest 定義查詢測試的請求結構
type QueryTestRequest struct {
	Id   *uint  `json:"id"`   // Id: 查詢的唯一標識符，必填
	Name string `json:"name"` // Name: 查詢的名稱，必填
}
