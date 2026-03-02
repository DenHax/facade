package components

import (
	"fmt"
)

// Receiver представляет ресивер с акустической системой
type Receiver struct {
	name         string
	isOn         bool
	volume       int
	surroundMode string
	isMuted      bool
}

// NewReceiver создает новый экземпляр ресивера
func NewReceiver(name string) *Receiver {
	return &Receiver{
		name:         name,
		isOn:         false,
		volume:       20,
		surroundMode: "stereo",
		isMuted:      false,
	}
}

// On включает ресивер
func (r *Receiver) On() error {
	if r.isOn {
		return fmt.Errorf("ресивер %s уже включен", r.name)
	}
	r.isOn = true
	fmt.Printf("[Receiver] %s: включен\n", r.name)
	return nil
}

// Off выключает ресивер
func (r *Receiver) Off() error {
	if !r.isOn {
		return fmt.Errorf("ресивер %s уже выключен", r.name)
	}
	r.isOn = false
	r.isMuted = false
	fmt.Printf("[Receiver] %s: выключен\n", r.name)
	return nil
}

// SetVolume устанавливает уровень громкости (0-100)
func (r *Receiver) SetVolume(level int) error {
	if !r.isOn {
		return fmt.Errorf("нельзя изменить громкость: ресивер %s выключен", r.name)
	}
	if level < 0 || level > 100 {
		return fmt.Errorf("уровень громкости должен быть в диапазоне 0-100")
	}
	r.volume = level
	r.isMuted = false
	fmt.Printf("[Receiver] %s: громкость установлена на %d\n", r.name, level)
	return nil
}

// SetSurroundMode устанавливает режим объемного звучания
func (r *Receiver) SetSurroundMode(mode string) error {
	if !r.isOn {
		return fmt.Errorf("нельзя изменить режим: ресивер %s выключен", r.name)
	}
	validModes := map[string]bool{
		"stereo":   true,
		"dolby":    true,
		"dts":      true,
		"prologic": true,
		"mono":     true,
		"concert":  true,
		"movie":    true,
		"game":     true,
	}
	if !validModes[mode] {
		return fmt.Errorf("недопустимый режим объемного звучания: %s", mode)
	}
	r.surroundMode = mode
	fmt.Printf("[Receiver] %s: режим объемного звучания изменен на %s\n", r.name, mode)
	return nil
}

// Mute отключает звук
func (r *Receiver) Mute() error {
	if !r.isOn {
		return fmt.Errorf("нельзя отключить звук: ресивер %s выключен", r.name)
	}
	if r.isMuted {
		return fmt.Errorf("звук уже отключен")
	}
	r.isMuted = true
	fmt.Printf("[Receiver] %s: звук отключен (mute)\n", r.name)
	return nil
}

// Unmute включает звук
func (r *Receiver) Unmute() error {
	if !r.isOn {
		return fmt.Errorf("нельзя включить звук: ресивер %s выключен", r.name)
	}
	if !r.isMuted {
		return fmt.Errorf("звук уже включен")
	}
	r.isMuted = false
	fmt.Printf("[Receiver] %s: звук включен (unmute)\n", r.name)
	return nil
}

// IsOn возвращает состояние ресивера
func (r *Receiver) IsOn() bool {
	return r.isOn
}

// GetName возвращает название ресивера
func (r *Receiver) GetName() string {
	return r.name
}

// GetVolume возвращает текущий уровень громкости
func (r *Receiver) GetVolume() int {
	return r.volume
}

// GetSurroundMode возвращает текущий режим объемного звучания
func (r *Receiver) GetSurroundMode() string {
	return r.surroundMode
}

// IsMuted возвращает состояние mute
func (r *Receiver) IsMuted() bool {
	return r.isMuted
}
