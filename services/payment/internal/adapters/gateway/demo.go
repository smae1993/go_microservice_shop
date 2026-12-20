package gateway

import (
	"context"

	"shop/services/payment/internal/application"
	"shop/services/payment/internal/domain"
)

type Demo struct{}

func (Demo) Verify(_ context.Context, p *domain.Payment, outcome string) (application.Verification, error) {
	return application.Verification{Success: outcome == "success", Amount: p.Amount(), Reference: "demo-" + p.ID()}, nil
}
