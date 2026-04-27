package audio

import (
	"fmt"
	"sync"
	"time"

	"github.com/gordonklaus/portaudio"
)

const (
	SampleRate = 16000.0
	bufferSize = 4096
)

func Record(out []float32) ([]float32, error) {
	portaudio.Initialize()
	defer portaudio.Terminate()
	var mu sync.Mutex

	stream, err := portaudio.OpenDefaultStream(
		1,          // 1 входной канал (моно)
		0,          // нет выходного канала
		SampleRate, // частота дискретизации (должна совпадать с записью)
		bufferSize, // размер буфера
		func(in []float32) {
			mu.Lock()
			defer mu.Unlock()
			out = append(out, in...)
		},
	)

	if err != nil {
		fmt.Println("Ошибка открытия потока:", err)
		return nil, err
	}
	defer stream.Close()

	if err = stream.Start(); err != nil {
		fmt.Println("Ошибка запуска потока:", err)
	}
	defer stream.Stop()

	fmt.Println("Press Enter to stop")
	fmt.Scanln()

	return out, nil
}

func Play(samples []float32) {
	portaudio.Initialize()
	defer portaudio.Terminate()

	position := 0
	stream, err := portaudio.OpenDefaultStream(
		0,          // входных каналов нет
		1,          // 1 выходной канал (моно)
		SampleRate, // частота дискретизации (должна совпадать с записью)
		bufferSize, // размер буфера
		func(out []float32) {
			for i := range out {
				if position < len(samples) {
					out[i] = samples[position]
					position++
				} else {
					out[i] = 0 // тишина, когда сэмплы закончились
				}
			}
		},
	)

	if err != nil {
		fmt.Println("Ошибка открытия потока:", err)
		return
	}
	defer stream.Close()

	if err = stream.Start(); err != nil {
		fmt.Println("Ошибка запуска потока:", err)
		return
	}
	defer stream.Stop()

	duration := float64(len(samples)) / SampleRate
	fmt.Printf("Воспроизведение %.2f сек...\n", duration)

	time.Sleep(time.Duration(duration*1000)*time.Millisecond + 200*time.Millisecond)

	fmt.Println("Воспроизведение завершено")
}

func StreamRecord(onChunk func([]float32)) {
	portaudio.Initialize()
	defer portaudio.Terminate()

	stream, err := portaudio.OpenDefaultStream(
		1,
		0,
		SampleRate,
		bufferSize,
		func(in []float32) {
			buf := make([]float32, len(in))
			copy(buf, in)
			onChunk(buf)
		},
	)

	if err != nil {
		fmt.Printf("Ошибка открытия потока: %v\n", err)
		return
	}
	defer stream.Close()

	if err = stream.Start(); err != nil {
		fmt.Printf("Ошибка запуска потока: %v\n", err)
		return
	}
	defer stream.Stop()

	fmt.Println("🎤 Говорите... (Enter для остановки)")
	fmt.Scanln()
}
