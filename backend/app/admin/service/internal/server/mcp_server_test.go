package server

import (
	"context"
	"testing"

	"go-wind-cms/pkg/middleware/auth"
)

func TestAuthorizeMcpAndAuthz(t *testing.T) {
	const secret = "mcp-secret-token-123"

	// Missing header
	if err := authorizeMcp(context.Background(), secret); err == nil {
		t.Fatal("expected error for missing Authorization header")
	}

	// Empty server token
	ctxValid := context.WithValue(context.Background(), mcpTokenCtxKey{}, "Bearer "+secret)
	if err := authorizeMcp(ctxValid, ""); err == nil {
		t.Fatal("expected error when configured MCP token is empty")
	}

	// Wrong token
	ctxWrong := context.WithValue(context.Background(), mcpTokenCtxKey{}, "Bearer wrong")
	if err := authorizeMcp(ctxWrong, secret); err == nil {
		t.Fatal("expected error for wrong bearer token")
	}

	// Valid token
	if err := authorizeMcp(ctxValid, secret); err != nil {
		t.Fatalf("expected valid token to pass, got %v", err)
	}

	// mcpAuthz injects machine identity
	authedCtx, err := mcpAuthz(ctxValid, secret)
	if err != nil {
		t.Fatalf("mcpAuthz unexpected error: %v", err)
	}
	op, err := auth.FromContext(authedCtx)
	if err != nil {
		t.Fatalf("expected operator in context, got %v", err)
	}
	if op.GetUsername() != "mcp" || op.GetUserId() != 0 || op.GetTenantId() != 0 {
		t.Fatalf("unexpected mcp operator: %+v", op)
	}
}
