package repository

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mthpedrosa/financial-exchange-challenge-wk/internal/domain/entity"
	"github.com/mthpedrosa/financial-exchange-challenge-wk/internal/domain/port"
)

type PostgresOrderRepository struct {
	db *pgxpool.Pool
}

func NewPostgresOrderRepository(db *pgxpool.Pool) port.OrderRepository {
	return &PostgresOrderRepository{db: db}
}

func (r *PostgresOrderRepository) FindMatches(ctx context.Context, order *entity.Order) ([]*entity.Order, error) {
	query := `
        SELECT id, account_id, instrument_id, type, status, price, quantity, remaining_quantity, created_at, updated_at
        FROM orders
        WHERE
            instrument_id = $1
            AND type != $2
            AND status = 'OPEN'
            AND account_id != $4 
            AND CASE
                WHEN $2 = 'BUY' THEN price::numeric <= $3::numeric
                WHEN $2 = 'SELL' THEN price::numeric >= $3::numeric
            END
        ORDER BY 
            -- Para ordens de COMPRA, priorize a VENDA mais barata
            CASE WHEN $2 = 'BUY' THEN price::numeric END ASC,
            -- Para ordens de VENDA, priorize a COMPRA mais cara
            CASE WHEN $2 = 'SELL' THEN price::numeric END DESC,
            -- Se os preços forem iguais, a mais antiga tem prioridade
            created_at ASC
    `

	rows, err := r.db.Query(ctx, query,
		order.InstrumentID,
		order.Type,
		order.Price.Text('f', -1),
		order.AccountID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var matches []*entity.Order
	for rows.Next() {
		var o entity.Order
		var price, quantity, remainingQuantity string
		if err := rows.Scan(
			&o.ID,
			&o.AccountID,
			&o.InstrumentID,
			&o.Type,
			&o.Status,
			&price,
			&quantity,
			&remainingQuantity,
			&o.CreatedAt,
			&o.UpdatedAt,
		); err != nil {
			return nil, err
		}
		// A conversão de volta para big.Float permanece igual
		o.Price, _ = new(big.Float).SetString(price)
		o.Quantity, _ = new(big.Float).SetString(quantity)
		o.RemainingQuantity, _ = new(big.Float).SetString(remainingQuantity)
		matches = append(matches, &o)
	}
	return matches, nil
}

func (r *PostgresOrderRepository) UpdateStatusAndQuantity(ctx context.Context, orderID string, filledQty *big.Float, status string) error {
	cmd, err := r.db.Exec(ctx, `
        UPDATE orders
        SET remaining_quantity = remaining_quantity - $1, status = $2, updated_at = $3
        WHERE id = $4
    `, filledQty, status, time.Now(), orderID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return errors.New("order not found")
	}
	return nil
}

func (r *PostgresOrderRepository) FindByID(ctx context.Context, id string) (*entity.Instrument, error) {
	query := `SELECT id, base_asset, quote_asset, created_at, updated_at FROM instruments WHERE id = $1`

	var acc entity.Instrument
	err := r.db.QueryRow(ctx, query, id).Scan(
		&acc.ID,
		&acc.BaseAsset,
		&acc.QuoteAsset,
		&acc.CreatedAt,
		&acc.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &entity.Instrument{}, fmt.Errorf("instrument not found: %w", err)
		}
		return &entity.Instrument{}, err
	}

	return &acc, nil
}

// Assinatura da função Transfer refatorada
func (r *PostgresOrderRepository) Transfer(
	ctx context.Context,
	sellerID, buyerID string,
	baseAsset, quoteAsset string,
	quantity, totalPrice *big.Float,
) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// 1. Debita o Base Asset (ex: BTC) do vendedor
	_, err = tx.Exec(ctx, `
        UPDATE balances SET amount = amount - $1, updated_at = NOW()
        WHERE account_id = $2 AND asset = $3 AND amount >= $1`,
		quantity, sellerID, baseAsset)
	if err != nil {
		return fmt.Errorf("failed to debit base asset from seller: %w", err)
	}

	// 2. Credita o Base Asset (ex: BTC) para o comprador
	_, err = tx.Exec(ctx, `
        INSERT INTO balances (account_id, asset, amount) VALUES ($1, $2, $3)
        ON CONFLICT (account_id, asset) DO UPDATE SET amount = balances.amount + $3, updated_at = NOW()`,
		buyerID, baseAsset, quantity)
	if err != nil {
		return fmt.Errorf("failed to credit base asset to buyer: %w", err)
	}

	// 3. Debita o Quote Asset (ex: BRL) do comprador
	_, err = tx.Exec(ctx, `
        UPDATE balances SET amount = amount - $1, updated_at = NOW()
        WHERE account_id = $2 AND asset = $3 AND amount >= $1`,
		totalPrice, buyerID, quoteAsset)
	if err != nil {
		return fmt.Errorf("failed to debit quote asset from buyer: %w", err)
	}

	// 4. Credita o Quote Asset (ex: BRL) para o vendedor
	_, err = tx.Exec(ctx, `
        INSERT INTO balances (account_id, asset, amount) VALUES ($1, $2, $3)
        ON CONFLICT (account_id, asset) DO UPDATE SET amount = balances.amount + $3, updated_at = NOW()`,
		sellerID, quoteAsset, totalPrice)
	if err != nil {
		return fmt.Errorf("failed to credit quote asset to seller: %w", err)
	}

	return tx.Commit(ctx)
}
