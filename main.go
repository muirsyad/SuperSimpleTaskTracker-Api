package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"rest/internal/handler"
	"time"

	"github.com/go-chi/chi/v5"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

type message struct {
	Message string `json:"message"`
}

// modal class
type role struct {
	id   int
	name string
}

type project struct {
	id   int
	name string
}

type status struct {
	id   int
	name string
}

type users struct {
	id       int
	name     string
	email    string
	password string
	role     string
}

type task struct {
	id          int
	title       string
	description string
	dueOn       int
	projectId   int
	status      int
	userId      int
}

type authPayload struct {
	Email    string
	Password string
}

type messageResponse struct {
	Message string `json:"message"`
}

func loadEnv() {
	if err := godotenv.Load(); err != nil {
		fmt.Println("missing env")
	}
}

func main() {

	loadEnv()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	db, ok := os.LookupEnv("DATABASE_URL")
	if !ok {
		fmt.Println("DATABASE_URL is not set")
	}
	fmt.Println(db)
	db2, err := sql.Open("pgx", db)
	if err != nil {
		fmt.Println("got error nigga")
		fmt.Println(err)
	}
	fmt.Println(db2)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db2.PingContext(ctx); err != nil {
		fmt.Println("database ping failed:", err)
	} else {
		fmt.Println("database connected")
	}
	r := chi.NewRouter()

	r.Post("/auth", handler.AuthHandler)

	http.ListenAndServe(":"+port, r)
}
