package ollama

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"neyaAI/config"
	"neyaAI/internal/entity/request"
	"neyaAI/internal/entity/response"
	"neyaAI/internal/infrastructure"
	"neyaAI/vo"
)

type Control struct {
	cfg *config.Config
}

func NewOllama(cfg *config.Config) infrastructure.BaseModel {
	return &Control{
		cfg: cfg,
	}
}

func (obj *Control) Message(ctx context.Context, message string) (string, error) {
	chatRequest := request.Chat{
		Model:  obj.cfg.ModelName,
		Stream: false,
		Messages: []request.ChatMessage{
			{
				Role:    vo.MessageRole_System,
				Content: fmt.Sprintf("Твое имя - %s. %s", obj.cfg.Agent.Name, obj.cfg.Agent.Description),
			},
			{
				Role:    vo.MessageRole_User,
				Content: message,
			},
		},
	}

	requestMarshalled, err := json.Marshal(&chatRequest)
	fmt.Println(string(requestMarshalled))
	if err != nil {
		return "", err
	}

	requestBuffer := bytes.NewBuffer(requestMarshalled)

	apiResponse, err := http.Post(obj.cfg.ModelAPI, "application/json", requestBuffer)
	if err != nil {
		return "", err
	}
	defer apiResponse.Body.Close()

	responseContent, err := io.ReadAll(apiResponse.Body)
	if err != nil {
		return "", err
	}

	var chatResponse response.Chat
	err = json.Unmarshal(responseContent, &chatResponse)
	if err != nil {
		return "", err
	}

	fmt.Println(chatResponse.Message.Content)

	return chatResponse.Message.Content, nil
}
