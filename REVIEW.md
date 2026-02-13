# mogcli Code Review

**Date:** 2026-02-13  
**Scope:** Security, concurrency, UX/UI, code quality  
**Codebase:** ~9,700 LOC (internal packages)

---

## Summary

mogcli is a well-structured Go CLI with good separation of concerns. The codebase follows Go conventions and has reasonable test coverage. However, there are security concerns around file path handling, a race condition in the circuit breaker, and several UX improvements that could be made.

**Critical Issues:** 2  
**High Severity:** 2  
**Medium Severity:** 5  
**Low Severity:** 4  

---

## Security Issues

### 🔴 CRITICAL: Path Traversal in OneDrive File Operations

**Files:**
- `internal/cmd/onedrive.go:93, 128, 133`
- `internal/config/paths.go:120-145`

**Description:**  
User-supplied file paths for OneDrive upload/download are not validated against directory traversal attacks. The `ExpandPath()` function only handles `~` expansion but does not prevent `../` sequences.

```go
// internal/cmd/onedrive.go:128
localPath, err := config.ExpandPath(strings.TrimSpace(c.LocalPath))

// internal/cmd/onedrive.go:133
content, err := os.ReadFile(localPath) //nolint:gosec // user-provided file path
```

The `nolint:gosec` comment acknowledges the risk but doesn't mitigate it.

**Attack Vector:**
```bash
# Read arbitrary files during upload
mog onedrive put ../../../etc/passwd --path /stolen.txt

# Write to arbitrary locations during download
mog onedrive get /file.txt --out ../../../tmp/malicious
```

**Recommendation:**  
Add path canonicalization and validation:

```go
func SafeExpandPath(basePath, userPath string) (string, error) {
    expanded, err := ExpandPath(userPath)
    if err != nil {
        return "", err
    }
    
    cleaned := filepath.Clean(expanded)
    absBase, _ := filepath.Abs(basePath)
    absCleaned, _ := filepath.Abs(cleaned)
    
    if !strings.HasPrefix(absCleaned, absBase) {
        return "", fmt.Errorf("path escapes base directory: %s", userPath)
    }
    
    return cleaned, nil
}
```

---

### 🔴 CRITICAL: Race Condition in Circuit Breaker

**File:** `internal/graph/circuitbreaker.go:41-55`

**Description:**  
The `IsOpen()` method reads and writes multiple fields under a single mutex lock, but there's a Time-of-Check-Time-of-Use (TOCTOU) issue. Between checking `IsOpen()` in `client.go:83` and recording success/failure, the circuit breaker state can change.

```go
// internal/graph/client.go:83-84
if c.Breaker != nil && c.Breaker.IsOpen() {
    return nil, nil, &CircuitBreakerError{}
}
// ... request happens here, breaker state can change ...
if c.Breaker != nil {
    c.Breaker.RecordSuccess()
}
```

**Impact:**  
Under high concurrency, requests may be allowed through an open breaker, or the failure count may not accurately reflect the actual error rate.

**Recommendation:**  
Use an atomic check-and-execute pattern:

```go
func (cb *CircuitBreaker) Execute(fn func() error) error {
    cb.mu.Lock()
    if cb.open && time.Since(cb.lastFailure) <= CircuitBreakerResetTime {
        cb.mu.Unlock()
        return &CircuitBreakerError{}
    }
    cb.mu.Unlock()
    
    err := fn()
    
    cb.mu.Lock()
    defer cb.mu.Unlock()
    if err != nil {
        cb.failures++
        cb.lastFailure = time.Now()
        if cb.failures >= CircuitBreakerThreshold {
            cb.open = true
        }
    } else {
        cb.failures = 0
        cb.open = false
    }
    return err
}
```

---

### 🟠 HIGH: No Validation of Pagination Token Host

**File:** `internal/cmd/pagination.go:8-26`

**Description:**  
The pagination token URL is validated for format but not for host. An attacker could inject a malicious URL as a `--page` token to redirect API calls.

```go
func normalizePageToken(raw string) (string, error) {
    // Only checks for valid URL format, not host
    if u.Scheme != "http" && u.Scheme != "https" {
        return "", usage("--page must be an absolute http(s) URL")
    }
    return u.String(), nil
}
```

The Graph client has `sameHost()` validation (line 235), but pagination tokens bypass this in `Paginate()` when passed as a full URL.

**Recommendation:**  
Validate that pagination URLs match the expected Microsoft Graph host:

```go
var allowedHosts = []string{"graph.microsoft.com"}

func normalizePageToken(raw string) (string, error) {
    // ... existing validation ...
    
    if !isAllowedHost(u.Host) {
        return "", usage("--page URL must be a Microsoft Graph URL")
    }
    return u.String(), nil
}
```

---

### 🟠 HIGH: Client Secret Visible in Process List

**File:** `internal/cmd/auth.go:70`

**Description:**  
The `--client-secret` flag accepts secrets directly on the command line, which exposes them in process listings (`ps aux`).

```go
ClientSecret    string `name:"client-secret" help:"Client secret for app-only mode"`
```

While `--client-secret-env` is provided as an alternative, users may not realize the security implications.

**Recommendation:**  
1. Add a warning when `--client-secret` is used directly
2. Consider deprecating the flag in favor of env-var-only input
3. Add interactive secret prompting when neither is provided

---

### 🟡 MEDIUM: Unvalidated Profile Names in File Paths

**Files:**
- `internal/profile/store.go:33-39`
- `internal/auth/manager.go:55-60`

**Description:**  
Profile names are used in secret key construction without strict validation. While `NormalizeName()` only trims whitespace, profile names could contain path-sensitive characters.

```go
func tokenCacheKey(profileName string) string {
    return "mog:cache:" + strings.TrimSpace(profileName)
}
```

The base64 encoding in `secretPath()` mitigates this for file paths, but profile names like `../malicious` could cause issues elsewhere.

**Recommendation:**  
Add character validation to `NormalizeName()`:

```go
func NormalizeName(name string) (string, error) {
    normalized := strings.TrimSpace(name)
    if normalized == "" {
        return "", ErrInvalidName
    }
    
    for _, r := range normalized {
        if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || 
             (r >= '0' && r <= '9') || r == '-' || r == '_') {
            return "", fmt.Errorf("%w: invalid character %q", ErrInvalidName, r)
        }
    }
    
    return normalized, nil
}
```

---

### 🟡 MEDIUM: Tokens Not Cleared from Memory

**File:** `internal/auth/manager.go`

**Description:**  
Access tokens and refresh tokens are stored in regular Go strings, which cannot be securely cleared from memory. This is a common limitation in Go, but sensitive data remains in memory longer than necessary.

**Recommendation:**  
Consider using `[]byte` for tokens and implementing a secure clear function:

```go
func secureZero(b []byte) {
    for i := range b {
        b[i] = 0
    }
}
```

---

## Concurrency Issues

### 🟡 MEDIUM: Config File Read/Write Race

**Files:**
- `internal/config/config.go:43-70` (WriteConfig)
- `internal/config/config.go:90-115` (ReadConfig)

**Description:**  
Multiple `mog` processes running concurrently could race on config file reads and writes. While atomic rename is used, there's no file locking.

```go
func WriteConfig(cfg File) error {
    // No file locking
    tmp := path + ".tmp"
    if err := os.WriteFile(tmp, b, 0o600); err != nil { ... }
    if err := os.Rename(tmp, path); err != nil { ... }
}
```

**Impact:**  
Lost updates if two processes modify profiles simultaneously.

**Recommendation:**  
Use file locking via `flock()` or a lockfile pattern for config modifications.

---

## UX Issues

### 🟡 MEDIUM: No Confirmation for Destructive Operations

**File:** `internal/cmd/onedrive.go:189`

**Description:**  
While `onedrive rm` has confirmation via `confirmDestructive()`, there's no undo mechanism and the confirmation message doesn't show file size or type.

```go
if err := confirmDestructive(ctx, flags, fmt.Sprintf("delete %s", c.Path)); err != nil {
```

**Recommendation:**  
Fetch item metadata before confirmation to show:
- File size
- Last modified date  
- Whether it's a folder (recursive delete warning)

---

### 🟢 LOW: Inconsistent Error Messages

**Files:** Various

**Description:**  
Error messages mix styles:
- `internal/graph/errors.go`: "Graph API error (404 NotFound): ..."
- `internal/auth/manager.go`: "token exchange failed (error_code): description"
- `internal/profile/store.go`: Bare sentinel errors like `ErrProfileNotFound`

**Recommendation:**  
Standardize error format across the codebase. Consider wrapping all user-facing errors through `errfmt.Format()`.

---

### 🟢 LOW: No Progress Indicator for Large File Transfers

**File:** `internal/cmd/onedrive.go:76, 133`

**Description:**  
File uploads and downloads show no progress. For large files, the CLI appears frozen.

**Recommendation:**  
Add a progress bar using a library like `github.com/schollz/progressbar/v3`:

```go
bar := progressbar.DefaultBytes(fileSize, "Uploading")
reader := progressbar.NewReader(file, bar)
```

---

### 🟢 LOW: Missing `--dry-run` Flag for Write Operations

**Files:**
- `internal/cmd/mail.go` (send)
- `internal/cmd/calendar.go` (create, update, delete)
- `internal/cmd/onedrive.go` (put, rm, mkdir)

**Description:**  
Users cannot preview what will happen before executing write operations.

**Recommendation:**  
Add `--dry-run` flag that shows what would be done without making changes.

---

### 🟢 LOW: Hard-coded Pagination Limit

**File:** `internal/cmd/onedrive.go:25`

**Description:**  
Default max of 100 items may not suit all use cases, and users might not realize there's more data.

```go
Max  int    `name:"max" default:"100" help:"Maximum items to return"`
```

**Recommendation:**  
When results are truncated, always print a hint about pagination even in non-JSON mode.

---

## Code Quality Issues

### 🟡 MEDIUM: Duplicated `decodeValuePage` Function

**Files:**
- `internal/services/calendar/service.go:82-99`
- `internal/services/mail/service.go` (similar)
- `internal/services/tasks/service.go` (similar)

**Description:**  
The same OData response parsing logic is duplicated across services.

**Recommendation:**  
Extract to a shared helper in `internal/graph/`:

```go
func DecodeODataPage(body []byte) ([]map[string]any, string, error)
```

---

### 🟡 MEDIUM: Panic-based Exit Handling

**File:** `internal/cmd/root.go:166`

**Description:**  
The CLI uses panics for exit code handling:

```go
kong.Exit(func(code int) { panic(exitPanic{code: code}) }),
```

While this is recovered, it's an unusual pattern that could confuse contributors.

**Recommendation:**  
Document this pattern clearly or refactor to use error wrapping with exit codes.

---

### 🟢 LOW: Unused `nolint` Comment Context

**File:** `internal/cmd/onedrive.go:133`

**Description:**  
The `nolint:gosec` comment acknowledges the issue but doesn't document why it's acceptable:

```go
content, err := os.ReadFile(localPath) //nolint:gosec // user-provided file path
```

**Recommendation:**  
Either fix the underlying issue or document why the risk is acceptable:

```go
//nolint:gosec // Path is validated by ExpandPath and intentionally user-controlled for CLI use
```

---

### 🟢 LOW: Missing Godoc on Exported Types

**Files:** Various

**Description:**  
Several exported types lack documentation:
- `graph.Client`
- `auth.Manager`
- `profile.Store`

**Recommendation:**  
Add Godoc comments to all exported types and functions.

---

## Positive Observations

1. **Good use of interfaces** - `authManager` and `profileStore` interfaces enable testing
2. **Atomic config writes** - Using rename for safe config updates
3. **Proper context propagation** - All operations accept `context.Context`
4. **Consistent output modes** - `--json` and `--plain` are well-implemented
5. **Good error wrapping** - `fmt.Errorf` with `%w` used consistently
6. **Circuit breaker pattern** - Protects against cascading failures
7. **Rate limit handling** - Proper retry-after and exponential backoff

---

## Recommended Priority

1. **Immediate:** Fix path traversal vulnerability in OneDrive operations
2. **High:** Address circuit breaker race condition
3. **High:** Validate pagination token hosts
4. **Medium:** Add profile name validation
5. **Medium:** Add progress indicators for file transfers
6. **Low:** Refactor duplicated code, add documentation
