package services

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const aiVisionSecretPrefix = "enc:v1:"

var aiVisionCryptoState = struct {
	sync.Mutex
	key []byte
}{}

// InitAIVisionCrypto 初始化 AI 视觉密钥的本地加密密钥。
// 密钥保存在数据目录的隐藏文件中，权限 0600；数据库只保存加密后的 API Key。
func InitAIVisionCrypto(dataDir string) error {
	if strings.TrimSpace(dataDir) == "" {
		dataDir = "./data"
	}
	keyPath := filepath.Join(dataDir, ".ai_vision_key")

	aiVisionCryptoState.Lock()
	defer aiVisionCryptoState.Unlock()

	if key, err := os.ReadFile(keyPath); err == nil {
		if len(key) != 32 {
			return fmt.Errorf("AI 视觉加密密钥文件无效：%s", keyPath)
		}
		if err := os.Chmod(keyPath, 0o600); err != nil {
			return fmt.Errorf("修正 AI 视觉加密密钥权限失败：%w", err)
		}
		aiVisionCryptoState.key = append([]byte(nil), key...)
		return nil
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("读取 AI 视觉加密密钥失败：%w", err)
	}

	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return fmt.Errorf("创建 AI 视觉加密目录失败：%w", err)
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return fmt.Errorf("生成 AI 视觉加密密钥失败：%w", err)
	}
	f, err := os.OpenFile(keyPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		if os.IsExist(err) {
			existing, readErr := os.ReadFile(keyPath)
			if readErr != nil {
				return fmt.Errorf("读取 AI 视觉加密密钥失败：%w", readErr)
			}
			if len(existing) != 32 {
				return fmt.Errorf("AI 视觉加密密钥文件无效：%s", keyPath)
			}
			aiVisionCryptoState.key = append([]byte(nil), existing...)
			return nil
		}
		return fmt.Errorf("写入 AI 视觉加密密钥失败：%w", err)
	}
	defer f.Close()
	if _, err := f.Write(key); err != nil {
		return fmt.Errorf("写入 AI 视觉加密密钥失败：%w", err)
	}
	aiVisionCryptoState.key = key
	return nil
}

func aiVisionCryptoKey() ([]byte, error) {
	aiVisionCryptoState.Lock()
	defer aiVisionCryptoState.Unlock()
	if len(aiVisionCryptoState.key) != 32 {
		return nil, errors.New("AI 视觉加密尚未初始化")
	}
	return append([]byte(nil), aiVisionCryptoState.key...), nil
}

func encryptAIVisionSecret(plain string) (string, error) {
	if plain == "" {
		return "", nil
	}
	key, err := aiVisionCryptoKey()
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nil, nonce, []byte(plain), nil)
	return aiVisionSecretPrefix + base64.RawStdEncoding.EncodeToString(append(nonce, sealed...)), nil
}

func decryptAIVisionSecret(value string) (string, error) {
	if !strings.HasPrefix(value, aiVisionSecretPrefix) {
		return value, nil
	}
	key, err := aiVisionCryptoKey()
	if err != nil {
		return "", err
	}
	raw, err := base64.RawStdEncoding.DecodeString(strings.TrimPrefix(value, aiVisionSecretPrefix))
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", errors.New("AI 视觉加密数据无效")
	}
	nonce, ciphertext := raw[:gcm.NonceSize()], raw[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func isAIVisionSecretEncrypted(value string) bool {
	return strings.HasPrefix(value, aiVisionSecretPrefix)
}
