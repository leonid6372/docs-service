package requests

import (
	"encoding/json"
	"fmt"
)

type CreateDocumentForm struct {
	Meta *DocumentMeta   `json:"meta"`
	JSON json.RawMessage `json:"json"`
}

type DocumentMeta struct {
	Name     string   `json:"name"`
	IsFile   bool     `json:"file"`
	IsPublic bool     `json:"public"`
	Token    string   `json:"token"`
	Mime     string   `json:"mime"`
	Grant    []string `json:"grant"`
}

func (m *CreateDocumentForm) Validate() error {
	if m.Meta.Name == "" {
		return fmt.Errorf("empty name")
	}

	if m.Meta.Token == "" {
		return fmt.Errorf("empty token")
	}

	if m.Meta.Mime == "" {
		return fmt.Errorf("empty mime")
	}

	if !m.Meta.IsFile && len(m.JSON) == 0 {
		return fmt.Errorf("if not file json body must be not empty")
	}

	return nil
}
