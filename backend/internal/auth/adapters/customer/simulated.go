package customer

import (
	"context"

	"tecnocable-go/backend/internal/auth/domain"
)

type simulatedAccount struct {
	password string
	customer domain.CustomerSnapshot
}

type SimulatedProvider struct {
	accounts map[string]simulatedAccount
}

func NewSimulatedProvider() SimulatedProvider {
	return SimulatedProvider{accounts: map[string]simulatedAccount{
		"12345678": {
			password: "123456",
			customer: domain.CustomerSnapshot{
				CustomerRef: "sim-customer-12345678",
				DisplayName: "Cliente Tecnocable",
				Status:      domain.CustomerActive,
				Plan: domain.PlanSnapshot{
					Code:                 "familiar",
					Name:                 "Plan Familiar",
					MaxConcurrentStreams: 4,
				},
			},
		},
		"87654321": {
			password: "654321",
			customer: domain.CustomerSnapshot{
				CustomerRef: "sim-customer-87654321",
				DisplayName: "Hogar Rivera",
				Status:      domain.CustomerActive,
				Plan: domain.PlanSnapshot{
					Code:                 "individual",
					Name:                 "GO Individual",
					MaxConcurrentStreams: 1,
				},
			},
		},
	}}
}

func (provider SimulatedProvider) Authenticate(_ context.Context, dni, password string) (domain.CustomerSnapshot, error) {
	account, exists := provider.accounts[dni]
	if !exists || account.password != password {
		return domain.CustomerSnapshot{}, domain.ErrInvalidCredentials
	}
	return account.customer, nil
}

func (provider SimulatedProvider) FindByRef(_ context.Context, customerRef string) (domain.CustomerSnapshot, error) {
	for _, account := range provider.accounts {
		if account.customer.CustomerRef == customerRef {
			return account.customer, nil
		}
	}
	return domain.CustomerSnapshot{}, domain.ErrCustomerNotFound
}
