package main

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"time"

	"uuid"

	"github.com/aretedu/mneme-audio/internal/speech/adapter/out/espeak"
	"github.com/aretedu/mneme-audio/internal/speech/adapter/out/ffmpeg"
	"github.com/aretedu/mneme-audio/internal/speech/adapter/out/sherpa"
	"github.com/aretedu/mneme-audio/internal/speech/catalog"
	"github.com/aretedu/mneme-audio/internal/speech/config"
	"github.com/aretedu/mneme-audio/internal/speech/domain"
	"github.com/aretedu/mneme-audio/internal/speech/usecase"
)

type job struct {
	Voice string `json:"voice"`
	Text  string `json:"text"`
	Out   string `json:"out"`
}

func main() {
	var jobs []job
	raw, err := os.ReadFile(os.Args[2])
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(raw, &jobs); err != nil {
		panic(err)
	}
	all, _ := catalog.Voices()
	voices, _ := catalog.Installed(all, os.Args[1])
	cfg := config.Config{ModelsDir: os.Args[1], Threads: 2, LoadedModels: 4, Concurrency: 1, QueueWait: time.Minute, MaxTextRunes: 5000, MaxPreviewRunes: 5000}
	engine := sherpa.New(sherpa.Config{ModelsDir: cfg.ModelsDir, Threads: 2, MaxLoaded: 4})
	defer engine.Close()
	svc := usecase.NewService(cfg, voices, engine, espeak.New("espeak-ng"), ffmpeg.New("ffmpeg", "24k"), nil, time.Now)
	for _, j := range jobs {
		start := time.Now()
		a, err := svc.Render(context.Background(), uuid.UUID{}, usecase.SpeechRequest{Text: j.Text, Voice: domain.VoiceRef{VoiceID: j.Voice}})
		if err != nil {
			panic(fmt.Errorf("%s: %w", j.Out, err))
		}
		writeWav(j.Out, a.Samples, a.Rate)
		fmt.Printf("%s %.2fs audio in %.2fs\n", j.Out, float64(len(a.Samples))/float64(a.Rate), time.Since(start).Seconds())
	}
}

func writeWav(path string, samples []float32, rate int) {
	f, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	n := uint32(len(samples) * 2)
	w := func(v any) { _ = binary.Write(f, binary.LittleEndian, v) }
	f.WriteString("RIFF")
	w(36 + n)
	f.WriteString("WAVEfmt ")
	w(uint32(16)); w(uint16(1)); w(uint16(1)); w(uint32(rate)); w(uint32(rate * 2)); w(uint16(2)); w(uint16(16))
	f.WriteString("data")
	w(n)
	for _, s := range samples {
		w(int16(math.Max(-1, math.Min(1, float64(s))) * 32767))
	}
}
