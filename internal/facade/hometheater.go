// Package facade реализует паттерн Фасад для управления домашним кинотеатром
package facade

import (
	"fmt"
	"hometheater/internal/modes"
	"hometheater/pkg/interfaces"
)

// HomeTheaterFacade предоставляет упрощенный интерфейс для управления домашним кинотеатром
type HomeTheaterFacade struct {
	tv       interfaces.TV
	bluray   interfaces.BluRayPlayer
	receiver interfaces.Receiver
}

// NewHomeTheaterFacade создает новый фасад домашнего кинотеатра
func NewHomeTheaterFacade(tv interfaces.TV, bluray interfaces.BluRayPlayer, receiver interfaces.Receiver) *HomeTheaterFacade {
	return &HomeTheaterFacade{
		tv:       tv,
		bluray:   bluray,
		receiver: receiver,
	}
}

// WatchMovie включает систему для просмотра фильма
func (h *HomeTheaterFacade) WatchMovie(movie string) error {
	fmt.Println("\n=== Начинаем просмотр фильма ===")

	if err := h.tv.On(); err != nil {
		return fmt.Errorf("ошибка включения TV: %w", err)
	}

	if err := h.receiver.On(); err != nil {
		return fmt.Errorf("ошибка включения ресивера: %w", err)
	}

	if err := h.bluray.On(); err != nil {
		return fmt.Errorf("ошибка включения Blu-Ray: %w", err)
	}

	if err := h.tv.SetDisplayFormat("16:9"); err != nil {
		return fmt.Errorf("ошибка настройки формата: %w", err)
	}

	if err := h.tv.SetBrightnessMode("cinema"); err != nil {
		return fmt.Errorf("ошибка настройки яркости: %w", err)
	}

	if err := h.tv.Set3DMode(false); err != nil {
		return fmt.Errorf("ошибка настройки 3D: %w", err)
	}

	if err := h.receiver.SetVolume(35); err != nil {
		return fmt.Errorf("ошибка настройки громкости: %w", err)
	}

	if err := h.receiver.SetSurroundMode("dolby"); err != nil {
		return fmt.Errorf("ошибка настройки режима звука: %w", err)
	}

	if err := h.bluray.LoadDisc(movie); err != nil {
		return fmt.Errorf("ошибка загрузки диска: %w", err)
	}

	if err := h.bluray.Play(); err != nil {
		return fmt.Errorf("ошибка запуска воспроизведения: %w", err)
	}

	fmt.Println("=== Система готова к просмотру фильма ===")
	return nil
}

// EndMovie завершает просмотр фильма и выключает систему
func (h *HomeTheaterFacade) EndMovie() error {
	fmt.Println("\n=== Завершаем просмотр фильма ===")

	if err := h.bluray.Stop(); err != nil {
		return fmt.Errorf("ошибка остановки воспроизведения: %w", err)
	}

	if err := h.bluray.Eject(); err != nil {
		return fmt.Errorf("ошибка извлечения диска: %w", err)
	}

	if err := h.bluray.Off(); err != nil {
		return fmt.Errorf("ошибка выключения Blu-Ray: %w", err)
	}

	if err := h.receiver.Off(); err != nil {
		return fmt.Errorf("ошибка выключения ресивера: %w", err)
	}

	if err := h.tv.Off(); err != nil {
		return fmt.Errorf("ошибка выключения TV: %w", err)
	}

	fmt.Println("=== Система выключена ===")
	return nil
}

// ListenToMusic включает систему для прослушивания музыки
func (h *HomeTheaterFacade) ListenToMusic() error {
	fmt.Println("\n=== Начинаем прослушивание музыки ===")

	if err := h.receiver.On(); err != nil {
		return fmt.Errorf("ошибка включения ресивера: %w", err)
	}

	if err := h.receiver.SetVolume(25); err != nil {
		return fmt.Errorf("ошибка настройки громкости: %w", err)
	}

	if err := h.receiver.SetSurroundMode("stereo"); err != nil {
		return fmt.Errorf("ошибка настройки режима звука: %w", err)
	}

	fmt.Println("=== Система готова к прослушиванию музыки ===")
	return nil
}

// EndMusic завершает прослушивание музыки
func (h *HomeTheaterFacade) EndMusic() error {
	fmt.Println("\n=== Завершаем прослушивание музыки ===")

	if err := h.receiver.Off(); err != nil {
		return fmt.Errorf("ошибка выключения ресивера: %w", err)
	}

	fmt.Println("=== Система выключена ===")
	return nil
}

// ActivateMode активирует предустановленный режим
func (h *HomeTheaterFacade) ActivateMode(mode modes.ModeType, discTitle string) error {
	config, err := modes.GetModeConfig(mode)
	if err != nil {
		return err
	}

	fmt.Printf("\n=== Активация режима: %s ===\n", config.Name)

	// Включаем компоненты
	if config.TVOn {
		if err := h.tv.On(); err != nil {
			return fmt.Errorf("ошибка включения TV: %w", err)
		}
	}

	if config.ReceiverOn {
		if err := h.receiver.On(); err != nil {
			return fmt.Errorf("ошибка включения ресивера: %w", err)
		}
	}

	if config.BlurayOn {
		if err := h.bluray.On(); err != nil {
			return fmt.Errorf("ошибка включения Blu-Ray: %w", err)
		}
	}

	// Настраиваем TV
	if config.TVOn {
		if err := h.tv.SetDisplayFormat(config.DisplayFormat); err != nil {
			return fmt.Errorf("ошибка настройки формата: %w", err)
		}

		if err := h.tv.SetBrightnessMode(config.BrightnessMode); err != nil {
			return fmt.Errorf("ошибка настройки яркости: %w", err)
		}

		if err := h.tv.Set3DMode(config.Is3DMode); err != nil {
			return fmt.Errorf("ошибка настройки 3D: %w", err)
		}
	}

	// Настраиваем ресивер
	if config.ReceiverOn {
		if err := h.receiver.SetVolume(config.Volume); err != nil {
			return fmt.Errorf("ошибка настройки громкости: %w", err)
		}

		if err := h.receiver.SetSurroundMode(config.SurroundMode); err != nil {
			return fmt.Errorf("ошибка настройки режима звука: %w", err)
		}
	}

	// Загружаем и воспроизводим диск если нужно
	if config.BlurayOn && discTitle != "" {
		if err := h.bluray.LoadDisc(discTitle); err != nil {
			return fmt.Errorf("ошибка загрузки диска: %w", err)
		}

		if err := h.bluray.Play(); err != nil {
			return fmt.Errorf("ошибка запуска воспроизведения: %w", err)
		}
	}

	fmt.Printf("=== Режим '%s' активирован ===\n\n", config.Name)
	return nil
}

// PowerOff выключает всю систему
func (h *HomeTheaterFacade) PowerOff() error {
	fmt.Println("\n=== Выключение всей системы ===")

	if h.bluray.IsOn() {
		if err := h.bluray.Stop(); err != nil {
			return fmt.Errorf("ошибка остановки Blu-Ray: %w", err)
		}
		if err := h.bluray.Eject(); err != nil {
			return fmt.Errorf("ошибка извлечения диска: %w", err)
		}
		if err := h.bluray.Off(); err != nil {
			return fmt.Errorf("ошибка выключения Blu-Ray: %w", err)
		}
	}

	if h.receiver.IsOn() {
		if err := h.receiver.Off(); err != nil {
			return fmt.Errorf("ошибка выключения ресивера: %w", err)
		}
	}

	if h.tv.IsOn() {
		if err := h.tv.Off(); err != nil {
			return fmt.Errorf("ошибка выключения TV: %w", err)
		}
	}

	fmt.Println("=== Вся система выключена ===")
	return nil
}

// GetTV возвращает TV
func (h *HomeTheaterFacade) GetTV() interfaces.TV {
	return h.tv
}

// GetBluRayPlayer возвращает Blu-Ray проигрыватель
func (h *HomeTheaterFacade) GetBluRayPlayer() interfaces.BluRayPlayer {
	return h.bluray
}

// GetReceiver возвращает ресивер
func (h *HomeTheaterFacade) GetReceiver() interfaces.Receiver {
	return h.receiver
}
