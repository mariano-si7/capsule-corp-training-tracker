# Capsule Corp Training Tracker (100G Gravity Chamber)

![Go](https://img.shields.io/badge/Go-Fiber_v3-00ADD8?logo=go&logoColor=white)
![Vue 3](https://img.shields.io/badge/Vue_3-Vuetify_3-4FC08D?logo=vue.js&logoColor=white)
![Firebird 5](https://img.shields.io/badge/Firebird_5-SQLite_Fallback-F05032)
![Qdrant](https://img.shields.io/badge/Qdrant-Vector_DB-DC244C)
![Redis](https://img.shields.io/badge/Redis-Sessions-DC382D?logo=redis&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker&logoColor=white)
![CI](https://github.com/mariano-si7/capsule-corp-training-tracker/actions/workflows/ci.yml/badge.svg)

Full-stack calisthenics training & progressive-overload tracker built with **Go (Fiber v3)**, **Vue 3 + Vuetify 3**, **Firebird 5** (with automatic **SQLite** fallback), **Redis 7**, and a **2-stage local RAG pipeline** powered by **Qdrant**, **Python FastAPI + FastEmbed (Bi-Encoder + Cross-Encoder)**, and **llama.cpp**.

## Live Demo

**https://capsule-corp-training-production.up.railway.app**

Deployed as a PWA on **Railway Free** ($0/month, no credit card): Docker multi-stage build (Vue frontend + Go binary), SQLite persisted on a mounted volume at `/data`, HTTPS domain, and App Sleeping enabled (the service sleeps when idle and wakes on the next request, so the first load may take a few seconds). See [DEPLOY_CLOUD.md](DEPLOY_CLOUD.md) for the full deployment guide.

---

## System Architecture

```mermaid
flowchart TD
    UI["Frontend SPA\nVue 3 + Vuetify 3 + Axios"] -->|REST JSON + Bearer Token| API["Backend API\nGo + Fiber v3 (:3000)"]
    API -->|Primary SQL\nAuto-fallback to SQLite| FB[("Firebird 5\n(:3050)")]
    API -->|Session Store| RD[("Redis 7\n(:6379)")]
    API -->|POST /embeddings & /rerank| EMB["Python FastAPI + FastEmbed\nBGE-Small + BGE-Reranker (:8000)"]
    API -->|Cosine Vector Search| QD[("Qdrant Vector DB\n(:6333)")]
    API -->|POST /v1/chat/completions| LLM["llama.cpp Local LLM\n(:8080 / :9090)"]
```

### Key Engineering Highlights
- **Layered Go Architecture (`handlers` → `service` → `repository` → `database`):** Clean separation of concerns with manual dependency injection in `main.go`.
- **2-Stage Local RAG Pipeline:**
  1. **Dense Retrieval:** Generates 384-dim embeddings (`BAAI/bge-small-en-v1.5`) and retrieves Top-10 candidates from **Qdrant** via cosine similarity.
  2. **Cross-Encoder Re-ranking:** Re-scores candidates with `BAAI/bge-reranker-base` to pass the Top-3 grounded training chunks to the local LLM (`llama.cpp`).
- **Graceful Degradation (Resilience):** Automatically falls back to **SQLite** if Firebird 5 is unavailable, in-memory vector search if Qdrant is offline, and deterministic coach feedback if `llama.cpp` is not running—making local development and CI fast and reliable.
- **Applied Security:** `bcrypt` password hashing (`PasswordHash` excluded via `json:"-"`), stateless **HMAC-SHA256** tokens verified in constant time (`hmac.Equal`), Redis-backed session store, and protected route middleware.

---

## REST API Overview

| Method | Endpoint | Auth | Description |
| :--- | :--- | :---: | :--- |
| `POST` | `/api/auth/register` | Public | Create user account (`bcrypt` hash) |
| `POST` | `/api/auth/login` | Public | Issue signed Bearer token + Redis session |
| `GET` | `/api/auth/me` | Bearer | Current authenticated user profile |
| `POST` | `/api/auth/logout` | Bearer | Invalidate active session |
| `GET / POST` | `/api/exercises` | Public / Bearer | List or add calisthenics exercises |
| `GET / POST` | `/api/workouts` | Bearer | Log individual workouts & compute progressive overload |
| `POST` | `/api/sessions/checkin` | Bearer | Multi-exercise daily check-in with AI Coach verdict |
| `GET` | `/api/sessions/history` | Bearer | Chronological training session history |
| `GET` | `/api/sessions/today` | Bearer | Current day session summary |
| `GET` | `/api/analytics/insights` | Bearer | Push/pull balance, volume delta, and plateau detection |
| `POST` | `/api/rag/ask` | Bearer | Ask Coach Goku / Vegeta grounded in `knowledge_base/` |
| `POST` | `/api/rag/reindex` | Bearer | Re-ingest Markdown manuals into Qdrant |

---

## Quick Start

### Option 1: Full Containerized Stack (Docker Compose)
```bash
docker compose up -d --build
# Open http://127.0.0.1:3000
```

### Option 2: Lightweight Local Mode (Go + Automatic SQLite Fallback)
```bash
# 1. Build frontend bundle
cd frontend && npm ci && npm run build && cd ..

# 2. Run Go backend (falls back to SQLite automatically if Firebird is stopped)
go run main.go
```

### Running the Automated Test Suite (13 Go test files)
```bash
go test -v -count=1 ./...
```
Includes tests across `database`, `handlers`, `rag`, `repository`, `service`, and root E2E (`main_test.go`).
