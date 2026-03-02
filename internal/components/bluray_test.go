package components

import (
	"testing"
)

func TestNewBluRayPlayer(t *testing.T) {
	player := NewBluRayPlayer("Test Player")

	if player.GetName() != "Test Player" {
		t.Errorf("ожидалось имя 'Test Player', получено '%s'", player.GetName())
	}

	if player.IsOn() {
		t.Error("новый проигрыватель должен быть выключен")
	}

	if player.GetDiscTitle() != "" {
		t.Error("новый проигрыватель не должен содержать диск")
	}
}

func TestBluRayPlayer_OnOff(t *testing.T) {
	player := NewBluRayPlayer("Test Player")

	err := player.On()
	if err != nil {
		t.Errorf("не удалось включить проигрыватель: %v", err)
	}

	if !player.IsOn() {
		t.Error("проигрыватель должен быть включен")
	}

	err = player.Off()
	if err != nil {
		t.Errorf("не удалось выключить проигрыватель: %v", err)
	}

	if player.IsOn() {
		t.Error("проигрыватель должен быть выключен")
	}
}

func TestBluRayPlayer_DiscOperations(t *testing.T) {
	player := NewBluRayPlayer("Test Player")
	player.On()

	// Загрузка диска
	err := player.LoadDisc("Test Movie")
	if err != nil {
		t.Errorf("не удалось загрузить диск: %v", err)
	}

	if player.GetDiscTitle() != "Test Movie" {
		t.Errorf("ожидался диск 'Test Movie', получен '%s'", player.GetDiscTitle())
	}

	// Попытка загрузить второй диск
	err = player.LoadDisc("Another Movie")
	if err == nil {
		t.Error("должна быть ошибка при загрузке диска в занятый проигрыватель")
	}

	// Воспроизведение
	err = player.Play()
	if err != nil {
		t.Errorf("не удалось запустить воспроизведение: %v", err)
	}

	if !player.IsPlaying() {
		t.Error("должно быть активное воспроизведение")
	}

	// Пауза
	err = player.Pause()
	if err != nil {
		t.Errorf("не удалось поставить на паузу: %v", err)
	}

	if !player.IsPaused() {
		t.Error("должна быть активная пауза")
	}

	// Остановка
	err = player.Stop()
	if err != nil {
		t.Errorf("не удалось остановить воспроизведение: %v", err)
	}

	if player.IsPlaying() {
		t.Error("воспроизведение должно быть остановлено")
	}

	// Извлечение диска
	err = player.Eject()
	if err != nil {
		t.Errorf("не удалось извлечь диск: %v", err)
	}

	if player.GetDiscTitle() != "" {
		t.Error("диск должен быть извлечен")
	}
}

func TestBluRayPlayer_PlayWithoutDisc(t *testing.T) {
	player := NewBluRayPlayer("Test Player")
	player.On()

	err := player.Play()
	if err == nil {
		t.Error("должна быть ошибка при попытке воспроизведения без диска")
	}
}

func TestBluRayPlayer_PlayWhenOff(t *testing.T) {
	player := NewBluRayPlayer("Test Player")

	err := player.Play()
	if err == nil {
		t.Error("должна быть ошибка при попытке воспроизведения выключенного проигрывателя")
	}
}
