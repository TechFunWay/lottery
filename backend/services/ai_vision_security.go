package services

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
)

func aiVisionPrivateAllowed() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("AI_VISION_ALLOW_PRIVATE"))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

func validateAIVisionBaseURL(raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fmt.Errorf("接口地址不能为空")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("接口地址格式不正确：%w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("接口地址只支持 http 或 https")
	}
	if u.Hostname() == "" {
		return fmt.Errorf("接口地址缺少主机名")
	}
	if u.User != nil {
		return fmt.Errorf("接口地址不允许包含账号密码")
	}

	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if host == "metadata.google.internal" || host == "169.254.169.254" {
		return fmt.Errorf("接口地址指向云元数据服务，已禁止")
	}

	ips := []net.IP{}
	if ip := net.ParseIP(host); ip != nil {
		ips = append(ips, ip)
	} else {
		resolved, resolveErr := net.LookupIP(host)
		if resolveErr != nil {
			return fmt.Errorf("无法解析接口地址主机：%w", resolveErr)
		}
		ips = append(ips, resolved...)
	}
	if len(ips) == 0 {
		return fmt.Errorf("接口地址没有解析到有效 IP")
	}
	for _, ip := range ips {
		if ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
			return fmt.Errorf("接口地址指向链路本地或未指定地址，已禁止")
		}
		if !aiVisionPrivateAllowed() && (ip.IsLoopback() || ip.IsPrivate()) {
			return fmt.Errorf("默认禁止接口地址访问内网或本机；如确需自建本地模型，请设置 AI_VISION_ALLOW_PRIVATE=1")
		}
	}
	return nil
}

// ValidateAIVisionBaseURL 供配置保存入口在落库前校验接口地址。
func ValidateAIVisionBaseURL(raw string) error {
	return validateAIVisionBaseURL(raw)
}
