// Package modes предоставляет предустановленные режимы работы домашнего кинотеатра
package modes

import (
	"fmt"
)

// ModeType определяет тип режима
type ModeType string

const (
	// MovieMode режим просмотра фильмов
	MovieMode ModeType = "movie"
	// CartoonMode режим просмотра мультфильмов
	CartoonMode ModeType = "cartoon"
	// ClassicalMusicMode режим классической музыки
	ClassicalMusicMode ModeType = "classical"
	// PartyMode режим вечеринки
	PartyMode ModeType = "party"
	// GameMode режим игр
	GameMode ModeType = "game"
	// SportMode режим спортивных трансляций
	SportMode ModeType = "sport"
)

// ModeConfig содержит конфигурацию режима
type ModeConfig struct {
	Name           string
	TVOn           bool
	ReceiverOn     bool
	BlurayOn       bool
	DisplayFormat  string
	BrightnessMode string
	Is3DMode       bool
	Volume         int
	SurroundMode   string
}

// GetModeConfig возвращает конфигурацию для указанного режима
func GetModeConfig(mode ModeType) (ModeConfig, error) {
	switch mode {
	case MovieMode:
		return ModeConfig{
			Name:           "Кино",
			TVOn:           true,
			ReceiverOn:     true,
			BlurayOn:       true,
			DisplayFormat:  "16:9",
			BrightnessMode: "cinema",
			Is3DMode:       false,
			Volume:         35,
			SurroundMode:   "dolby",
		}, nil

	case CartoonMode:
		return ModeConfig{
			Name:           "Мультфильмы",
			TVOn:           true,
			ReceiverOn:     true,
			BlurayOn:       true,
			DisplayFormat:  "16:9",
			BrightnessMode: "high",
			Is3DMode:       false,
			Volume:         30,
			SurroundMode:   "stereo",
		}, nil

	case ClassicalMusicMode:
		return ModeConfig{
			Name:           "Классическая музыка",
			TVOn:           false,
			ReceiverOn:     true,
			BlurayOn:       true,
			DisplayFormat:  "16:9",
			BrightnessMode: "normal",
			Is3DMode:       false,
			Volume:         25,
			SurroundMode:   "concert",
		}, nil

	case PartyMode:
		return ModeConfig{
			Name:           "Вечеринка",
			TVOn:           true,
			ReceiverOn:     true,
			BlurayOn:       false,
			DisplayFormat:  "16:9",
			BrightnessMode: "high",
			Is3DMode:       false,
			Volume:         60,
			SurroundMode:   "dts",
		}, nil

	case GameMode:
		return ModeConfig{
			Name:           "Игры",
			TVOn:           true,
			ReceiverOn:     true,
			BlurayOn:       false,
			DisplayFormat:  "16:9",
			BrightnessMode: "game",
			Is3DMode:       false,
			Volume:         40,
			SurroundMode:   "game",
		}, nil

	case SportMode:
		return ModeConfig{
			Name:           "Спорт",
			TVOn:           true,
			ReceiverOn:     true,
			BlurayOn:       false,
			DisplayFormat:  "16:9",
			BrightnessMode: "sport",
			Is3DMode:       false,
			Volume:         45,
			SurroundMode:   "dolby",
		}, nil

	default:
		return ModeConfig{}, fmt.Errorf("неизвестный режим: %s", mode)
	}
}

// GetAllModes возвращает список всех доступных режимов
func GetAllModes() []ModeType {
	return []ModeType{
		MovieMode,
		CartoonMode,
		ClassicalMusicMode,
		PartyMode,
		GameMode,
		SportMode,
	}
}

// GetModeName возвращает название режима на русском языке
func GetModeName(mode ModeType) string {
	config, err := GetModeConfig(mode)
	if err != nil {
		return string(mode)
	}
	return config.Name
}
