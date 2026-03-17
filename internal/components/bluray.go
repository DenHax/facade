package components

import (
	"fmt"
)

// BluRayPlayer представляет Blu-Ray проигрыватель
type BluRayPlayer struct {
	name      string
	isOn      bool
	isPlaying bool
	isPaused  bool
	discTitle string
}

// NewBluRayPlayer создает новый экземпляр Blu-Ray проигрывателя
func NewBluRayPlayer(name string) *BluRayPlayer {
	return &BluRayPlayer{
		name:      name,
		isOn:      false,
		isPlaying: false,
		isPaused:  false,
		discTitle: "",
	}
}

// On включает Blu-Ray проигрыватель
func (b *BluRayPlayer) On() error {
	if b.isOn {
		return fmt.Errorf("Blu-Ray проигрыватель %s уже включен", b.name)
	}
	b.isOn = true
	fmt.Printf("[Blu-Ray] %s: включен\n", b.name)
	return nil
}

// Off выключает Blu-Ray проигрыватель
func (b *BluRayPlayer) Off() error {
	if !b.isOn {
		return fmt.Errorf("Blu-Ray проигрыватель %s уже выключен", b.name)
	}
	b.isOn = false
	b.isPlaying = false
	b.isPaused = false
	fmt.Printf("[Blu-Ray] %s: выключен\n", b.name)
	return nil
}

// Play запускает воспроизведение
func (b *BluRayPlayer) Play() error {
	if !b.isOn {
		return fmt.Errorf("нельзя запустить воспроизведение: проигрыватель %s выключен", b.name)
	}
	if b.discTitle == "" {
		return fmt.Errorf("нет диска в проигрывателе %s", b.name)
	}
	if b.isPlaying {
		return fmt.Errorf("воспроизведение уже запущено")
	}
	b.isPlaying = true
	b.isPaused = false
	fmt.Printf("[Blu-Ray] %s: воспроизведение '%s'\n", b.name, b.discTitle)
	return nil
}

// Stop останавливает воспроизведение
func (b *BluRayPlayer) Stop() error {
	if !b.isOn {
		return fmt.Errorf("нельзя остановить: проигрыватель %s выключен", b.name)
	}
	if !b.isPlaying {
		return fmt.Errorf("воспроизведение не запущено")
	}
	b.isPlaying = false
	b.isPaused = false
	fmt.Printf("[Blu-Ray] %s: воспроизведение остановлено\n", b.name)
	return nil
}

// Pause приостанавливает воспроизведение
func (b *BluRayPlayer) Pause() error {
	if !b.isOn {
		return fmt.Errorf("нельзя приостановить: проигрыватель %s выключен", b.name)
	}
	if !b.isPlaying {
		return fmt.Errorf("воспроизведение не запущено")
	}
	if b.isPaused {
		return fmt.Errorf("воспроизведение уже приостановлено")
	}
	b.isPaused = true
	fmt.Printf("[Blu-Ray] %s: воспроизведение приостановлено\n", b.name)
	return nil
}

// Eject извлекает диск
func (b *BluRayPlayer) Eject() error {
	if !b.isOn {
		return fmt.Errorf("нельзя извлечь диск: проигрыватель %s выключен", b.name)
	}
	if b.discTitle != "" {
		fmt.Printf("[Blu-Ray] %s: диск '%s' извлечен\n", b.name, b.discTitle)
		b.discTitle = ""
		b.isPlaying = false
		b.isPaused = false
	} else {
		fmt.Printf("[Blu-Ray] %s: лоток пуст\n", b.name)
	}
	return nil
}

// LoadDisc загружает диск
func (b *BluRayPlayer) LoadDisc(title string) error {
	if !b.isOn {
		return fmt.Errorf("нельзя загрузить диск: проигрыватель %s выключен", b.name)
	}
	if b.discTitle != "" {
		return fmt.Errorf("в проигрывателе %s уже есть диск '%s'", b.name, b.discTitle)
	}
	b.discTitle = title
	fmt.Printf("[Blu-Ray] %s: загружен диск '%s'\n", b.name, title)
	return nil
}

// IsOn возвращает состояние проигрывателя
func (b *BluRayPlayer) IsOn() bool {
	return b.isOn
}

// GetName возвращает название проигрывателя
func (b *BluRayPlayer) GetName() string {
	return b.name
}

// IsPlaying возвращает состояние воспроизведения
func (b *BluRayPlayer) IsPlaying() bool {
	return b.isPlaying
}

// IsPaused возвращает состояние паузы
func (b *BluRayPlayer) IsPaused() bool {
	return b.isPaused
}

// GetDiscTitle возвращает название загруженного диска
func (b *BluRayPlayer) GetDiscTitle() string {
	return b.discTitle
}

// GetCurrentDisc возвращает название текущего диска (алиас для совместимости)
func (b *BluRayPlayer) GetCurrentDisc() string {
	if b.discTitle == "" {
		return ""
	}
	return b.discTitle
}
