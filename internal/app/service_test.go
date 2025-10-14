package app

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/mthpedrosa/financial-exchange-challenge-wk/internal/domain/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type OrderRepository interface {
	FindMatches(ctx context.Context, order *entity.Order) ([]*entity.Order, error)
	FindByID(ctx context.Context, instrumentID string) (*entity.Instrument, error) // Novo método necessário
	Transfer(ctx context.Context, sellerID, buyerID, baseAsset, quoteAsset string, quantity, totalPrice *big.Float) error
	UpdateStatusAndQuantity(ctx context.Context, orderID string, filledQty *big.Float, status string) error
}

type mockOrderRepo struct {
	matchesToReturn    []*entity.Order
	instrumentToReturn *entity.Instrument
	failOn             string

	transferCall *struct {
		sellerID   string
		buyerID    string
		baseAsset  string
		quoteAsset string
		quantity   *big.Float
		totalPrice *big.Float
	}
	updateStatusAndQuantityCalls []struct {
		orderID string
		qty     *big.Float
		status  string
	}
}

func (m *mockOrderRepo) FindMatches(ctx context.Context, order *entity.Order) ([]*entity.Order, error) {
	if m.failOn == "find_matches" {
		return nil, errors.New("find matches error")
	}
	return m.matchesToReturn, nil
}

func (m *mockOrderRepo) FindByID(ctx context.Context, instrumentID string) (*entity.Instrument, error) {
	if m.failOn == "find_by_id" {
		return nil, errors.New("find by id error")
	}
	return m.instrumentToReturn, nil
}

func (m *mockOrderRepo) Transfer(ctx context.Context, sellerID, buyerID, baseAsset, quoteAsset string, quantity, totalPrice *big.Float) error {
	if m.failOn == "transfer" {
		return errors.New("transfer error")
	}
	m.transferCall = &struct {
		sellerID   string
		buyerID    string
		baseAsset  string
		quoteAsset string
		quantity   *big.Float
		totalPrice *big.Float
	}{sellerID, buyerID, baseAsset, quoteAsset, quantity, totalPrice}
	return nil
}

func (m *mockOrderRepo) UpdateStatusAndQuantity(ctx context.Context, orderID string, filledQty *big.Float, status string) error {
	if m.failOn == "update" {
		return errors.New("update error")
	}
	m.updateStatusAndQuantityCalls = append(m.updateStatusAndQuantityCalls, struct {
		orderID string
		qty     *big.Float
		status  string
	}{orderID, filledQty, status})
	return nil
}

func TestProcessOrder_FullMatch(t *testing.T) {
	// Cenário: Uma ordem de compra de 10 BTC encontra uma ordem de venda de 10 BTC. Ambas devem ser preenchidas.
	mockRepo := &mockOrderRepo{
		matchesToReturn: []*entity.Order{
			{
				ID:                "sellOrder1",
				AccountID:         "sellerAcc",
				Type:              entity.OrderTypeSell,
				RemainingQuantity: big.NewFloat(10),
				Price:             big.NewFloat(100),
			},
		},
		instrumentToReturn: &entity.Instrument{
			ID:         "BTCBRL",
			BaseAsset:  "BTC",
			QuoteAsset: "BRL",
		},
	}

	buyOrder := &entity.Order{
		ID:                "buyOrder1",
		AccountID:         "buyerAcc",
		Type:              entity.OrderTypeBuy,
		InstrumentID:      "BTCBRL",
		RemainingQuantity: big.NewFloat(10),
		Price:             big.NewFloat(100),
		Quantity:          big.NewFloat(10),
	}

	service := NewOrderService(mockRepo)
	err := service.ProcessOrder(context.Background(), buyOrder)

	// Asserts
	require.NoError(t, err)

	// Verifica a transferência
	require.NotNil(t, mockRepo.transferCall, "A função Transfer deveria ter sido chamada")
	assert.Equal(t, "sellerAcc", mockRepo.transferCall.sellerID)
	assert.Equal(t, "buyerAcc", mockRepo.transferCall.buyerID)
	assert.Equal(t, "BTC", mockRepo.transferCall.baseAsset)
	assert.Equal(t, "BRL", mockRepo.transferCall.quoteAsset)
	assert.Equal(t, 0, big.NewFloat(10).Cmp(mockRepo.transferCall.quantity), "Quantidade transferida deve ser 10")
	assert.Equal(t, 0, big.NewFloat(1000).Cmp(mockRepo.transferCall.totalPrice), "Preço total deve ser 1000 (10 * 100)")

	// Verifica as atualizações de status
	require.Len(t, mockRepo.updateStatusAndQuantityCalls, 2, "Duas ordens deveriam ter sido atualizadas")

	// Update da ordem de Venda (match)
	assert.Equal(t, "sellOrder1", mockRepo.updateStatusAndQuantityCalls[0].orderID)
	assert.Equal(t, string(entity.OrderStatusFilled), mockRepo.updateStatusAndQuantityCalls[0].status)
	assert.Equal(t, 0, big.NewFloat(10).Cmp(mockRepo.updateStatusAndQuantityCalls[0].qty))

	// Update da ordem de Compra (original)
	assert.Equal(t, "buyOrder1", mockRepo.updateStatusAndQuantityCalls[1].orderID)
	assert.Equal(t, string(entity.OrderStatusFilled), mockRepo.updateStatusAndQuantityCalls[1].status)
	assert.Equal(t, 0, big.NewFloat(10).Cmp(mockRepo.updateStatusAndQuantityCalls[1].qty))
}

func TestProcessOrder_NoMatch(t *testing.T) {
	// Cenário: Uma ordem de compra não encontra nenhuma ordem de venda. Nada deve acontecer.
	mockRepo := &mockOrderRepo{
		matchesToReturn:    []*entity.Order{}, // Nenhuma match encontrada
		instrumentToReturn: &entity.Instrument{ID: "BTCBRL", BaseAsset: "BTC", QuoteAsset: "BRL"},
	}

	buyOrder := &entity.Order{
		ID:                "buyOrder1",
		AccountID:         "buyerAcc",
		Type:              entity.OrderTypeBuy,
		InstrumentID:      "BTCBRL",
		RemainingQuantity: big.NewFloat(10),
		Price:             big.NewFloat(100),
		Quantity:          big.NewFloat(10),
	}

	service := NewOrderService(mockRepo)
	err := service.ProcessOrder(context.Background(), buyOrder)

	require.NoError(t, err)
	assert.Nil(t, mockRepo.transferCall, "A função Transfer não deveria ter sido chamada")
	assert.Len(t, mockRepo.updateStatusAndQuantityCalls, 0, "Nenhuma ordem deveria ter sido atualizada")
}

func TestProcessOrder_PartialThenFullMatch(t *testing.T) {
	// Cenário: Uma ordem de compra de 15 BTC encontra duas ordens de venda, uma de 5 e outra de 10.
	mockRepo := &mockOrderRepo{
		matchesToReturn: []*entity.Order{
			{ID: "sellOrder1", AccountID: "sellerAcc1", RemainingQuantity: big.NewFloat(5), Price: big.NewFloat(100)},
			{ID: "sellOrder2", AccountID: "sellerAcc2", RemainingQuantity: big.NewFloat(10), Price: big.NewFloat(100)},
		},
		instrumentToReturn: &entity.Instrument{ID: "BTCBRL", BaseAsset: "BTC", QuoteAsset: "BRL"},
	}

	buyOrder := &entity.Order{
		ID:                "buyOrder1",
		AccountID:         "buyerAcc",
		Type:              entity.OrderTypeBuy,
		InstrumentID:      "BTCBRL",
		RemainingQuantity: big.NewFloat(15),
		Price:             big.NewFloat(100),
		Quantity:          big.NewFloat(15),
	}

	service := NewOrderService(mockRepo)
	err := service.ProcessOrder(context.Background(), buyOrder)

	require.NoError(t, err)
	require.Len(t, mockRepo.updateStatusAndQuantityCalls, 3, "Três ordens deveriam ter sido atualizadas")

	// Verifica a ordem original (deve ser FILLED)
	assert.Equal(t, "buyOrder1", mockRepo.updateStatusAndQuantityCalls[2].orderID)
	assert.Equal(t, string(entity.OrderStatusFilled), mockRepo.updateStatusAndQuantityCalls[2].status)
	assert.Equal(t, 0, big.NewFloat(15).Cmp(mockRepo.updateStatusAndQuantityCalls[2].qty))
}

func TestProcessOrder_ErrorHandling(t *testing.T) {
	baseOrder := &entity.Order{
		ID: "order1", AccountID: "acc1", Type: entity.OrderTypeBuy, InstrumentID: "instr1",
		RemainingQuantity: big.NewFloat(5), Price: big.NewFloat(100), Quantity: big.NewFloat(5),
	}

	// Mock de instrumento para passar da chamada FindByID
	mockInstrument := &entity.Instrument{ID: "instr1", BaseAsset: "BTC", QuoteAsset: "BRL"}

	// Mock de matches para chegar nas chamadas de erro
	mockMatches := []*entity.Order{{ID: "match1", AccountID: "acc2", RemainingQuantity: big.NewFloat(5)}}

	testCases := []struct {
		name   string
		failOn string
	}{
		{"FindMatchesError", "find_matches"},
		{"FindByIDError", "find_by_id"},
		{"TransferError", "transfer"},
		{"UpdateError", "update"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockRepo := &mockOrderRepo{
				failOn:             tc.failOn,
				matchesToReturn:    mockMatches,
				instrumentToReturn: mockInstrument,
			}
			service := NewOrderService(mockRepo)
			err := service.ProcessOrder(context.Background(), baseOrder)
			assert.Error(t, err, "Esperado um erro para o caso: %s", tc.name)
		})
	}
}
