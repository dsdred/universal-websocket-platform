package configurationstore

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
)

func TestOperatorMigrationRollbackAndResetPreserveDomain(t *testing.T) {
	f, path := createFixture(t)
	seed(t, f)
	wantResponse(t, f.request("POST", versionsPath, "", ""), 201)
	wantResponse(t, f.request("POST", versionsPath+"/1/publish", "", ""), 200)
	wantResponse(t, f.request("POST", versionsPath, "", ""), 201)
	wantResponse(t, f.request("POST", versionsPath+"/2/publish", "", ""), 200)
	before := wantResponse(t, f.request("GET", versionsPath, "", ""), 200)
	ctx := context.Background()
	if _, err := f.store.OperatorVerifier(ctx); !errors.Is(err, ErrOperatorUninitialized) {
		t.Fatal(err)
	}
	bytesV1, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.store.ConfigureOperator(ctx, "", false); err == nil {
		t.Fatal("empty verifier migration must fail")
	}
	afterFailure, err := os.ReadFile(path)
	if err != nil || string(afterFailure) != string(bytesV1) {
		t.Fatalf("migration rollback changed raw database: %v", err)
	}
	if err := f.store.ConfigureOperator(ctx, "test verifier", false); err != nil {
		t.Fatal(err)
	}
	if err := f.store.ConfigureOperator(ctx, "new verifier", false); err == nil {
		t.Fatal("repeat init replaced credentials")
	}
	first, err := f.store.OperatorVerifier(ctx)
	if err != nil || first != "test verifier" {
		t.Fatal("initial verifier was not preserved")
	}
	if err := f.store.ConfigureOperator(ctx, "reset verifier", true); err != nil {
		t.Fatal(err)
	}
	if err := f.store.Close(); err != nil {
		t.Fatal(err)
	}
	f = openFixture(t, path)
	defer f.store.Close()
	after, err := f.store.OperatorVerifier(ctx)
	if err != nil || after != "reset verifier" {
		t.Fatal("offline reset not durable")
	}
	if history := wantResponse(t, f.request("GET", versionsPath, "", ""), 200); history != before {
		t.Fatal("operator operations changed version history")
	}
	if created := wantResponse(t, f.request("POST", versionsPath, "", ""), 201); !strings.Contains(created, `"id":3`) || !strings.Contains(created, `"number":3`) {
		t.Fatal("operator migration changed ID or version counters")
	}
}
