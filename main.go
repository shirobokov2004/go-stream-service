package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

// streamHandler обрабатывает запросы пользователей на прослушивание музыки
func streamHandler(w http.ResponseWriter, r *http.Request) {
	// Открываем аудиофайл
	trackName := r.PathValue("track")
	if trackName == "" {
		http.Error(w, "No name", http.StatusBadRequest)
		return
	}
	safeTrackName := filepath.Base(trackName)

	file, err := os.Open(safeTrackName)
	if err != nil {
		log.Printf("Ошибка открытия файла: %v", err)
		http.Error(w, "Аудиофайл не найден", http.StatusNotFound)
		return
	}
	// Гарантируем закрытие файла после того, как клиент отключится
	defer file.Close()

	// Устанавливаем правильные HTTP-заголовки для стриминга аудио
	w.Header().Set("Content-Type", "audio/mpeg")
	w.Header().Set("Transfer-Encoding", "chunked")
	w.Header().Set("Connection", "keep-alive")

	log.Println("Клиент подключился, начинаем стриминг...")

	// Буфер для чтения файла кусочками по 32 Килобайта
	buffer := make([]byte, 32*1024)

	// Копируем данные из файла в HTTP-ответ кусочками в цикле.
	// io.CopyBuffer делает это эффективно, не загружая весь файл в оперативную память.
	_, err = io.CopyBuffer(w, file, buffer)
	if err != nil {
		log.Printf("Стриминг прерван: %v", err)
		return
	}

	log.Println("Стриминг файла успешно завершен.")
}

func main() {
	// Регистрируем наш эндпоинт
	http.HandleFunc("/stream/{track}", streamHandler)

	port := ":8080"
	fmt.Printf("Сервер запущен на http://localhost%s/stream\n", port)

	// Запускаем веб-сервер (он под капотом использует goroutines на каждый запрос)
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Не удалось запустить сервер: %v", err)
	}
}
