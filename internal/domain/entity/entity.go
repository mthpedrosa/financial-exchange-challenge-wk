package entity

import (
	"math/big"
	"time"
)

type OrderType string
type OrderStatus string

const (
	OrderTypeBuy  OrderType = "BUY"
	OrderTypeSell OrderType = "SELL"

	OrderStatusOpen            OrderStatus = "OPEN"
	OrderStatusPartiallyFilled OrderStatus = "PARTIALLY_FILLED"
	OrderStatusFilled          OrderStatus = "FILLED"
	OrderStatusCancelled       OrderStatus = "CANCELLED"
)

type Order struct {
	ID                string
	AccountID         string
	InstrumentID      string
	Type              OrderType
	Status            OrderStatus
	Price             *big.Float
	Quantity          *big.Float
	RemainingQuantity *big.Float
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type Instrument struct {
	ID         string    `json:"id"`
	BaseAsset  string    `json:"base_asset"`
	QuoteAsset string    `json:"quote_asset"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
