package main

import (
	"fmt"
	"net"
)

// ### Требования к серверу:
// - Слушает подключения на порту `8080`
// - При подключении клиента отправляет строку `"OK\n"`
// - Закрывает соединение после отправки ответа
// - Должен корректно обрабатывать множественные подключения

func main() {
	errChan := make(chan error, 1)
	// инициализация сервера - слушает подключения на порту `8080`
	server, errorServer := net.Listen("tcp", ":8080")
	if errorServer != nil {
		fmt.Println("ошибка Listen: ", errorServer, "\n")
		return
	}

	defer server.Close()
	fmt.Print("сервер \n")

	for {
		go func() {
			connect, error := server.Accept()
			defer connect.Close()
			if error != nil {
				errChan <- fmt.Errorf("ошибка Connection %w", error)
			}

			// отправка ответа клиенту
			n, error := connect.Write([]byte("OK\n"))
			fmt.Print("сервер n ", n, "\n")
			if error != nil {
				errChan <- fmt.Errorf("ошибка Write %w", error)
			}
		}()

		select {
		case err := <-errChan:
			fmt.Println("ошибка сервера: ", err, "\n")
		default:
		}
	}
}
