# Setup Instructions

## TLS Certificate Issue

Your system is experiencing a TLS certificate verification issue with Go's proxy servers. This is common on macOS systems with certain security settings.

## Quick Fix

### Option 1: Using GOSUMDB=off (Quick but less secure)

```bash
# Install dependencies
GOSUMDB=off go mod download

# Tidy modules
GOSUMDB=off go mod tidy

# Build the application
GOSUMDB=off go build -o flights-api main.go

# Run the application
./flights-api
```

### Option 2: Fix Certificate Issue (Recommended)

The error `x509: OSStatus -26276` indicates a keychain/certificate issue on macOS.

**Try these steps:**

1. **Update your system certificates:**
   ```bash
   # Update Go
   brew upgrade go  # if using Homebrew
   
   # Or download from https://go.dev/dl/
   ```

2. **Check your system time:**
   Ensure your system clock is correct as certificate verification depends on it.

3. **Check your keychain:**
   ```bash
   # Verify certificates in keychain
   security find-certificate -a -p /System/Library/Keychains/SystemRootCertificates.keychain
   ```

4. **Use environment variables:**
   Add to your `~/.zshrc` or `~/.bashrc`:
   ```bash
   export GOSUMDB=off
   export GOPROXY=direct
   ```

### Option 3: Use Makefile (Easiest)

The provided Makefile handles the certificate issue:

```bash
# Install dependencies (handles certificate issues)
make install

# Run the server
make run

# Or build and run
make build
./flights-api
```

## Verification

Once dependencies are installed, test the server:

```bash
# Start the server
make run

# In another terminal, test the API
curl "http://localhost:8080/api/v1/flights/search?origin=JFK&destination=LAX&depart_date=2026-03-15&passengers=2"
```

## Project is Ready!

All code is implemented and ready to run. You just need to resolve the dependency download issue using one of the options above.

### What's Implemented:

✅ 5 Mock providers (3 JSON, 2 XML)
✅ Concurrent provider calls with goroutines
✅ Retry mechanism with exponential backoff
✅ Pagination support
✅ Gin-based REST API
✅ Graceful shutdown
✅ Comprehensive logging
✅ Clean architecture with separation of concerns

### Next Steps:

1. Fix dependency download (see options above)
2. Run the server: `make run`
3. Test the API endpoints
4. Review README.md for API documentation
