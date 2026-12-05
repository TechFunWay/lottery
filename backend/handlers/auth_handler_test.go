package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"lottery-backend/database"
	"lottery-backend/middleware"
	"lottery-backend/models"
	"lottery-backend/utils"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type createUserResponse struct {
	Data    models.User `json:"data"`
	Message string      `json:"message"`
	Error   string      `json:"error"`
}

func setupCreateUserHandlerTest(t *testing.T) (*gin.Engine, *gorm.DB, *models.User, *models.User) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	previousDB := database.DB
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("打开测试数据库失败: %v", err)
	}
	database.DB = db
	t.Cleanup(func() { database.DB = previousDB })

	if err := db.AutoMigrate(&models.User{}, &models.SystemConfig{}); err != nil {
		t.Fatalf("迁移测试表失败: %v", err)
	}

	admin := models.User{
		Username: "admin",
		Password: utils.HashPassword(utils.MD5Hash("admin123")),
		Role:     "admin",
		Status:   "active",
	}
	regular := models.User{
		Username: "regular",
		Password: utils.HashPassword(utils.MD5Hash("regular123")),
		Role:     "user",
		Status:   "active",
	}
	if err := db.Create(&admin).Error; err != nil {
		t.Fatalf("创建管理员失败: %v", err)
	}
	if err := db.Create(&regular).Error; err != nil {
		t.Fatalf("创建普通用户失败: %v", err)
	}
	if err := db.Create(&models.SystemConfig{Key: models.ConfigKeyAllowRegister, Value: "false"}).Error; err != nil {
		t.Fatalf("关闭自由注册失败: %v", err)
	}

	router := gin.New()
	authorized := router.Group("/api")
	authorized.Use(middleware.AuthMiddleware())
	users := authorized.Group("/users")
	users.Use(middleware.AdminMiddleware())
	users.POST("", CreateUser)
	return router, db, &admin, &regular
}

func createUserToken(t *testing.T, user *models.User) string {
	t.Helper()
	token, err := middleware.GenerateToken(user)
	if err != nil {
		t.Fatalf("生成测试令牌失败: %v", err)
	}
	return token
}

func postCreateUserJSON(t *testing.T, router *gin.Engine, token string, body any) (*httptest.ResponseRecorder, createUserResponse) {
	t.Helper()
	data, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("序列化请求失败: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/users", bytes.NewReader(data))
	request.Header.Set("Content-Type", "application/json")
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	var payload createUserResponse
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatalf("解析响应失败: %v，响应=%s", err, response.Body.String())
	}
	return response, payload
}

func TestCreateUserAllowsAdminWhenRegistrationDisabled(t *testing.T) {
	router, db, admin, _ := setupCreateUserHandlerTest(t)
	if registerConfigService.IsAllowRegister() {
		t.Fatal("测试前置条件应为关闭自由注册")
	}
	frontendMD5 := utils.MD5Hash("secret123")

	response, payload := postCreateUserJSON(t, router, createUserToken(t, admin), gin.H{
		"username": "alice",
		"password": frontendMD5,
		"email":    "alice@example.com",
		"role":     "user",
		"status":   "disabled",
	})
	if response.Code != http.StatusCreated {
		t.Fatalf("状态码=%d，期望 201，响应=%s", response.Code, response.Body.String())
	}
	if payload.Message != "创建成功" || payload.Data.Username != "alice" {
		t.Fatalf("创建响应不正确: %+v", payload)
	}
	if payload.Data.Email != "alice@example.com" || payload.Data.Role != "user" || payload.Data.Status != "disabled" {
		t.Fatalf("创建用户字段不正确: %+v", payload.Data)
	}
	if payload.Data.Password != "" {
		t.Fatalf("响应不应泄露密码: %+v", payload.Data)
	}

	var stored models.User
	if err := db.First(&stored, payload.Data.ID).Error; err != nil {
		t.Fatalf("读取已创建用户失败: %v", err)
	}
	if stored.Password != utils.HashPassword(frontendMD5) {
		t.Fatalf("落库密码哈希不正确: %q", stored.Password)
	}
}

func TestCreateUserRequiresAdmin(t *testing.T) {
	router, db, _, regular := setupCreateUserHandlerTest(t)
	body := gin.H{
		"username": "alice",
		"password": utils.MD5Hash("secret123"),
		"role":     "user",
		"status":   "active",
	}

	if response, _ := postCreateUserJSON(t, router, "", body); response.Code != http.StatusUnauthorized {
		t.Fatalf("未登录状态码=%d，期望 401", response.Code)
	}
	if response, _ := postCreateUserJSON(t, router, createUserToken(t, regular), body); response.Code != http.StatusForbidden {
		t.Fatalf("普通用户状态码=%d，期望 403", response.Code)
	}

	var count int64
	if err := db.Model(&models.User{}).Count(&count).Error; err != nil {
		t.Fatalf("统计用户失败: %v", err)
	}
	if count != 2 {
		t.Fatalf("无权限请求不应创建用户，实际用户数=%d", count)
	}
}

func TestCreateUserReturnsChineseValidationErrors(t *testing.T) {
	router, db, admin, _ := setupCreateUserHandlerTest(t)
	if err := db.Create(&models.User{Username: "duplicate", Password: "x", Role: "user", Status: "active"}).Error; err != nil {
		t.Fatalf("创建重复用户名测试数据失败: %v", err)
	}
	token := createUserToken(t, admin)
	password := utils.MD5Hash("secret123")

	tests := []struct {
		name string
		body gin.H
		want string
	}{
		{name: "空用户名", body: gin.H{"password": password}, want: "用户名不能为空"},
		{name: "空密码", body: gin.H{"username": "alice"}, want: "密码不能为空"},
		{name: "密码过短", body: gin.H{"username": "alice", "password": "12345"}, want: "密码长度至少为6位"},
		{name: "非法角色", body: gin.H{"username": "alice", "password": password, "role": "guest"}, want: "角色只能为 admin 或 user"},
		{name: "非法状态", body: gin.H{"username": "alice", "password": password, "status": "deleted"}, want: "状态只能为 active 或 disabled"},
		{name: "重复用户名", body: gin.H{"username": "duplicate", "password": password}, want: "用户名已存在"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response, payload := postCreateUserJSON(t, router, token, tt.body)
			if response.Code != http.StatusBadRequest {
				t.Fatalf("状态码=%d，期望 400，响应=%s", response.Code, response.Body.String())
			}
			if payload.Error != tt.want {
				t.Fatalf("错误=%q，期望 %q", payload.Error, tt.want)
			}
		})
	}

	request := httptest.NewRequest(http.MethodPost, "/api/users", bytes.NewBufferString("{"))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest || !bytes.Contains(response.Body.Bytes(), []byte("请求参数格式不正确")) {
		t.Fatalf("坏 JSON 应返回中文错误，状态码=%d 响应=%s", response.Code, response.Body.String())
	}
}
