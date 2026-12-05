package services

import (
	"context"
	"encoding/json"
	"io"
	"lottery-backend/database"
	"lottery-backend/models"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupConfigDB(t *testing.T) {
	t.Helper()
	if err := InitAIVisionCrypto(t.TempDir()); err != nil {
		t.Fatalf("初始化 AI 加密失败: %v", err)
	}
	previousDB := database.DB
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("打开测试数据库失败: %v", err)
	}
	if err := db.AutoMigrate(&models.SystemConfig{}); err != nil {
		t.Fatalf("迁移配置表失败: %v", err)
	}
	database.DB = db
	t.Cleanup(func() { database.DB = previousDB })
}

func TestExtractJSON(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"纯 JSON", `{"game":"大乐透"}`, `{"game":"大乐透"}`},
		{"markdown 围栏", "```json\n{\"game\":\"大乐透\"}\n```", `{"game":"大乐透"}`},
		{"前后有说明文字", "识别结果如下：\n{\"game\":\"双色球\",\"note\":\"第26124期\"}\n以上。", `{"game":"双色球","note":"第26124期"}`},
		{"字符串内含大括号", `结果：{"note":"包含}字符"}`, `{"note":"包含}字符"}`},
		{"字符串内含转义引号", `{"note":"他说\"好\""}`, `{"note":"他说\"好\""}`},
		{"嵌套对象", `{"draws":[{"main":["02"]}]}`, `{"draws":[{"main":["02"]}]}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := extractJSON(c.in); got != c.want {
				t.Fatalf("extractJSON(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}

func TestNormalizeAIGame(t *testing.T) {
	cases := []struct {
		in    string
		want  string
		match bool
	}{
		{"超级大乐透", "大乐透", true},
		{"大乐透", "大乐透", true},
		{"体彩 排列3", "排列3", true},
		{"排列3", "排列3", true},
		{"3D", "福彩3D", true},
		{"双色球", "双色球", true},
		{"七星彩", "七星彩", true},
		{"七乐彩", "七乐彩", true},
		{"刮刮乐", "", false},
		{"", "", false},
	}
	for _, c := range cases {
		got, ok := normalizeAIGame(c.in)
		if got != c.want || ok != c.match {
			t.Fatalf("normalizeAIGame(%q) = (%q, %v), want (%q, %v)", c.in, got, ok, c.want, c.match)
		}
	}
}

func TestTryNormalizeAIDate(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"2026-10-31", "2026-10-31"},
		{"2026/10/31", "2026-10-31"},
		{"2026年10月31日", "2026-10-31"},
		{"26/10/31 17:41:29", "2026-10-31"},
		{"26.10.31", "2026-10-31"},
		{"", ""},
		{"开奖", ""},
		{"2099-13-40", ""},
	}
	for _, c := range cases {
		if got := tryNormalizeAIDate(c.in); got != c.want {
			t.Fatalf("tryNormalizeAIDate(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// 用户提供的真实票面：超级大乐透 第26124期，单式 5 注 1 倍，合计 10 元
func daLeTouTicketRecognition() *TicketRecognition {
	return &TicketRecognition{
		Game:         "超级大乐透",
		Issue:        "26124",
		PurchaseDate: "2026-10-31",
		Multiplier:   1,
		TotalPrice:   10,
		Draws: []TicketDraw{
			{Main: []string{"02", "13", "19", "32", "33"}, Extra: []string{"06", "08"}},
			{Main: []string{"01", "07", "09", "14", "31"}, Extra: []string{"01", "10"}},
			{Main: []string{"03", "06", "08", "12", "25"}, Extra: []string{"03", "10"}},
			{Main: []string{"12", "20", "22", "24", "31"}, Extra: []string{"01", "11"}},
			{Main: []string{"24", "25", "32", "33", "34"}, Extra: []string{"04", "12"}},
		},
	}
}

func TestNormalizeTicketRecognition_DaLeTou(t *testing.T) {
	res := NormalizeTicketRecognition(daLeTouTicketRecognition())
	if res.Game != "大乐透" || !res.GameMatched {
		t.Fatalf("彩种归一化错误: %s matched=%v", res.Game, res.GameMatched)
	}
	if res.Issue != "26124" || res.PurchaseDate != "2026-10-31" || res.Multiplier != 1 {
		t.Fatalf("基础字段错误: %+v", res)
	}
	if res.ValidCount != 5 || res.InvalidCount != 0 {
		t.Fatalf("应 5 注全部有效，got valid=%d invalid=%d warnings=%v", res.ValidCount, res.InvalidCount, res.Warnings)
	}
	want0 := "02 13 19 32 33 + 06 08"
	if res.Lines[0].Text != want0 {
		t.Fatalf("第 1 行格式错误: %q, want %q", res.Lines[0].Text, want0)
	}
	if len(res.FieldErrors) != 0 {
		t.Fatalf("不应有字段错误: %v", res.FieldErrors)
	}
	for _, w := range res.Warnings {
		if strings.Contains(w, "合计") {
			t.Fatalf("5注×2元×1倍=10元 不应触发金额告警: %v", res.Warnings)
		}
	}
}

func TestNormalizeTicketRecognition_ShuangSeQiu(t *testing.T) {
	res := NormalizeTicketRecognition(&TicketRecognition{
		Game:  "双色球",
		Issue: "2026124",
		Draws: []TicketDraw{
			{Main: []string{"01", "07", "09", "14", "31", "33"}, Extra: []string{"10"}},
		},
	})
	if res.ValidCount != 1 || res.InvalidCount != 0 {
		t.Fatalf("valid=%d invalid=%d warnings=%v", res.ValidCount, res.InvalidCount, res.Lines[0].Warning)
	}
	if res.Lines[0].Text != "01 07 09 14 31 33 + 10" {
		t.Fatalf("双色球行格式错误: %q", res.Lines[0].Text)
	}
}

func TestNormalizeTicketRecognition_QiXingCai(t *testing.T) {
	res := NormalizeTicketRecognition(&TicketRecognition{
		Game:  "七星彩",
		Issue: "26125",
		Draws: []TicketDraw{
			{Main: []string{"1", "2", "3", "4", "5", "6"}, Extra: []string{"7"}},
		},
	})
	if res.ValidCount != 1 {
		t.Fatalf("valid=%d warning=%s", res.ValidCount, res.Lines[0].Warning)
	}
	// 数字型不补零、不排序
	if res.Lines[0].Text != "1 2 3 4 5 6 + 7" {
		t.Fatalf("七星彩行格式错误: %q", res.Lines[0].Text)
	}
}

func TestNormalizeTicketRecognition_QiLeCai(t *testing.T) {
	res := NormalizeTicketRecognition(&TicketRecognition{
		Game:  "七乐彩",
		Issue: "26125",
		Draws: []TicketDraw{
			{Main: []string{"03", "06", "08", "12", "25", "28", "30"}, Extra: []string{}},
		},
	})
	if res.ValidCount != 1 {
		t.Fatalf("valid=%d warning=%s", res.ValidCount, res.Lines[0].Warning)
	}
	if strings.Contains(res.Lines[0].Text, "+") {
		t.Fatalf("七乐彩无副区，不应有 + : %q", res.Lines[0].Text)
	}
}

func TestNormalizeTicketRecognition_InvalidCases(t *testing.T) {
	// 主区个数不对 + 号码超范围
	res := NormalizeTicketRecognition(&TicketRecognition{
		Game:  "大乐透",
		Issue: "26124",
		Draws: []TicketDraw{
			{Main: []string{"02", "13", "19"}, Extra: []string{"06", "08"}},
			{Main: []string{"02", "13", "19", "32", "99"}, Extra: []string{"06", "08"}},
			{Main: []string{"02", "13", "19", "32", "13"}, Extra: []string{"06", "08"}},
			{Main: []string{"02", "13", "19", "32", "33"}, Extra: []string{"06"}},
		},
	})
	if res.ValidCount != 0 || res.InvalidCount != 4 {
		t.Fatalf("应 4 注全部无效，got valid=%d invalid=%d", res.ValidCount, res.InvalidCount)
	}
	if !strings.Contains(res.Lines[1].Warning, "超出范围") {
		t.Fatalf("99 应报超范围: %q", res.Lines[1].Warning)
	}
	if !strings.Contains(res.Lines[2].Warning, "重复") {
		t.Fatalf("重复号码应告警: %q", res.Lines[2].Warning)
	}
	if !strings.Contains(res.Lines[3].Warning, "副区需要 2 个") {
		t.Fatalf("副区个数应告警: %q", res.Lines[3].Warning)
	}
}

func TestNormalizeTicketRecognition_UnknownGame(t *testing.T) {
	res := NormalizeTicketRecognition(&TicketRecognition{
		Game:  "刮刮乐",
		Issue: "x",
		Draws: []TicketDraw{{Main: []string{"01"}}},
	})
	if res.GameMatched {
		t.Fatal("刮刮乐不应匹配")
	}
	if _, ok := res.FieldErrors["game"]; !ok {
		t.Fatalf("应有 game 字段错误: %v", res.FieldErrors)
	}
}

func TestNormalizeTicketRecognition_DateFixup(t *testing.T) {
	rec := daLeTouTicketRecognition()
	rec.PurchaseDate = "26/10/31 17:41:29"
	res := NormalizeTicketRecognition(rec)
	if res.PurchaseDate != "2026-10-31" {
		t.Fatalf("日期应修正为 2026-10-31, got %q", res.PurchaseDate)
	}
}

func TestResolveAIVisionConfig_Precedence(t *testing.T) {
	setupConfigDB(t)
	svc := ConfigService{}

	// 内置
	previousBuiltin := BuiltInAIVisionConfig
	BuiltInAIVisionConfig = `{"base_url":"https://builtin/v1","api_key":"k-builtin","model":"m-builtin"}`
	t.Cleanup(func() { BuiltInAIVisionConfig = previousBuiltin })

	// 无环境变量、无库配置 → builtin
	t.Setenv("AI_VISION_API_KEY", "")
	t.Setenv("AI_VISION_BASE_URL", "")
	t.Setenv("AI_VISION_MODEL", "")
	cfg, source := svc.ResolveAIVisionConfig(7)
	if source != AIVisionSourceBuiltin || cfg.APIKey != "k-builtin" || cfg.Model != "m-builtin" {
		t.Fatalf("应取内置: %+v %s", cfg, source)
	}

	// 环境变量覆盖
	t.Setenv("AI_VISION_API_KEY", "k-env")
	t.Setenv("AI_VISION_MODEL", "m-env")
	cfg, source = svc.ResolveAIVisionConfig(7)
	if source != AIVisionSourceEnv || cfg.APIKey != "k-env" || cfg.Model != "m-env" {
		t.Fatalf("环境变量应覆盖内置: %+v %s", cfg, source)
	}
	if cfg.BaseURL != "https://builtin/v1" {
		t.Fatalf("环境变量未提供的字段应回落内置: %q", cfg.BaseURL)
	}

	// 管理员全局覆盖
	if err := svc.SetAIVisionGlobalConfig(&AIVisionConfig{BaseURL: "https://admin/v1", APIKey: "k-admin", Model: "m-admin"}); err != nil {
		t.Fatalf("保存全局配置失败: %v", err)
	}
	cfg, source = svc.ResolveAIVisionConfig(7)
	if source != AIVisionSourceAdmin || cfg.APIKey != "k-admin" {
		t.Fatalf("管理员应最高（用户未配置时）: %+v %s", cfg, source)
	}

	// 用户自配逐字段覆盖
	if err := svc.SetAIVisionUserConfig(7, &AIVisionConfig{APIKey: "k-user", Model: "m-user"}); err != nil {
		t.Fatalf("保存用户配置失败: %v", err)
	}
	cfg, source = svc.ResolveAIVisionConfig(7)
	if source != AIVisionSourceUser || cfg.APIKey != "k-user" || cfg.Model != "m-user" {
		t.Fatalf("用户应最高: %+v %s", cfg, source)
	}
	if cfg.BaseURL != "https://admin/v1" {
		t.Fatalf("用户未填的 base_url 应继承管理员: %q", cfg.BaseURL)
	}

	// 其他用户不受影响
	cfg2, source2 := svc.ResolveAIVisionConfig(8)
	if source2 != AIVisionSourceAdmin || cfg2.APIKey != "k-admin" {
		t.Fatalf("其他用户应取管理员: %+v %s", cfg2, source2)
	}

	// 清除用户配置
	if err := svc.SetAIVisionUserConfig(7, nil); err != nil {
		t.Fatalf("清除用户配置失败: %v", err)
	}
	if got, _ := svc.GetAIVisionUserConfig(7); got != nil {
		t.Fatalf("清除后应为空")
	}
}

// fakeOpenAI 起一个假的 OpenAI 兼容 /v1/chat/completions 服务，返回固定 content
func fakeOpenAI(t *testing.T, content string, status int, capture *map[string]any) *httptest.Server {
	t.Helper()
	t.Setenv("AI_VISION_ALLOW_PRIVATE", "1")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if capture != nil {
			m := map[string]any{}
			_ = json.Unmarshal(body, &m)
			*capture = m
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		resp := map[string]any{
			"choices": []map[string]any{
				{"message": map[string]any{"content": content}},
			},
		}
		if status != http.StatusOK {
			resp = map[string]any{"error": map[string]any{"message": "invalid api key", "type": "auth_error"}}
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestRecognizeTicket(t *testing.T) {
	svc := ConfigService{}
	var captured map[string]any
	content := "```json\n" + `{"game":"超级大乐透","issue":"26124","purchase_date":"2026-10-31","multiplier":1,"total_price":10,"draws":[{"main":["02","13","19","32","33"],"extra":["06","08"]}]}` + "\n```"
	srv := fakeOpenAI(t, content, http.StatusOK, &captured)

	rec, err := svc.RecognizeTicket(context.Background(), AIVisionConfig{
		BaseURL: srv.URL, APIKey: "test-key", Model: "test-vision",
	}, "aGVsbG8=", "image/jpeg")
	if err != nil {
		t.Fatalf("识别失败: %v", err)
	}
	if rec.Game != "超级大乐透" || rec.Issue != "26124" || len(rec.Draws) != 1 {
		t.Fatalf("识别结果不符: %+v", rec)
	}
	// 校验请求形态
	if captured["model"] != "test-vision" {
		t.Fatalf("模型名错误: %v", captured["model"])
	}
	msgs := captured["messages"].([]any)
	msg0 := msgs[0].(map[string]any)
	parts := msg0["content"].([]any)
	imgPart := parts[0].(map[string]any)
	imgURL := imgPart["image_url"].(map[string]any)["url"].(string)
	if !strings.HasPrefix(imgURL, "data:image/jpeg;base64,aGVsbG8=") {
		t.Fatalf("图片 data URI 错误: %q", imgURL)
	}
}

func TestRecognizeTicket_AuthError(t *testing.T) {
	svc := ConfigService{}
	srv := fakeOpenAI(t, "", http.StatusUnauthorized, nil)
	_, err := svc.RecognizeTicket(context.Background(), AIVisionConfig{
		BaseURL: srv.URL, APIKey: "bad", Model: "m",
	}, "aGVsbG8=", "image/jpeg")
	if err == nil || !strings.Contains(err.Error(), "鉴权失败") {
		t.Fatalf("应报鉴权失败: %v", err)
	}
}

func TestRecognizeTicket_Unconfigured(t *testing.T) {
	svc := ConfigService{}
	_, err := svc.RecognizeTicket(context.Background(), AIVisionConfig{}, "", "")
	if err == nil || !strings.Contains(err.Error(), "未配置完整") {
		t.Fatalf("未配置应快速失败: %v", err)
	}
}

func TestAIVisionChatURL(t *testing.T) {
	cases := map[string]string{
		"https://open.bigmodel.cn/api/paas/v4":        "https://open.bigmodel.cn/api/paas/v4/chat/completions",
		"https://api.openai.com/v1":                   "https://api.openai.com/v1/chat/completions",
		"https://api.openai.com/v1/chat/completions/": "https://api.openai.com/v1/chat/completions",
		"https://x.example.com":                       "https://x.example.com/v1/chat/completions",
	}
	for in, want := range cases {
		if got := aiVisionChatURL(in); got != want {
			t.Fatalf("aiVisionChatURL(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTestAIVision(t *testing.T) {
	svc := ConfigService{}
	srv := fakeOpenAI(t, "pong", http.StatusOK, nil)
	if err := svc.TestAIVision(AIVisionConfig{BaseURL: srv.URL, APIKey: "k", Model: "m"}); err != nil {
		t.Fatalf("测试连通性失败: %v", err)
	}
	srv2 := fakeOpenAI(t, "", http.StatusUnauthorized, nil)
	if err := svc.TestAIVision(AIVisionConfig{BaseURL: srv2.URL, APIKey: "bad", Model: "m"}); err == nil {
		t.Fatal("鉴权失败应返回错误")
	}
}
