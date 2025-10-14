package app

import (
	"context"
	"log/slog"
	"math/big"

	"github.com/mthpedrosa/financial-exchange-challenge-wk/internal/domain/entity"
	"github.com/mthpedrosa/financial-exchange-challenge-wk/internal/domain/port"
)

type OrderService struct {
	orderRepo port.OrderRepository
}

func NewOrderService(orderRepo port.OrderRepository) *OrderService {
	return &OrderService{
		orderRepo: orderRepo,
	}
}

func (s *OrderService) ProcessOrder(ctx context.Context, order *entity.Order) error {
	matches, err := s.orderRepo.FindMatches(ctx, order)
	if err != nil {
		return err
	}

	remaining := new(big.Float).Set(order.RemainingQuantity)

	for _, match := range matches {
		if remaining.Cmp(big.NewFloat(0)) <= 0 { // check if remaining is zero or negative
			break
		}
		tradeQty := minBig(remaining, match.RemainingQuantity)

		var buyer, seller string
		if order.Type == entity.OrderTypeBuy {
			buyer = order.AccountID
			seller = match.AccountID
		} else {
			buyer = match.AccountID
			seller = order.AccountID
		}

		instrument, err := s.orderRepo.FindByID(ctx, order.InstrumentID)
		if err != nil {
			return err
		}

		totalPrice := new(big.Float).Mul(tradeQty, order.Price)

		if err := s.orderRepo.Transfer(
			ctx,
			seller,
			buyer,
			instrument.BaseAsset,
			instrument.QuoteAsset,
			tradeQty,
			totalPrice,
		); err != nil {
			return err
		}

		newMatchRemaining := new(big.Float).Sub(match.RemainingQuantity, tradeQty)
		matchStatus := entity.OrderStatusPartiallyFilled
		if newMatchRemaining.Cmp(big.NewFloat(0)) <= 0 {
			matchStatus = entity.OrderStatusFilled
		}

		if err := s.orderRepo.UpdateStatusAndQuantity(
			ctx,
			match.ID,
			tradeQty,
			string(matchStatus),
		); err != nil {
			return err
		}

		remaining.Sub(remaining, tradeQty)
	}

	tradedQuantity := new(big.Float).Sub(order.RemainingQuantity, remaining)
	finalStatus := entity.OrderStatusOpen
	if tradedQuantity.Cmp(big.NewFloat(0)) > 0 {
		finalStatus = entity.OrderStatusPartiallyFilled
		if remaining.Cmp(big.NewFloat(0)) <= 0 {
			finalStatus = entity.OrderStatusFilled
		}
	}

	// alter status only if some trade happened
	if tradedQuantity.Cmp(big.NewFloat(0)) == 0 {
		slog.Info("Nenhum trade executado para a ordem. A ordem permanece aberta.", "orderID", order.ID)
		return nil // Nenhum erro, a ordem apenas não encontrou match e continua no livro.
	}

	return s.orderRepo.UpdateStatusAndQuantity(
		ctx,
		order.ID,
		tradedQuantity,
		string(finalStatus),
	)
}

func minBig(a, b *big.Float) *big.Float {
	if a.Cmp(b) < 0 {
		return new(big.Float).Set(a)
	}
	return new(big.Float).Set(b)
}
