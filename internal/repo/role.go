package repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
)

type role struct {
	Id   int
	Name string
}

func UpdateRole(ctx context.Context, db *sql.DB, name string, id int) (int, error) {
	var updated int
	err := db.QueryRowContext(ctx, "UPDATE role set name = $1 where id = $2 RETURNING id", name, id).Scan(updated)

	if err != nil {
		return 0, fmt.Errorf("got error nigga")
	}
	return updated, nil
}

func GetRoles(ctx context.Context, db *sql.DB) ([]role, error) {
	var roles []role

	row, err := db.QueryContext(ctx, "SELECT id,name FROM role")
	if err != nil {
		return nil, fmt.Errorf("list roles: %w", err)
	}
	defer row.Close()

	for row.Next() {
		var r role
		if err := row.Scan(&r.Id, &r.Name); err != nil {
			return nil, fmt.Errorf("scan roles: %w", err)
		}
		roles = append(roles, r)
	}

	if err := row.Err(); err != nil {
		return nil, fmt.Errorf("read roles error %w", err)
	}
	return roles, nil
}

func GetRole(ctx context.Context, db *sql.DB, id int) (role, error) {
	var r role

	err := db.QueryRowContext(ctx, "SELECT id,name FROM role where id = $1", id).Scan(&r.Id, &r.Name)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return role{}, errors.New("role not found")
		}
		return role{}, fmt.Errorf("error on db query: %w", err)
	}
	return r, nil
}

func DeleteRole(ctx context.Context, db *sql.DB, id int) (bool, error) {
	r, err := db.ExecContext(ctx, "DELETE FROM role WHERE id = $1", id)
	if err != nil {
		return false, fmt.Errorf("error on delete action for role: %w", err)
	}
	n, err := r.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("error on ger affected row: %w", err)
	}
	if n == 0 {
		return false, fmt.Errorf("error no affected row: %w", err)
	}
	return true, nil
}

func CreateRoleRepo(ctx context.Context, conn *sql.DB, name string) (int, error) {
	var id int

	err := conn.QueryRowContext(ctx, "INSERT INTO role (name) values ($1) RETURNING id", name).Scan(&id)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return 0, fmt.Errorf("duplicate insert")
		} else {
			return 0, fmt.Errorf("got error %w", err)
		}
	}
	return id, nil

}
