package registry

import "testing"

func TestGRPCServiceName(t *testing.T) {
	if got := GRPCServiceName("app.iam"); got != "app.iam.grpc" {
		t.Fatalf("expected app.iam.grpc, got %q", got)
	}
	if got := GRPCServiceName("app.iam.grpc"); got != "app.iam.grpc" {
		t.Fatalf("expected idempotent app.iam.grpc, got %q", got)
	}
	if got := GRPCServiceName(""); got != "" {
		t.Fatalf("expected empty string, got %q", got)
	}
}
