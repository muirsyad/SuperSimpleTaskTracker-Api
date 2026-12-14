package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

type authPayload struct {
	Email    string
	Password string
}

func (a *App) AuthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		log.Printf("error dude fuck")
		return
	}
	defer r.Body.Close()

	var payload authPayload

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "cannot read body", http.StatusBadRequest)
		return
	}

	if err := json.Unmarshal(body, &payload); err != nil {
		http.Error(w, "Invalid json", http.StatusBadRequest)
	}

	if payload.Email == "" {
		http.Error(w, "Email is required", http.StatusBadRequest)
		return
	}

	fmt.Println(payload.Email)
	GetDbConnection()
	JsonWrite(w, http.StatusOK, messageResponse{Message: "success auth"})

}
