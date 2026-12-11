package usecase

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"neyaAI/internal/controller/chat/request"
	"neyaAI/internal/controller/chat/response"
	"neyaAI/internal/infrastructure"
	"neyaAI/vo"
)

type messageUsecase struct {
	baseModel infrastructure.BaseModel
}

func NewMessageUsecase(baseModel infrastructure.BaseModel) *messageUsecase {
	return &messageUsecase{
		baseModel: baseModel,
	}
}

func (obj *messageUsecase) Message(ctx context.Context, message string) (string, error) {
	chatRequest := request.Chat{
		Model:  obj.baseModel.GetModelName(),
		Stream: false,
		Messages: []request.ChatMessage{
			{
				Role:    vo.MessageRole_System,
				Content: obj.baseModel.GetDescription(),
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

	apiResponse, err := http.Post(obj.baseModel.GetModelAPI(), "application/json", requestBuffer)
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
