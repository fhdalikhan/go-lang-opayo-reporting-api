# Opayo Reporting API - Go Client

A Go client library for connecting to the Opayo (formerly SagePay) Reporting API to fetch settlement dates and transaction details.

This is a Go port of the PHP library [opayo-reporting-api](https://github.com/fhdalikhan/opayo-reporting-api).

## Features

- ✅ Fetch batch lists with settlement dates
- ✅ Retrieve detailed transaction information
- ✅ Support for both Live and Sandbox environments
- ✅ Automatic pagination for large batches (>50 transactions)
- ✅ MD5 signature generation for secure API requests
- ✅ Timezone-aware date handling (Europe/London)

## Installation

```bash
go get github.com/fhdalikhan/go-lang-opayo-reporting-api
```

## Usage

### Basic Example

```go
package main

import (
    "fmt"
    "log"
    
    "github.com/fhdalikhan/go-lang-opayo-reporting-api/opayo"
)

func main() {
    // Create configuration
    config := &opayo.Config{
        Vendor:    "your-vendor-name",
        User:      "your-username",
        Password:  "your-password",
        StartDate: "11/09/2025 00:00:00", // dd/mm/yyyy HH:MM:SS
        EndDate:   "11/09/2025 23:59:59",
    }
    
    // Create client
    client, err := opayo.NewGetBatchList(config)
    if err != nil {
        log.Fatal(err)
    }
    
    // Set to live mode (default is sandbox)
    client.SetLiveMode()
    
    // Fetch settlements
    settlements, err := client.Send()
    if err != nil {
        log.Fatal(err)
    }
    
    // Process results
    for vendorTxCode, transaction := range settlements {
        fmt.Printf("Transaction: %s\n", vendorTxCode)
        fmt.Printf("  Settled: %s\n", transaction.Completed)
        fmt.Printf("  Batch ID: %d\n", transaction.BatchID)
    }
}
```

### Using Default Dates

If you don't specify `StartDate` and `EndDate`, the library will default to 3 days ago:

```go
config := &opayo.Config{
    Vendor:   "your-vendor-name",
    User:     "your-username",
    Password: "your-password",
    // StartDate and EndDate will be set to 3 days ago automatically
}
```

### Sandbox Mode

For testing, use sandbox mode:

```go
client.SetSandboxMode()
```

## API Reference

### Config

```go
type Config struct {
    Vendor    string // Your Opayo vendor name
    User      string // API user
    Password  string // API password
    StartDate string // Format: dd/mm/yyyy HH:MM:SS
    EndDate   string // Format: dd/mm/yyyy HH:MM:SS
}
```

### Transaction

```go
type Transaction struct {
    VendorTxCode string    // Transaction reference
    Started      time.Time // Transaction start time
    Completed    time.Time // Settlement date
    VPSTxID      string    // Opayo transaction ID
    BatchID      int       // Batch identifier
}
```

### GetBatchList

Main client for fetching settlement data:

```go
// Create new client
client, err := opayo.NewGetBatchList(config)

// Set mode
client.SetLiveMode()    // Use live API
client.SetSandboxMode() // Use sandbox API

// Set custom dates
client.SetStartDate("01/01/2025 00:00:00")
client.SetEndDate("31/01/2025 23:59:59")

// Fetch data
settlements, err := client.Send()
```

## Date Format

All dates must be in the format: `dd/mm/yyyy HH:MM:SS`

Examples:
- `11/09/2025 00:00:00`
- `31/12/2025 23:59:59`

## How It Works

1. **GetBatchList** - Fetches a list of settlement batches for the specified date range
2. **GetBatchDetail** - For each batch, retrieves detailed transaction information
3. **Pagination** - Automatically handles batches with more than 50 transactions by fetching in chunks
4. **Filtering** - Excludes refunded transactions from results

## Error Handling

The library returns detailed errors for common issues:

```go
settlements, err := client.Send()
if err != nil {
    log.Printf("Error fetching settlements: %v", err)
    // Handle error appropriately
}
```

## Comparison with PHP Version

This Go implementation provides the same functionality as the PHP version:

| Feature | PHP | Go |
|---------|-----|-----|
| GetBatchList | ✅ | ✅ |
| GetBatchDetail | ✅ | ✅ |
| Live/Sandbox modes | ✅ | ✅ |
| Signature generation | ✅ | ✅ |
| Automatic pagination | ✅ | ✅ |
| Refund filtering | ✅ | ✅ |

## Example Output

```
Started: [2025-11-18 19:06:00]
Start Date: 11/09/2025 00:00:00
End Date: 11/09/2025 23:59:59

Found 15 transactions

Settlement Record:
  Reference: ORDER-12345
  Settled Date: 2025-09-11 14:30:00
  Vendor Tx Code: ORDER-12345
  Started: 2025-09-11 10:15:00
  VPS Tx ID: {ABC123-DEF456-GHI789}
  Batch ID: 98765
  Timestamp: 1731945960
---
```

## Requirements

- Go 1.21 or higher
- Dependencies:
  - `github.com/beevik/etree` - XML parsing

## License

GPL-3.0-or-later

## Author

Fahad Ali Khan

## Related Projects

- [PHP Version](https://github.com/fhdalikhan/opayo-reporting-api) - Original PHP implementation
