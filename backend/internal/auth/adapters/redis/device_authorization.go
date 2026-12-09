package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"
	"tecnocable-go/backend/internal/auth/application"
	"tecnocable-go/backend/internal/auth/domain"
)

const (
	deviceKeyPrefix = "device-auth:device:"
	userKeyPrefix   = "device-auth:user:"
)

var createScript = goredis.NewScript(`
if redis.call('EXISTS', KEYS[1]) == 1 or redis.call('EXISTS', KEYS[2]) == 1 then
  return 'CONFLICT'
end
redis.call('SET', KEYS[1], ARGV[1], 'PX', ARGV[2])
redis.call('SET', KEYS[2], KEYS[1], 'PX', ARGV[2])
return 'OK'
`)

var approveScript = goredis.NewScript(`
local device_key = redis.call('GET', KEYS[1])
if not device_key then return 'EXPIRED' end
local raw = redis.call('GET', device_key)
if not raw then return 'EXPIRED' end
local record = cjson.decode(raw)
if record.status == 'CONSUMED' then return 'CONSUMED' end
local ttl = redis.call('PTTL', device_key)
if ttl <= 0 then return 'EXPIRED' end
record.status = 'APPROVED'
record.customer = cjson.decode(ARGV[1])
redis.call('SET', device_key, cjson.encode(record), 'PX', ttl)
return 'OK'
`)

var consumeScript = goredis.NewScript(`
local raw = redis.call('GET', KEYS[1])
if not raw then return 'EXPIRED' end
local record = cjson.decode(raw)
if record.status == 'PENDING' then return 'PENDING' end
if record.status == 'CONSUMED' then return 'CONSUMED' end
local customer = cjson.encode(record.customer)
record.status = 'CONSUMED'
record.customer = nil
redis.call('SET', KEYS[1], cjson.encode(record), 'PX', 60000)
redis.call('DEL', '` + userKeyPrefix + `' .. record.user_code)
return customer
`)

type DeviceAuthorizationStore struct {
	client goredis.Scripter
	now    func() time.Time
}

func NewDeviceAuthorizationStore(client goredis.Scripter, now func() time.Time) DeviceAuthorizationStore {
	return DeviceAuthorizationStore{client: client, now: now}
}

type redisRecord struct {
	Status     string `json:"status"`
	UserCode   string `json:"user_code"`
	DeviceName string `json:"device_name"`
	Platform   string `json:"platform"`
}

type customerJSON struct {
	CredentialVersion int64                 `json:"credential_version"`
	CustomerRef       string                `json:"customer_ref"`
	DisplayName       string                `json:"display_name"`
	Status            domain.CustomerStatus `json:"status"`
	Plan              planJSON              `json:"plan"`
}

type planJSON struct {
	Code                 string `json:"code"`
	Name                 string `json:"name"`
	MaxConcurrentStreams int    `json:"max_concurrent_streams"`
}

func (store DeviceAuthorizationStore) Create(ctx context.Context, record application.DeviceAuthorizationRecord) error {
	ttl := record.ExpiresAt.Sub(store.now().UTC())
	if ttl <= 0 {
		return application.ErrAuthorizationExpired
	}
	payload, err := json.Marshal(redisRecord{
		Status: "PENDING", UserCode: record.UserCode,
		DeviceName: record.DeviceName, Platform: record.Platform,
	})
	if err != nil {
		return err
	}
	result, err := createScript.Run(
		ctx, store.client,
		[]string{deviceKeyPrefix + record.DeviceCodeHash, userKeyPrefix + record.UserCode},
		string(payload), ttl.Milliseconds(),
	).Text()
	if err != nil {
		return fmt.Errorf("create device authorization in redis: %w", err)
	}
	if result == "CONFLICT" {
		return application.ErrAuthorizationCodeConflict
	}
	return nil
}

func (store DeviceAuthorizationStore) Approve(ctx context.Context, userCode string, customer domain.CustomerSnapshot) error {
	payload, err := json.Marshal(customerToJSON(customer))
	if err != nil {
		return err
	}
	result, err := approveScript.Run(ctx, store.client, []string{userKeyPrefix + userCode}, string(payload)).Text()
	if err != nil {
		return fmt.Errorf("approve device authorization in redis: %w", err)
	}
	return statusError(result)
}

func (store DeviceAuthorizationStore) ConsumeApproved(ctx context.Context, deviceCodeHash string) (domain.CustomerSnapshot, error) {
	result, err := consumeScript.Run(ctx, store.client, []string{deviceKeyPrefix + deviceCodeHash}).Text()
	if err != nil {
		return domain.CustomerSnapshot{}, fmt.Errorf("consume device authorization in redis: %w", err)
	}
	if result == "PENDING" || result == "EXPIRED" || result == "CONSUMED" {
		return domain.CustomerSnapshot{}, statusError(result)
	}
	var customer customerJSON
	if err := json.Unmarshal([]byte(result), &customer); err != nil {
		return domain.CustomerSnapshot{}, fmt.Errorf("decode approved customer: %w", err)
	}
	return customer.toDomain(), nil
}

func statusError(status string) error {
	switch status {
	case "OK":
		return nil
	case "PENDING":
		return application.ErrAuthorizationPending
	case "EXPIRED":
		return application.ErrAuthorizationExpired
	case "CONSUMED":
		return application.ErrAuthorizationConsumed
	default:
		return errors.New("unexpected device authorization state")
	}
}

func customerToJSON(customer domain.CustomerSnapshot) customerJSON {
	return customerJSON{
		CredentialVersion: customer.CredentialVersion,
		CustomerRef:       customer.CustomerRef, DisplayName: customer.DisplayName, Status: customer.Status,
		Plan: planJSON{Code: customer.Plan.Code, Name: customer.Plan.Name, MaxConcurrentStreams: customer.Plan.MaxConcurrentStreams},
	}
}

func (customer customerJSON) toDomain() domain.CustomerSnapshot {
	return domain.CustomerSnapshot{
		CredentialVersion: customer.CredentialVersion,
		CustomerRef:       customer.CustomerRef, DisplayName: customer.DisplayName, Status: customer.Status,
		Plan: domain.PlanSnapshot{Code: customer.Plan.Code, Name: customer.Plan.Name, MaxConcurrentStreams: customer.Plan.MaxConcurrentStreams},
	}
}
