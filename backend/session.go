package main

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

func (app *application) createAdminSession() (string, error) {
	randBytes := make([]byte, 32)
	rand.Read(randBytes)
	token := hex.EncodeToString(randBytes)
	sum := sha256.Sum256([]byte(token))
	keyHash := hex.EncodeToString(sum[:])
	expireTime := time.Now().Add(24 * time.Hour).Unix()
	_, err := app.db.Exec(`
		INSERT INTO admin_sessions (token_hash, expires_at)
		VALUES (?, ?);
	`, keyHash, expireTime)
	if err != nil {
		return "", fmt.Errorf("error: sqlite command %w", err)
	}
	return token, nil
}

func (app *application) validateAdminSession(token string) (bool, error) {
	keyHash, isFormatValid := hashSessionToken(token)
	if !isFormatValid {
		return false, nil
	}
	var expireTime int64
	if err := app.db.QueryRow(`
		SELECT expires_at
		FROM admin_sessions
		WHERE token_hash = ?
	`, keyHash).Scan(&expireTime); errors.Is(err, sql.ErrNoRows) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	if expireTime <= time.Now().Unix() {
		return false, nil
	}
	return true, nil
}

func (app *application) deleteAdminSession(token string) error {
	keyHash, isFormatValid := hashSessionToken(token)
	if !isFormatValid {
		return nil
	}
	if _, err := app.db.Exec(`
		DELETE
		FROM admin_sessions
		WHERE token_hash = ?
	`, keyHash); err != nil {
		return fmt.Errorf("error: delete go wrong in database %w", err)
	}
	return nil
}

// hashSessionToken 对长度为 64 的 token 文本计算 SHA-256，并返回十六进制摘要。
// 第二个返回值表示长度是否符合约定；为 false 时，调用方不应使用第一个返回值。
// 此函数不检查会话是否存在或过期。
func hashSessionToken(token string) (string, bool) {
	if len(token) != 64 {
		return "", false
	}
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:]), true
}
