package main

import (
	"log"
	"time"
)

func main() {
	createAtTs, _ := time.Parse("2006-01-02T15:04:05.999Z07:00", "2025-12-11T06:37:11Z")
	log.Printf("createAtTs: %v", createAtTs)
	expiredTs := time.Now().Add(-time.Duration(180) * time.Hour * 24)
	log.Printf("expiredTs: %v", expiredTs)
	if createAtTs.Before(expiredTs) {
		log.Printf("expiredTs: %v", expiredTs)
		log.Println("expired")
		return
	}
}
