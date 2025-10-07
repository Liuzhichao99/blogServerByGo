package api

// 导入依赖：全局配置与日志、请求/响应模型、工具函数、Gin 框架和 zap 日志库
import (
	"server/global"
	"server/model/request"
	"server/model/response"
	"server/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// FeedbackApi 反馈相关 API 的接收器类型（用于绑定方法）
type FeedbackApi struct {
}

// FeedbackNew 获取最新反馈
func (feedbackApi *FeedbackApi) FeedbackNew(c *gin.Context) {
	// 调用 service 层获取最新反馈列表
	list, err := feedbackService.FeedbackNew()
	if err != nil {
		// 记录错误日志并返回失败响应
		global.Log.Error("Failed to get new feedback:", zap.Error(err))
		response.FailWithMessage("Failed to get new feedback", c)
		return
	}
	// 成功则返回列表数据
	response.OkWithData(list, c)
}

// FeedbackCreate 创建反馈
func (feedbackApi *FeedbackApi) FeedbackCreate(c *gin.Context) {
	// 解析请求体 JSON 到 request.FeedbackCreate 结构体
	var req request.FeedbackCreate
	err := c.ShouldBindJSON(&req)
	if err != nil {
		// 解析失败则返回错误信息
		response.FailWithMessage(err.Error(), c)
		return
	}

	// 从上下文获取 UUID（如用于标识匿名用户或前端生成的唯一标识）
	req.UUID = utils.GetUUID(c)
	// 调用 service 层创建反馈
	err = feedbackService.FeedbackCreate(req)
	if err != nil {
		// 创建失败记录日志并返回失败响应
		global.Log.Error("Failed to create feedback:", zap.Error(err))
		response.FailWithMessage("Failed to create feedback", c)
		return
	}
	// 创建成功返回成功消息
	response.OkWithMessage("Successfully created feedback", c)
}

// FeedbackInfo 获取用户反馈信息
func (feedbackApi *FeedbackApi) FeedbackInfo(c *gin.Context) {
	// 从上下文获取 UUID 以查询该用户的反馈
	uuid := utils.GetUUID(c)
	// 调用 service 层获取反馈信息
	list, err := feedbackService.FeedbackInfo(uuid)
	if err != nil {
		// 查询失败记录日志并返回失败响应
		global.Log.Error("Failed to get feedback information:", zap.Error(err))
		response.FailWithMessage("Failed to get feedback information", c)
		return
	}
	// 返回查询到的反馈信息
	response.OkWithData(list, c)
}

// FeedbackDelete 删除反馈
func (feedbackApi *FeedbackApi) FeedbackDelete(c *gin.Context) {
	// 解析删除请求的 JSON 参数到 request.FeedbackDelete
	var req request.FeedbackDelete
	err := c.ShouldBindJSON(&req)
	if err != nil {
		// 参数解析失败返回错误消息
		response.FailWithMessage(err.Error(), c)
		return
	}

	// 调用 service 层执行删除操作
	err = feedbackService.FeedbackDelete(req)
	if err != nil {
		// 删除失败记录日志并返回失败响应
		global.Log.Error("Failed to delete feedback:", zap.Error(err))
		response.FailWithMessage("Failed to delete feedback", c)
		return
	}
	// 删除成功返回成功消息
	response.OkWithMessage("Successfully deleted feedback", c)
}

// FeedbackReply 回复反馈
func (feedbackApi *FeedbackApi) FeedbackReply(c *gin.Context) {
	// 解析回复请求的 JSON 参数到 request.FeedbackReply
	var req request.FeedbackReply
	err := c.ShouldBindJSON(&req)
	if err != nil {
		// 参数解析失败返回错误信息
		response.FailWithMessage(err.Error(), c)
		return
	}

	// 调用 service 层进行回复更新
	err = feedbackService.FeedbackReply(req)
	if err != nil {
		// 更新失败记录日志并返回失败响应
		global.Log.Error("Failed to update feedback:", zap.Error(err))
		response.FailWithMessage("Failed to update feedback", c)
		return
	}
	// 回复成功返回成功消息
	response.OkWithMessage("Successfully updated feedback", c)
}

// FeedbackList 获取反馈列表（支持分页）
func (feedbackApi *FeedbackApi) FeedbackList(c *gin.Context) {
	// 解析查询参数到通用分页结构 request.PageInfo
	var pageInfo request.PageInfo
	err := c.ShouldBindQuery(&pageInfo)
	if err != nil {
		// 解析失败返回错误
		response.FailWithMessage(err.Error(), c)
		return
	}

	// 调用 service 层获取列表数据与总数
	list, total, err := feedbackService.FeedbackList(pageInfo)
	if err != nil {
		// 查询失败记录日志并返回失败响应
		global.Log.Error("Failed to get feedback list:", zap.Error(err))
		response.FailWithMessage("Failed to get feedback list", c)
		return
	}
	// 返回分页结果（包含列表和总数）
	response.OkWithData(response.PageResult{
		List:  list,
		Total: total,
	}, c)
}
