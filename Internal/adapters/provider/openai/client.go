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
	model  string
}

func New(apiKey string, model string) *Client {
	return &Client{
		client: sdk.NewClient(option.WithAPIKey(apiKey)),
		model:  model,
	}
}

func (c *Client) Generate(ctx context.Context, req domain.Request) (domain.Response, error) {

	// Convert domain messages to OpenAI messages(openai's go sdk struct)
	// It does it for every Generate() because LLM usually needs whole context to answer the most recent one.
	inputs := make(responses.ResponseInputParam, 0, len(req.Messages))

	for _, msg := range req.Messages {

		switch msg.Type{
		case domain.TypeMessage:
			input := responses.ResponseInputItemParamOfMessage(
				msg.Content,
				responses.EasyInputMessageRole(msg.Role),
			)
			inputs = append(inputs, input)
		case domain.TypeToolCall:
			input := responses.ResponseInputItemParamOfFunctionCall(
				msg.Arguments,
				msg.CallID,
				msg.ToolName,
			)
			inputs = append(inputs, input)
		case domain.TypeToolResult:
			

		default:
			
		}

		input := responses.ResponseInputItemParamOfMessage(
			msg.Content,
			responses.EasyInputMessageRole(msg.Role),
		)

		responses.ResponseInputItemParamOfFunctionCall(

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

	// Convert OpenAI response(the sdk struct) to Response{} struct in domain
	messages := make([]domain.Message, 0, len(resp.Output))

	for _, item := range resp.Output {
		switch item.Type {
	
		case "message":
			msg := item.AsMessage()
	
			var content string
	
			for _, c := range msg.Content {
				if c.Type == "output_text" {
					content += c.Text
				}
			}
	
			messages = append(messages, domain.Message{
				Type:    domain.TypeMessage,
				Role:    domain.RoleAssistant,
				Content: content,
			})
	
		case "function_call":
			call := item.AsFunctionCall()
	
			messages = append(messages, domain.Message{
				Type:      domain.TypeToolCall,
				Role:      domain.RoleAssistant,
				CallID:    call.CallID,
				ToolName:  call.Name,
				Arguments: call.Arguments,
			})
		}
	}
}
