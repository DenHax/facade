// Класс Facade (Фасад)
// Основной класс, предоставляющий упрощённый интерфейс для управления подсистемами
type HomeTheaterFacade struct {
	tv       TV
	bluray   BluRayPlayer
	receiver Receiver
}

// Конструктор фасада
func NewHomeTheaterFacade(tv TV, bluray BluRayPlayer, receiver Receiver) *HomeTheaterFacade {
	return &HomeTheaterFacade{
		tv:       tv,
		bluray:   bluray,
		receiver: receiver,
	}
}

// Метод фасада: запуск просмотра фильма
func (h *HomeTheaterFacade) WatchMovie(movie string) error {
	if err := h.tv.On(); err != nil {
		return err
	}
	if err := h.receiver.On(); err != nil {
		return err
	}
	if err := h.bluray.On(); err != nil {
		return err
	}
	if err := h.tv.SetDisplayFormat("16:9"); err != nil {
		return err
	}
	if err := h.tv.SetBrightnessMode("cinema"); err != nil {
		return err
	}
	if err := h.tv.Set3DMode(false); err != nil {
		return err
	}
	if err := h.receiver.SetVolume(35); err != nil {
		return err
	}
	if err := h.receiver.SetSurroundMode("dolby"); err != nil {
		return err
	}
	if err := h.bluray.LoadDisc(movie); err != nil {
		return err
	}
	if err := h.bluray.Play(); err != nil {
		return err
	}
	return nil
}

// Метод фасада: завершение просмотра фильма
func (h *HomeTheaterFacade) EndMovie() error {
	if err := h.bluray.Stop(); err != nil {
		return err
	}
	if err := h.bluray.Eject(); err != nil {
		return err
	}
	if err := h.bluray.Off(); err != nil {
		return err
	}
	if err := h.receiver.Off(); err != nil {
		return err
	}
	if err := h.tv.Off(); err != nil {
		return err
	}
	return nil
}

// Метод фасада: запуск прослушивания музыки
func (h *HomeTheaterFacade) ListenToMusic() error {
	if err := h.receiver.On(); err != nil {
		return err
	}
	if err := h.receiver.SetVolume(25); err != nil {
		return err
	}
	if err := h.receiver.SetSurroundMode("stereo"); err != nil {
		return err
	}
	return nil
}

// Метод фасада: завершение прослушивания музыки
func (h *HomeTheaterFacade) EndMusic() error {
	if err := h.receiver.Off(); err != nil {
		return err
	}
	return nil
}

// Метод фасада: полное выключение системы
func (h *HomeTheaterFacade) PowerOff() error {
	if h.bluray.IsOn() {
		if err := h.bluray.Stop(); err != nil {
			return err
		}
		if err := h.bluray.Eject(); err != nil {
			return err
		}
		if err := h.bluray.Off(); err != nil {
			return err
		}
	}
	if h.receiver.IsOn() {
		if err := h.receiver.Off(); err != nil {
			return err
		}
	}
	if h.tv.IsOn() {
		if err := h.tv.Off(); err != nil {
			return err
		}
	}
	return nil
}

// Интерфейс Subsystem A (Телевизор)
type TV interface {
	On() error
	Off() error
	SetDisplayFormat(format string) error
	SetBrightnessMode(mode string) error
	Set3DMode(enabled bool) error
	IsOn() bool
}

// Интерфейс Subsystem B (Ресивер)
type Receiver interface {
	On() error
	Off() error
	SetVolume(level int) error
	SetSurroundMode(mode string) error
	IsOn() bool
}

// Интерфейс Subsystem C (Blu-Ray плеер)
type BluRayPlayer interface {
	On() error
	Off() error
	Play() error
	Stop() error
	Eject() error
	LoadDisc(title string) error
	IsOn() bool
}

// Реализация Subsystem A (Конкретный класс телевизора)
type tvImpl struct {
	name           string
	isOn           bool
	displayFormat  string
	brightnessMode string
	is3DMode       bool
}

func NewTV(name string) *tvImpl {
	return &tvImpl{
		name:           name,
		isOn:           false,
		displayFormat:  "16:9",
		brightnessMode: "normal",
		is3DMode:       false,
	}
}

func (t *tvImpl) On() error {
	t.isOn = true
	return nil
}

func (t *tvImpl) Off() error {
	t.isOn = false
	return nil
}

func (t *tvImpl) SetDisplayFormat(format string) error {
	t.displayFormat = format
	return nil
}

func (t *tvImpl) SetBrightnessMode(mode string) error {
	t.brightnessMode = mode
	return nil
}

func (t *tvImpl) Set3DMode(enabled bool) error {
	t.is3DMode = enabled
	return nil
}

func (t *tvImpl) IsOn() bool {
	return t.isOn
}

// Реализация Subsystem B (Конкретный класс ресивера)
type receiverImpl struct {
	name         string
	isOn         bool
	volume       int
	surroundMode string
}

func NewReceiver(name string) *receiverImpl {
	return &receiverImpl{
		name:         name,
		isOn:         false,
		volume:       20,
		surroundMode: "stereo",
	}
}

func (r *receiverImpl) On() error {
	r.isOn = true
	return nil
}

func (r *receiverImpl) Off() error {
	r.isOn = false
	return nil
}

func (r *receiverImpl) SetVolume(level int) error {
	r.volume = level
	return nil
}

func (r *receiverImpl) SetSurroundMode(mode string) error {
	r.surroundMode = mode
	return nil
}

func (r *receiverImpl) IsOn() bool {
	return r.isOn
}

// Реализация Subsystem C (Конкретный класс Blu-Ray плеера)
type blurayImpl struct {
	name      string
	isOn      bool
	isPlaying bool
	discTitle string
}

func NewBluRayPlayer(name string) *blurayImpl {
	return &blurayImpl{
		name:      name,
		isOn:      false,
		isPlaying: false,
		discTitle: "",
	}
}

func (b *blurayImpl) On() error {
	b.isOn = true
	return nil
}

func (b *blurayImpl) Off() error {
	b.isOn = false
	return nil
}

func (b *blurayImpl) Play() error {
	b.isPlaying = true
	return nil
}

func (b *blurayImpl) Stop() error {
	b.isPlaying = false
	return nil
}

func (b *blurayImpl) Eject() error {
	b.discTitle = ""
	return nil
}

func (b *blurayImpl) LoadDisc(title string) error {
	b.discTitle = title
	return nil
}

func (b *blurayImpl) IsOn() bool {
	return b.isOn
}
