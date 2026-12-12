package handler

import (
	"context"
	"fmt"
	"net/http"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"github.com/zhikongming/stock/biz/model"
	"github.com/zhikongming/stock/biz/service"
)

// UpdateHotTopic 更新热点数据
// POST /api/hot_topic/update
func UpdateHotTopic(ctx context.Context, c *app.RequestContext) {
	var req model.UpdateHotTopicReq
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.H{
			"message": fmt.Sprintf("bad request: %v", err),
		})
		return
	}

	if err := service.UpdateHotTopic(ctx, &req); err != nil {
		c.JSON(http.StatusInternalServerError, utils.H{
			"message": fmt.Sprintf("error: %v", err),
		})
		return
	}
	c.JSON(http.StatusOK, utils.H{
		"message": "success",
	})
}

// GetHotTopic 获取热点数据
// GET /api/hot_topic/get?date=2025-12-12
func GetHotTopic(ctx context.Context, c *app.RequestContext) {
	date := c.DefaultQuery("date", "")

	resp, err := service.GetHotTopic(ctx, date)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.H{
			"message": fmt.Sprintf("error: %v", err),
		})
		return
	}
	c.JSON(http.StatusOK, utils.H{
		"data": resp,
	})
}

// GetMarketData 获取市场概况数据（涨跌统计 + 涨停/跌停/炸板等）
// GET /market/data
func GetMarketData(ctx context.Context, c *app.RequestContext) {
	data, err := service.GetMarketData(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.H{
			"message": fmt.Sprintf("error: %v", err),
		})
		return
	}
	c.JSON(http.StatusOK, data)
}
