package main

import (
	"crypto/sha256"
	"encoding/hex"

	"gin-kratos-gorm/internal/platform/auth"
	"gin-kratos-gorm/internal/platform/config"
	"gin-kratos-gorm/internal/services/order"
)

type refundOpsTokenParser struct {
	manager *auth.Manager
}

func newRefundOpsTokenParser(cfg *config.Config) *refundOpsTokenParser {
	return &refundOpsTokenParser{manager: auth.NewManager(cfg)}
}

func (p *refundOpsTokenParser) ParseRefundOpsToken(raw string) (order.RefundOpsClaims, error) {
	claims, err := p.manager.Parse(raw)
	if err != nil {
		return order.RefundOpsClaims{}, err
	}
	sum := sha256.Sum256([]byte(raw))
	return order.RefundOpsClaims{
		UserID:  int64(claims.UserID),
		Roles:   claims.Roles,
		TokenID: "tok:" + hex.EncodeToString(sum[:16]),
	}, nil
}
