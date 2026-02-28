# 🔍 CodeReview — Real-Time Collaborative Code Review Platform

A production-ready, self-hosted code review platform built using a microservices architecture.

It enables:

- Collaborative code reviews
- Automated static code analysis
- Real-time notifications
- Event-driven processing
- Clean service isolation

---

# 🏗️ System Architecture

The platform follows a decoupled microservices architecture with asynchronous event processing.

## High-Level Flow

- Client → API Gateway (HTTP + WebSocket)
- Gateway → gRPC services
- Review Service → RabbitMQ events
- Analysis Service → async processing
- Notification Service → real-time WebSocket broadcast

---

# 🛠️ Tech Stack

| Layer | Technology | Purpose |
|-------|------------|----------|
| Backend | Go 1.23 | High-performance microservices |
| Frontend | Vue.js 3 + TypeScript + Tailwind CSS v4 | Reactive SPA |
| Database | MySQL 8.0 | Relational persistence (Raw SQL) |
| Messaging | RabbitMQ 3 | Event-driven async processing |
| IPC | gRPC | Service-to-service communication |
| Real-time | WebSocket | Live updates |
| Auth | JWT (HMAC-SHA256) + bcrypt | Stateless authentication |
| Orchestration | Docker Compose | Local infrastructure |

---

# 📁 Project Structure

```
code-review/
│
├── docker-compose.yml
│
├── backend/
│   ├── cmd/
│   │   ├── user-service/
│   │   ├── review-service/
│   │   ├── analysis-service/
│   │   ├── notification-service/
│   │   └── gateway/
│   │
│   ├── internal/
│   │   ├── database/
│   │   ├── rabbitmq/
│   │   ├── user/
│   │   ├── review/
│   │   ├── analysis/
│   │   ├── notification/
│   │   └── gateway/
│   │
│   ├── pkg/
│   │   ├── auth/
│   │   └── config/
│   │
│   └── proto/
│
└── frontend/
    ├── src/
    │   ├── stores/
    │   ├── views/
    │   ├── components/
    │   └── composables/
```

---

# 🚀 Getting Started

## Prerequisites

- Go ≥ 1.21
- Node.js ≥ 18
- Docker + Docker Compose

---

## 1. Start Infrastructure

```bash
docker-compose up -d
```

This starts:

- MySQL → localhost:3306
- RabbitMQ → localhost:5672
- RabbitMQ Management UI → http://localhost:15672

---

## 2. Start Backend Services

Run each service in separate terminals:

```bash
cd backend

go run ./cmd/user-service/
go run ./cmd/review-service/
go run ./cmd/analysis-service/
go run ./cmd/notification-service/
go run ./cmd/gateway/
```

---

## 3. Start Frontend

```bash
cd frontend
npm install
npm run dev
```

Open:

```
http://localhost:5173
```

---

# 🔐 Environment Variables

| Variable | Default |
|----------|----------|
| DB_HOST | localhost |
| DB_PORT | 3306 |
| DB_USER | codereview |
| DB_PASSWORD | codereview123 |
| DB_NAME | codereview |
| RABBITMQ_URL | amqp://guest:guest@localhost:5672/ |
| JWT_SECRET | supersecretkey |
| USER_SERVICE_ADDR | localhost:50051 |
| REVIEW_SERVICE_ADDR | localhost:50052 |
| NOTIFICATION_SERVICE_ADDR | localhost:50054 |
| GATEWAY_PORT | 8080 |

---

# 🔌 API Endpoints

Base URL:

```
http://localhost:8080
```

---

## Auth (Public — /o)

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | /o/register | Register user |
| POST | /o/login | Login & receive JWT |

---

## Reviews (Protected — /r)

Header:

```
Authorization: Bearer <token>
```

| Method | Endpoint |
|--------|----------|
| GET | /r/reviews |
| POST | /r/reviews |
| GET | /r/reviews/:id |
| PUT | /r/reviews/:id/status |
| GET | /r/reviews/:id/comments |
| POST | /r/reviews/:id/comments |

---

## Notifications

| Method | Endpoint |
|--------|----------|
| GET | /r/notifications |
| PUT | /r/notifications/:id/read |

---

## WebSocket

```
ws://localhost:8080/ws?user_id=<USER_ID>
```

Receives real-time events such as:

- review.created
- analysis.completed
- comment.added
- notification.created

---

# 🧠 Event Flow

```mermaid
sequenceDiagram
User->>Gateway: Create Review
Gateway->>ReviewSvc: gRPC CreateReview
ReviewSvc->>RabbitMQ: publish review.created
RabbitMQ->>AnalysisSvc: consume
AnalysisSvc->>ReviewSvc: StoreAnalysisResults
AnalysisSvc->>RabbitMQ: publish analysis.completed
RabbitMQ->>NotificationSvc: consume
NotificationSvc->>Gateway: WS broadcast
```

---

# 🔬 Static Analysis Rules

The Analysis Service scans for:

- Hardcoded secrets
- Line length > 120 chars
- Deep nesting (>4 levels)
- Long functions (>50 lines)
- Debug print statements
- TODO/FIXME markers
- Magic numbers
- Trailing whitespace
- Empty catch blocks

Rules defined in:

```
backend/internal/analysis/analyzer.go
```

---

# 🗄️ Database Schema

Auto-migrated tables:

- users
- reviews
- comments
- analysis_results
- notifications

---

# 🛡️ Production Hardening

Key engineering fixes implemented:

- Manual proto.Message compatibility for custom gRPC types
- Correct protobuf + JSON struct tagging
- Strict JWT middleware validation
- WebSocket auto-reconnect logic
- Centralized configuration loader
- Raw SQL migrations (no ORM abstraction)

---

# 🏗️ Build & Verify

## Backend

```bash
cd backend
go build ./...
```

## Frontend

```bash
cd frontend
npm run build
```

---

# 📈 Future Improvements

- Per-service containerization
- CI/CD pipeline integration
- Distributed tracing
- Horizontal scaling
- RBAC support
- Code diff visualization
- Syntax highlighting engine

---

# 📄 License

MIT