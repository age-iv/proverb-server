package main

import (
	"fmt"
	"log"
	"math/rand"
	"net"
	"time"
)

// Список Go-поговорок (взяты с официального сайта go-proverbs.github.io)
var proverbs = []string{
	"Don't communicate by sharing memory, share memory by communicating.",
	"Concurrency is not parallelism.",
	"Channels orchestrate; mutexes serialize.",
	"The bigger the interface, the weaker the abstraction.",
	"Make the zero value useful.",
	"Gofmt's style is no one's favorite, yet gofmt is everyone's favorite.",
	"Documentation is for users.",
	"A little copying is better than a little dependency.",
	"Clear is better than clever.",
	"Reflection is never clear.",
	"Errors are values.",
	"Don't just check errors, handle them gracefully.",
	"Design the architecture, name the components, document the details.",
	"Gophers are the Gophers of Go.",
}

// handleConnection обрабатывает одно клиентское подключение.
// Каждые 3 секунды отправляет случайную поговорку.
func handleConnection(conn net.Conn) {
	defer conn.Close()

	log.Printf("Клиент подключён: %s", conn.RemoteAddr())

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		// Выбираем случайную поговорку
		proverb := proverbs[rand.Intn(len(proverbs))]
		// Отправляем клиенту с переводом строки
		_, err := fmt.Fprintf(conn, "%s\n", proverb)
		if err != nil {
			// Если ошибка (клиент отключился), завершаем горутину
			log.Printf("Клиент %s отключился: %v", conn.RemoteAddr(), err)
			return
		}
	}
}

func main() {
	// Инициализируем генератор случайных чисел
	rand.Seed(time.Now().UnixNano())

	// Запускаем TCP-сервер на порту 8080
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatalf("Не удалось запустить сервер: %v", err)
	}
	defer listener.Close()

	log.Println("Сервер запущен на порту 8080. Ожидаем подключения...")

	// Бесконечно принимаем новые соединения
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Ошибка при принятии соединения: %v", err)
			continue
		}
		// Каждое подключение обрабатывается в отдельной горутине
		go handleConnection(conn)
	}
}
