package main

import (
	"crypto/subtle"
	"encoding/json/v2"
	"fmt"
	"os"

	"golang.org/x/crypto/argon2"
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
