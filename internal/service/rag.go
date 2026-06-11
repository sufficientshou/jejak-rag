package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/googleai"
	"github.com/tmc/langchaingo/schema"
	"github.com/tmc/langchaingo/textsplitter"

	"jejak-rag/internal/repository"
)

type RAGService struct {
	vectorStore repository.VectorStore
	llm         llms.Model
}

func NewRAGService(vectorStore repository.VectorStore, geminiAPIKey string) *RAGService {
	llm, _ := googleai.New(context.Background(), googleai.WithAPIKey(geminiAPIKey), googleai.WithDefaultModel("gemini-2.0-flash"))
	return &RAGService{
		vectorStore: vectorStore,
		llm:         llm,
	}
}

func (s *RAGService) Ingest(ctx context.Context, content string, metadata map[string]any) error {
	splitter := textsplitter.NewRecursiveCharacter(
		textsplitter.WithChunkSize(1000),
		textsplitter.WithChunkOverlap(200),
	)

	chunks, err := splitter.SplitText(content)
	if err != nil {
		return fmt.Errorf("splitting text: %w", err)
	}

	docs := make([]schema.Document, len(chunks))
	for i, chunk := range chunks {
		docs[i] = schema.Document{
			PageContent: chunk,
			Metadata:    metadata,
		}
	}

	return s.vectorStore.AddDocuments(ctx, docs)
}

func (s *RAGService) Query(ctx context.Context, question string, topK int) (string, error) {
	if topK <= 0 {
		topK = 5
	}

	docs, err := s.vectorStore.SimilaritySearch(ctx, question, topK)
	if err != nil {
		return "", fmt.Errorf("similarity search: %w", err)
	}

	contextParts := make([]string, len(docs))
	for i, doc := range docs {
		contextParts[i] = doc.PageContent
	}
	retrievedContext := strings.Join(contextParts, "\n\n---\n\n")

	prompt := fmt.Sprintf(
		"Berdasarkan konteks berikut, jawab pertanyaan dengan akurat dan ringkas.\n\nKonteks:\n%s\n\nPertanyaan: %s\n\nJawaban:",
		retrievedContext,
		question,
	)

	response, err := llms.GenerateFromSinglePrompt(ctx, s.llm, prompt)
	if err != nil {
		return "", fmt.Errorf("generating response: %w", err)
	}

	return response, nil
}
