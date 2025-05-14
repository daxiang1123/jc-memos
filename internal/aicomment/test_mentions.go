package aicomment

import (
	"fmt"
)

// TestExtractAIMentions is a test function to verify the AI mention extraction logic
func TestExtractAIMentions() {
	// Create a test config
	config := &Config{
		BaseURL:         "https://chat.strensmind.com:16443/v1",
		EnableAIComment: true,
		AppConfigs: []AppConfig{
			{
				Name:            "夸夸小助手",
				APIKey:          "app-1s0HUASnlNcSxpzY6chi6Duj",
				CreatorUsername: "kuakua",
			},
			{
				Name:            "能量小助手",
				APIKey:          "app-08YTS8k88ADRPg7cbjd1J9pZ",
				CreatorUsername: "nengliang",
			},
		},
	}

	// Create a test service
	service := &Service{
		Config: config,
	}

	// Test cases
	testCases := []struct {
		name    string
		content string
	}{
		{
			name:    "Test with 夸夸小助手",
			content: "这是一个测试备忘录，@夸夸小助手 请给我一些积极的评价。",
		},
		{
			name:    "Test with 能量小助手",
			content: "这是另一个测试备忘录，@能量小助手 请给我一些鼓励。",
		},
		{
			name:    "Test with both assistants",
			content: "这是一个同时提及两个助手的测试，@夸夸小助手 和 @能量小助手 请给我一些评价和鼓励。",
		},
		{
			name:    "Test with no assistants",
			content: "这是一个没有提及任何助手的测试。",
		},
		{
			name:    "Test with unknown assistant",
			content: "这是一个提及未知助手的测试，@未知助手 请给我一些建议。",
		},
	}

	// Run tests
	fmt.Println("Running AI mention extraction tests...")
	for _, tc := range testCases {
		fmt.Printf("\n=== Test Case: %s ===\n", tc.name)
		fmt.Printf("Content: %s\n", tc.content)
		
		mentions := service.extractAIMentions(tc.content)
		
		fmt.Printf("Extracted mentions: %v\n", mentions)
		if len(mentions) > 0 {
			fmt.Println("✅ Successfully extracted mentions")
		} else {
			fmt.Println("❌ No mentions extracted")
		}
	}
}
