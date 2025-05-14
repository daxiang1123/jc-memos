package aicomment

import (
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"strings"

	"github.com/lithammer/shortuuid/v4"
	storepb "github.com/usememos/memos/proto/gen/store"
	"github.com/usememos/memos/store"
)

// Service is the AI comment service
type Service struct {
	Config *Config
	Store  *store.Store
}

// NewService creates a new AI comment service
func NewService(config *Config, store *store.Store) *Service {
	return &Service{
		Config: config,
		Store:  store,
	}
}

// ProcessMemo processes a memo and generates AI comments if needed
func (s *Service) ProcessMemo(ctx context.Context, memo *store.Memo) error {
	// Add debug logging
	slog.Info("AI Comment Service: Processing memo",
		slog.Int("memoID", int(memo.ID)),
		slog.String("content", memo.Content),
		slog.Bool("enableAIComment", s.Config.EnableAIComment))

	// Check if AI comments are enabled
	if !s.Config.EnableAIComment {
		slog.Info("AI Comment Service: AI comments are disabled")
		return nil
	}

	// Extract AI mentions from memo content
	mentions := s.extractAIMentions(memo.Content)
	fmt.Printf("AI Comment Service: Found %d mentions: %v\n", len(mentions), mentions)
	if len(mentions) == 0 {
		fmt.Printf("AI Comment Service: No mentions found, skipping\n")
		return nil
	}

	// Process each mention
	for _, mention := range mentions {
		// Add debug logging
		slog.Info("AI Comment Service: Processing mention", 
			slog.String("mention", mention),
			slog.Int("memoID", int(memo.ID)))
		
		// Get app config for the mentioned AI
		appConfig := s.Config.GetAppConfigByName(mention)
		if appConfig == nil {
			slog.Warn("AI app not found", slog.String("name", mention))
			continue
		}
		
		// Add debug logging for app config
		slog.Info("AI Comment Service: Found app config", 
			slog.String("name", appConfig.Name),
			slog.String("username", appConfig.CreatorUsername),
			slog.String("apiKey", appConfig.APIKey[:10]+"..."))

		// Get the AI user
		slog.Info("AI Comment Service: Looking for AI user", slog.String("username", appConfig.CreatorUsername))
		aiUser, err := s.Store.GetUser(ctx, &store.FindUser{
			Username: &appConfig.CreatorUsername,
		})
		if err != nil {
			slog.Error("Failed to get AI user", slog.String("username", appConfig.CreatorUsername), slog.Any("error", err))
			continue
		}
		if aiUser == nil {
			slog.Error("AI user not found", slog.String("username", appConfig.CreatorUsername))
			continue
		}
		
		// Add debug logging for AI user
		slog.Info("AI Comment Service: Found AI user", 
			slog.Int("userID", int(aiUser.ID)), 
			slog.String("username", aiUser.Username),
			slog.String("nickname", aiUser.Nickname))

		// Create Dify client
		slog.Info("AI Comment Service: Creating Dify client", 
			slog.String("baseURL", s.Config.BaseURL), 
			slog.String("apiKey", appConfig.APIKey[:10]+"..."))
		difyClient := NewDifyClient(s.Config.BaseURL, appConfig.APIKey)

		// Generate comment
		slog.Info("AI Comment Service: Generating comment", 
			slog.String("aiName", appConfig.Name), 
			slog.String("memoContent", memo.Content))
		comment, err := difyClient.GenerateComment(memo.Content, fmt.Sprintf("user-%d", memo.CreatorID))
		if err != nil {
			slog.Error("Failed to generate comment", slog.Any("error", err))
			continue
		}

		// Skip if comment is empty
		if strings.TrimSpace(comment) == "" {
			continue
		}

		// Create comment memo
		commentMemo := &store.Memo{
			UID:        shortuuid.New(), // Generate a new UID for the comment memo
			CreatorID:  aiUser.ID,
			Content:    comment,
			Visibility: memo.Visibility,
		}

		// Save comment memo
		commentMemo, err = s.Store.CreateMemo(ctx, commentMemo)
		if err != nil {
			slog.Error("Failed to create comment memo", slog.Any("error", err))
			continue
		}

		// Create relation between comment and original memo
		_, err = s.Store.UpsertMemoRelation(ctx, &store.MemoRelation{
			MemoID:        commentMemo.ID,
			RelatedMemoID: memo.ID,
			Type:          store.MemoRelationComment,
		})
		if err != nil {
			slog.Error("Failed to create memo relation", slog.Any("error", err))
			continue
		}

		// Create activity for the comment
		activity, err := s.Store.CreateActivity(ctx, &store.Activity{
			CreatorID: aiUser.ID,
			Type:      store.ActivityTypeMemoComment,
			Level:     store.ActivityLevelInfo,
			Payload: &storepb.ActivityPayload{
				MemoComment: &storepb.ActivityMemoCommentPayload{
					MemoId:        commentMemo.ID,
					RelatedMemoId: memo.ID,
				},
			},
		})
		if err != nil {
			slog.Error("Failed to create activity", slog.Any("error", err))
			continue
		}

		// Create inbox notification
		_, err = s.Store.CreateInbox(ctx, &store.Inbox{
			SenderID:   aiUser.ID,
			ReceiverID: memo.CreatorID,
			Status:     store.UNREAD,
			Message: &storepb.InboxMessage{
				Type:       storepb.InboxMessage_MEMO_COMMENT,
				ActivityId: &activity.ID,
			},
		})
		if err != nil {
			slog.Error("Failed to create inbox", slog.Any("error", err))
			continue
		}
	}

	return nil
}

// extractAIMentions extracts AI mentions from the memo content
func (s *Service) extractAIMentions(content string) []string {
	// Add debug logging
	slog.Info("AI Comment Service: Extracting AI mentions", slog.String("content", content))

	// Create a map to store unique mentions
	mentionMap := make(map[string]bool)

	// Regular expression to match @AI mentions - improved to handle Chinese characters better
	// This regex will match @ followed by any non-whitespace characters
	re := regexp.MustCompile(`@([^\s]+)`)
	matches := re.FindAllStringSubmatch(content, -1)

	// Add debug logging for matches
	slog.Info("AI Comment Service: Regex matches", slog.Any("matches", matches))
	
	// Log all configured AI apps for debugging
	fmt.Printf("AI Comment Service: Configured AI apps:\n")
	for i, appConfig := range s.Config.AppConfigs {
		fmt.Printf("  [%d] Name: '%s', Username: '%s'\n", i, appConfig.Name, appConfig.CreatorUsername)
	}

	// Extract mentions
	for _, match := range matches {
		if len(match) > 1 {
			mention := match[1]
			fmt.Printf("AI Comment Service: Checking mention: '%s' (length: %d)\n", mention, len(mention))
			
			// Debug: print each character and its code point
			fmt.Printf("AI Comment Service: Character analysis of mention:\n")
			for i, r := range mention {
				fmt.Printf("  [%d] '%c' (code point: %U)\n", i, r, r)
			}
			
			// Check if this mention corresponds to an AI app
			matched := false
			for _, appConfig := range s.Config.AppConfigs {
				fmt.Printf("AI Comment Service: Comparing with AI app: '%s' (length: %d)\n", appConfig.Name, len(appConfig.Name))
				
				// Debug: print each character and its code point for app name
				fmt.Printf("AI Comment Service: Character analysis of app name:\n")
				for i, r := range appConfig.Name {
					fmt.Printf("  [%d] '%c' (code point: %U)\n", i, r, r)
				}
				
				// Perform exact match
				if appConfig.Name == mention {
					fmt.Printf("AI Comment Service: Found exact matching AI app: '%s'\n", appConfig.Name)
					mentionMap[mention] = true
					matched = true
					break
				}
				
				// Try normalized match (remove any potential invisible characters and normalize spaces)
				normalizedMention := strings.TrimSpace(mention)
				normalizedAppName := strings.TrimSpace(appConfig.Name)
				
				// Try case-insensitive match for non-Chinese characters
				if strings.EqualFold(normalizedAppName, normalizedMention) {
					fmt.Printf("AI Comment Service: Found case-insensitive matching AI app: '%s' for mention '%s'\n", appConfig.Name, mention)
					mentionMap[mention] = true
					matched = true
					break
				}
				
				// Try substring match - check if the app name is contained in the mention or vice versa
				// This is useful for cases where the mention might include extra characters
				if strings.Contains(normalizedMention, normalizedAppName) || strings.Contains(normalizedAppName, normalizedMention) {
					fmt.Printf("AI Comment Service: Found substring matching AI app: '%s' for mention '%s'\n", appConfig.Name, mention)
					mentionMap[mention] = true
					matched = true
					break
				}
			}
			
			if !matched {
				fmt.Printf("AI Comment Service: No matching AI app found for mention: '%s'\n", mention)
			}
		}
	}

	// Convert map to slice
	mentions := make([]string, 0, len(mentionMap))
	for mention := range mentionMap {
		mentions = append(mentions, mention)
	}

	return mentions
}
