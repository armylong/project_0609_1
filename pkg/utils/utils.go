package utils

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
	"sync"
	"time"
)

var (
	counter int64
	mu      sync.Mutex
)

func GenerateOrderNo(prefix string) string {
	mu.Lock()
	counter++
	mu.Unlock()

	now := time.Now()
	return fmt.Sprintf("%s%s%04d%06d", prefix, now.Format("20060102"), now.Format("150405"), counter%10000)
}

func HashPassword(password string) string {
	h := sha256.New()
	h.Write([]byte(password))
	salt := "erp-system-salt-2024"
	h.Write([]byte(salt))
	return hex.EncodeToString(h.Sum(nil))
}

func VerifyPassword(password, hash string) bool {
	return HashPassword(password) == hash
}

func GenerateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, length)
	for i := range result {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		result[i] = charset[n.Int64()]
	}
	return string(result)
}

func FormatAmount(amount float64) string {
	return fmt.Sprintf("%.2f", amount)
}

func ParseAmount(s string) float64 {
	var f float64
	fmt.Sscanf(s, "%f", &f)
	return f
}

type Snowflake struct {
	mu        sync.Mutex
	timestamp int64
	sequence  int64
}

var snowflake *Snowflake

func InitSnowflake() {
	snowflake = &Snowflake{}
}

func GetSnowflakeID() int64 {
	if snowflake == nil {
		InitSnowflake()
	}
	return snowflake.Generate()
}

const (
	epoch        = int64(1704067200000)
	nodeBits     = uint8(10)
	sequenceBits = uint8(12)
	maxSequence  = int64(-1) ^ (int64(-1) << sequenceBits)
	nodeShift    = sequenceBits
	timestampShift = sequenceBits + nodeBits
	nodeID       = int64(1)
)

func (s *Snowflake) Generate() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UnixMilli()
	if now == s.timestamp {
		s.sequence = (s.sequence + 1) & maxSequence
		if s.sequence == 0 {
			for now <= s.timestamp {
				now = time.Now().UnixMilli()
			}
		}
	} else {
		s.sequence = 0
	}

	s.timestamp = now
	id := ((now - epoch) << timestampShift) | (nodeID << nodeShift) | s.sequence
	return id
}

func GetCurrentTime() string {
	return time.Now().Format("2006-01-02 15:04:05")
}

func GetDateOnly() string {
	return time.Now().Format("2006-01-02")
}

func InStringSlice(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func UniqueStringSlice(slice []string) []string {
	seen := make(map[string]bool)
	result := make([]string, 0)
	for _, s := range slice {
		if !seen[s] {
			seen[s] = true
			result = append(result, s)
		}
	}
	return result
}
