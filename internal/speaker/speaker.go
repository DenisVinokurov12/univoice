// internal/speaker/speaker.go
package speaker

import (
	"log"
	"os/exec"
	"sync"
	"sync/atomic"
)

type Speaker struct {
	mu       sync.Mutex
	speaking atomic.Bool
}

func New() *Speaker {
	return &Speaker{}
}

// IsSpeaking возвращает true, пока идёт воспроизведение
func (s *Speaker) IsSpeaking() bool {
	return s.speaking.Load()
}

func (s *Speaker) Speak(text string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.speaking.Store(true)
	defer s.speaking.Store(false)

	cmd := exec.Command("say", "-v", "Samantha", text)
	if err := cmd.Run(); err != nil {
		log.Printf("Ошибка озвучки: %v", err)
	}
}
