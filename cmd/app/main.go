package main

import (
	"fmt"
	"log"

	"github.com/DenisVinokurov12/univoice/internal/audio"
	"github.com/DenisVinokurov12/univoice/internal/speaker"
	"github.com/DenisVinokurov12/univoice/internal/transcriber"
	"github.com/DenisVinokurov12/univoice/internal/vosk"
	trans "github.com/bas24/googletranslatefree"
)

func main() {
	srv := vosk.NewServer("2700")
	if err := srv.Start(); err != nil {
		log.Fatal(err)
	}
	defer srv.Stop()

	tr, err := transcriber.New(srv.Addr())
	if err != nil {
		log.Fatal(err)
	}
	defer tr.Close()

	spk := speaker.New()

	go tr.ReadResults(
		func(text string) {
			translate, err := trans.Translate(text, "ru", "en")

			if err != nil {
				fmt.Println(err)
				return
			}

			fmt.Printf("\r ✅ %s\n", translate)
			go spk.Speak(translate)
		},
	)

	audio.StreamRecord(func(samples []float32) {
		if spk.IsSpeaking() {
			return
		}

		if sendErr := tr.SendAudio(samples); sendErr != nil {
			log.Printf("Ошибка отправки: %s", sendErr)
		}
	})
}
