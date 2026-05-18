package server

import (
	"fmt"
	"log"
	"net/http"

	"github.com/ananas1k289/final-project/pkg/api"
)

func Run(port int) {
	api.Init()

	http.Handle("/", http.FileServer(http.Dir("./web")))

	addr := fmt.Sprintf(":%d", port)
	log.Printf("Сервер запущен на http://localhost%s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Ошибка запуска сервера: %v", err)
	}
}
