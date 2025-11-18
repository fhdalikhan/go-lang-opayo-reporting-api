# Example Usage

This example demonstrates how to use the Opayo Reporting API Go client to fetch settlement dates.

## Setup

### 1. Create `.env` File

Copy the `.env.example` from the root directory and create a `.env` file in the root:

```bash
# From the root directory
cp .env.example .env
```

### 2. Add Your Credentials

Edit `.env` and add your actual Opayo credentials:

```bash
OPAYO_VENDOR=muslimaid
OPAYO_USER=i3MEDIA
OPAYO_PASSWORD=your-actual-password
OPAYO_START_DATE=11/09/2025 00:00:00
OPAYO_END_DATE=11/09/2025 23:59:59
```

**Important**: The `.env` file is already in `.gitignore` and will NOT be committed to git.

## Running the Example

### Option 1: Using Environment Variables (Recommended)

#### On Windows (PowerShell):

```powershell
$env:OPAYO_VENDOR="muslimaid"
$env:OPAYO_USER="i3MEDIA"
$env:OPAYO_PASSWORD="your-password"
$env:OPAYO_START_DATE="11/09/2025 00:00:00"
$env:OPAYO_END_DATE="11/09/2025 23:59:59"

go run example/main.go
```

#### On Windows (Command Prompt):

```cmd
set OPAYO_VENDOR=muslimaid
set OPAYO_USER=i3MEDIA
set OPAYO_PASSWORD=your-password
set OPAYO_START_DATE=11/09/2025 00:00:00
set OPAYO_END_DATE=11/09/2025 23:59:59

go run example/main.go
```

#### On Linux/Mac:

```bash
export OPAYO_VENDOR="muslimaid"
export OPAYO_USER="i3MEDIA"
export OPAYO_PASSWORD="your-password"
export OPAYO_START_DATE="11/09/2025 00:00:00"
export OPAYO_END_DATE="11/09/2025 23:59:59"

go run example/main.go
```

### Option 2: One-Line Command

#### Windows (PowerShell):

```powershell
$env:OPAYO_VENDOR="muslimaid"; $env:OPAYO_USER="i3MEDIA"; $env:OPAYO_PASSWORD="your-password"; go run example/main.go
```

#### Linux/Mac:

```bash
OPAYO_VENDOR=muslimaid OPAYO_USER=i3MEDIA OPAYO_PASSWORD=your-password go run example/main.go
```

### Option 3: Using a .env File with godotenv (Advanced)

If you want to automatically load from `.env` file, you can use `godotenv`:

1. Install godotenv:
```bash
go get github.com/joho/godotenv
```

2. Add to the top of `main.go`:
```go
import "github.com/joho/godotenv"

func init() {
    godotenv.Load()
}
```

Then just run:
```bash
go run example/main.go
```

## Expected Output

```
Started: [2025-11-18 20:09:53]
Start Date: 11/09/2025 00:00:00
End Date: 11/09/2025 23:59:59
Vendor: muslimaid
User: i3MEDIA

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

Completed: [2025-11-18 20:09:56]
```

## Switching Between Live and Sandbox

Edit `main.go` and change:

```go
// For production
client.SetLiveMode()

// For testing
client.SetSandboxMode()
```

## Security Notes

- ✅ Never commit `.env` file to git
- ✅ Never hardcode credentials in source code
- ✅ Use environment variables for sensitive data
- ✅ The `.env` file is already in `.gitignore`
- ✅ `.env.example` is safe to commit (no real credentials)

## Troubleshooting

### Error: "OPAYO_VENDOR, OPAYO_USER, and OPAYO_PASSWORD environment variables are required"

**Solution**: Make sure you've set the environment variables before running.

### Error: "no required module provides package"

**Solution**: Run from the root directory:
```bash
cd c:/work/projects/fahad-playground/go-lang/pillar-opayo-settlements
go run example/main.go
```

Or install the module first:
```bash
go mod download
```
