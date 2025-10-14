package port

import (
	"context"
	"math/big"

	"github.com/mthpedrosa/financial-exchange-challenge-wk/internal/domain/entity"
)

type OrderRepository interface {
	FindMatches(ctx context.Context, order *entity.Order) ([]*entity.Order, error)
	UpdateStatusAndQuantity(ctx context.Context, orderID string, filledQty *big.Float, status string) error
	Transfer(
		ctx context.Context,
		sellerID, buyerID string,
		baseAsset, quoteAsset string,
		quantity, totalPrice *big.Float,
	) error
	FindByID(ctx context.Context, id string) (*entity.Instrument, error)
}
