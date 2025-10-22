package llm

import (
	"context"

	openai "github.com/sashabaranov/go-openai"
)

type OpenAIClient struct {
	api   *openai.Client
	model string
}

func NewOpenAI(apiKey, model string) *OpenAIClient {
	return &OpenAIClient{api: openai.NewClient(apiKey), model: model}
}

func (c *OpenAIClient) Chat(prompt string) (string, error) {
	resp, err := c.api.CreateChatCompletion(
		context.Background(),
		openai.ChatCompletionRequest{
			Model: c.model,
			Messages: []openai.ChatCompletionMessage{
				{Role: "user", Content: prompt},
			},
		})
	if err != nil {
		return "", err
	}
	return resp.Choices[0].Message.Content, nil
}

func (c *OpenAIClient) Embed(text string) ([]float32, error) {
	resp, err := c.api.CreateEmbeddings(
		context.Background(),
		openai.EmbeddingRequest{
			Model: openai.SmallEmbedding3,
			Input: []string{text},
		})
	if err != nil {
		return nil, err
	}
	return resp.Data[0].Embedding, nil
}
