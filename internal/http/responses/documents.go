package responses

import "encoding/json"

type CreateDocumentData struct {
	JSON json.RawMessage `json:"json"`
	File string          `json:"file"`
}
