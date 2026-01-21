# Rule Engine (Go)

A **config-driven, concurrent rule engine** written in Go.
The engine evaluates business rules in parallel and produces a final decision:
**ALLOW**, **REVIEW**, or **REJECT** — based on configurable policies.

The engine supports:

* Rule configuration via JSON files
* Runtime context via **command-line arguments**
* Decision thresholds via **environment variables**

---

## ✨ Features

* Concurrent rule evaluation using goroutines
* Pluggable rule architecture
* JSON-based rule configuration (multiple files)
* CLI-based context input (amount, velocity, IP)
* Environment-based decision thresholds
* Early rejection for hard-stop rules
* Clean, extensible, production-ready structure

---

## 📁 Project Structure

```
    rule-engine/
    ├── cmd/
    │   └── app/
    │       └── main.go          # CLI entry point
    ├── internal/
    │   ├── domain/
    │   │   ├── context.go       # Request context model
    │   │   └── result.go        # Rule result model
    │   ├── engine/
    │   │   └── engine.go        # Rule engine core
    │   ├── factory/
    │   │   └── rule_factory.go  # JSON → rule loader
    │   ├── rules/
    │   │   ├── amount_rule.go
    │   │   ├── ip_whitelist_rule.go
    │   │   └── velocity_rule.go
    │   └── config/
    │       └── rules/
    │           ├── amount_rules.json
    │           ├── ip_rules.json
    │           └── velocity_rules.json
    ├── go.mod
    └── README.md
```

---

## 🧩 Supported Rules

### 1. Amount Rule

Evaluates transaction amount and adds risk score.

```json
{
  "type": "AMOUNT",
  "threshold": 1000
}
```

---

### 2. IP Whitelist Rule (Hard Reject)

Rejects requests from non-whitelisted IPs.

```json
{
  "type": "IP_WHITELIST",
  "allowed_ips": ["192.168.1.10", "10.0.0.5"]
}
```

---

### 3. Velocity Rule

Detects high-frequency activity and adds score.

```json
{
  "type": "VELOCITY",
  "max_velocity": 5,
  "score": 40
}
```

---

## Configuration

### Rule Configuration

* All `.json` files inside `internal/config/rules/` are loaded automatically
* Each file may contain one or more rules
* Rules are merged at startup

---

### Environment Variables

| Variable                 | Description                           | Default |
| ------------------------ | ------------------------------------- | ------- |
| `REVIEW_SCORE_THRESHOLD` | Minimum total score to trigger REVIEW | `50`    |

Example:

```bash
export REVIEW_SCORE_THRESHOLD=70
```

---

## Running the Application

### CLI Usage

```bash
go run cmd/app/main.go \
  --amount=2000 \
  --velocity=7 \
  --ip=192.168.1.10
```

### CLI Flags

| Flag         | Description                      |
| ------------ | -------------------------------- |
| `--amount`   | Transaction amount               |
| `--velocity` | Number of actions in time window |
| `--ip`       | Client IP address                |

Use:

```bash
go run cmd/app/main.go --help
```

---

## Decision Logic

| Condition                      | Decision |
| ------------------------------ | -------- |
| Any rule returns `Reject=true` | REJECT   |
| Total score ≥ threshold        | REVIEW   |
| Otherwise                      | ALLOW    |

## Concurrency Model

* Each rule executes in its own goroutine
* Results collected via buffered channels
* Early exit on rejection
* No shared mutable state
* Leak-safe execution

## Adding a New Rule

1. Create a new rule in `internal/rules`
2. Implement `Evaluate(ctx Context) Result`
3. Extend `RuleConfig` (if needed)
4. Add case in `rule_factory.go`
5. Add JSON configuration file
