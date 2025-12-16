package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	if err := godotenv.Load(".env"); err != nil {
		log.Println("Warning: Could not load .env file")
	}

	smtpHost := os.Getenv("SMTP_HOST")
	smtpPort := os.Getenv("SMTP_PORT")

	if smtpHost == "" || smtpPort == "" {
		log.Fatal("SMTP_HOST and SMTP_PORT must be set in .env")
	}

	fmt.Println("🔍 Testing SMTP Connection...")
	fmt.Println("========================================")
	fmt.Printf("Host: %s\n", smtpHost)
	fmt.Printf("Port: %s\n", smtpPort)
	fmt.Println()

	// Test 1: DNS Resolution
	fmt.Println("1️⃣  Testing DNS resolution...")
	ips, err := net.LookupIP(smtpHost)
	if err != nil {
		log.Fatalf("❌ DNS lookup failed: %v", err)
	}
	fmt.Printf("✅ DNS resolved to: %v\n", ips)
	fmt.Println()

	// Test 2: TCP Connection
	fmt.Println("2️⃣  Testing TCP connection...")
	addr := fmt.Sprintf("%s:%s", smtpHost, smtpPort)

	conn, err := net.DialTimeout("tcp", addr, 10*time.Second)
	if err != nil {
		log.Fatalf("❌ TCP connection failed: %v\n", err)
		fmt.Println()
		fmt.Println("Possible issues:")
		fmt.Println("  - Firewall blocking port 587")
		fmt.Println("  - Antivirus blocking SMTP")
		fmt.Println("  - Network proxy/VPN interference")
		fmt.Println("  - ISP blocking SMTP ports")
		fmt.Println()
		fmt.Println("Solutions:")
		fmt.Println("  1. Try port 465 (SMTP with SSL) instead of 587")
		fmt.Println("  2. Check Windows Firewall settings")
		fmt.Println("  3. Temporarily disable antivirus")
		fmt.Println("  4. Try from a different network")
		return
	}
	defer conn.Close()

	fmt.Printf("✅ TCP connection successful to %s\n", addr)
	fmt.Println()

	fmt.Println("========================================")
	fmt.Println("✅ SMTP server is reachable!")
	fmt.Println("   Your email configuration should work.")
}
