package prompt 

import (
	"embed"
	"slices"
	"strings"
	_ "embed"
	
	"harness/core/domain"
)



//go:embed base.md
var baseInstruction string

// Input to an agent
type Input struct {
    Instructions    string				// Instruction specific for the agent, who will use this Input
    ContextMessages []domain.Message	//selective info, like memory index or environment
    History         []domain.Message
    Tools           []domain.ToolDefinition
}

// developer's note:
// why Roledeveloper/RoleSystem/RoleUser...etc?
// Because the way the model was trained actually recognized and prioritized the role; developer/system > user
// and most provider's sdk support that and offer a go code field to benefit from that.
func (in Input) Build() domain.Request {

    prefix := []domain.Message{
        {
            Type:    domain.TypeMessage, 
            Role:    domain.RoleSystem,
            Content: baseInstruction,
        },
    }

    if strings.TrimSpace(in.Instructions) != "" {
        prefix = append(prefix, domain.Message{
            Type:    domain.TypeMessage,
            Role:    domain.RoleDeveloper,
            Content: in.Instructions,
        })
    }

    return domain.Request{
        Messages: slices.Concat(	//returns []domain.Message{{prefix}, ContxtMsg, History}
									//Concat => shallow copy
            prefix,
            in.ContextMessages,
            in.History,
        ),
        ToolDefinitions: slices.Clone(in.Tools),
    }
}
