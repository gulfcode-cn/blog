package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/json/v2"
	"fmt"
	"golang.org/x/crypto/argon2"
	"os"
)

type passwordRecord struct {
	Hash    []byte `json:"hash"`
	Salt    []byte `json:"salt"`
	Time    uint32 `json:"time"`
	Memory  uint32 `json:"memory"`
	Threads uint8  `json:"threads"`
}

// read password record from file in path
// input path return password json and error
func loadPasswordRecord(path string) (passwordRecord, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return passwordRecord{}, fmt.Errorf("read file failed: %w", err)
	}
	var record passwordRecord
	err = json.Unmarshal(data, &record, json.RejectUnknownMembers(true))
	if err != nil {
		return passwordRecord{}, fmt.Errorf("decode password record: %w", err)
	}
	if len(record.Hash) != 32 || len(record.Salt) != 16 ||
		record.Time != 2 || record.Memory != 19*1024 || record.Threads != 1 {
		return passwordRecord{}, fmt.Errorf("invalid password record")
	}
	return record, nil
}

// varify password
func verifyPassword(password string, record passwordRecord) bool {
	// get candidate hash
	candidateHash := argon2.IDKey([]byte(password), record.Salt,
		record.Time, record.Memory, record.Threads, uint32(len(record.Hash)))
	// verify password and printf
	matched := subtle.ConstantTimeCompare(candidateHash, record.Hash) == 1
	fmt.Printf("password matched: %t\n", matched)
	return matched
}

func initPassword(inputPassword string) (ok bool) {
	if inputPassword == "" {
		fmt.Printf("connt input air")
		return false
	}
	salt := make([]byte, 16)
	salt_len, err := rand.Read(salt)
	if salt_len != 16 && err != nil {
		fmt.Printf("error: init salt: %v", err)
		return false
	}
	hash := argon2.IDKey([]byte(inputPassword), salt, 2, 19*1024, 1, 32)
	data, err := json.Marshal(passwordRecord{
		Hash:    hash,
		Salt:    salt,
		Time:    2,
		Memory:  19 * 1024,
		Threads: 1,
	})
	if err != nil {
		fmt.Printf("error: trans passwordRecord into json data %v", err)
		return false
	}
	file, err := os.OpenFile(
		"data/admin-password.json",
		os.O_WRONLY|os.O_CREATE|os.O_EXCL,
		0o600,
	)
	if err != nil {
		fmt.Printf("error: open file %v", err)
		return false
	}
	defer func() {
		err := file.Close()
		if err != nil {
			fmt.Printf("close password file: %v\n", err)
			ok = false
		}
	}()
	if _, err = file.Write(data); err != nil {
		fmt.Printf("error: write file %v", err)
		return false
	}
	return true
}
