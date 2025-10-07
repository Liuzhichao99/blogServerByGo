package api

// 匯入套件：本檔案使用的全域、請求/回應模型、工具與 Gin、Zap 日誌
import (
	"server/global"         // 全域變數與 logger
	"server/model/request"  // 請求參數結構
	"server/model/response" // 回應輔助結構
	"server/utils"          // 工具函式 (取得使用者 ID 等)

	"github.com/gin-gonic/gin" // Gin 框架
	"go.uber.org/zap"          // Zap 日誌
)

// ArticleApi 組織文章相關 API 的方法集合
type ArticleApi struct {
}

// ArticleInfoByID 根據文章 id 取得文章內容
func (articleApi *ArticleApi) ArticleInfoByID(c *gin.Context) {
	// 解析 URI 參數為 request.ArticleInfoByID 結構 (包含 ID)
	var req request.ArticleInfoByID
	err := c.ShouldBindUri(&req)
	if err != nil {
		// 綁定失敗回傳錯誤訊息
		response.FailWithMessage(err.Error(), c)
		return
	}

	// 呼叫 service 層取得文章
	article, err := articleService.ArticleInfoByID(req.ID)
	if err != nil {
		// 若取得失敗，記錄錯誤並回傳失敗訊息
		global.Log.Error("Failed to get article information:", zap.Error(err))
		response.FailWithMessage("Failed to get article information", c)
		return
	}
	// 成功回傳文章資料
	response.OkWithData(article, c)
}

// ArticleSearch 文章搜尋（依 query 參數）
func (articleApi *ArticleApi) ArticleSearch(c *gin.Context) {
	// 解析 query 參數為 request.ArticleSearch 結構
	var info request.ArticleSearch
	err := c.ShouldBindQuery(&info)
	if err != nil {
		// 解析失敗回傳錯誤
		response.FailWithMessage(err.Error(), c)
		return
	}

	// 呼叫 service 執行搜尋並取得列表與總數
	list, total, err := articleService.ArticleSearch(info)
	if err != nil {
		// 記錄錯誤並回傳失敗
		global.Log.Error("Failed to get article search results:", zap.Error(err))
		response.FailWithMessage("Failed to get article search results", c)
		return
	}
	// 回傳分頁結果（list 與 total）
	response.OkWithData(response.PageResult{
		List:  list,
		Total: total,
	}, c)
}

// ArticleCategory 取得所有文章類別與各類別數量
func (articleApi *ArticleApi) ArticleCategory(c *gin.Context) {
	// 取得類別與數量
	category, err := articleService.ArticleCategory()
	if err != nil {
		// 發生錯誤則記錄並回傳
		global.Log.Error("Failed to get article category:", zap.Error(err))
		response.FailWithMessage("Failed to get article category", c)
		return
	}
	// 回傳類別資料
	response.OkWithData(category, c)
}

// ArticleTags 取得所有文章標籤與數量
func (articleApi *ArticleApi) ArticleTags(c *gin.Context) {
	// 取得標籤與數量
	tags, err := articleService.ArticleTags()
	if err != nil {
		// 記錄錯誤並回傳失敗訊息
		global.Log.Error("Failed to get article tags:", zap.Error(err))
		response.FailWithMessage("Failed to get article tags", c)
		return
	}
	// 回傳標籤資料
	response.OkWithData(tags, c)
}

// ArticleLike 對文章執行收藏或取消收藏操作
func (articleApi *ArticleApi) ArticleLike(c *gin.Context) {
	// 解析 JSON 請求為 ArticleLike 結構
	var req request.ArticleLike
	err := c.ShouldBindJSON(&req)
	if err != nil {
		// 綁定失敗回傳錯誤
		response.FailWithMessage(err.Error(), c)
		return
	}

	// 取得當前使用者 ID 並放入請求結構
	req.UserID = utils.GetUserID(c)
	// 執行收藏/取消收藏動作
	err = articleService.ArticleLike(req)
	if err != nil {
		// 記錄錯誤並回傳
		global.Log.Error("Failed to complete the operation:", zap.Error(err))
		response.FailWithMessage("Failed to complete the operation", c)
		return
	}
	// 成功訊息
	response.OkWithMessage("Successfully completed the operation", c)
}

// ArticleIsLike 回傳使用者是否收藏該文章（收藏狀態）
func (articleApi *ArticleApi) ArticleIsLike(c *gin.Context) {
	// 解析 query 參數為 ArticleLike 結構（不含 UserID）
	var req request.ArticleLike
	err := c.ShouldBindQuery(&req)
	if err != nil {
		// 綁定失敗回傳錯誤
		response.FailWithMessage(err.Error(), c)
		return
	}

	// 設定目前使用者 ID
	req.UserID = utils.GetUserID(c)
	// 查詢是否已收藏
	isLike, err := articleService.ArticleIsLike(req)
	if err != nil {
		// 記錄錯誤並回傳失敗
		global.Log.Error("Failed to get like status:", zap.Error(err))
		response.FailWithMessage("Failed to get like status", c)
		return
	}
	// 回傳布林結果
	response.OkWithData(isLike, c)
}

// ArticleLikesList 取得使用者收藏文章的列表（分頁）
func (articleApi *ArticleApi) ArticleLikesList(c *gin.Context) {
	// 解析分頁查詢參數為 ArticleLikesList 結構
	var pageInfo request.ArticleLikesList
	err := c.ShouldBindQuery(&pageInfo)
	if err != nil {
		// 綁定失敗回傳錯誤
		response.FailWithMessage(err.Error(), c)
		return
	}

	// 設定使用者 ID 為目前使用者
	pageInfo.UserID = utils.GetUserID(c)
	// 呼叫 service 取得列表與總數
	list, total, err := articleService.ArticleLikesList(pageInfo)
	if err != nil {
		// 記錄錯誤並回傳
		global.Log.Error("Failed to get likes list:", zap.Error(err))
		response.FailWithMessage("Failed to get likes list", c)
		return
	}
	// 回傳分頁結果
	response.OkWithData(response.PageResult{
		List:  list,
		Total: total,
	}, c)
}

// ArticleCreate 發布文章
func (articleApi *ArticleApi) ArticleCreate(c *gin.Context) {
	// 解析 JSON 為 ArticleCreate 結構
	var req request.ArticleCreate
	err := c.ShouldBindJSON(&req)
	if err != nil {
		// 綁定錯誤回傳
		response.FailWithMessage(err.Error(), c)
		return
	}

	// 呼叫 service 建立文章
	err = articleService.ArticleCreate(req)
	if err != nil {
		// 記錄失敗並回傳
		global.Log.Error("Failed to create article:", zap.Error(err))
		response.FailWithMessage("Failed to create article", c)
		return
	}
	// 建立成功回傳訊息
	response.OkWithMessage("Successfully created article", c)
}

// ArticleDelete 刪除文章
func (articleApi *ArticleApi) ArticleDelete(c *gin.Context) {
	// 解析 JSON 為 ArticleDelete 結構
	var req request.ArticleDelete
	err := c.ShouldBindJSON(&req)
	if err != nil {
		// 綁定錯誤回傳
		response.FailWithMessage(err.Error(), c)
		return
	}

	// 呼叫 service 刪除文章
	err = articleService.ArticleDelete(req)
	if err != nil {
		// 記錄錯誤並回傳
		global.Log.Error("Failed to delete article:", zap.Error(err))
		response.FailWithMessage("Failed to delete article", c)
		return
	}
	// 刪除成功回傳訊息
	response.OkWithMessage("Successfully deleted article", c)
}

// ArticleUpdate 更新文章內容
func (articleApi *ArticleApi) ArticleUpdate(c *gin.Context) {
	// 解析 JSON 為 ArticleUpdate 結構
	var req request.ArticleUpdate
	err := c.ShouldBindJSON(&req)
	if err != nil {
		// 綁定失敗回傳
		response.FailWithMessage(err.Error(), c)
		return
	}

	// 呼叫 service 更新文章
	err = articleService.ArticleUpdate(req)
	if err != nil {
		// 記錄錯誤並回傳
		global.Log.Error("Failed to update article:", zap.Error(err))
		response.FailWithMessage("Failed to update article", c)
		return
	}
	// 成功回傳訊息
	response.OkWithMessage("Successfully updated article", c)
}

// ArticleList 取得文章列表（分頁）
func (articleApi *ArticleApi) ArticleList(c *gin.Context) {
	// 解析 query 為 ArticleList 分頁參數
	var pageInfo request.ArticleList
	err := c.ShouldBindQuery(&pageInfo)
	if err != nil {
		// 綁定失敗回傳錯誤
		response.FailWithMessage(err.Error(), c)
		return
	}

	// 呼叫 service 取得文章列表與總數
	list, total, err := articleService.ArticleList(pageInfo)
	if err != nil {
		// 記錄錯誤並回傳
		global.Log.Error("Failed to get article list:", zap.Error(err))
		response.FailWithMessage("Failed to get article list", c)
		return
	}
	// 回傳分頁結果
	response.OkWithData(response.PageResult{
		List:  list,
		Total: total,
	}, c)
}
