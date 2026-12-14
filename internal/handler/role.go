package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type role struct {
	Name string
}

type roleResponse struct {
	Success    bool
	Message    string
	AffectedId int
}

func (a *App) CreateRoleHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		fmt.Println("nigga wrong method pass")
		return
	}
	defer r.Body.Close()

	var payload role

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "cannot read body", http.StatusBadRequest)
		return
	}

	if err := json.Unmarshal(body, &payload); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
	}
	fmt.Println(payload)

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	insertId, err := CreateRoleRepo(ctx, a.DB, payload.Name)
	if err != nil {
		fmt.Println("error nigga", err)
		JsonWrite(w, http.StatusOK, roleResponse{Success: false, Message: "Error inserted role", AffectedId: 0})
	} else {
		JsonWrite(w, http.StatusOK, roleResponse{Success: true, Message: "New Role:  " + payload.Name, AffectedId: insertId})

	}

}

func CreateRoleRepo(ctx context.Context, conn *sql.DB, name string) (int, error) {
	var id int

	err := conn.QueryRowContext(ctx, "INSERT INTO role (name) values ($1) RETURNING id", name).Scan(&id)

	if err != nil {
		return 0, fmt.Errorf("insert role: %w", err)
	}
	return id, nil

}
