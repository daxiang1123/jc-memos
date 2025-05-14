package v1

import (
	"context"
	"log/slog"

	"github.com/usememos/memos/internal/aicomment"
	v1pb "github.com/usememos/memos/proto/gen/api/v1"
	"github.com/usememos/memos/store"
)

// AICommentService is the interface for the AI comment service
type AICommentService interface {
	ProcessMemo(ctx context.Context, memo *v1pb.Memo) error
}

// aiCommentServiceImpl is the implementation of AICommentService
type aiCommentServiceImpl struct {
	aiService *aicomment.Service
	apiService *APIV1Service
}

// NewAICommentService creates a new AI comment service
func NewAICommentService(aiService *aicomment.Service, apiService *APIV1Service) AICommentService {
	return &aiCommentServiceImpl{
		aiService: aiService,
		apiService: apiService,
	}
}

// ProcessMemo processes a memo and generates AI comments if needed
func (s *aiCommentServiceImpl) ProcessMemo(ctx context.Context, memo *v1pb.Memo) error {
	// Extract memo ID from name
	memoUID, err := ExtractMemoUIDFromName(memo.Name)
	if err != nil {
		slog.Error("Failed to extract memo UID", slog.Any("error", err))
		return err
	}

	// Get memo from store
	storeMemo, err := s.apiService.Store.GetMemo(ctx, &store.FindMemo{UID: &memoUID})
	if err != nil {
		slog.Error("Failed to get memo", slog.Any("error", err))
		return err
	}

	// Process memo with AI comment service
	err = s.aiService.ProcessMemo(ctx, storeMemo)
	if err != nil {
		slog.Error("Failed to process memo", slog.Any("error", err))
		return err
	}

	return nil
}
