// Package main - веб-сервер для демонстрации паттерна Фасад
package main

import (
	"encoding/json"
	"fmt"
	"hometheater/internal/components"
	"hometheater/internal/facade"
	"hometheater/internal/modes"
	"html/template"
	"log"
	"net/http"
	"sync"
)

type HomeTheaterServer struct {
	facade  *facade.HomeTheaterFacade
	logs    []string
	mu      sync.Mutex
	logChan chan string
}

func NewHomeTheaterServer() *HomeTheaterServer {
	tv := components.NewTV("Samsung 4K QLED")
	bluray := components.NewBluRayPlayer("Sony Blu-Ray Player")
	receiver := components.NewReceiver("Yamaha RX-V6A")

	f := facade.NewHomeTheaterFacade(tv, bluray, receiver)

	server := &HomeTheaterServer{
		facade:  f,
		logs:    []string{},
		logChan: make(chan string, 100),
	}

	go func() {
		for msg := range server.logChan {
			server.mu.Lock()
			server.logs = append(server.logs, msg)
			if len(server.logs) > 50 {
				server.logs = server.logs[len(server.logs)-50:]
			}
			server.mu.Unlock()
		}
	}()

	return server
}

func (s *HomeTheaterServer) addLog(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	s.logChan <- msg
}

var server *HomeTheaterServer

const htmlTemplate = `<!DOCTYPE html>
<html lang="ru">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Домашний Кинотеатр - Паттерн Фасад</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            background: linear-gradient(135deg, #1a1a2e 0%, #16213e 100%);
            min-height: 100vh;
            color: #e0e0e0;
            padding: 20px;
        }
        
        .container {
            max-width: 1200px;
            margin: 0 auto;
        }
        
        h1 {
            text-align: center;
            color: #00d9ff;
            font-size: 2.5em;
            margin-bottom: 10px;
            text-shadow: 0 0 20px rgba(0, 217, 255, 0.5);
        }
        
        .subtitle {
            text-align: center;
            color: #888;
            margin-bottom: 30px;
            font-size: 1.1em;
        }
        
        .facade-info {
            background: rgba(255, 255, 255, 0.05);
            border: 1px solid rgba(0, 217, 255, 0.3);
            border-radius: 10px;
            padding: 20px;
            margin-bottom: 30px;
        }
        
        .facade-info h2 {
            color: #00d9ff;
            margin-bottom: 15px;
            font-size: 1.3em;
        }
        
        .facade-info p {
            line-height: 1.6;
            color: #ccc;
        }
        
        .system-status {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
            gap: 20px;
            margin-bottom: 30px;
        }
        
        .component-card {
            background: rgba(255, 255, 255, 0.08);
            border-radius: 15px;
            padding: 25px;
            border: 1px solid rgba(255, 255, 255, 0.1);
            transition: all 0.3s ease;
        }
        
        .component-card:hover {
            transform: translateY(-5px);
            box-shadow: 0 10px 30px rgba(0, 0, 0, 0.3);
        }
        
        .component-card h3 {
            color: #00d9ff;
            margin-bottom: 15px;
            font-size: 1.2em;
            display: flex;
            align-items: center;
            gap: 10px;
        }
        
        .component-card .icon {
            font-size: 1.5em;
        }
        
        .status-item {
            display: flex;
            justify-content: space-between;
            padding: 8px 0;
            border-bottom: 1px solid rgba(255, 255, 255, 0.1);
        }
        
        .status-item:last-child {
            border-bottom: none;
        }
        
        .status-label {
            color: #888;
        }
        
        .status-value {
            color: #fff;
            font-weight: 500;
        }
        
        .status-value.on {
            color: #00ff88;
        }
        
        .status-value.off {
            color: #ff4444;
        }
        
        .controls-section {
            background: rgba(255, 255, 255, 0.08);
            border-radius: 15px;
            padding: 25px;
            margin-bottom: 30px;
        }
        
        .controls-section h2 {
            color: #00d9ff;
            margin-bottom: 20px;
        }
        
        .button-group {
            display: flex;
            flex-wrap: wrap;
            gap: 12px;
            margin-bottom: 20px;
        }
        
        .btn {
            padding: 12px 24px;
            border: none;
            border-radius: 8px;
            font-size: 1em;
            cursor: pointer;
            transition: all 0.3s ease;
            font-weight: 500;
        }
        
        .btn:hover {
            transform: translateY(-2px);
            box-shadow: 0 5px 20px rgba(0, 0, 0, 0.3);
        }
        
        .btn:active {
            transform: translateY(0);
        }
        
        .btn-primary {
            background: linear-gradient(135deg, #00d9ff, #0099cc);
            color: #000;
        }
        
        .btn-secondary {
            background: linear-gradient(135deg, #667eea, #764ba2);
            color: #fff;
        }
        
        .btn-success {
            background: linear-gradient(135deg, #00ff88, #00cc6a);
            color: #000;
        }
        
        .btn-danger {
            background: linear-gradient(135deg, #ff4444, #cc0000);
            color: #fff;
        }
        
        .btn-warning {
            background: linear-gradient(135deg, #ffa500, #ff6600);
            color: #000;
        }
        
        .btn-info {
            background: linear-gradient(135deg, #4facfe, #00f2fe);
            color: #000;
        }
        
        .mode-buttons {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
            gap: 10px;
        }
        
        .btn-mode {
            padding: 15px;
            background: rgba(255, 255, 255, 0.1);
            border: 1px solid rgba(0, 217, 255, 0.3);
            color: #00d9ff;
        }
        
        .btn-mode:hover {
            background: rgba(0, 217, 255, 0.2);
            border-color: #00d9ff;
        }
        
        .log-section {
            background: rgba(0, 0, 0, 0.4);
            border-radius: 15px;
            padding: 25px;
        }
        
        .log-section h2 {
            color: #00d9ff;
            margin-bottom: 15px;
        }
        
        .log-container {
            background: #0a0a0a;
            border-radius: 8px;
            padding: 15px;
            max-height: 400px;
            overflow-y: auto;
            font-family: 'Courier New', monospace;
            font-size: 0.9em;
        }
        
        .log-entry {
            padding: 5px 0;
            border-bottom: 1px solid #222;
            animation: fadeIn 0.3s ease;
        }
        
        .log-entry:last-child {
            border-bottom: none;
        }
        
        .log-entry .timestamp {
            color: #666;
            margin-right: 10px;
        }
        
        .log-entry .message {
            color: #ccc;
        }
        
        .log-entry .message.tv {
            color: #00d9ff;
        }
        
        .log-entry .message.bluray {
            color: #ffa500;
        }
        
        .log-entry .message.receiver {
            color: #00ff88;
        }
        
        .log-entry .message.facade {
            color: #ff88ff;
        }
        
        .log-entry .message.system {
            color: #ffff00;
        }
        
        .log-entry .message.action {
            color: #ff6666;
        }
        
        @keyframes fadeIn {
            from { opacity: 0; transform: translateX(-10px); }
            to { opacity: 1; transform: translateX(0); }
        }
        
        .auto-refresh {
            animation: pulse 2s infinite;
        }
        
        @keyframes pulse {
            0%, 100% { opacity: 1; }
            50% { opacity: 0.7; }
        }
        
        .divider {
            height: 2px;
            background: linear-gradient(90deg, transparent, #00d9ff, transparent);
            margin: 30px 0;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>🎬 Домашний Кинотеатр</h1>
        <p class="subtitle">Демонстрация паттерна Фасад (Facade Pattern)</p>
        
        <div class="facade-info">
            <h2>Что такое Фасад?</h2>
            <p>
                <strong>Фасад</strong> — это структурный паттерн проектирования, который предоставляет 
                упрощённый интерфейс к сложной подсистеме. В нашем случае фасад 
                <code>HomeTheaterFacade</code> скрывает сложность управления тремя компонентами 
                (TV, Blu-Ray, Ресивер) за простыми методами: <code>WatchMovie()</code>, 
                <code>ListenToMusic()</code>, <code>ActivateMode()</code>.
            </p>
        </div>
        
        <div class="system-status">
            <div class="component-card">
                <h3><span class="icon">📺</span> Телевизор</h3>
                <div class="status-item">
                    <span class="status-label">Состояние:</span>
                    <span class="status-value" id="tv-status">Выключен</span>
                </div>
                <div class="status-item">
                    <span class="status-label">Формат:</span>
                    <span class="status-value" id="tv-format">16:9</span>
                </div>
                <div class="status-item">
                    <span class="status-label">Яркость:</span>
                    <span class="status-value" id="tv-brightness">normal</span>
                </div>
                <div class="status-item">
                    <span class="status-label">3D:</span>
                    <span class="status-value" id="tv-3d">Выкл</span>
                </div>
            </div>
            
            <div class="component-card">
                <h3><span class="icon">💿</span> Blu-Ray</h3>
                <div class="status-item">
                    <span class="status-label">Состояние:</span>
                    <span class="status-value" id="bluray-status">Выключен</span>
                </div>
                <div class="status-item">
                    <span class="status-label">Диск:</span>
                    <span class="status-value" id="bluray-disc">Нет диска</span>
                </div>
                <div class="status-item">
                    <span class="status-label">Воспроизведение:</span>
                    <span class="status-value" id="bluray-playing">Остановлено</span>
                </div>
            </div>
            
            <div class="component-card">
                <h3><span class="icon">🔊</span> Ресивер</h3>
                <div class="status-item">
                    <span class="status-label">Состояние:</span>
                    <span class="status-value" id="receiver-status">Выключен</span>
                </div>
                <div class="status-item">
                    <span class="status-label">Громкость:</span>
                    <span class="status-value" id="receiver-volume">-</span>
                </div>
                <div class="status-item">
                    <span class="status-label">Режим:</span>
                    <span class="status-value" id="receiver-mode">-</span>
                </div>
            </div>
        </div>
        
        <div class="controls-section">
            <h2>Управление</h2>
            
            <h3 style="color: #aaa; margin-bottom: 10px;">Основные действия</h3>
            <div class="button-group">
                <button class="btn btn-primary" onclick="apiCall('/api/watch-movie', {movie: 'Матрица'})">Смотреть фильм</button>
                <button class="btn btn-danger" onclick="apiCall('/api/end-movie')">Завершить фильм</button>
                <button class="btn btn-secondary" onclick="apiCall('/api/listen-music')">Слушать музыку</button>
                <button class="btn btn-warning" onclick="apiCall('/api/end-music')">Завершить музыку</button>
                <button class="btn btn-danger" onclick="apiCall('/api/power-off')">Выключить всё</button>
            </div>
            
            <div class="divider"></div>
            
            <h3 style="color: #aaa; margin-bottom: 10px;">Предустановленные режимы</h3>
            <div class="mode-buttons">
                <button class="btn btn-mode" onclick="apiCall('/api/activate-mode', {mode: 'movie', title: 'Матрица'})">🎬 Кино</button>
                <button class="btn btn-mode" onclick="apiCall('/api/activate-mode', {mode: 'cartoon', title: 'Король Лев'})">📺 Мультфильмы</button>
                <button class="btn btn-mode" onclick="apiCall('/api/activate-mode', {mode: 'classical', title: 'Моцарт'})">🎻 Классика</button>
                <button class="btn btn-mode" onclick="apiCall('/api/activate-mode', {mode: 'party', title: ''})">🎉 Вечеринка</button>
                <button class="btn btn-mode" onclick="apiCall('/api/activate-mode', {mode: 'game', title: ''})">🎮 Игры</button>
                <button class="btn btn-mode" onclick="apiCall('/api/activate-mode', {mode: 'sport', title: ''})">⚽ Спорт</button>
            </div>
        </div>
        
        <div class="log-section">
            <h2>Журнал событий <span class="auto-refresh">●</span></h2>
            <div class="log-container" id="log-container">
                <div class="log-entry">
                    <span class="timestamp">[00:00:00]</span>
                    <span class="message system">Система инициализирована. Готов к работе.</span>
                </div>
            </div>
        </div>
    </div>
    
    <script>
        function apiCall(url, data = {}) {
            fetch(url, {
                method: 'POST',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify(data)
            })
            .then(r => r.json())
            .then(data => {
                if (data.logs) {
                    updateLogs(data.logs);
                }
                if (data.status) {
                    updateStatus(data.status);
                }
            })
            .catch(err => console.error(err));
        }
        
        function updateStatus(status) {
            if (status.tv !== undefined) {
                document.getElementById('tv-status').textContent = status.tv.on ? 'Включен' : 'Выключен';
                document.getElementById('tv-status').className = 'status-value ' + (status.tv.on ? 'on' : 'off');
                document.getElementById('tv-format').textContent = status.tv.format || '16:9';
                document.getElementById('tv-brightness').textContent = status.tv.brightness || 'normal';
                document.getElementById('tv-3d').textContent = status.tv.is3d ? 'Вкл' : 'Выкл';
            }
            
            if (status.bluray !== undefined) {
                document.getElementById('bluray-status').textContent = status.bluray.on ? 'Включен' : 'Выключен';
                document.getElementById('bluray-status').className = 'status-value ' + (status.bluray.on ? 'on' : 'off');
                document.getElementById('bluray-disc').textContent = status.bluray.disc || 'Нет диска';
                document.getElementById('bluray-playing').textContent = status.bluray.playing ? 'Играет' : 'Остановлено';
            }
            
            if (status.receiver !== undefined) {
                document.getElementById('receiver-status').textContent = status.receiver.on ? 'Включен' : 'Выключен';
                document.getElementById('receiver-status').className = 'status-value ' + (status.receiver.on ? 'on' : 'off');
                document.getElementById('receiver-volume').textContent = status.receiver.on ? status.receiver.volume : '-';
                document.getElementById('receiver-mode').textContent = status.receiver.mode || '-';
            }
        }
        
        function updateLogs(logs) {
            const container = document.getElementById('log-container');
            container.innerHTML = '';
            
            logs.forEach(log => {
                const div = document.createElement('div');
                div.className = 'log-entry';
                
                const time = new Date().toLocaleTimeString();
                let typeClass = 'system';
                if (log.includes('[TV]')) typeClass = 'tv';
                else if (log.includes('[Blu-Ray]')) typeClass = 'bluray';
                else if (log.includes('[Receiver]')) typeClass = 'receiver';
                else if (log.includes('===')) typeClass = 'facade';
                else if (log.includes('Выключение') || log.includes('Завершаем') || log.includes('Начинаем')) typeClass = 'action';
                
                div.innerHTML = '<span class="timestamp">[' + time + ']</span><span class="message ' + typeClass + '">' + log + '</span>';
                container.appendChild(div);
            });
            
            container.scrollTop = container.scrollHeight;
        }
        
        setInterval(() => {
            fetch('/api/status').then(r => r.json()).then(data => {
                if (data.status) updateStatus(data.status);
                if (data.logs) updateLogs(data.logs);
            });
        }, 2000);
        
        fetch('/api/status').then(r => r.json()).then(data => {
            if (data.status) updateStatus(data.status);
            if (data.logs) updateLogs(data.logs);
        });
    </script>
</body>
</html>`

type APIResponse struct {
	Status map[string]interface{} `json:"status,omitempty"`
	Logs   []string               `json:"logs,omitempty"`
	Error  string                 `json:"error,omitempty"`
}

func homePage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	tmpl, err := template.New("home").Parse(htmlTemplate)
	if err != nil {
		http.Error(w, "Template error", 500)
		return
	}
	tmpl.Execute(w, nil)
}

func getStatus(w http.ResponseWriter, r *http.Request) {
	response := APIResponse{
		Status: map[string]interface{}{
			"tv": map[string]interface{}{
				"on":         server.facade.GetTV().IsOn(),
				"format":     server.facade.GetTV().GetDisplayFormat(),
				"brightness": server.facade.GetTV().GetBrightnessMode(),
				"is3d":       server.facade.GetTV().Is3DMode(),
			},
			"bluray": map[string]interface{}{
				"on":      server.facade.GetBluRayPlayer().IsOn(),
				"disc":    server.facade.GetBluRayPlayer().GetCurrentDisc(),
				"playing": server.facade.GetBluRayPlayer().IsPlaying(),
			},
			"receiver": map[string]interface{}{
				"on":     server.facade.GetReceiver().IsOn(),
				"volume": server.facade.GetReceiver().GetVolume(),
				"mode":   server.facade.GetReceiver().GetSurroundMode(),
			},
		},
	}

	server.mu.Lock()
	response.Logs = make([]string, len(server.logs))
	copy(response.Logs, server.logs)
	server.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func watchMovie(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Movie string `json:"movie"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	server.addLog("=== Начинаем просмотр фильма ===")

	server.facade.GetTV().On()
	server.addLog(fmt.Sprintf("[TV] %s: включен", server.facade.GetTV().GetName()))

	server.facade.GetReceiver().On()
	server.addLog(fmt.Sprintf("[Receiver] %s: включен", server.facade.GetReceiver().GetName()))

	server.facade.GetBluRayPlayer().On()
	server.addLog(fmt.Sprintf("[Blu-Ray] %s: включен", server.facade.GetBluRayPlayer().GetName()))

	server.facade.GetTV().SetDisplayFormat("16:9")
	server.addLog(fmt.Sprintf("[TV] %s: формат отображения изменен на 16:9", server.facade.GetTV().GetName()))

	server.facade.GetTV().SetBrightnessMode("cinema")
	server.addLog(fmt.Sprintf("[TV] %s: режим яркости изменен на cinema", server.facade.GetTV().GetName()))

	server.facade.GetTV().Set3DMode(false)

	server.facade.GetReceiver().SetVolume(35)
	server.addLog(fmt.Sprintf("[Receiver] %s: громкость установлена на 35", server.facade.GetReceiver().GetName()))

	server.facade.GetReceiver().SetSurroundMode("dolby")
	server.addLog(fmt.Sprintf("[Receiver] %s: режим звука dolby", server.facade.GetReceiver().GetName()))

	server.facade.GetBluRayPlayer().LoadDisc(req.Movie)
	server.addLog(fmt.Sprintf("[Blu-Ray] загружен диск: %s", req.Movie))

	server.facade.GetBluRayPlayer().Play()
	server.addLog(fmt.Sprintf("[Blu-Ray] воспроизведение начато"))

	server.addLog("=== Система готова к просмотру фильма ===")

	getStatus(w, r)
}

func endMovie(w http.ResponseWriter, r *http.Request) {
	server.addLog("=== Завершаем просмотр фильма ===")

	server.facade.GetBluRayPlayer().Stop()
	server.addLog("[Blu-Ray] воспроизведение остановлено")

	server.facade.GetBluRayPlayer().Eject()
	server.addLog("[Blu-Ray] диск извлечен")

	server.facade.GetBluRayPlayer().Off()
	server.addLog(fmt.Sprintf("[Blu-Ray] %s: выключен", server.facade.GetBluRayPlayer().GetName()))

	server.facade.GetReceiver().Off()
	server.addLog(fmt.Sprintf("[Receiver] %s: выключен", server.facade.GetReceiver().GetName()))

	server.facade.GetTV().Off()
	server.addLog(fmt.Sprintf("[TV] %s: выключен", server.facade.GetTV().GetName()))

	server.addLog("=== Система выключена ===")

	getStatus(w, r)
}

func listenMusic(w http.ResponseWriter, r *http.Request) {
	server.addLog("=== Начинаем прослушивание музыки ===")

	server.facade.GetReceiver().On()
	server.addLog(fmt.Sprintf("[Receiver] %s: включен", server.facade.GetReceiver().GetName()))

	server.facade.GetReceiver().SetVolume(25)
	server.addLog(fmt.Sprintf("[Receiver] %s: громкость установлена на 25", server.facade.GetReceiver().GetName()))

	server.facade.GetReceiver().SetSurroundMode("stereo")
	server.addLog(fmt.Sprintf("[Receiver] %s: режим звука stereo", server.facade.GetReceiver().GetName()))

	server.addLog("=== Система готова к прослушиванию музыки ===")

	getStatus(w, r)
}

func endMusic(w http.ResponseWriter, r *http.Request) {
	server.addLog("=== Завершаем прослушивание музыки ===")

	server.facade.GetReceiver().Off()
	server.addLog(fmt.Sprintf("[Receiver] %s: выключен", server.facade.GetReceiver().GetName()))

	server.addLog("=== Система выключена ===")

	getStatus(w, r)
}

func activateMode(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Mode  string `json:"mode"`
		Title string `json:"title"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	mode := modes.ModeType(req.Mode)
	config, err := modes.GetModeConfig(mode)
	if err != nil {
		json.NewEncoder(w).Encode(APIResponse{Error: err.Error()})
		return
	}

	server.addLog(fmt.Sprintf("=== Активация режима: %s ===", config.Name))

	if config.TVOn {
		server.facade.GetTV().On()
		server.addLog(fmt.Sprintf("[TV] %s: включен", server.facade.GetTV().GetName()))
	}

	if config.ReceiverOn {
		server.facade.GetReceiver().On()
		server.addLog(fmt.Sprintf("[Receiver] %s: включен", server.facade.GetReceiver().GetName()))
	}

	if config.BlurayOn {
		server.facade.GetBluRayPlayer().On()
		server.addLog(fmt.Sprintf("[Blu-Ray] %s: включен", server.facade.GetBluRayPlayer().GetName()))
	}

	if config.TVOn {
		server.facade.GetTV().SetDisplayFormat(config.DisplayFormat)
		server.addLog(fmt.Sprintf("[TV] формат: %s", config.DisplayFormat))

		server.facade.GetTV().SetBrightnessMode(config.BrightnessMode)
		server.addLog(fmt.Sprintf("[TV] яркость: %s", config.BrightnessMode))

		server.facade.GetTV().Set3DMode(config.Is3DMode)
	}

	if config.ReceiverOn {
		server.facade.GetReceiver().SetVolume(config.Volume)
		server.addLog(fmt.Sprintf("[Receiver] громкость: %d", config.Volume))

		server.facade.GetReceiver().SetSurroundMode(config.SurroundMode)
		server.addLog(fmt.Sprintf("[Receiver] режим: %s", config.SurroundMode))
	}

	if config.BlurayOn && req.Title != "" {
		server.facade.GetBluRayPlayer().LoadDisc(req.Title)
		server.addLog(fmt.Sprintf("[Blu-Ray] загружен: %s", req.Title))

		server.facade.GetBluRayPlayer().Play()
		server.addLog("[Blu-Ray] воспроизведение начато")
	}

	server.addLog(fmt.Sprintf("=== Режим '%s' активирован ===", config.Name))

	getStatus(w, r)
}

func powerOff(w http.ResponseWriter, r *http.Request) {
	server.addLog("=== Выключение всей системы ===")

	if server.facade.GetBluRayPlayer().IsOn() {
		server.facade.GetBluRayPlayer().Stop()
		server.facade.GetBluRayPlayer().Eject()
		server.facade.GetBluRayPlayer().Off()
		server.addLog(fmt.Sprintf("[Blu-Ray] %s: выключен", server.facade.GetBluRayPlayer().GetName()))
	}

	if server.facade.GetReceiver().IsOn() {
		server.facade.GetReceiver().Off()
		server.addLog(fmt.Sprintf("[Receiver] %s: выключен", server.facade.GetReceiver().GetName()))
	}

	if server.facade.GetTV().IsOn() {
		server.facade.GetTV().Off()
		server.addLog(fmt.Sprintf("[TV] %s: выключен", server.facade.GetTV().GetName()))
	}

	server.addLog("=== Вся система выключена ===")

	getStatus(w, r)
}

func main() {
	server = NewHomeTheaterServer()

	http.HandleFunc("/", homePage)
	http.HandleFunc("/api/status", getStatus)
	http.HandleFunc("/api/watch-movie", watchMovie)
	http.HandleFunc("/api/end-movie", endMovie)
	http.HandleFunc("/api/listen-music", listenMusic)
	http.HandleFunc("/api/end-music", endMusic)
	http.HandleFunc("/api/activate-mode", activateMode)
	http.HandleFunc("/api/power-off", powerOff)

	fmt.Println("╔══════════════════════════════════════════════════════════╗")
	fmt.Println("║     СЕРВЕР ДОМАШНЕГО КИНОТЕАТРА (Паттерн Фасад)          ║")
	fmt.Println("╚══════════════════════════════════════════════════════════╝")
	fmt.Println()
	fmt.Println("Откройте в браузере: http://localhost:8081")
	fmt.Println()

	log.Fatal(http.ListenAndServe(":8081", nil))
}
