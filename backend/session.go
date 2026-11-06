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
	if len(token) != 64 {
		return false, nil
	}
	sum := sha256.Sum256([]byte(token))
	keyHash := hex.EncodeToString(sum[:])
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
