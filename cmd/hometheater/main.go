// Package main является точкой входа для демонстрации работы домашнего кинотеатра
package main

import (
	"fmt"
	"hometheater/internal/components"
	"hometheater/internal/facade"
	"hometheater/internal/modes"
)

func main() {
	fmt.Println("╔══════════════════════════════════════════════════════════╗")
	fmt.Println("║     СИСТЕМА УПРАВЛЕНИЯ ДОМАШНИМ КИНОТЕАТРОМ             ║")
	fmt.Println("║     (Паттерн Фасад)                                      ║")
	fmt.Println("╚══════════════════════════════════════════════════════════╝")
	fmt.Println()

	// Создаем компоненты системы
	tv := components.NewTV("Samsung 4K QLED")
	bluray := components.NewBluRayPlayer("Sony Blu-Ray Player")
	receiver := components.NewReceiver("Yamaha RX-V6A")

	// Создаем фасад для управления системой
	homeTheater := facade.NewHomeTheaterFacade(tv, bluray, receiver)

	// Демонстрация 1: Просмотр фильма
	fmt.Println("═══════════════════════════════════════════════════════════")
	fmt.Println("ДЕМОНСТРАЦИЯ 1: Просмотр фильма")
	fmt.Println("═══════════════════════════════════════════════════════════")

	if err := homeTheater.WatchMovie("Матрица"); err != nil {
		fmt.Printf("Ошибка: %v\n", err)
	}

	// Имитация просмотра
	fmt.Println("... просмотр фильма ...")

	if err := homeTheater.EndMovie(); err != nil {
		fmt.Printf("Ошибка: %v\n", err)
	}

	// Демонстрация 2: Прослушивание музыки
	fmt.Println("\n═══════════════════════════════════════════════════════════")
	fmt.Println("ДЕМОНСТРАЦИЯ 2: Прослушивание музыки")
	fmt.Println("═══════════════════════════════════════════════════════════")

	if err := homeTheater.ListenToMusic(); err != nil {
		fmt.Printf("Ошибка: %v\n", err)
	}

	fmt.Println("... прослушивание музыки ...")

	if err := homeTheater.EndMusic(); err != nil {
		fmt.Printf("Ошибка: %v\n", err)
	}

	// Демонстрация 3: Использование предустановленных режимов
	fmt.Println("\n═══════════════════════════════════════════════════════════")
	fmt.Println("ДЕМОНСТРАЦИЯ 3: Предустановленные режимы")
	fmt.Println("═══════════════════════════════════════════════════════════")

	// Режим мультфильмов
	fmt.Println("\n--- Режим: Мультфильмы ---")
	if err := homeTheater.ActivateMode(modes.CartoonMode, "Король Лев"); err != nil {
		fmt.Printf("Ошибка: %v\n", err)
	}

	if err := homeTheater.PowerOff(); err != nil {
		fmt.Printf("Ошибка: %v\n", err)
	}

	// Режим классической музыки
	fmt.Println("\n--- Режим: Классическая музыка ---")
	if err := homeTheater.ActivateMode(modes.ClassicalMusicMode, "Моцарт - Симфония №40"); err != nil {
		fmt.Printf("Ошибка: %v\n", err)
	}

	if err := homeTheater.PowerOff(); err != nil {
		fmt.Printf("Ошибка: %v\n", err)
	}

	// Режим вечеринки
	fmt.Println("\n--- Режим: Вечеринка ---")
	if err := homeTheater.ActivateMode(modes.PartyMode, ""); err != nil {
		fmt.Printf("Ошибка: %v\n", err)
	}

	// Подключаем музыку через другой источник
	fmt.Println("... музыка играет с внешнего источника ...")

	if err := homeTheater.PowerOff(); err != nil {
		fmt.Printf("Ошибка: %v\n", err)
	}

	// Режим игр
	fmt.Println("\n--- Режим: Игры ---")
	if err := homeTheater.ActivateMode(modes.GameMode, ""); err != nil {
		fmt.Printf("Ошибка: %v\n", err)
	}

	fmt.Println("... игра запущена на консоли ...")

	if err := homeTheater.PowerOff(); err != nil {
		fmt.Printf("Ошибка: %v\n", err)
	}

	// Вывод списка всех доступных режимов
	fmt.Println("\n═══════════════════════════════════════════════════════════")
	fmt.Println("ДОСТУПНЫЕ РЕЖИМЫ:")
	fmt.Println("═══════════════════════════════════════════════════════════")
	for _, mode := range modes.GetAllModes() {
		fmt.Printf("  • %s (%s)\n", modes.GetModeName(mode), mode)
	}

	fmt.Println("\n═══════════════════════════════════════════════════════════")
	fmt.Println("ДЕМОНСТРАЦИЯ ЗАВЕРШЕНА")
	fmt.Println("═══════════════════════════════════════════════════════════")
}
