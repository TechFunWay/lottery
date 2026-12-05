package handlers

import (
	"testing"
	"time"
)

func TestAIVisionRateLimiter(t *testing.T) {
	limiter := newAIVisionRateLimiter(2, time.Minute)
	if !limiter.Allow(1) || !limiter.Allow(1) {
		t.Fatal("前两次请求应通过")
	}
	if limiter.Allow(1) {
		t.Fatal("第三次请求应被限流")
	}
	if !limiter.Allow(2) {
		t.Fatal("不同用户应独立限流")
	}
}
