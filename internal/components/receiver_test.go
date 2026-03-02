package components

import (
	"testing"
)

func TestNewReceiver(t *testing.T) {
	receiver := NewReceiver("Test Receiver")

	if receiver.GetName() != "Test Receiver" {
		t.Errorf("ожидалось имя 'Test Receiver', получено '%s'", receiver.GetName())
	}

	if receiver.IsOn() {
		t.Error("новый ресивер должен быть выключен")
	}

	if receiver.GetVolume() != 20 {
		t.Errorf("ожидалась громкость 20, получена %d", receiver.GetVolume())
	}

	if receiver.GetSurroundMode() != "stereo" {
		t.Errorf("ожидался режим 'stereo', получен '%s'", receiver.GetSurroundMode())
	}
}

func TestReceiver_OnOff(t *testing.T) {
	receiver := NewReceiver("Test Receiver")

	err := receiver.On()
	if err != nil {
		t.Errorf("не удалось включить ресивер: %v", err)
	}

	if !receiver.IsOn() {
		t.Error("ресивер должен быть включен")
	}

	err = receiver.Off()
	if err != nil {
		t.Errorf("не удалось выключить ресивер: %v", err)
	}

	if receiver.IsOn() {
		t.Error("ресивер должен быть выключен")
	}
}

func TestReceiver_SetVolume(t *testing.T) {
	receiver := NewReceiver("Test Receiver")
	receiver.On()

	// Тестируем валидные значения громкости
	testVolumes := []int{0, 10, 50, 100}
	for _, vol := range testVolumes {
		err := receiver.SetVolume(vol)
		if err != nil {
			t.Errorf("не удалось установить громкость %d: %v", vol, err)
		}
		if receiver.GetVolume() != vol {
			t.Errorf("ожидалась громкость %d, получена %d", vol, receiver.GetVolume())
		}
	}

	// Тестируем невалидные значения
	invalidVolumes := []int{-1, 101}
	for _, vol := range invalidVolumes {
		err := receiver.SetVolume(vol)
		if err == nil {
			t.Errorf("должна быть ошибка при установке громкости %d", vol)
		}
	}

	// Тестируем установку громкости на выключенном ресивере
	receiver.Off()
	err := receiver.SetVolume(50)
	if err == nil {
		t.Error("должна быть ошибка при изменении громкости выключенного ресивера")
	}
}

func TestReceiver_SetSurroundMode(t *testing.T) {
	receiver := NewReceiver("Test Receiver")
	receiver.On()

	validModes := []string{"stereo", "dolby", "dts", "prologic", "mono", "concert", "movie", "game"}
	for _, mode := range validModes {
		err := receiver.SetSurroundMode(mode)
		if err != nil {
			t.Errorf("не удалось установить режим %s: %v", mode, err)
		}
		if receiver.GetSurroundMode() != mode {
			t.Errorf("ожидался режим %s, получен %s", mode, receiver.GetSurroundMode())
		}
	}

	err := receiver.SetSurroundMode("invalid")
	if err == nil {
		t.Error("должна быть ошибка при установке невалидного режима")
	}
}

func TestReceiver_Mute(t *testing.T) {
	receiver := NewReceiver("Test Receiver")
	receiver.On()

	// Включаем mute
	err := receiver.Mute()
	if err != nil {
		t.Errorf("не удалось включить mute: %v", err)
	}

	if !receiver.IsMuted() {
		t.Error("mute должен быть включен")
	}

	// Повторный вызов Mute должен вернуть ошибку
	err = receiver.Mute()
	if err == nil {
		t.Error("должна быть ошибка при повторном вызове Mute")
	}

	// Выключаем mute
	err = receiver.Unmute()
	if err != nil {
		t.Errorf("не удалось выключить mute: %v", err)
	}

	if receiver.IsMuted() {
		t.Error("mute должен быть выключен")
	}

	// Установка громкости должна отключать mute
	receiver.Mute()
	receiver.SetVolume(50)
	if receiver.IsMuted() {
		t.Error("установка громкости должна отключать mute")
	}
}

func TestReceiver_MuteWhenOff(t *testing.T) {
	receiver := NewReceiver("Test Receiver")

	err := receiver.Mute()
	if err == nil {
		t.Error("должна быть ошибка при попытке mute выключенного ресивера")
	}
}
