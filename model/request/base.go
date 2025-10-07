package request

// SendEmailVerificationCode: 用于接收前端传来的发送邮件验证码请求
type SendEmailVerificationCode struct {
	// Email: 接收验证码的电子邮件地址，必填且需为合法的 email 格式
	Email string `json:"email" binding:"required,email"`
	// Captcha: 用户输入的图形或短信验证码，必填且长度为 6
	Captcha string `json:"captcha" binding:"required,len=6"`
	// CaptchaID: 验证码对应的 ID（用于在服务器端比对或追踪），必填
	CaptchaID string `json:"captcha_id" binding:"required"`
	// binding是validation的标签，表示该字段是必填的且需要满足特定格式。可以看https://pkg.go.dev/github.com/go-playground/validator/v10
}

//前端发来的请求体
// {
//   "email": "test@example.com",
//   "captcha": "123456",
//   "captcha_id": "abc123"
// }


