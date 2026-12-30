package requests

import (
	"fmt"

	"github.com/leonid6372/docs-service/pkg/regexp"
)

type TokenRequest struct {
	Token string `json:"token"`
}

func (r *TokenRequest) Validate() error {
	if len(r.Token) != 18 {
		return fmt.Errorf("invalid token")
	}

	return nil
}

type RegisterRequest struct {
	Token    string `json:"token"`
	Login    string `json:"login"`
	Password string `json:"pswd"`
}

func (r *RegisterRequest) Validate() error {
	if len(r.Token) != 18 {
		return fmt.Errorf("invalid token")
	}

	if !regexp.ValidLogin(r.Login) {
		return fmt.Errorf("invalid login")
	}

	if !regexp.ValidPassword(r.Password) {
		return fmt.Errorf("invalid password")
	}

	return nil
}

type LoginRequest struct {
	Login    string `json:"login"`
	Password string `json:"pswd"`
}

func (r *LoginRequest) Validate() error {
	if r.Login == "" {
		return fmt.Errorf("empty login")
	}

	if r.Password == "" || len(r.Password) > 72 {
		return fmt.Errorf("invalid password length")
	}

	return nil
}
