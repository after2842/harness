package domain

import (
	"encoding/json"
)

type Reasoning struct{
	Summary 	string
	Provider 	string
	RawData 	json.RawMessage
}