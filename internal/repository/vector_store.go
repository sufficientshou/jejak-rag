package repository

import (
	"context"
	"fmt"
	"net/url"

	"github.com/tmc/langchaingo/embeddings"
	"github.com/tmc/langchaingo/llms/googleai"
	"github.com/tmc/langchaingo/schema"
	"github.com/tmc/langchaingo/vectorstores"
	"github.com/tmc/langchaingo/vectorstores/qdrant"
)

type VectorStore interface {
	AddDocuments(ctx context.Context, docs []schema.Document) error
	SimilaritySearch(ctx context.Context, query string, numDocuments int) ([]schema.Document, error)
}

type QdrantStore struct {
	store vectorstores.VectorStore
}

func NewQdrantStore(qdrantURL, collectionName, geminiAPIKey string) (*QdrantStore, error) {
	parsedURL, err := url.Parse(qdrantURL)
	if err != nil {
		return nil, fmt.Errorf("parsing qdrant url: %w", err)
	}

	llm, err := googleai.New(context.Background(), googleai.WithAPIKey(geminiAPIKey))
	if err != nil {
		return nil, err
	}

	embedder, err := embeddings.NewEmbedder(llm)
	if err != nil {
		return nil, err
	}

	store, err := qdrant.New(
		qdrant.WithURL(*parsedURL),
		qdrant.WithCollectionName(collectionName),
		qdrant.WithEmbedder(embedder),
	)
	if err != nil {
		return nil, err
	}

	return &QdrantStore{store: store}, nil
}

func (q *QdrantStore) AddDocuments(ctx context.Context, docs []schema.Document) error {
	_, err := q.store.AddDocuments(ctx, docs)
	return err
}

func (q *QdrantStore) SimilaritySearch(ctx context.Context, query string, numDocuments int) ([]schema.Document, error) {
	return q.store.SimilaritySearch(ctx, query, numDocuments)
}
