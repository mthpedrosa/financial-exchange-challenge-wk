package dto

import (
	"math/big"

	"github.com/mthpedrosa/financial-exchange-challenge-wk/internal/domain/entity"
)

type OrderDTO struct {
	ID                string `json:"id"`
	AccountID         string `json:"account_id"`
	InstrumentID      string `json:"instrument_id"`
	Type              string `json:"type"`
	Status            string `json:"status"`
	Price             string `json:"price"`
	RemainingQuantity string `json:"remaining_quantity"`
	Quantity          string `json:"quantity"`
}

func (dto *OrderDTO) ToEntity() (*entity.Order, error) {
	price, _, err := big.ParseFloat(dto.Price, 10, 0, big.ToZero)
	if err != nil {
		return nil, err
	}
	quantity, _, err := big.ParseFloat(dto.Quantity, 10, 0, big.ToZero)
	if err != nil {
		return nil, err
	}
	remainingQuantity, _, err := big.ParseFloat(dto.Quantity, 10, 0, big.ToZero)
	if err != nil {
		return nil, err
	}
	return &entity.Order{
		ID:                dto.ID,
		AccountID:         dto.AccountID,
		InstrumentID:      dto.InstrumentID,
		Type:              entity.OrderType(dto.Type),
		Status:            entity.OrderStatus(dto.Status),
		Price:             price,
		Quantity:          quantity,
		RemainingQuantity: remainingQuantity,
	}, nil
}
