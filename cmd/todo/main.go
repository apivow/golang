package main

import (
	"bufio"
	"fmt"
	"os"
	"project_go/internal/service"
	"strconv"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	
	for {
		fmt.Println("\n1. Добавить 2. Удалить 3. Список 4. Статус задачи 5. Редактировать статус 0. Завершить")
		fmt.Println("Выберите действие: ")

		scanner.Scan()
		command := scanner.Text()

		switch command {
		case "1":
			fmt.Println("Название задачи")
			scanner.Scan()
			name := scanner.Text()

			err := service.Add(name)
			if err != nil {
				fmt.Println("Ошибка", err)
			} else {
				fmt.Println("Успешно")
			}


		case "2":
			fmt.Println("Введите ID задачи: ")
			scanner.Scan()
			idSTR := scanner.Text()
			id, _ := strconv.Atoi(idSTR)

			err := service.Delete(id)
			if err != nil {
				fmt.Println("Ошибка", err)
			}


		case "3":
			_, err := service.Read()
			if err != nil {
				fmt.Println("Ошибка")
			} else {
				fmt.Println(service.Read())
			}


		case "4":
			fmt.Println("Введите название задачи: ")
			scanner.Scan()
			name := scanner.Text()

			_, err := service.Status(name)
			if err != nil {
				fmt.Println("Ошибка", err)
			} else {
				fmt.Println("Успешно")
			}


		case "5":
			fmt.Println("Введите название задачи: ")
			scanner.Scan()
			name := scanner.Text()

			err := service.EditStatus(name)
			if err != nil {
				fmt.Println("Ошибка", err)
			} else {
				fmt.Println("Статус изменен")
			}

			
		case "0":
			return

		default:
			fmt.Println("Неизавестная команда")
		}
	}
}