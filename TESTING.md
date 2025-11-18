# Testing Guide

## How to Test Locally Without Committing Credentials

This guide shows you how to test the example with your real credentials while keeping them safe from Git.

## Quick Start (Easiest Method)

### For Windows Users:

1. **Copy the example script**:
   ```cmd
   copy run-example.bat.example run-example.bat
   ```

2. **Edit `run-example.bat`** and add your credentials:
   ```batch
   set OPAYO_VENDOR=muslimaid
   set OPAYO_USER=i3MEDIA
   set OPAYO_PASSWORD=your-actual-password
   ```

3. **Run it**:
   ```cmd
   .\run-example.bat
   ```

✅ **Safe**: `run-example.bat` is in `.gitignore` and won't be committed!

### For Linux/Mac Users:

1. **Copy the example script**:
   ```bash
   cp run-example.sh.example run-example.sh
   chmod +x run-example.sh
   ```

2. **Edit `run-example.sh`** and add your credentials:
   ```bash
   export OPAYO_VENDOR="muslimaid"
   export OPAYO_USER="i3MEDIA"
   export OPAYO_PASSWORD="your-actual-password"
   ```

3. **Run it**:
   ```bash
   ./run-example.sh
   ```

## Alternative Methods

### Method 1: Set Environment Variables Manually

#### Windows (Command Prompt):
```cmd
set OPAYO_VENDOR=muslimaid
set OPAYO_USER=i3MEDIA
set OPAYO_PASSWORD=your-password
set OPAYO_START_DATE=11/09/2025 00:00:00
set OPAYO_END_DATE=11/09/2025 23:59:59

go run example/main.go
```

#### Windows (PowerShell):
```powershell
$env:OPAYO_VENDOR="muslimaid"
$env:OPAYO_USER="i3MEDIA"
$env:OPAYO_PASSWORD="your-password"
$env:OPAYO_START_DATE="11/09/2025 00:00:00"
$env:OPAYO_END_DATE="11/09/2025 23:59:59"

go run example/main.go
```

#### Linux/Mac:
```bash
export OPAYO_VENDOR="muslimaid"
export OPAYO_USER="i3MEDIA"
export OPAYO_PASSWORD="your-password"
export OPAYO_START_DATE="11/09/2025 00:00:00"
export OPAYO_END_DATE="11/09/2025 23:59:59"

go run example/main.go
```

### Method 2: Use .env File (Requires godotenv)

1. **Create `.env` file in root**:
   ```bash
   cp .env.example .env
   ```

2. **Edit `.env`** with your credentials:
   ```
   OPAYO_VENDOR=muslimaid
   OPAYO_USER=i3MEDIA
   OPAYO_PASSWORD=your-actual-password
   OPAYO_START_DATE=11/09/2025 00:00:00
   OPAYO_END_DATE=11/09/2025 23:59:59
   ```

3. **Install godotenv**:
   ```bash
   go get github.com/joho/godotenv
   ```

4. **Update `example/main.go`** (add at top):
   ```go
   import "github.com/joho/godotenv"
   
   func init() {
       godotenv.Load()
   }
   ```

5. **Run**:
   ```bash
   go run example/main.go
   ```

## What Gets Committed to GitHub?

### ✅ Safe to Commit (Will be pushed):
- `example/main.go` - Uses environment variables, no hardcoded credentials
- `.env.example` - Template with placeholder values
- `run-example.bat.example` - Template script
- `run-example.sh.example` - Template script
- `run-example.ps1.example` - Template script
- `.gitignore` - Protects your credentials

### ❌ Never Committed (Protected by .gitignore):
- `.env` - Your actual credentials
- `run-example.bat` - Your actual script with credentials
- `run-example.sh` - Your actual script with credentials
- `run-example.ps1` - Your actual script with credentials

## Verify What Will Be Committed

Before pushing to GitHub, check:

```bash
git status
```

You should NOT see:
- `.env`
- `run-example.bat`
- `run-example.sh`
- `run-example.ps1`

If you see any of these, they're in `.gitignore` and won't be committed.

## Testing Different Environments

### Test with Sandbox:

Edit your script or set:
```bash
# In main.go, change:
client.SetSandboxMode()  # For testing
```

### Test with Live:

```bash
# In main.go, change:
client.SetLiveMode()  # For production
```

## Expected Output

When running successfully:

```
Running Opayo example...
Started: [2025-11-18 20:18:10]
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

Completed: [2025-11-18 20:18:11]
```

## Troubleshooting

### Error: "OPAYO_VENDOR, OPAYO_USER, and OPAYO_PASSWORD environment variables are required"

**Cause**: Environment variables not set.

**Solution**: Make sure you set the variables before running, or use one of the script methods above.

### No transactions found

**Possible causes**:
1. No settlements in the date range
2. Wrong credentials
3. Using sandbox mode but need live mode (or vice versa)

**Solution**: 
- Check your date range
- Verify credentials
- Switch between `SetLiveMode()` and `SetSandboxMode()`

### Script won't run on Windows

**For PowerShell execution policy error**:
```powershell
# Run as Administrator
Set-ExecutionPolicy -ExecutionPolicy RemoteSigned -Scope CurrentUser
```

Or just use the `.bat` file instead:
```cmd
.\run-example.bat
```

## Summary

1. ✅ Copy `run-example.bat.example` to `run-example.bat`
2. ✅ Add your real credentials to `run-example.bat`
3. ✅ Run `.\run-example.bat`
4. ✅ Your credentials stay local (protected by `.gitignore`)
5. ✅ Push to GitHub safely - no credentials will be committed!
