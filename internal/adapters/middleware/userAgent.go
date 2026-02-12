package middleware

import (
	"bufio"
	"log"
	"math/rand"
	"os"
	"strings"
)

var userAgents []string

func init() {
	paths := []string{
		"useragents.txt",
	}

	for _, path := range paths {
		if _, err := os.Stat(path); err == nil {
			loadUserAgents(path)
			return
		}
	}

	log.Printf("⚠️  useragents.txt not found in expected locations (this is optional)")
}

func loadUserAgents(filename string) {
	file, err := os.Open(filename)
	if err != nil {
		log.Printf("⚠️  Gagal buka %s: %v", filename, err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		ua := strings.TrimSpace(scanner.Text())
		if ua != "" {
			userAgents = append(userAgents, ua)
		}
	}

	if err := scanner.Err(); err != nil {
		log.Printf("⚠️  Error baca %s: %v", filename, err)
	}
}

func GetUserAgent() string {
	if len(userAgents) == 0 {
		return "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36 Edg/122.0.0.0"
	}
	return userAgents[rand.Intn(len(userAgents))]
}
