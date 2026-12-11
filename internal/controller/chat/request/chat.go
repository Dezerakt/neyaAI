package request

import "neyaAI/vo"

type Chat struct {
	Model    string        `json:"model"`
	Messages []ChatMessage `json:"messages"`
	Stream   bool          `json:"stream"`
}

type ChatMessage struct {
	Role    vo.MessageRole `json:"role"`
	Content string         `json:"content"`
}
