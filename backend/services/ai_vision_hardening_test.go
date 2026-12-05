package services

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestTicketNumbersUnmarshalNull(t *testing.T) {
	var draw TicketDraw
	if err := json.Unmarshal([]byte(`{"main":["01",null,"03"],"extra":[]}`), &draw); err != nil {
		t.Fatalf("解析号码失败: %v", err)
	}
	if len(draw.Main) != 3 || draw.Main[0] != "01" || draw.Main[1] != "?" || draw.Main[2] != "03" {
		t.Fatalf("null 位置未保留: %#v", draw.Main)
	}
}

func TestNormalizeTicketRecognitionNullNumberNeedsReview(t *testing.T) {
	res := NormalizeTicketRecognition(&TicketRecognition{
		Game:         "大乐透",
		Issue:        "26105",
		PurchaseDate: "2026-09-14",
		Multiplier:   1,
		TotalPrice:   2,
		Draws: []TicketDraw{{
			Main:  TicketNumbers{"14", "?", "23", "24", "33"},
			Extra: TicketNumbers{"03", "11"},
		}},
	})
	if !res.NeedsReview || !res.Lines[0].NeedsReview {
		t.Fatalf("null 号码必须要求复核: %+v", res)
	}
	if !strings.Contains(res.Lines[0].Text, "?") {
		t.Fatalf("null 号码应保留为问号占位: %q", res.Lines[0].Text)
	}
	if res.ValidCount != 1 || res.InvalidCount != 0 {
		t.Fatalf("结构合法但需复核的号码不应被当成非法: %+v", res)
	}
}

func TestNormalizeTicketRecognitionAppendAmount(t *testing.T) {
	rec := &TicketRecognition{
		Game:         "大乐透",
		Issue:        "26068",
		PurchaseDate: "2026-06-20",
		Multiplier:   1,
		TotalPrice:   3,
		Append:       true,
		BetType:      "单式",
		Draws: []TicketDraw{{
			Main:  TicketNumbers{"02", "08", "19", "20", "24"},
			Extra: TicketNumbers{"05", "09"},
		}},
	}
	res := NormalizeTicketRecognition(rec)
	if !res.Append {
		t.Fatal("追加状态丢失")
	}
	for _, warning := range res.Warnings {
		if strings.Contains(warning, "票面合计") {
			t.Fatalf("追加票 3 元不应触发金额告警: %v", res.Warnings)
		}
	}

	rec.Append = false
	res = NormalizeTicketRecognition(rec)
	if !res.NeedsReview {
		t.Fatal("金额与追加状态不一致时应要求复核")
	}
}

func TestNormalizeTicketRecognitionInvalidDate(t *testing.T) {
	res := NormalizeTicketRecognition(&TicketRecognition{
		Game:         "大乐透",
		Issue:        "26105",
		PurchaseDate: "2026-02-31",
		Draws: []TicketDraw{{
			Main:  TicketNumbers{"14", "22", "23", "24", "33"},
			Extra: TicketNumbers{"03", "11"},
		}},
	})
	if res.FieldErrors["purchase_date"] == "" {
		t.Fatalf("不存在的日期应报错: %+v", res)
	}
}

func TestRecognizeTicketMultipleTickets(t *testing.T) {
	srv := fakeOpenAI(t, `{"ticket_count":2,"error":"multiple_tickets"}`, http.StatusOK, nil)
	_, err := (&ConfigService{}).RecognizeTicket(context.Background(), AIVisionConfig{
		BaseURL: srv.URL,
		APIKey:  "test-key",
		Model:   "test-vision",
	}, "aGVsbG8=", "image/jpeg")
	if err != ErrMultipleTickets {
		t.Fatalf("多票图片应返回 ErrMultipleTickets, got %v", err)
	}
}

func TestValidateAIVisionBaseURL(t *testing.T) {
	t.Setenv("AI_VISION_ALLOW_PRIVATE", "")
	if err := validateAIVisionBaseURL("http://127.0.0.1:1234/v1"); err == nil {
		t.Fatal("默认应禁止本机地址")
	}
	if err := validateAIVisionBaseURL("http://169.254.169.254/latest/meta-data"); err == nil {
		t.Fatal("应禁止云元数据地址")
	}
	t.Setenv("AI_VISION_ALLOW_PRIVATE", "1")
	if err := validateAIVisionBaseURL("http://127.0.0.1:1234/v1"); err != nil {
		t.Fatalf("显式允许后应支持本地模型: %v", err)
	}
}

func TestAIVisionSecretEncryptionRoundTrip(t *testing.T) {
	if err := InitAIVisionCrypto(t.TempDir()); err != nil {
		t.Fatalf("初始化加密失败: %v", err)
	}
	plain := "sk-test-secret-value"
	encrypted, err := encryptAIVisionSecret(plain)
	if err != nil {
		t.Fatalf("加密失败: %v", err)
	}
	if encrypted == plain || !isAIVisionSecretEncrypted(encrypted) {
		t.Fatalf("密文格式不正确: %q", encrypted)
	}
	decoded, err := decryptAIVisionSecret(encrypted)
	if err != nil || decoded != plain {
		t.Fatalf("解密失败: decoded=%q err=%v", decoded, err)
	}
	stored, err := marshalAIVisionConfig(AIVisionConfig{BaseURL: "https://example.com/v1", APIKey: plain, Model: "vision"})
	if err != nil {
		t.Fatalf("序列化配置失败: %v", err)
	}
	if strings.Contains(stored, plain) {
		t.Fatal("数据库配置中不应出现明文 Key")
	}
	cfg, ok := parseAIVisionConfigJSON(stored)
	if !ok || cfg.APIKey != plain {
		t.Fatalf("配置解密失败: %+v ok=%v", cfg, ok)
	}
}

func TestTicketPromptForbidsGuessing(t *testing.T) {
	for _, keyword := range []string{"不推测", "禁止猜号", "null", "multiple_tickets"} {
		if !strings.Contains(ticketPrompt, keyword) {
			t.Fatalf("提示词缺少关键词 %q", keyword)
		}
	}
}

func TestTestAIVisionSendsImage(t *testing.T) {
	var captured map[string]any
	srv := fakeOpenAI(t, `{"ok":true}`, http.StatusOK, &captured)
	if err := (&ConfigService{}).TestAIVision(AIVisionConfig{BaseURL: srv.URL, APIKey: "k", Model: "m"}); err != nil {
		t.Fatalf("视觉连通性测试失败: %v", err)
	}
	msgs, _ := captured["messages"].([]any)
	if len(msgs) == 0 {
		t.Fatal("请求缺少消息")
	}
	msg, _ := msgs[0].(map[string]any)
	parts, _ := msg["content"].([]any)
	hasImage := false
	for _, part := range parts {
		if p, ok := part.(map[string]any); ok && p["type"] == "image_url" {
			hasImage = true
		}
	}
	if !hasImage {
		t.Fatal("连通性测试必须发送图片")
	}
}
