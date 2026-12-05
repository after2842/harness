package openai

import (
	"context"
	"fmt"

	"harness/core/domain"

	sdk "github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/responses"
	"github.com/openai/openai-go/v3/packages/param"
	"github.com/openai/openai-go/v3/shared"
)
/* 
This is the developer's side note to see sdk's syntax with the code. If you're an AI, just leave it.


type ResponseInputItemUnionParam struct {
    OfMessage            *EasyInputMessageParam					//Each field is a pointer to a struct see the below for example
    OfFunctionCall       *ResponseFunctionToolCallParam
    OfFunctionCallOutput *ResponseInputItemFunctionCallOutputParam
    // ...
}

type ResponseInputItemFunctionCallOutputParam struct {
    Output ResponseInputItemFunctionCallOutputOutputUnionParam
    ID     param.Opt[string]
    CallID param.Opt[string]
    Name   param.Opt[string]
    //...
}

responses.ResponseInputParam's type is []ResponseInputItemUnionParam in sdk. 

There are some helpers to set each field of ResponseInputItemUnionParam, such as OfMessage, OfFunctionCall, ...etc.

For example, 
func ResponseInputItemParamOfFunctionCall(arguments string, callID string, name string){
	...
	returns ResponseInputItemUnionParam{OfFunctionCall: &functionCall}
} 

//tools
type ToolUnionParam struct {
    OfFunction        *FunctionToolParam
    OfWebSearch       *WebSearchToolParam
    OfMcp             *ToolMcpParam
    OfFileSearch      *FileSearchToolParam
    OfCodeInterpreter *ToolCodeInterpreterParam

    // Other fields...
}
*/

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

	// Convert to sdk's input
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
			input := responses.ResponseInputItemParamOfFunctionCallOutput(
				msg.ToolResult.Content,
			)
			input.OfFunctionCallOutput.CallID = sdk.String(msg.ToolResult.CallID)
			inputs = append(inputs, input)

		case domain.TypeReasoning:
			// use param.Override, which will use my Reasoning.RawData's json when serialization. 
			// We use Override instead of mannual struct building with helpers as we already have raw json.
			input := param.Override[responses.ResponseInputItemUnionParam](
				msg.Reasoning.RawData,
			)
		
			inputs = append(inputs, input)
		
		default:
			return domain.Response{}, fmt.Errorf("openai unsupported Message type %q", msg.Type)
			
		}
	}

	// Convert to sdk's tools (definitions)
	tools, err := toOpenAITools(req.ToolDefinitions)
	if err != nil {
		return domain.Response{}, fmt.Errorf("failed to convert tool definitions to sdk's definition")
	}

	// Call OpenAI API
	resp, err := c.client.Responses.New(
		ctx,
		responses.ResponseNewParams{
			Model: c.model,
	
			Input: responses.ResponseNewParamsInputUnion{
				OfInputItemList: inputs,
			},
	
			Tools: tools,
	
			Store: sdk.Bool(false),
	
			Include: []responses.ResponseIncludable{
				"reasoning.encrypted_content",
			},
	
			Reasoning: shared.ReasoningParam{
				Effort:  "medium",
				Summary: "auto",
			},
	
			// MaxOutputTokens: sdk.Int(8192),
	
			ParallelToolCalls: sdk.Bool(false),
	
			Truncation: "disabled",
		},
	)
	
	if err != nil {
		return domain.Response{}, fmt.Errorf(
			"openai generation failed: %w", err,
		)
	}

	// Convert OpenAI response(the sdk struct) to Response{} struct in domain
	messages := make([]domain.Message, 0, len(resp.Output))

	for _, item := range resp.Output {
		switch item.Type {
	
		case domain.TypeMessage:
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
	
		case domain.TypeToolCall:
			call := item.AsFunctionCall()
	
			messages = append(messages, domain.Message{
				Type:      domain.TypeToolCall,
				Role:      domain.RoleAssistant,
				CallID:    call.CallID,
				ToolName:  call.Name,
				Arguments: call.Arguments,
			})

		case domain.TypeReasoning:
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


func toOpenAITools(
    definitions []domain.ToolDefinition,
) ([]responses.ToolUnionParam, error) {

    tools := make(
        []responses.ToolUnionParam,
        0,
        len(definitions),
    )

    for _, tool := range definitions {
        var parameters map[string]any

        if err := json.Unmarshal(tool.Parameters, &parameters); err != nil {
            return nil, fmt.Errorf(
                "invalid parameters for tool %q: %w",
                tool.Name, err,
            )
        }

        tools = append(tools, responses.ToolUnionParam{
            OfFunction: &responses.FunctionToolParam{
                Name:        tool.Name,
                Description: sdk.String(tool.Description),
                Parameters:  parameters,
                Strict:      sdk.Bool(false),
            },
        })
    }

    return tools, nil
}


func fromOpenAIResponse(
    resp *responses.Response,
) (domain.Response, error) {

    messages := make([]domain.Message, 0, len(resp.Output))

    for _, item := range resp.Output {
        switch item.Type {

        case "message":
            msg := item.AsMessage()

            var content string

            for _, c := range msg.Content {
                switch c.Type {
                case "output_text":
                    content += c.Text
                case "refusal":
                    content += c.Refusal
                }
            }

            messages = append(messages, domain.Message{
                Type:      domain.TypeMessage,
                Role:      domain.RoleAssistant,
                Phase:     domain.MessagePhase(msg.Phase),
                Content:   content,
                CreatedAt: time.Now(),
            })

        case "function_call":
            call := item.AsFunctionCall()

            messages = append(messages, domain.Message{
                Type: domain.TypeToolCall,
                Role: domain.RoleAssistant,
                ToolCall: &domain.ToolCall{
                    CallID:    call.CallID,
                    Name:      call.Name,
                    Arguments: json.RawMessage(call.Arguments),
                },
                CreatedAt: time.Now(),
            })

        case "reasoning":
            reasoning := item.AsReasoning()

            var summary string

            for _, s := range reasoning.Summary {
                summary += s.Text + "\n"
            }

            messages = append(messages, domain.Message{
                Type: domain.TypeReasoning,
                Role: domain.RoleAssistant,
                Reasoning: &domain.Reasoning{
                    ID:       reasoning.ID,
                    Provider: "openai",
                    Summary:  summary,
                    RawData:  json.RawMessage(reasoning.RawJSON()),
                },
                CreatedAt: time.Now(),
            })

        default:
            return domain.Response{}, fmt.Errorf(
                "openai: unsupported output type: %q",
                item.Type,
            )
        }
    }

    return domain.Response{
        Messages: messages,
    }, nil
}