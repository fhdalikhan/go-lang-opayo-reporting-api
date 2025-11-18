package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/fhdalikhan/go-lang-opayo-reporting-api/opayo"
)

func main() {
	fmt.Printf("Started: [%s]\n", time.Now().Format("2006-01-02 15:04:05"))

	// Configuration - read from environment variables
	startDate := getEnv("OPAYO_START_DATE", "11/09/2025 00:00:00")
	endDate := getEnv("OPAYO_END_DATE", "11/09/2025 23:59:59")
	vendor := getEnv("OPAYO_VENDOR", "")
	user := getEnv("OPAYO_USER", "")
	password := getEnv("OPAYO_PASSWORD", "")

	// Validate required credentials
	if vendor == "" || user == "" || password == "" {
		log.Fatal("Error: OPAYO_VENDOR, OPAYO_USER, and OPAYO_PASSWORD environment variables are required")
	}

	fmt.Printf("Start Date: %s\n", startDate)
	fmt.Printf("End Date: %s\n", endDate)
	fmt.Printf("Vendor: %s\n", vendor)
	fmt.Printf("User: %s\n", user)

	// Create config
	config := &opayo.Config{
		Vendor:    vendor,
		User:      user,
		Password:  password,
		StartDate: startDate,
		EndDate:   endDate,
	}

	// Create GetBatchList client
	opayoClient, err := opayo.NewGetBatchList(config)
	if err != nil {
		log.Fatalf("Failed to create Opayo client: %v", err)
	}

	// Set to live mode (use SetSandboxMode() for testing)
	opayoClient.SetLiveMode()

	// Fetch settlement data
	result, err := opayoClient.Send()
	if err != nil {
		log.Fatalf("Failed to fetch settlement data: %v", err)
	}

	// Process results
	fmt.Printf("\nFound %d transactions\n\n", len(result))

	for transactionReference, data := range result {
		settlementDate := data.Completed
		vendorTxCode := transactionReference

		// Handle transaction references with -S- suffix
		if strings.Contains(transactionReference, "-S-") {
			parts := strings.Split(transactionReference, "-S-")
			if len(parts) > 0 {
				transactionReference = parts[0]
			}
		}

		// Display settlement information
		fmt.Printf("Settlement Record:\n")
		fmt.Printf("  Reference: %s\n", transactionReference)
		fmt.Printf("  Settled Date: %s\n", settlementDate.Format("2006-01-02 15:04:05"))
		fmt.Printf("  Vendor Tx Code: %s\n", vendorTxCode)
		fmt.Printf("  Started: %s\n", data.Started.Format("2006-01-02 15:04:05"))
		fmt.Printf("  VPS Tx ID: %s\n", data.VPSTxID)
		fmt.Printf("  Batch ID: %d\n", data.BatchID)
		fmt.Printf("  Timestamp: %d\n", time.Now().Unix())
		fmt.Println("---")

		// Here you would typically store this data in your database
		// Example:
		// storeSettlementDate(transactionReference, settlementDate, vendorTxCode, data)
	}

	fmt.Printf("\nCompleted: [%s]\n", time.Now().Format("2006-01-02 15:04:05"))
}

// getEnv gets an environment variable with a default fallback
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// storeSettlementDate would store the settlement data in your database
// This is just a placeholder to show how you might use the data
func storeSettlementDate(ref string, settledDate time.Time, vendorTxCode string, data opayo.Transaction) {
	// Example database insert logic would go here
	// db.Exec("INSERT INTO opayo_settlement_dates ...")
}
