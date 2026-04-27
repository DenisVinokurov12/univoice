# 🎙 UniVoice

**Real-time voice translator** — приложение, которое слушает речь с микрофона, распознаёт её, переводит и озвучивает перевод на лету.

🎤 Микрофон → 📝 Распознавание (Vosk) → 🌍 Перевод (Google Translate) → 🔊 Озвучка (macOS TTS)

## Возможности

- Потоковое распознавание речи через [Vosk](https://alphacephei.com/vosk/)
- Автоматический перевод распознанного текста
- Мгновенное озвучивание перевода
- Защита от петли обратной связи (микрофон не ловит собственный вывод)
- Vosk-сервер запускается автоматически вместе с приложением

## Текущие ограничения

> Проект находится на стадии MVP

- **Языковая пара:** Русский → Английский
- **Платформа:** macOS (озвучка через встроенную команду `say`)

В перспективе планируется:
- Поддержка произвольных языковых пар
- Кроссплатформенность (Linux, Windows)
- Выбор голоса и движка TTS
- Конфигурация через флаги / файл настроек

## Архитектура
- cmd/app/main.go — точка входа 
- internal/
  - audio/recorder.go — захват аудио с микрофона (PortAudio) 
  - transcriber/transcriber.go — WebSocket-клиент к Vosk 
  - speaker/speaker.go — озвучивание переведённого текста 
  - vosk/server.go — управление Vosk-сервером как дочерним процессом 
- vosk/
  - vosk_server.py — WebSocket-сервер распознавания речи 
  - vosk-model-ru-0.42/ — языковая модель Vosk

## Зависимости

### Go

| Пакет | Назначение |
|---|---|
| [gordonklaus/portaudio](https://github.com/gordonklaus/portaudio) | Захват аудио с микрофона |
| [gorilla/websocket](https://github.com/gorilla/websocket) | WebSocket-клиент для связи с Vosk |
| [bas24/googletranslatefree](https://github.com/bas24/googletranslatefree) | Перевод текста через Google Translate |

### Системные

| Зависимость | Установка (macOS) |
|---|---|
| PortAudio | `brew install portaudio` |
| Python 3 | `brew install python3` |

### Python (для Vosk-сервера)

```bash 
bash pip3 install vosk websockets
```

### Языковая модель Vosk

```bash
cd vosk 
curl -LO https://alphacephei.com/vosk/models/vosk-model-ru-0.42.zip
unzip vosk-model-ru-0.42.zip
```

## Сборка и запуск

### Сборка

```bash
bash go build -o univoice cmd/app/main.go
```

### Запуск

```bash
./univoice
```

Приложение автоматически запустит Vosk-сервер, дождётся его готовности и начнёт слушать микрофон. Для остановки нажмите Enter.

### Структура для распространения

```text
univoice              ← бинарник
vosk/
  vosk_server.py
  vosk-model-ru-0.42/
```

### Процесс разработки
При разработке проекта активно использовался AI-ассистент в качестве инструмента парного программирования — для проектирования архитектуры, выбора технологий, ревью кода и итеративного улучшения решений. Все архитектурные решения принимались разработчиком, AI выступал в роли второго инженера в паре — ускоряя цикл разработки и повышая качество кода.