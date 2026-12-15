package storage

import (
	"context"
	"errors"
	"fmt"

	"github.com/ealia28/avito-merch2025internship/internal/domain"
	"github.com/jackc/pgx/v5"
)

type BuyRepo struct{}

func (r *BuyRepo) Buy(ctx context.Context, userID int64, price int32) (bool, error) {
	tx, ok := txFromContext(ctx)
	if !ok {
		return false, errors.New("no transaction found in context")
	}

	const query = `
		UPDATE users
		SET balance = balance - $2
		WHERE id = $1 AND balance >= $2
	`
	result, err := tx.Exec(ctx, query, userID, price)
	if err != nil {
		return false, fmt.Errorf("debit balance:%w", err)
	}

	return result.RowsAffected() == 1, nil
}

func (r *BuyRepo) AddToInventory(ctx context.Context, userID int64, merchID int64) error {
	tx, ok := txFromContext(ctx)
	if !ok {
		return errors.New("no transaction found in context")
	}

	const query = `
		INSERT INTO inventory (user_id, merch_id, quantity)
		VALUES ($1, $2, 1)
		ON CONFLICT (user_id, merch_id) DO UPDATE
		SET quantity = inventory.quantity + 1
	`
	if _, err := tx.Exec(ctx, query, userID, merchID); err != nil {
		return fmt.Errorf("add to inventory:%w", err)
	}

	return nil

}

func (r *BuyRepo) GetItemByName(ctx context.Context, name string) (id int64, price int32, err error) {
	tx, ok := txFromContext(ctx)
	if !ok {
		return 0, 0, errors.New("no transaction found in context")
	}

	const query = `SELECT id, price FROM merch where name = $1`
	err = tx.QueryRow(ctx, query, name).Scan(&id, &price)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, 0, domain.ErrItemNotFound
	}
	if err != nil {
		return 0, 0, fmt.Errorf("get item by name: %w", err)
	}
	return id, price, nil
}
