package openai

import (
	"context"
	"fmt"
	
	"harness/core/domain"
	"harness/core/ports"

    sdk "github.com/openai/openai-go/v3"
    "github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/responses"
)


type Client struct {
	proClient sdk.Client 
	model string
}

func New(apiKey string, model string) (*Client) {
	return &Clinet{
		proClient: sdk.NewClinet(option.WithAPIKey(apiKey)),
		model: model,
	}
}

func (c *Client) Generate(ctx context.Context, prompt string) (string, error) {

    resp, err := c.proClient.Responses.New(
        ctx,
        responses.ResponseNewParams{
            Model: c.model,
            Input: responses.ResponseNewParamsInputUnion{
                OfString: sdk.String(prompt),
            },
        },
    )

    if err != nil {
        return "", err
    }

    return resp.OutputText(), nil
}

