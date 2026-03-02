package facade

import (
	"testing"

	"hometheater/internal/components"
	"hometheater/internal/modes"
)

func TestNewHomeTheaterFacade(t *testing.T) {
	tv := components.NewTV("Test TV")
	bluray := components.NewBluRayPlayer("Test Blu-Ray")
	receiver := components.NewReceiver("Test Receiver")

	facade := NewHomeTheaterFacade(tv, bluray, receiver)

	if facade == nil {
		t.Fatal("фасад не должен быть nil")
	}

	if facade.GetTV() != tv {
		t.Error("TV в фасаде не совпадает")
	}

	if facade.GetBluRayPlayer() != bluray {
		t.Error("Blu-Ray в фасаде не совпадает")
	}

	if facade.GetReceiver() != receiver {
		t.Error("Receiver в фасаде не совпадает")
	}
}

func TestHomeTheaterFacade_WatchMovie(t *testing.T) {
	tv := components.NewTV("Test TV")
	bluray := components.NewBluRayPlayer("Test Blu-Ray")
	receiver := components.NewReceiver("Test Receiver")
	facade := NewHomeTheaterFacade(tv, bluray, receiver)

	err := facade.WatchMovie("Test Movie")
	if err != nil {
		t.Errorf("не удалось начать просмотр фильма: %v", err)
	}

	// Проверяем, что все компоненты включены
	if !tv.IsOn() {
		t.Error("TV должен быть включен")
	}
	if !bluray.IsOn() {
		t.Error("Blu-Ray должен быть включен")
	}
	if !receiver.IsOn() {
		t.Error("Receiver должен быть включен")
	}
}

func TestHomeTheaterFacade_EndMovie(t *testing.T) {
	tv := components.NewTV("Test TV")
	bluray := components.NewBluRayPlayer("Test Blu-Ray")
	receiver := components.NewReceiver("Test Receiver")
	facade := NewHomeTheaterFacade(tv, bluray, receiver)

	// Сначала начинаем просмотр
	facade.WatchMovie("Test Movie")

	// Завершаем просмотр
	err := facade.EndMovie()
	if err != nil {
		t.Errorf("не удалось завершить просмотр фильма: %v", err)
	}

	// Проверяем, что все компоненты выключены
	if tv.IsOn() {
		t.Error("TV должен быть выключен")
	}
	if bluray.IsOn() {
		t.Error("Blu-Ray должен быть выключен")
	}
	if receiver.IsOn() {
		t.Error("Receiver должен быть выключен")
	}
}

func TestHomeTheaterFacade_ListenToMusic(t *testing.T) {
	tv := components.NewTV("Test TV")
	bluray := components.NewBluRayPlayer("Test Blu-Ray")
	receiver := components.NewReceiver("Test Receiver")
	facade := NewHomeTheaterFacade(tv, bluray, receiver)

	err := facade.ListenToMusic()
	if err != nil {
		t.Errorf("не удалось начать прослушивание музыки: %v", err)
	}

	// Проверяем, что ресивер включен
	if !receiver.IsOn() {
		t.Error("Receiver должен быть включен")
	}
}

func TestHomeTheaterFacade_EndMusic(t *testing.T) {
	tv := components.NewTV("Test TV")
	bluray := components.NewBluRayPlayer("Test Blu-Ray")
	receiver := components.NewReceiver("Test Receiver")
	facade := NewHomeTheaterFacade(tv, bluray, receiver)

	facade.ListenToMusic()

	err := facade.EndMusic()
	if err != nil {
		t.Errorf("не удалось завершить прослушивание музыки: %v", err)
	}

	if receiver.IsOn() {
		t.Error("Receiver должен быть выключен")
	}
}

func TestHomeTheaterFacade_ActivateMode(t *testing.T) {
	tv := components.NewTV("Test TV")
	bluray := components.NewBluRayPlayer("Test Blu-Ray")
	receiver := components.NewReceiver("Test Receiver")
	facade := NewHomeTheaterFacade(tv, bluray, receiver)

	// Тестируем режим мультфильмов
	err := facade.ActivateMode(modes.CartoonMode, "Test Cartoon")
	if err != nil {
		t.Errorf("не удалось активировать режим мультфильмов: %v", err)
	}

	if !tv.IsOn() {
		t.Error("TV должен быть включен в режиме мультфильмов")
	}

	// Тестируем классическую музыку
	facade.PowerOff()
	err = facade.ActivateMode(modes.ClassicalMusicMode, "Test Music")
	if err != nil {
		t.Errorf("не удалось активировать режим классической музыки: %v", err)
	}

	// В режиме классической музыки TV должен быть выключен
	if tv.IsOn() {
		t.Error("TV должен быть выключен в режиме классической музыки")
	}

	// Тестируем невалидный режим
	err = facade.ActivateMode(modes.ModeType("invalid"), "")
	if err == nil {
		t.Error("должна быть ошибка при активации невалидного режима")
	}
}

func TestHomeTheaterFacade_PowerOff(t *testing.T) {
	tv := components.NewTV("Test TV")
	bluray := components.NewBluRayPlayer("Test Blu-Ray")
	receiver := components.NewReceiver("Test Receiver")
	facade := NewHomeTheaterFacade(tv, bluray, receiver)

	// Включаем систему
	facade.WatchMovie("Test Movie")

	// Выключаем всю систему
	err := facade.PowerOff()
	if err != nil {
		t.Errorf("не удалось выключить систему: %v", err)
	}

	if tv.IsOn() {
		t.Error("TV должен быть выключен")
	}
	if bluray.IsOn() {
		t.Error("Blu-Ray должен быть выключен")
	}
	if receiver.IsOn() {
		t.Error("Receiver должен быть выключен")
	}
}

func TestHomeTheaterFacade_PowerOffWhenAlreadyOff(t *testing.T) {
	tv := components.NewTV("Test TV")
	bluray := components.NewBluRayPlayer("Test Blu-Ray")
	receiver := components.NewReceiver("Test Receiver")
	facade := NewHomeTheaterFacade(tv, bluray, receiver)

	// Система уже выключена, попытка выключить не должна вызвать ошибку
	err := facade.PowerOff()
	if err != nil {
		t.Errorf("не должно быть ошибки при выключении уже выключенной системы: %v", err)
	}
}
