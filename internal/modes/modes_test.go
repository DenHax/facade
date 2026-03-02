package modes

import (
	"testing"
)

func TestGetModeConfig(t *testing.T) {
	tests := []struct {
		mode        ModeType
		expectError bool
		name        string
	}{
		{MovieMode, false, "Кино"},
		{CartoonMode, false, "Мультфильмы"},
		{ClassicalMusicMode, false, "Классическая музыка"},
		{PartyMode, false, "Вечеринка"},
		{GameMode, false, "Игры"},
		{SportMode, false, "Спорт"},
		{ModeType("invalid"), true, ""},
	}

	for _, tt := range tests {
		config, err := GetModeConfig(tt.mode)

		if tt.expectError {
			if err == nil {
				t.Errorf("для режима %s ожидалась ошибка", tt.mode)
			}
		} else {
			if err != nil {
				t.Errorf("для режима %s не ожидалась ошибка: %v", tt.mode, err)
			}
			if config.Name != tt.name {
				t.Errorf("для режима %s ожидалось название '%s', получено '%s'", tt.mode, tt.name, config.Name)
			}
		}
	}
}

func TestGetAllModes(t *testing.T) {
	modes := GetAllModes()

	expectedCount := 6
	if len(modes) != expectedCount {
		t.Errorf("ожидалось %d режимов, получено %d", expectedCount, len(modes))
	}

	// Проверяем, что все ожидаемые режимы присутствуют
	expectedModes := []ModeType{
		MovieMode,
		CartoonMode,
		ClassicalMusicMode,
		PartyMode,
		GameMode,
		SportMode,
	}

	for _, expected := range expectedModes {
		found := false
		for _, mode := range modes {
			if mode == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("режим %s не найден в списке всех режимов", expected)
		}
	}
}

func TestGetModeName(t *testing.T) {
	tests := []struct {
		mode         ModeType
		expectedName string
	}{
		{MovieMode, "Кино"},
		{CartoonMode, "Мультфильмы"},
		{ClassicalMusicMode, "Классическая музыка"},
		{PartyMode, "Вечеринка"},
		{GameMode, "Игры"},
		{SportMode, "Спорт"},
		{ModeType("unknown"), "unknown"},
	}

	for _, tt := range tests {
		name := GetModeName(tt.mode)
		if name != tt.expectedName {
			t.Errorf("для режима %s ожидалось название '%s', получено '%s'", tt.mode, tt.expectedName, name)
		}
	}
}

func TestMovieModeConfig(t *testing.T) {
	config, err := GetModeConfig(MovieMode)
	if err != nil {
		t.Fatalf("не удалось получить конфигурацию: %v", err)
	}

	// Проверяем настройки для режима кино
	if !config.TVOn {
		t.Error("TV должен быть включен в режиме кино")
	}
	if !config.ReceiverOn {
		t.Error("Receiver должен быть включен в режиме кино")
	}
	if !config.BlurayOn {
		t.Error("Blu-Ray должен быть включен в режиме кино")
	}
	if config.DisplayFormat != "16:9" {
		t.Errorf("ожидался формат 16:9, получен %s", config.DisplayFormat)
	}
	if config.BrightnessMode != "cinema" {
		t.Errorf("ожидался режим яркости cinema, получен %s", config.BrightnessMode)
	}
	if config.Is3DMode {
		t.Error("3D должен быть выключен в режиме кино")
	}
	if config.Volume != 35 {
		t.Errorf("ожидалась громкость 35, получена %d", config.Volume)
	}
	if config.SurroundMode != "dolby" {
		t.Errorf("ожидался режим dolby, получен %s", config.SurroundMode)
	}
}

func TestClassicalMusicModeConfig(t *testing.T) {
	config, err := GetModeConfig(ClassicalMusicMode)
	if err != nil {
		t.Fatalf("не удалось получить конфигурацию: %v", err)
	}

	// Проверяем настройки для классической музыки
	if config.TVOn {
		t.Error("TV должен быть выключен в режиме классической музыки")
	}
	if !config.ReceiverOn {
		t.Error("Receiver должен быть включен в режиме классической музыки")
	}
	if !config.BlurayOn {
		t.Error("Blu-Ray должен быть включен в режиме классической музыки")
	}
	if config.SurroundMode != "concert" {
		t.Errorf("ожидался режим concert, получен %s", config.SurroundMode)
	}
}
