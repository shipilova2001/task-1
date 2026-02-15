package main

import (
	"bytes"
	"fmt"
	"net"
)

// ### Требования к клиенту:
// - Подключается к серверу на `localhost:8080`
// - Читает ответ от сервера
// - Проверяет, что получен ответ `"OK\n"`
// - Корректно закрывает соединение

func main() {
	errChan := make(chan error, 1)

	go func() {
		// клиент - подкл к серверу (в горутине, тк возможно множественные подкл-ия)
		conn, errorClient := net.Dial("tcp", ":8080")
		if errorClient != nil {
			fmt.Println("ошибка Dial: ", errorClient, "\n")
			return
		}
		defer conn.Close()
		fmt.Print("клиент \n")

		result := make([]byte, 3)

		n, error := conn.Read(result)
		if error != nil {
			errChan <- fmt.Errorf("ошибка Read %w", error)
		}
		fmt.Print("клиент n ", n, "\n")
		fmt.Printf("As result:      %x\n", result)
		fmt.Printf("As byte:      %x\n", []byte("OK\n"))

		if bytes.Equal(result, []byte("OK\n")) {
			errChan <- fmt.Errorf("ошибка, ответ не равен OK")
		}
	}()
	select {
	case err := <-errChan:
		fmt.Println("ошибка клиента: ", err, "\n")
	default:
	}
}
