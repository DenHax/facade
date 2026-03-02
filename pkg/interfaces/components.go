// Package interfaces предоставляет публичные интерфейсы для компонентов домашнего кинотеатра
package interfaces

// TV определяет интерфейс управления телевизором
type TV interface {
	On() error
	Off() error
	SetDisplayFormat(format string) error
	SetBrightnessMode(mode string) error
	Set3DMode(enabled bool) error
	IsOn() bool
	GetName() string
}

// BluRayPlayer определяет интерфейс управления Blu-Ray проигрывателем
type BluRayPlayer interface {
	On() error
	Off() error
	Play() error
	Stop() error
	Pause() error
	Eject() error
	LoadDisc(title string) error
	IsOn() bool
	GetName() string
}

// Receiver определяет интерфейс управления ресивером с акустической системой
type Receiver interface {
	On() error
	Off() error
	SetVolume(level int) error
	SetSurroundMode(mode string) error
	Mute() error
	Unmute() error
	IsOn() bool
	GetName() string
}
