# Jejak RAG

Backend Retrieval-Augmented Generation (RAG) untuk memproses dan menjawab pertanyaan berdasarkan dokumen yang di-ingest.

## Tech Stack

- **Language:** Go
- **HTTP Framework:** [Fiber](https://github.com/gofiber/fiber)
- **RAG Framework:** [LangChainGo](https://github.com/tmc/langchaingo)
- **LLM & Embedding:** Google Gemini API
- **Vector Store:** [Qdrant](https://qdrant.tech)

## Project Structure

```
jejak-rag/
├── cmd/api/main.go                  # Entry point & server bootstrap
├── internal/
│   ├── delivery/http/handler.go     # REST API handlers
│   ├── repository/vector_store.go   # Qdrant vector store
│   └── service/rag.go               # RAG business logic
├── .env.example                     # Environment template
├── go.mod
└── go.sum
```

## Getting Started

### Prerequisites

- Go 1.23+
- Qdrant instance (local atau cloud)
- Google Gemini API key

### Setup

```bash
# Clone repo
git clone https://github.com/sufficientshou/jejak-rag.git
cd jejak-rag

# Copy dan isi environment variables
cp .env.example .env

# Download dependencies
go mod tidy

# Jalankan server
go run cmd/api/main.go
```

Server akan berjalan di `http://localhost:3000` (atau sesuai `APP_PORT`).

## API Endpoints

### Ingest Document

```
POST /api/v1/ingest
```

Memecah teks menjadi chunks, generate embedding, dan simpan ke Qdrant.

**Request:**
```json
{
  "content": "Isi dokumen yang ingin di-ingest...",
  "metadata": {
    "source": "nama-dokumen.pdf",
    "author": "Nama Author"
  }
}
```

**Response:** `201 Created`
```json
{
  "message": "document ingested successfully"
}
```

### Query

```
POST /api/v1/query
```

Cari dokumen relevan dan generate jawaban menggunakan Gemini.

**Request:**
```json
{
  "question": "Pertanyaan kamu di sini?",
  "top_k": 5
}
```

**Response:** `200 OK`
```json
{
  "answer": "Jawaban berdasarkan konteks dokumen..."
}
```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `APP_PORT` | Port server | `3000` |
| `GEMINI_API_KEY` | API key Google Gemini | - |
| `QDRANT_URL` | URL Qdrant instance | `http://localhost:6333` |
| `QDRANT_COLLECTION` | Nama collection Qdrant | `documents` |

## License

MIT
