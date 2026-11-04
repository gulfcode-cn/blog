package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/json/v2"
	"fmt"
	"os"

	"golang.org/x/crypto/argon2"
)

type passwordRecord struct {
	Salt    []byte `json:"salt"`
	Hash    []byte `json:"hash"`
	Time    uint32 `json:"time"`
	Memory  uint32 `json:"memory"`
	Threads uint8  `json:"threads"`
}

func savePasswordRecord(path string, record passwordRecord) error {
	data, err := json.Marshal(record)
	if err != nil {
		return fmt.Errorf("encode password record: %w", err)
	}
	err = os.WriteFile(path, data, 0o600)
	if err != nil {
		return fmt.Errorf("write password record: %w", err)
	}
	return nil
}

func loadPasswordRecord(path string) (passwordRecord, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return passwordRecord{}, fmt.Errorf("read password record: %w", err)
	}
	var record passwordRecord
	err = json.Unmarshal(data, &record, json.RejectUnknownMembers(true))
	if err != nil {
		return passwordRecord{}, fmt.Errorf("decode password record: %w", err)
	}
	// 本实验只接受这一组参数；校验通过后才能用于 Argon2 计算。
	if len(record.Hash) != 32 || len(record.Salt) != 16 ||
		record.Time != 2 || record.Memory != 19*1024 || record.Threads != 1 {
		return passwordRecord{}, fmt.Errorf("invalid password record")
	}
	return record, nil
}

func main() {
	// Args[0] 是程序名，后面才是命令行参数。
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 || len(args) > 2 {
		return fmt.Errorf("usage: go run . init | go run . check [sample-password]")
	}
	// 路径相对于运行目录；旧 password.txt 保留，不覆盖。
	const path = "password-record.json"
	// 仅用于学习实验；命令行参数也只用于测试样例密码。
	const samplePassword = "learning-only-password"

	switch args[0] {
	case "init":
		if len(args) != 1 {
			return fmt.Errorf("usage: go run . init")
		}
		record := passwordRecord{
			Salt:    make([]byte, 16),
			Time:    2,
			Memory:  19 * 1024,
			Threads: 1,
		}
		rand.Read(record.Salt)
		record.Hash = argon2.IDKey(
			[]byte(samplePassword), record.Salt,
			record.Time, record.Memory, record.Threads, 32,
		)
		if err := savePasswordRecord(path, record); err != nil {
			return err
		}
		fmt.Printf("saved sample password record: %s\n", path)
		return nil

	case "check":
		inputPassword := samplePassword
		if len(args) == 2 {
			inputPassword = args[1]
		}
		// 验证只读取旧记录，不生成盐，也不写文件。
		record, err := loadPasswordRecord(path)
		if err != nil {
			return err
		}
		candidateHash := argon2.IDKey(
			[]byte(inputPassword), record.Salt,
			record.Time, record.Memory, record.Threads, uint32(len(record.Hash)),
		)
		matched := subtle.ConstantTimeCompare(record.Hash, candidateHash) == 1
		fmt.Printf("password matches: %t\n", matched)
		return nil

	default:
		return fmt.Errorf("unknown mode %q: use init or check", args[0])
	}
}
