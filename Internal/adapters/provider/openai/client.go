package openai

import (
	"context"

	"harness/core/domain"

    sdk "github.com/openai/openai-go/v3"
    "github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/responses"
)


type Client struct {
	client sdk.Client 
	model string
}

func New(apiKey string, model string) (*Client) {
	return &Client{
		client: sdk.NewClient(option.WithAPIKey(apiKey)),
		model: model,
	}
}

func (c *Client) Generate(ctx context.Context, req domain.Request) (domain.Response, error) {

    // Convert domain messages to OpenAI messages(openai's go sdk struct)
    inputs := make(responses.ResponseInputParam, 0, len(req.Messages))

    for _, msg := range req.Messages {
        input := responses.ResponseInputItemParamOfMessage(
            msg.Content,
            responses.EasyInputMessageRole(msg.Role),
        )

        inputs = append(inputs, input)
    }

    // Call OpenAI API
    resp, err := c.client.Responses.New(
        ctx,
        responses.ResponseNewParams{
            Model: c.model,
            Input: responses.ResponseNewParamsInputUnion{
                OfInputItemList: inputs,
            },
            Tools: []responses.ToolUnionParam{
                responses.ToolParamOfWebSearch(responses.WebSearchToolTypeWebSearch),
            },
        },
    )

    if err != nil {
        return domain.Response{}, err
    }

    // Convert OpenAI response(the sdk struct) to my struct, domain.Response
    return domain.Response{
        Message: domain.Message{
            Role:    "assistant",
            Content: resp.OutputText(),
        },
    }, nil
}

