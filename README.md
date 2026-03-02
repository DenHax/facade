# Home Theater Control System

Система управления домашним кинотеатром на Go с использованием паттерна проектирования **Фасад (Facade)**.

## Описание

Проект демонстрирует реализацию паттерна Фасад для управления сложной системой домашнего кинотеатра. Фасад предоставляет упрощенный интерфейс для работы с множеством подсистем (телевизор, Blu-Ray проигрыватель, ресивер).

## Архитектура

### Компоненты системы

1. **TV (Телевизор)**
   - Включение/выключение
   - Формат отображения (16:9, 4:3, 21:9, auto)
   - Режим яркости (low, normal, high, cinema, sport, game)
   - 3D режим

2. **BluRayPlayer (Blu-Ray проигрыватель)**
   - Включение/выключение
   - Загрузка/извлечение диска
   - Воспроизведение, пауза, остановка

3. **Receiver (Ресивер)**
   - Включение/выключение
   - Громкость (0-100)
   - Режимы объемного звучания (stereo, dolby, dts, prologic, mono, concert, movie, game)
   - Mute/Unmute

### Паттерн Фасад

`HomeTheaterFacade` предоставляет упрощенные методы:
- `WatchMovie(movie string)` - настройка системы для просмотра фильма
- `EndMovie()` - завершение просмотра и выключение
- `ListenToMusic()` - настройка для прослушивания музыки
- `EndMusic()` - завершение прослушивания
- `ActivateMode(mode, discTitle)` - активация предустановленного режима
- `PowerOff()` - полное выключение системы

### Режимы работы

- **Кино (Movie)** - оптимальные настройки для фильмов
- **Мультфильмы (Cartoon)** - яркое изображение, стерео звук
- **Классическая музыка (Classical)** - только ресивер с концертным режимом
- **Вечеринка (Party)** - высокая громкость, DTS
- **Игры (Game)** - игровой режим
- **Спорт (Sport)** - спортивный режим

## Структура проекта

```
.
├── cmd/
│   └── hometheater/
│       └── main.go              # Точка входа
├── internal/
│   ├── components/
│   │   ├── tv.go               # TV компонент
│   │   ├── bluray.go           # Blu-Ray компонент
│   │   ├── receiver.go         # Receiver компонент
│   │   └── *_test.go           # Тесты компонентов
│   ├── facade/
│   │   ├── hometheater.go      # Реализация Фасада
│   │   └── hometheater_test.go # Тесты фасада
│   └── modes/
│       ├── modes.go            # Режимы работы
│       └── modes_test.go       # Тесты режимов
├── pkg/
│   └── interfaces/
│       └── components.go       # Интерфейсы компонентов
├── go.mod
├── go.sum
├── AGENT.md                     # Правила разработки
└── README.md                    # Этот файл
```

## Установка и запуск

```bash
# Клонирование репозитория
git clone <repository-url>
cd hometheater

# Запуск приложения
go run cmd/hometheater/main.go

# Сборка
go build -o hometheater cmd/hometheater/main.go
./hometheater
```

## Тестирование

```bash
# Запуск всех тестов
go test ./...

# Запуск тестов с покрытием
go test -cover ./...

# Запуск тестов с детальным выводом
go test -v ./...
```

### Результаты тестирования

- **internal/components**: 87.8% покрытия
- **internal/facade**: 66.7% покрытия
- **internal/modes**: 100% покрытия

## Примеры использования

### Базовое использование

```go
package main

import (
    "hometheater/internal/components"
    "hometheater/internal/facade"
)

func main() {
    // Создаем компоненты
    tv := components.NewTV("Samsung 4K")
    bluray := components.NewBluRayPlayer("Sony")
    receiver := components.NewReceiver("Yamaha")
    
    // Создаем фасад
    ht := facade.NewHomeTheaterFacade(tv, bluray, receiver)
    
    // Смотрим фильм
    ht.WatchMovie("Матрица")
    // ... просмотр фильма ...
    ht.EndMovie()
}
```

### Использование режимов

```go
import "hometheater/internal/modes"

// Активируем режим мультфильмов
ht.ActivateMode(modes.CartoonMode, "Король Лев")

// Выключаем систему
ht.PowerOff()
```

## Технологии

- **Язык**: Go 1.23+
- **Паттерны**: Фасад (Facade), Интерфейсы
- **Тестирование**: Встроенное тестирование Go

## Лицензия

MIT License
