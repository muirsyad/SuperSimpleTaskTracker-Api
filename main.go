package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"rest/internal/handler"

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
	app := &handler.App{
		DB: db2}

	r := chi.NewRouter()

	r.Post("/auth", app.AuthHandler)
	//role api
	r.Get("/role", app.GetRoleHandler)
	r.Get("/role/{id}", app.GetRoleByIdHandler)
	r.Post("/role", app.CreateRoleHandler)
	r.Patch("/role", app.CreateRoleHandler)
	r.Delete("/role/{id}", app.DeleteRoleHandler)

	http.ListenAndServe(":"+port, r)
}
