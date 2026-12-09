package redis

import (
	"context"
	"testing"
	"time"

	goredis "github.com/redis/go-redis/v9"
	"tecnocable-go/backend/internal/auth/application"
	"tecnocable-go/backend/internal/auth/domain"
)

type scriptClientStub struct {
	result any
	keys   []string
	args   []any
}

func (stub *scriptClientStub) Eval(context.Context, string, []string, ...any) *goredis.Cmd {
	panic("unexpected Eval")
}
func (stub *scriptClientStub) EvalRO(context.Context, string, []string, ...any) *goredis.Cmd {
	panic("unexpected EvalRO")
}
func (stub *scriptClientStub) EvalSha(_ context.Context, _ string, keys []string, args ...any) *goredis.Cmd {
	stub.keys, stub.args = keys, args
	command := goredis.NewCmd(context.Background())
	command.SetVal(stub.result)
	return command
}
func (stub *scriptClientStub) EvalShaRO(context.Context, string, []string, ...any) *goredis.Cmd {
	panic("unexpected EvalShaRO")
}
func (stub *scriptClientStub) ScriptExists(context.Context, ...string) *goredis.BoolSliceCmd {
	panic("unexpected ScriptExists")
}
func (stub *scriptClientStub) ScriptLoad(context.Context, string) *goredis.StringCmd {
	panic("unexpected ScriptLoad")
}

func TestCreateUsesDeviceHashAndUserCodeWithSharedTTL(t *testing.T) {
	client := &scriptClientStub{result: "OK"}
	store := NewDeviceAuthorizationStore(client, func() time.Time { return time.Unix(100, 0) })
	record := application.DeviceAuthorizationRecord{
		DeviceCodeHash: "hash-1", UserCode: "ABCD-EFGH", DeviceName: "Sala",
		Platform: "ANDROID_TV", ExpiresAt: time.Unix(700, 0),
	}

	if err := store.Create(context.Background(), record); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if len(client.keys) != 2 || client.keys[0] != "device-auth:device:hash-1" || client.keys[1] != "device-auth:user:ABCD-EFGH" {
		t.Fatalf("keys = %#v", client.keys)
	}
	if client.args[len(client.args)-1] != int64(600000) {
		t.Fatalf("ttl arg = %#v", client.args[len(client.args)-1])
	}
}

func TestConsumeApprovedReturnsCustomerSnapshot(t *testing.T) {
	client := &scriptClientStub{result: `{"credential_version":3,"customer_ref":"customer-1","display_name":"Hogar","status":"ACTIVE","plan":{"code":"family","name":"Familiar","max_concurrent_streams":2}}`}
	store := NewDeviceAuthorizationStore(client, time.Now)

	customer, err := store.ConsumeApproved(context.Background(), "hash-1")
	if err != nil {
		t.Fatalf("ConsumeApproved() error = %v", err)
	}
	if customer.CredentialVersion != 3 || customerToJSON(customer).CredentialVersion != 3 || customer.CustomerRef != "customer-1" || customer.Status != domain.CustomerActive || customer.Plan.MaxConcurrentStreams != 2 {
		t.Fatalf("customer = %#v", customer)
	}
}

func TestConsumePendingMapsStableDomainError(t *testing.T) {
	client := &scriptClientStub{result: "PENDING"}
	store := NewDeviceAuthorizationStore(client, time.Now)

	_, err := store.ConsumeApproved(context.Background(), "hash-1")
	if err != application.ErrAuthorizationPending {
		t.Fatalf("error = %v, want ErrAuthorizationPending", err)
	}
}
