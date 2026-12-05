package services

import (
	"lottery-backend/database"
	"lottery-backend/middleware"
	"lottery-backend/models"
	"lottery-backend/utils"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestChangePasswordInvalidatesExistingToken(t *testing.T) {
	previousDB := database.DB
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("打开测试数据库失败: %v", err)
	}
	database.DB = db
	t.Cleanup(func() { database.DB = previousDB })

	if err := db.AutoMigrate(&models.User{}); err != nil {
		t.Fatalf("迁移用户表失败: %v", err)
	}

	const (
		oldPassword = "old-password-md5"
		newPassword = "new-password-md5"
	)
	user := models.User{
		Username: "admin",
		Password: utils.HashPassword(oldPassword),
		Role:     "admin",
		Status:   "active",
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("创建测试用户失败: %v", err)
	}

	oldToken, err := middleware.GenerateToken(&user)
	if err != nil {
		t.Fatalf("生成旧令牌失败: %v", err)
	}
	if status := authenticatedStatus(oldToken); status != http.StatusNoContent {
		t.Fatalf("修改密码前令牌状态码 = %d，期望 %d", status, http.StatusNoContent)
	}

	service := AuthService{}
	if err := service.ChangePassword(user.ID, oldPassword, newPassword); err != nil {
		t.Fatalf("修改密码失败: %v", err)
	}
	if status := authenticatedStatus(oldToken); status != http.StatusUnauthorized {
		t.Fatalf("修改密码后旧令牌状态码 = %d，期望 %d", status, http.StatusUnauthorized)
	}

	_, newToken, err := service.Login(user.Username, newPassword)
	if err != nil {
		t.Fatalf("使用新密码登录失败: %v", err)
	}
	if status := authenticatedStatus(newToken); status != http.StatusNoContent {
		t.Fatalf("新令牌状态码 = %d，期望 %d", status, http.StatusNoContent)
	}
}

func setupAuthServiceTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	previousDB := database.DB
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("打开测试数据库失败: %v", err)
	}
	database.DB = db
	t.Cleanup(func() { database.DB = previousDB })

	if err := db.AutoMigrate(&models.User{}); err != nil {
		t.Fatalf("迁移用户表失败: %v", err)
	}
	return db
}

func TestCreateUserUsesRegistrationPasswordHashAndRequestedFields(t *testing.T) {
	db := setupAuthServiceTestDB(t)
	service := AuthService{}
	frontendMD5 := utils.MD5Hash("secret123")

	user, err := service.CreateUser("  alice  ", frontendMD5, "  alice@example.com  ", "admin", "disabled")
	if err != nil {
		t.Fatalf("创建用户失败: %v", err)
	}
	if user.Username != "alice" || user.Email != "alice@example.com" {
		t.Fatalf("用户名或邮箱未正确去除首尾空白: %+v", user)
	}
	if user.Role != "admin" || user.Status != "disabled" {
		t.Fatalf("角色或状态未按请求保存: %+v", user)
	}
	if user.Password != utils.HashPassword(frontendMD5) {
		t.Fatalf("密码哈希与注册流程不一致: %q", user.Password)
	}

	var stored models.User
	if err := db.First(&stored, user.ID).Error; err != nil {
		t.Fatalf("读取已创建用户失败: %v", err)
	}
	if stored.Password != utils.HashPassword(frontendMD5) {
		t.Fatalf("落库密码哈希不正确: %q", stored.Password)
	}
}

func TestCreateUserDefaultsRoleAndStatus(t *testing.T) {
	setupAuthServiceTestDB(t)
	service := AuthService{}

	user, err := service.CreateUser("bob", utils.MD5Hash("secret123"), "", "", "")
	if err != nil {
		t.Fatalf("创建用户失败: %v", err)
	}
	if user.Role != "user" || user.Status != "active" {
		t.Fatalf("默认角色或状态不正确: role=%q status=%q", user.Role, user.Status)
	}
}

func TestCreateUserRejectsDuplicateUsername(t *testing.T) {
	setupAuthServiceTestDB(t)
	service := AuthService{}
	password := utils.MD5Hash("secret123")

	if _, err := service.CreateUser("alice", password, "", "user", "active"); err != nil {
		t.Fatalf("首次创建用户失败: %v", err)
	}
	if _, err := service.CreateUser("alice", password, "", "user", "active"); err == nil || err.Error() != "用户名已存在" {
		t.Fatalf("重复用户名错误 = %v，期望 用户名已存在", err)
	}
}

func TestCreateUserValidationErrorsAreChinese(t *testing.T) {
	setupAuthServiceTestDB(t)
	service := AuthService{}
	password := utils.MD5Hash("secret123")

	tests := []struct {
		name     string
		username string
		password string
		email    string
		role     string
		status   string
		want     string
	}{
		{name: "空用户名", password: password, want: "用户名不能为空"},
		{name: "用户名过长", username: string(make([]rune, 51)), password: password, want: "用户名长度不能超过50个字符"},
		{name: "空密码", username: "alice", want: "密码不能为空"},
		{name: "密码过短", username: "alice", password: "12345", want: "密码长度至少为6位"},
		{name: "邮箱过长", username: "alice", password: password, email: string(make([]rune, 101)), want: "邮箱长度不能超过100个字符"},
		{name: "非法角色", username: "alice", password: password, role: "guest", want: "角色只能为 admin 或 user"},
		{name: "非法状态", username: "alice", password: password, status: "deleted", want: "状态只能为 active 或 disabled"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := service.CreateUser(tt.username, tt.password, tt.email, tt.role, tt.status); err == nil || err.Error() != tt.want {
				t.Fatalf("错误 = %v，期望 %q", err, tt.want)
			}
		})
	}
}

func authenticatedStatus(token string) int {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/protected", middleware.AuthMiddleware(), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	request := httptest.NewRequest(http.MethodGet, "/protected", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response.Code
}
