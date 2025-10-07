package service

// 导入所需的包：全局配置与 DB、模型、工具等
import (
	"server/global"
	"server/model/database"
	"server/model/other"
	"server/model/request"
	"server/utils"

	"github.com/gofrs/uuid"
)

// FeedbackService 反馈服务的接收器类型（用于组织反馈相关的业务方法）
type FeedbackService struct {
}

// FeedbackNew 获取最新的几条反馈
func (feedbackService *FeedbackService) FeedbackNew() (feedbacks []database.Feedback, err error) {
	// 按 id 降序排序并限制 5 条记录，然后将结果放入 feedbacks 切片
	err = global.DB.Order("id desc").Limit(5).Find(&feedbacks).Error
	if err != nil {
		// 如果查询出错，返回 nil 和错误
		return nil, err
	}
	// 返回查询到的反馈切片和 nil 错误
	return feedbacks, nil
}

// FeedbackCreate 根据请求创建一条反馈记录
func (feedbackService *FeedbackService) FeedbackCreate(req request.FeedbackCreate) error {
	// 直接使用 GORM 的 Create 方法插入一条 Feedback 记录，字段来自请求
	return global.DB.Create(&database.Feedback{
		UserUUID: req.UUID,
		Content:  req.Content,
	}).Error
}

// FeedbackInfo 根据用户 UUID 获取该用户的反馈列表
func (feedbackService *FeedbackService) FeedbackInfo(uuid uuid.UUID) (feedbacks []database.Feedback, err error) {
	// 在 Feedback 模型上按 id 降序查找，条件是 user_uuid 等于传入的 uuid
	err = global.DB.Model(&database.Feedback{}).Order("id desc").Where("user_uuid = ?", uuid).Find(&feedbacks).Error
	if err != nil {
		// 查询失败返回错误
		return nil, err
	}
	// 返回查询结果与 nil 错误
	return feedbacks, nil
}

// FeedbackDelete 根据传入的 ID 列表删除反馈记录
func (feedbackService *FeedbackService) FeedbackDelete(req request.FeedbackDelete) error {
	// 如果没有要删除的 ID，则直接返回 nil（无操作）
	if len(req.IDs) == 0 {
		return nil
	}
	// 使用 GORM 的 Delete 方法删除指定 ID 的记录
	return global.DB.Delete(&database.Feedback{}, req.IDs).Error
}

// FeedbackReply 更新指定反馈记录的回复字段
func (feedbackService *FeedbackService) FeedbackReply(req request.FeedbackReply) error {
	// 使用 Take 找到指定 ID 的记录并更新 reply 字段的值
	return global.DB.Take(&database.Feedback{}, req.ID).Update("reply", req.Reply).Error
}

// FeedbackList 获取反馈的分页列表
func (feedbackService *FeedbackService) FeedbackList(info request.PageInfo) (interface{}, int64, error) {
	// 构造分页查询选项（包含 PageInfo）
	option := other.MySQLOption{
		PageInfo: info,
	}

	// 使用 utils 中的通用 MySQL 分页工具执行分页查询并返回结果
	return utils.MySQLPagination(&database.Feedback{}, option)
}
