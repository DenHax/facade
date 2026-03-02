// Package components реализует компоненты домашнего кинотеатра
package components

import (
	"fmt"
)

// TV представляет широкоформатный телевизор
type TV struct {
	name           string
	isOn           bool
	displayFormat  string
	brightnessMode string
	is3DMode       bool
}

// NewTV создает новый экземпляр телевизора
func NewTV(name string) *TV {
	return &TV{
		name:           name,
		isOn:           false,
		displayFormat:  "16:9",
		brightnessMode: "normal",
		is3DMode:       false,
	}
}

// On включает телевизор
func (t *TV) On() error {
	if t.isOn {
		return fmt.Errorf("телевизор %s уже включен", t.name)
	}
	t.isOn = true
	fmt.Printf("[TV] %s: включен\n", t.name)
	return nil
}

// Off выключает телевизор
func (t *TV) Off() error {
	if !t.isOn {
		return fmt.Errorf("телевизор %s уже выключен", t.name)
	}
	t.isOn = false
	fmt.Printf("[TV] %s: выключен\n", t.name)
	return nil
}

// SetDisplayFormat устанавливает формат отображения
func (t *TV) SetDisplayFormat(format string) error {
	if !t.isOn {
		return fmt.Errorf("нельзя изменить формат: телевизор %s выключен", t.name)
	}
	validFormats := map[string]bool{
		"16:9": true,
		"4:3":  true,
		"21:9": true,
		"auto": true,
	}
	if !validFormats[format] {
		return fmt.Errorf("недопустимый формат отображения: %s", format)
	}
	t.displayFormat = format
	fmt.Printf("[TV] %s: формат отображения изменен на %s\n", t.name, format)
	return nil
}

// SetBrightnessMode устанавливает режим яркости
func (t *TV) SetBrightnessMode(mode string) error {
	if !t.isOn {
		return fmt.Errorf("нельзя изменить яркость: телевизор %s выключен", t.name)
	}
	validModes := map[string]bool{
		"low":    true,
		"normal": true,
		"high":   true,
		"cinema": true,
		"sport":  true,
		"game":   true,
	}
	if !validModes[mode] {
		return fmt.Errorf("недопустимый режим яркости: %s", mode)
	}
	t.brightnessMode = mode
	fmt.Printf("[TV] %s: режим яркости изменен на %s\n", t.name, mode)
	return nil
}

// Set3DMode включает/выключает 3D режим
func (t *TV) Set3DMode(enabled bool) error {
	if !t.isOn {
		return fmt.Errorf("нельзя изменить 3D режим: телевизор %s выключен", t.name)
	}
	t.is3DMode = enabled
	if enabled {
		fmt.Printf("[TV] %s: 3D режим включен\n", t.name)
	} else {
		fmt.Printf("[TV] %s: 3D режим выключен\n", t.name)
	}
	return nil
}

// IsOn возвращает состояние телевизора
func (t *TV) IsOn() bool {
	return t.isOn
}

// GetName возвращает название телевизора
func (t *TV) GetName() string {
	return t.name
}

// GetDisplayFormat возвращает текущий формат отображения
func (t *TV) GetDisplayFormat() string {
	return t.displayFormat
}

// GetBrightnessMode возвращает текущий режим яркости
func (t *TV) GetBrightnessMode() string {
	return t.brightnessMode
}

// Is3DMode возвращает состояние 3D режима
func (t *TV) Is3DMode() bool {
	return t.is3DMode
}
