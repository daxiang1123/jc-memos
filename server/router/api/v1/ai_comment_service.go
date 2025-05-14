package v1

import (
	"context"
	"log/slog"

	"github.com/usememos/memos/internal/aicomment"
	"github.com/usememos/memos/store"
)

// AICommentHandler is responsible for handling AI comments
type AICommentHandler struct {
	aiService *aicomment.Service
}

// NewAICommentHandler creates a new AI comment handler
func NewAICommentHandler(s *store.Store, dataDir string) (*AICommentHandler, error) {
	// Load AI comment config
	config, err := aicomment.LoadConfig(dataDir)
	if err != nil {
		slog.Error("Failed to load AI comment config", slog.Any("error", err))
		return nil, err
	}

	// Create AI comment service
	aiService := aicomment.NewService(config, s)

	return &AICommentHandler{
		aiService: aiService,
	}, nil
}

// ProcessMemo processes a memo and generates AI comments if needed
func (h *AICommentHandler) ProcessMemo(ctx context.Context, memo *store.Memo) error {
	if h.aiService == nil {
		return nil
	}

	return h.aiService.ProcessMemo(ctx, memo)
}
