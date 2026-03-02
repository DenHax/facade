package components

import (
	"testing"
)

func TestNewTV(t *testing.T) {
	tv := NewTV("Test TV")

	if tv.GetName() != "Test TV" {
		t.Errorf("ожидалось имя 'Test TV', получено '%s'", tv.GetName())
	}

	if tv.IsOn() {
		t.Error("новый TV должен быть выключен")
	}

	if tv.GetDisplayFormat() != "16:9" {
		t.Errorf("ожидался формат '16:9', получен '%s'", tv.GetDisplayFormat())
	}
}

func TestTV_OnOff(t *testing.T) {
	tv := NewTV("Test TV")

	// Включение
	err := tv.On()
	if err != nil {
		t.Errorf("не удалось включить TV: %v", err)
	}

	if !tv.IsOn() {
		t.Error("TV должен быть включен")
	}

	// Повторное включение должно вернуть ошибку
	err = tv.On()
	if err == nil {
		t.Error("повторное включение должно вернуть ошибку")
	}

	// Выключение
	err = tv.Off()
	if err != nil {
		t.Errorf("не удалось выключить TV: %v", err)
	}

	if tv.IsOn() {
		t.Error("TV должен быть выключен")
	}
}

func TestTV_SetDisplayFormat(t *testing.T) {
	tv := NewTV("Test TV")

	// Попытка изменить формат выключенного TV
	err := tv.SetDisplayFormat("4:3")
	if err == nil {
		t.Error("должна быть ошибка при изменении формата выключенного TV")
	}

	// Включаем TV
	tv.On()

	// Тестируем валидные форматы
	validFormats := []string{"16:9", "4:3", "21:9", "auto"}
	for _, format := range validFormats {
		err := tv.SetDisplayFormat(format)
		if err != nil {
			t.Errorf("не удалось установить формат %s: %v", format, err)
		}
		if tv.GetDisplayFormat() != format {
			t.Errorf("ожидался формат %s, получен %s", format, tv.GetDisplayFormat())
		}
	}

	// Тестируем невалидный формат
	err = tv.SetDisplayFormat("invalid")
	if err == nil {
		t.Error("должна быть ошибка при установке невалидного формата")
	}
}

func TestTV_SetBrightnessMode(t *testing.T) {
	tv := NewTV("Test TV")
	tv.On()

	validModes := []string{"low", "normal", "high", "cinema", "sport", "game"}
	for _, mode := range validModes {
		err := tv.SetBrightnessMode(mode)
		if err != nil {
			t.Errorf("не удалось установить режим %s: %v", mode, err)
		}
		if tv.GetBrightnessMode() != mode {
			t.Errorf("ожидался режим %s, получен %s", mode, tv.GetBrightnessMode())
		}
	}

	err := tv.SetBrightnessMode("invalid")
	if err == nil {
		t.Error("должна быть ошибка при установке невалидного режима")
	}
}

func TestTV_Set3DMode(t *testing.T) {
	tv := NewTV("Test TV")

	// Попытка изменить 3D режим выключенного TV
	err := tv.Set3DMode(true)
	if err == nil {
		t.Error("должна быть ошибка при изменении 3D режима выключенного TV")
	}

	tv.On()

	// Включаем 3D
	err = tv.Set3DMode(true)
	if err != nil {
		t.Errorf("не удалось включить 3D: %v", err)
	}
	if !tv.Is3DMode() {
		t.Error("3D должен быть включен")
	}

	// Выключаем 3D
	err = tv.Set3DMode(false)
	if err != nil {
		t.Errorf("не удалось выключить 3D: %v", err)
	}
	if tv.Is3DMode() {
		t.Error("3D должен быть выключен")
	}
}
