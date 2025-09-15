package main

import (
	"log"
	"net/http"
	"os"

	"go_final_project/pkg/api" // Добавь этот импорт
	"go_final_project/pkg/db"
)

func main() {
	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = "scheduler.db"
	}

	err := db.Init(dbFile)
	if err != nil {
		log.Fatal("Ошибка инициализации БД:", err)
	}

	api.Init() // Инициализация API обработчиков

	port := getPort()
	webDir := "./web"

	http.Handle("/", http.FileServer(http.Dir(webDir)))

	log.Printf("Сервер запущен на порту %s", port)
	err = http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatal("Ошибка сервера:", err)
	}
}

func getPort() string {
	port := os.Getenv("TODO_PORT")
	if port == "" {
		return "7540"
	}
	return port
}
