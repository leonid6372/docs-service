package requests

import (
	"encoding/json"
	"fmt"
	"mime"
	"strings"
)

type CreateDocumentForm struct {
	Meta *DocumentMeta   `json:"meta"`
	JSON json.RawMessage `json:"json"`
}

type DocumentMeta struct {
	Name        string   `json:"name"`
	IsFile      bool     `json:"file"`
	IsPublic    bool     `json:"public"`
	Token       string   `json:"token"`
	Mime        string   `json:"mime"`
	LoginsGrant []string `json:"grant"`
}

func (m *CreateDocumentForm) Validate() error {
	if m.Meta == nil || strings.TrimSpace(m.Meta.Name) == "" {
		return fmt.Errorf("empty name")
	}

	if m.Meta.IsFile {
		if _, _, err := mime.ParseMediaType(m.Meta.Mime); err != nil || strings.ContainsAny(m.Meta.Mime, "\r\n") {
			return fmt.Errorf("invalid mime")
		}

		if len(m.JSON) != 0 {
			return fmt.Errorf("file cannot include a JSON body")
		}

	} else if !json.Valid(m.JSON) {
		return fmt.Errorf("invalid JSON body")
	}

	return nil
}
