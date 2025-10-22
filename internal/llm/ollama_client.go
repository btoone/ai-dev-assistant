package llm

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

type OllamaClient struct {
	BaseURL string
	Model   string
}

func NewOllama(model string) *OllamaClient {
	return &OllamaClient{
		BaseURL: "http://localhost:11434",
		Model:   model,
	}
}

func (c *OllamaClient) Chat(prompt string) (string, error) {
	body := map[string]string{
		"model":  c.Model,
		"prompt": prompt,
	}
	b, _ := json.Marshal(body)

	resp, err := http.Post(c.BaseURL+"/api/generate", "application/json", bytes.NewBuffer(b))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	// Ollama streams responses line-by-line JSON
	var sb strings.Builder
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		var chunk struct {
			Response string `json:"response"`
			Done     bool   `json:"done"`
		}
		_ = json.Unmarshal(scanner.Bytes(), &chunk)
		sb.WriteString(chunk.Response)
		if chunk.Done {
			break
		}
	}
	if err := scanner.Err(); err != nil && err != io.EOF {
		return "", err
	}
	return sb.String(), nil
}

func (c *OllamaClient) Embed(text string) ([]float32, error) {
	body := map[string]string{
		"model": c.Model,
		"input": text,
	}
	b, _ := json.Marshal(body)

	resp, err := http.Post(c.BaseURL+"/api/embeddings", "application/json", bytes.NewBuffer(b))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var res struct {
		Embedding []float32 `json:"embedding"`
	}
	err = json.NewDecoder(resp.Body).Decode(&res)
	return res.Embedding, err
}
