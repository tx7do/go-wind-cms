package service

import (
	"context"
	"testing"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
)

func TestAuthenticationRegisterUserInputGuards(t *testing.T) {
	svc := &AuthenticationService{}

	if _, err := svc.RegisterUser(context.Background(), nil); err == nil {
		t.Fatal("expected error for nil RegisterUserRequest")
	}
	if _, err := svc.RegisterUser(context.Background(), &authenticationV1.RegisterUserRequest{
		Username: "   ",
		Password: "secret",
	}); err == nil {
		t.Fatal("expected error for blank username")
	}
	if _, err := svc.RegisterUser(context.Background(), &authenticationV1.RegisterUserRequest{
		Username: "alice",
		Password: "",
	}); err == nil {
		t.Fatal("expected error for empty password")
	}
}
