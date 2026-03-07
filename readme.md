# 🚦 Rate Limiter

A rate limiting middleware built with Go that restricts how many requests an IP can make per route, using the Token Bucket algorithm.

> This project was built to get familiar with concurrency in Go using goroutines, channels, and mutexes.

---

## 🚀 Tech Stack

- **[Go](https://go.dev/)** — Main programming language
- **[Gin](https://github.com/gin-gonic/gin)** — HTTP web framework
- **[golang.org/x/time/rate](https://pkg.go.dev/golang.org/x/time/rate)** — Official Go Token Bucket implementation
- **[sync.Mutex](https://pkg.go.dev/sync#Mutex)** — Native Go concurrency primitive

---

## 📁 Project Structure

```
rate-limiter/
├── main.go
├── go.mod
└── middleware/
    └── ratelimit.go
```

---

## ⚙️ Getting Started

### Prerequisites

- [Go 1.21+](https://go.dev/dl/) installed

### Installation

```bash
# Clone the repository
git clone https://github.com/your-username/rate-limiter.git
cd rate-limiter

# Install dependencies
go mod tidy

# Run the server
go run main.go
```

The server will start at `http://localhost:8080`

---

## 📡 Routes

| Method | Endpoint | Limit |
|--------|----------|-------|
| `GET` | `/free` | No limit |
| `GET` | `/limited` | 5 requests per minute |
| `GET` | `/strict` | 2 requests per minute |

---

## 🖥️ Usage Examples

**Route with no limit:**
```
GET http://localhost:8080/free
```

**Route limited to 5 req/min:**
```
GET http://localhost:8080/limited
```

**Route limited to 2 req/min:**
```
GET http://localhost:8080/strict
```

**When the limit is exceeded, the API returns `429 Too Many Requests`:**
```json
{
    "error": "Too many requests",
    "message": "You have exceeded the request limit. Please try again later."
}
```

---

## ⚙️ Configuring Limits

Limits are configured in `main.go` using `NewRateLimiter(rps, burst, ttl)`:

```go
// 5 req/min → 1 token every 12 seconds, burst of 5, clean inactive IPs after 5 minutes
limitedRL := middleware.NewRateLimiter(rate.Every(12*time.Second), 5, 5*time.Minute)

// 2 req/min → 1 token every 30 seconds, burst of 2, clean inactive IPs after 5 minutes
strictRL := middleware.NewRateLimiter(rate.Every(30*time.Second), 2, 5*time.Minute)
```

| Parameter | Description |
|-----------|-------------|
| `rps` | How fast tokens are refilled (e.g. `rate.Every(12*time.Second)`) |
| `burst` | Maximum number of tokens in the bucket |
| `ttl` | How long before an inactive IP is removed from memory |

---

## 🧠 How It Works

### Token Bucket Algorithm

Each IP gets its own token bucket per route. Every request consumes one token. Tokens are refilled at a fixed rate over time. If the bucket is empty, the request is rejected with `429`.

```
IP: 192.168.0.1  →  [🪙 🪙 🪙 🪙 🪙]  ← 5 tokens available
Request 1        →  [🪙 🪙 🪙 🪙   ]  ← consumed 1
Request 2        →  [🪙 🪙 🪙      ]  ← consumed 1
...
Request 6        →  [              ]  ← 429 Too Many Requests
```

### Memory Cleanup

A background goroutine runs automatically and removes IPs that have been inactive longer than the configured `ttl`, preventing unbounded memory growth.

```
goroutine (background)
    ↓ every ttl interval
    → scans all IPs
    → deletes inactive ones
```

---

## 📚 What I Learned

- Implementing the Token Bucket algorithm in Go
- Using goroutines to run background tasks
- Using channels with `time.Ticker` for periodic execution
- Preventing race conditions with `sync.Mutex`
- Building reusable middleware with Gin
- Managing memory efficiently in long-running Go services