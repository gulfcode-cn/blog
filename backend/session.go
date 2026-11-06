package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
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
