package handlers

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"lottery-backend/logger"
	"lottery-backend/services"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// maxAIVisionImageBase64 上传图片 base64 上限（约 8MB 原图）
const maxAIVisionImageBase64 = 11 << 20

// maxAIVisionRequestBytes 在绑定 JSON 前限制请求体，避免超大 base64 先读入内存。
const maxAIVisionRequestBytes = maxAIVisionImageBase64 + (1 << 20)

type aiVisionConfigRequest struct {
	BaseURL string `json:"base_url"`
	APIKey  string `json:"api_key"`
	Model   string `json:"model"`
}

// GetMyAIVisionConfig GET /api/ai/config/me 当前用户生效的 AI 识别配置状态
func GetMyAIVisionConfig(c *gin.Context) {
	uid, _ := c.Get("user_id")
	userID, _ := uid.(uint)
	cfg, source := configService.ResolveAIVisionConfig(userID)
	userCfg, _ := configService.GetAIVisionUserConfig(userID)

	resp := gin.H{
		"configured":      cfg.Complete(),
		"source":          string(source),
		"masked_key":      services.MaskAPIFootballKey(cfg.APIKey),
		"base_url":        cfg.BaseURL,
		"model":           cfg.Model,
		"user_configured": userCfg != nil,
	}
	c.JSON(http.StatusOK, gin.H{"data": resp})
}

// SetMyAIVisionConfig PUT /api/ai/config/me 保存/清除（api_key 为空时清除）用户自配 AI 配置
func SetMyAIVisionConfig(c *gin.Context) {
	uid, _ := c.Get("user_id")
	userID, _ := uid.(uint)
	var req aiVisionConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if strings.TrimSpace(req.APIKey) == "" {
		if err := configService.SetAIVisionUserConfig(userID, nil); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "清除失败: " + err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "已清除个人 AI 识别配置"})
		return
	}
	cfg := services.AIVisionConfig{
		BaseURL: strings.TrimSpace(req.BaseURL),
		APIKey:  strings.TrimSpace(req.APIKey),
		Model:   strings.TrimSpace(req.Model),
	}
	if cfg.BaseURL == "" || cfg.Model == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "接口地址与模型名不能为空"})
		return
	}
	if err := services.ValidateAIVisionBaseURL(cfg.BaseURL); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := configService.SetAIVisionUserConfig(userID, &cfg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存失败: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "已保存个人 AI 识别配置"})
}

// TestAIVisionConfig POST /api/ai/config/test 测试 AI 配置连通性；字段留空时用当前用户生效配置
func TestAIVisionConfig(c *gin.Context) {
	uid, _ := c.Get("user_id")
	userID, _ := uid.(uint)
	var req aiVisionConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	cfg, _ := configService.ResolveAIVisionConfig(userID)
	if v := strings.TrimSpace(req.BaseURL); v != "" {
		cfg.BaseURL = v
	}
	if v := strings.TrimSpace(req.APIKey); v != "" {
		cfg.APIKey = v
	}
	if v := strings.TrimSpace(req.Model); v != "" {
		cfg.Model = v
	}
	if !cfg.Complete() {
		c.JSON(http.StatusBadRequest, gin.H{"error": "配置不完整，请填写接口地址、API Key 与模型名"})
		return
	}
	start := time.Now()
	if err := configService.TestAIVision(cfg); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{
		"ok":         true,
		"elapsed_ms": time.Since(start).Milliseconds(),
		"model":      cfg.Model,
	}})
}

// RecognizeTicketImage POST /api/ai/recognize-ticket 拍照识别彩票
func RecognizeTicketImage(c *gin.Context) {
	uid, _ := c.Get("user_id")
	userID, _ := uid.(uint)
	if !aiVisionRecognizeLimiter.Allow(userID) {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "识别请求过于频繁，请稍后再试"})
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxAIVisionRequestBytes)
	var req struct {
		Image string `json:"image" binding:"required"`
		Mime  string `json:"mime"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if len(req.Image) > maxAIVisionImageBase64 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "图片过大，请压缩后重试（不超过 8MB）"})
		return
	}
	imageData, err := base64.StdEncoding.DecodeString(req.Image)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "图片数据不是有效的 base64"})
		return
	}
	if len(imageData) < 1024 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "图片数据异常，请重新拍照"})
		return
	}
	if _, _, err := image.DecodeConfig(bytes.NewReader(imageData)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "图片格式无效，请上传 JPG 或 PNG"})
		return
	}
	mime := strings.TrimSpace(req.Mime)
	if mime != "" && !strings.HasPrefix(mime, "image/") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "仅支持图片文件"})
		return
	}

	cfg, _ := configService.ResolveAIVisionConfig(userID)
	rec, err := configService.RecognizeTicket(c.Request.Context(), cfg, req.Image, mime)
	if err != nil {
		if errors.Is(err, services.ErrMultipleTickets) {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"code": "multiple_tickets", "error": err.Error()})
			return
		}
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	result := services.NormalizeTicketRecognition(rec)

	// 结果落日志便于排查误识别（不落图片本体）
	if raw, e := json.Marshal(rec); e == nil {
		logger.GetSugarLogger().Infof("AI 彩票识别：user=%d raw=%s valid=%d invalid=%d",
			userID, string(raw), result.ValidCount, result.InvalidCount)
	}
	c.JSON(http.StatusOK, gin.H{"data": result})
}
