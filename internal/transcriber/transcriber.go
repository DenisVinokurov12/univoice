package transcriber

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"sync"

	"github.com/gorilla/websocket"
)

type Result struct {
	Partial string `json:"partial,omitempty"`
	Text    string `json:"text,omitempty"`
}

type Transcriber struct {
	conn    *websocket.Conn
	writeMu sync.Mutex
}

func New(addr string) (*Transcriber, error) {
	conn, _, err := websocket.DefaultDialer.Dial(addr, nil)
	if err != nil {
		return nil, fmt.Errorf("не удалось подключиться к Vosk: %w", err)
	}
	return &Transcriber{conn: conn}, nil
}

func (t *Transcriber) Close() {
	t.writeMu.Lock()
	defer t.writeMu.Unlock()

	err := t.conn.WriteMessage(websocket.TextMessage, []byte(`{"eof": 1}`))

	if err != nil {
		log.Printf("Ошибка закрытия соединения: %s", err)
		return
	}

	err = t.conn.Close()

	if err != nil {
		log.Printf("Ошибка закрытия соединения: %s", err)
	}
}

// SendAudio конвертирует float32 сэмплы в int16 PCM и отправляет в Vosk
func (t *Transcriber) SendAudio(samples []float32) error {
	buf := make([]byte, len(samples)*2)
	for i, s := range samples {
		if s > 1.0 {
			s = 1.0
		}
		if s < -1.0 {
			s = -1.0
		}
		val := int16(s * math.MaxInt16)
		buf[2*i] = byte(val)
		buf[2*i+1] = byte(val >> 8)
	}

	t.writeMu.Lock()
	defer t.writeMu.Unlock()
	return t.conn.WriteMessage(websocket.BinaryMessage, buf)
}

// ReadResults читает результаты распознавания в цикле
func (t *Transcriber) ReadResults(onFinal func(string)) {
	for {
		_, msg, err := t.conn.ReadMessage()
		if err != nil {
			log.Println("Соединение закрыто:", err)
			return
		}

		var result Result
		if err = json.Unmarshal(msg, &result); err != nil {
			continue
		}
		if result.Text != "" && onFinal != nil {
			onFinal(result.Text)
		}
	}
}
