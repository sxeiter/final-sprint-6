package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {

	logger := log.New(os.Stdout, "[MorseServer] ", log.LstdFlags)

	srv := server.NewServer(logger)

	if err := srv.Run(); err != nil {
		logger.Fatal("Критическая ошибка при запуске сервера: ", err)
	}
}
