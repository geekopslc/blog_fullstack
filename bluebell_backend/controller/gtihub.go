package controller

import (
	"bluebell_backend/logic"
	"bluebell_backend/models"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// GithubTrendingHandler 获取Github热榜项目
func GithubTrendingHandler(c *gin.Context) {
	p := &models.ParamGithubTrending{}
	if err := c.ShouldBindQuery(p); err != nil {
		zap.L().Error("GithubTrendingHandler with invalid params", zap.Error(err))
		ResponseError(c, CodeInvalidParams)
		return
	}

	zap.L().Info("GithubTrendingHandler params",
		zap.Int("language", p.Language),
		zap.Int64("page", p.Page),
		zap.Int64("size", p.Size))

	// 获取数据
	data, err := logic.GetGithubTrending(p)
	if err != nil {
		zap.L().Error("GetGithubTrending failed", zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}

	if data != nil {
		zap.L().Info("GithubTrendingHandler response",
			zap.Int("total_count", data.TotalCount),
			zap.Int("items_count", len(data.Items)))
	}

	ResponseSuccess(c, data)
}
