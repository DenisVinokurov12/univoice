package vosk

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/gorilla/websocket"
)

type Server struct {
	cmd  *exec.Cmd
	port string
}

func NewServer(port string) *Server {
	scriptPath := findScript()
	return &Server{
		cmd:  exec.Command("python3", scriptPath),
		port: port,
	}
}

// findScript ищет vosk_server.py рядом с бинарником, а затем в рабочей директории
func findScript() string {
	// 1. Рядом с исполняемым файлом
	if exe, err := os.Executable(); err == nil {
		candidate := filepath.Join(filepath.Dir(exe), "vosk", "vosk_server.py")
		if _, err = os.Stat(candidate); err == nil {
			return candidate
		}
	}

	// 2. Относительно рабочей директории (go run, отладка в IDE)
	return filepath.Join("vosk", "vosk_server.py")
}

func (s *Server) Start() error {
	if err := s.cmd.Start(); err != nil {
		return fmt.Errorf("не удалось запустить Vosk-сервер: %w", err)
	}

	// Ждём, пока сервер начнёт слушать порт
	if err := s.waitReady(60 * time.Second); err != nil {
		s.Stop()
		return err
	}

	log.Printf("Vosk-сервер запущен (PID %d) на порту %s", s.cmd.Process.Pid, s.port)
	return nil
}

func (s *Server) Stop() {
	if s.cmd.Process != nil {
		err := s.cmd.Process.Kill()

		if err != nil {
			fmt.Println(err)
			return
		}

		err = s.cmd.Wait()

		if err != nil {
			fmt.Println(err)
			return
		}

		log.Println("Vosk-сервер остановлен")
	}
}

func (s *Server) Addr() string {
	return "ws://localhost:" + s.port
}

func (s *Server) waitReady(timeout time.Duration) error {
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		conn, _, err := websocket.DefaultDialer.Dial(s.Addr(), nil)
		if err == nil {
			conn.Close()
			return nil
		}
		time.Sleep(1 * time.Second)
	}
	return fmt.Errorf("Vosk-сервер не стартовал за %v", timeout)
}
