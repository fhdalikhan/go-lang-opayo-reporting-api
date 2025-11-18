# Implementation Notes

## Overview

This Go service replicates the functionality of the PHP [opayo-reporting-api](https://github.com/fhdalikhan/opayo-reporting-api) library for connecting to the Opayo Reporting API to fetch settlement dates.

## Architecture

### Package Structure

```
go-lang-opayo-reporting-api/
├── opayo/                  # Main package
│   ├── client.go          # Base client and utilities
│   ├── types.go           # Data structures
│   ├── batch_detail.go    # GetBatchDetail implementation
│   ├── batch_list.go      # GetBatchList implementation
│   └── client_test.go     # Unit tests
├── example/               # Example usage
│   └── main.go
├── go.mod                 # Go module definition
├── README.md              # Documentation
└── Makefile              # Build automation
```

### Core Components

#### 1. Client (`client.go`)

Base HTTP client with:
- Live/Sandbox mode switching
- XML payload generation
- MD5 signature generation
- Date formatting utilities
- HTTP request handling

#### 2. GetBatchList (`batch_list.go`)

Main service that:
- Fetches batch lists for a date range
- Processes each batch to extract settlement dates
- Handles pagination (chunks of 50 transactions)
- Filters out refunded transactions
- Returns a map of `vendorTxCode` → `Transaction`

#### 3. GetBatchDetail (`batch_detail.go`)

Supporting service that:
- Fetches detailed transaction information for a specific batch
- Supports row-based pagination
- Returns XML document for processing

## Key Differences from PHP Implementation

### 1. Type Safety

**PHP:**
```php
$result = $opayo->send(); // Returns array
```

**Go:**
```go
result, err := opayo.Send() // Returns map[string]Transaction with error handling
```

### 2. Date Handling

**PHP:**
```php
$settlementDate = DateTimeImmutable::createFromFormat('d/m/Y H:i:s.u', $date, new \DateTimeZone('Europe/London'))->getTimestamp();
```

**Go:**
```go
settlementDate, err := ParseDate(dateStr) // Returns time.Time
```

### 3. Error Handling

**PHP:**
```php
try {
    $result = $opayo->send();
} catch (Exception $e) {
    // Handle error
}
```

**Go:**
```go
result, err := opayo.Send()
if err != nil {
    // Handle error
}
```

### 4. Configuration

**PHP:**
```php
$opayo = new I3\OpayoReportingApi\GetBatchList([
    'vendor' => $vendor,
    'user' => $user,
    'password' => $password,
    'startDate' => $startDate,
    'endDate' => $endDate,
]);
```

**Go:**
```go
config := &opayo.Config{
    Vendor:    vendor,
    User:      user,
    Password:  password,
    StartDate: startDate,
    EndDate:   endDate,
}
client, err := opayo.NewGetBatchList(config)
```

## API Flow

1. **GetBatchList.Send()** is called
2. Builds XML request with signature
3. Sends POST request to Opayo API
4. Parses XML response to extract batches
5. For each batch:
   - Extracts batch metadata (ID, settlement date, etc.)
   - Counts total transactions
   - If > 50 transactions, fetches in chunks
   - Calls **GetBatchDetail.Send()** for each chunk
6. Processes transaction XML:
   - Filters out refunded transactions
   - Extracts transaction details
   - Maps by `vendorTxCode`
7. Returns complete settlement map

## XML Structure

### Request (GetBatchList)

```xml
<vspaccess>
    <command>getBatchList</command>
    <vendor>your-vendor</vendor>
    <user>your-user</user>
    <startdate>11/09/2025 00:00:00</startdate>
    <enddate>11/09/2025 23:59:59</enddate>
    <signature>md5-hash</signature>
</vspaccess>
```

### Response (GetBatchList)

```xml
<vspaccess>
    <batches>
        <batch>
            <batchid>12345</batchid>
            <authprocessorname>SIMULATOR</authprocessorname>
            <completed>11/09/2025 14:30:00.000000</completed>
            <transactiongroups>
                <transactiongroup>
                    <currency>GBP</currency>
                    <paymentnumber>25</paymentnumber>
                </transactiongroup>
            </transactiongroups>
        </batch>
    </batches>
</vspaccess>
```

### Request (GetBatchDetail)

```xml
<vspaccess>
    <command>getBatchDetail</command>
    <vendor>your-vendor</vendor>
    <user>your-user</user>
    <batchid>12345</batchid>
    <authprocessor>SIMULATOR</authprocessor>
    <startrow>1</startrow>
    <endrow>50</endrow>
    <signature>md5-hash</signature>
</vspaccess>
```

### Response (GetBatchDetail)

```xml
<vspaccess>
    <transactions>
        <transaction>
            <vendortxcode>ORDER-12345</vendortxcode>
            <vpstxid>{ABC123-DEF456}</vpstxid>
            <started>11/09/2025 10:15:00.000000</started>
            <refunded>NO</refunded>
        </transaction>
    </transactions>
</vspaccess>
```

## Signature Generation

The signature is an MD5 hash of the XML payload including the password:

```go
elements["password"] = password
xml := CreateXML(elements)
signature := md5.Sum([]byte(xml))
```

## Testing

Run tests with:
```bash
go test ./opayo/...
```

Or use the Makefile:
```bash
make test
```

## Usage Example

See `example/main.go` for a complete working example that mirrors the PHP test script functionality.

## Dependencies

- **github.com/beevik/etree** - XML parsing and generation
  - Chosen for its simplicity and efficiency
  - Similar to PHP's SimpleXMLElement

## Future Enhancements

Potential improvements:
- [ ] Add retry logic for failed requests
- [ ] Implement request/response logging
- [ ] Add more comprehensive error types
- [ ] Support for other Opayo Reporting API commands
- [ ] Add integration tests (requires test credentials)
- [ ] Implement context support for cancellation
- [ ] Add metrics/observability hooks

## Migration from PHP

To migrate from the PHP version:

1. Replace composer dependency with Go module
2. Update configuration to use `opayo.Config` struct
3. Replace `$opayo->send()` with `client.Send()`
4. Handle errors explicitly (Go doesn't use exceptions)
5. Use `time.Time` instead of timestamps
6. Update database insertion logic to use Go database drivers

## Performance Considerations

- HTTP client reuse (single client per GetBatchList instance)
- Efficient XML parsing with etree
- Minimal memory allocations
- Concurrent batch processing possible (not implemented to match PHP behavior)

## Security Notes

- Never commit credentials to version control
- Use environment variables or secure configuration management
- API password is only used for signature generation, never sent in plain text
- HTTPS is enforced by the API URLs
