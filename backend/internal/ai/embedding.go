package ai

import (
    "context"
    "fmt"

    "github.com/sashabaranov/go-openai"
)

func GenerateEmbedding(client *openai.Client, text string) ([]float32, error) {
    req := openai.EmbeddingRequest{
        Input: []string{text},
        Model: openai.AdaEmbeddingV2,
    }

    resp, err := client.CreateEmbeddings(context.Background(), req)
    if err != nil {
        return nil, err
    }

    if len(resp.Data) == 0 {
        return nil, fmt.Errorf("no embedding returned")
    }

    return resp.Data[0].Embedding, nil
}
