package alarmquery

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// ChartShows handles GET /webMims/taskData/chartShows for day, week and month charts.
// @Summary 查询报警趋势图
// @Tags 报警查询
// @Param period query string false "day、week或month" default(day)
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/taskData/chartShows [get]
func (h *Handler) ChartShows(c *gin.Context) {
	var filter ChartFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"msg": "报警参数错误"})
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	items, err := h.logic.ChartShows(ctx, filter)
	if err != nil {
		h.writeError(c, "alarm chart", err)
		return
	}
	h.log.Info("alarm chart succeeded", zap.String("period", filter.Period), zap.Int("points", len(items)))
	c.JSON(http.StatusOK, gin.H{"taskChartList": items})
}

// TodayAlarmLevel handles GET /webMims/taskData/todayAlarmLevel for the five page counters.
// @Summary 查询当日报警等级统计
// @Tags 报警查询
// @Success 200 {object} TodayAlarmLevel
// @Failure 403 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/taskData/todayAlarmLevel [get]
func (h *Handler) TodayAlarmLevel(c *gin.Context) {
	ctx, cancel := requestContext(c)
	defer cancel()
	result, err := h.logic.TodayAlarmLevel(ctx)
	if err != nil {
		h.writeError(c, "today alarm level", err)
		return
	}
	h.log.Info("today alarm level succeeded", zap.Int("total", result.TodayAlarmCount))
	c.JSON(http.StatusOK, result)
}

// BigDataAnalysis handles GET /webMims/taskData/bigDataAnalysis and returns a readable summary.
// @Summary 分析报警数据
// @Tags 报警查询
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/taskData/bigDataAnalysis [get]
func (h *Handler) BigDataAnalysis(c *gin.Context) {
	var filter QueryFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"msg": "报警参数错误"})
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()
	content, err := h.logic.BigDataAnalysis(ctx, filter)
	if err != nil {
		h.writeError(c, "alarm big data analysis", err)
		return
	}
	h.log.Info("alarm big data analysis succeeded", zap.String("operator", operator(c)))
	c.JSON(http.StatusOK, gin.H{"content": content})
}

// AlgorithmTypes handles GET /webMims/algorithm for the alarm-type filter options.
// @Summary 查询报警算法类型
// @Tags 报警查询
// @Success 200 {object} map[string]interface{}
// @Failure 403 {object} map[string]string
// @Failure 418 {object} map[string]string
// @Router /webMims/algorithm [get]
func (h *Handler) AlgorithmTypes(c *gin.Context) {
	ctx, cancel := requestContext(c)
	defer cancel()
	items, err := h.logic.AlgorithmTypes(ctx)
	if err != nil {
		h.writeError(c, "alarm algorithm types", err)
		return
	}
	h.log.Info("alarm algorithm types succeeded", zap.Int("returned", len(items)))
	c.JSON(http.StatusOK, gin.H{"total": len(items), "list": items})
}
