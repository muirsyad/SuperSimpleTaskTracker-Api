package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"rest/internal/repo"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
)

type role struct {
	Name string
}

type roleResponse struct {
	Success    bool
	Message    string
	AffectedId int
}

type roleResponse2 struct {
	Success bool
	Data    any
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

	insertId, err := repo.CreateRoleRepo(ctx, a.DB, payload.Name)
	if err != nil {
		fmt.Println("error nigga", err)
		JsonWrite(w, http.StatusBadRequest, roleResponse{Success: false, Message: string(err.Error()), AffectedId: 0})
	} else {
		JsonWrite(w, http.StatusOK, roleResponse{Success: true, Message: "New Role:  " + payload.Name, AffectedId: insertId})

	}

}

func (a *App) GetRoleHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		fmt.Println("nigga wrong method pass")
		return
	}
	defer r.Body.Close()

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	roles, err := repo.GetRoles(ctx, a.DB)
	if err != nil {
		log.Printf("error on fetch list: %v", err)
	}
	fmt.Println(roles)
	JsonWrite(w, http.StatusOK, Response{Success: true, Message: "Successfully fetch role", Data: roles})

}

func (a *App) GetRoleByIdHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		JsonWrite(w, http.StatusMethodNotAllowed, Response{Success: false, Message: "method not allowed"})
		return
	}

	defer r.Body.Close()

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		JsonWrite(w, http.StatusBadRequest, Response{Success: false, Message: "Invalid id type passed"})
	}
	role, err := repo.GetRole(ctx, a.DB, int(id))
	if err != nil {
		JsonWrite(w, http.StatusBadRequest, Response{Success: false, Message: err.Error()})
		return

	}
	JsonWrite(w, http.StatusOK, Response{Success: true, Message: "role fetched", Data: role})
	return
}

func (a *App) DeleteRoleHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		log.Println("method not allowed")
		JsonWrite(w, http.StatusMethodNotAllowed, Response{Success: false, Message: r.Method})
		return
	}

	defer r.Body.Close()

	query := chi.URLParam(r, "id")

	id, err := strconv.Atoi(query)

	if err != nil {
		JsonWrite(w, http.StatusBadRequest, "id passed invalid type")
		return
	}

	if query == "" {
		fmt.Println("No id pass")
		JsonWrite(w, http.StatusBadRequest,
			Response{Success: true, Message: "no id passed for delete", Data: nil})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	deleted, err := repo.DeleteRole(ctx, a.DB, id)
	if err != nil {
		JsonWrite(w, http.StatusNotAcceptable, Response{Message: "error on delete", Success: false})
		return
	}
	if deleted {
		JsonWrite(w, http.StatusOK, Response{Message: "success delete role", Success: true})
		return
	}
}
