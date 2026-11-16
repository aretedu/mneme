package sherpa

/*
#cgo CFLAGS: -I${SRCDIR}
#include <stdlib.h>
#include "c-api.h"
*/
import "C"

import (
	"bufio"
	"container/list"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf8"
	"unsafe"

	_ "github.com/k2-fsa/sherpa-onnx-go-linux/v2"

	"github.com/aretedu/mneme-audio/internal/speech/domain"
	"github.com/aretedu/mneme-audio/internal/speech/usecase"
)

type Config struct {
	ModelsDir string
	Threads   int
	MaxLoaded int
}

type Engine struct {
	cfg    Config
	mu     sync.Mutex
	loaded map[string]*list.Element
	lru    *list.List
	tokens sync.Map
}

type model struct {
	key string
	mu  sync.Mutex
	tts *C.SherpaOnnxOfflineTts
}

var _ usecase.Engine = (*Engine)(nil)

func New(cfg Config) *Engine {
	return &Engine{cfg: cfg, loaded: map[string]*list.Element{}, lru: list.New()}
}

func (e *Engine) Close() {
	e.mu.Lock()
	defer e.mu.Unlock()
	for el := e.lru.Front(); el != nil; el = el.Next() {
		m := el.Value.(*model)
		m.mu.Lock()
		if m.tts != nil {
			C.SherpaOnnxDestroyOfflineTts(m.tts)
			m.tts = nil
		}
		m.mu.Unlock()
	}
	e.lru.Init()
	clear(e.loaded)
}

func (e *Engine) Tokens(voice domain.Voice) (func(rune) bool, error) {
	if cached, ok := e.tokens.Load(voice.Model); ok {
		return cached.(func(rune) bool), nil
	}
	f, err := os.Open(filepath.Join(e.cfg.ModelsDir, voice.Model, "tokens.txt"))
	if err != nil {
		return nil, fmt.Errorf("%w: %s", domain.ErrVoiceMissing, voice.ID)
	}
	defer f.Close()
	set := map[rune]bool{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		cut := strings.LastIndexByte(line, ' ')
		if cut < 0 {
			continue
		}
		symbol := line[:cut]
		if symbol == "" {
			symbol = " "
		}
		if utf8.RuneCountInString(symbol) == 1 {
			r, _ := utf8.DecodeRuneInString(symbol)
			set[r] = true
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	allowed := func(r rune) bool { return set[r] }
	e.tokens.Store(voice.Model, allowed)
	return allowed, nil
}

func (e *Engine) Generate(ctx context.Context, voice domain.Voice, phonemes []rune, params domain.Params) (usecase.Audio, error) {
	if err := ctx.Err(); err != nil {
		return usecase.Audio{}, err
	}
	if len(phonemes) == 0 {
		return usecase.Audio{}, errors.New("no phonemes")
	}
	m, err := e.model(voice, params.NoiseScale())
	if err != nil {
		return usecase.Audio{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.tts == nil {
		return usecase.Audio{}, errors.New("model was unloaded")
	}

	codes := (*C.int32_t)(C.malloc(C.size_t(len(phonemes)) * C.size_t(unsafe.Sizeof(C.int32_t(0)))))
	defer C.free(unsafe.Pointer(codes))
	for i, r := range phonemes {
		unsafe.Slice(codes, len(phonemes))[i] = C.int32_t(r)
	}
	lens := (*C.int32_t)(C.malloc(C.size_t(unsafe.Sizeof(C.int32_t(0)))))
	defer C.free(unsafe.Pointer(lens))
	*lens = C.int32_t(len(phonemes))
	empty := C.CString("")
	defer C.free(unsafe.Pointer(empty))

	var gen C.SherpaOnnxGenerationConfig
	gen.sid = C.int32_t(voice.Speaker)
	gen.speed = C.float(params.Speed)
	gen.silence_scale = 0.2
	gen.phoneme_codepoints = codes
	gen.phoneme_codepoints_lens = lens
	gen.phoneme_codepoints_num_sentences = 1

	audio := C.SherpaOnnxOfflineTtsGenerateWithConfig(m.tts, empty, &gen, nil, nil)
	if audio == nil {
		return usecase.Audio{}, fmt.Errorf("voice %s failed to generate", voice.ID)
	}
	defer C.SherpaOnnxDestroyOfflineTtsGeneratedAudio(audio)
	n := int(audio.n)
	samples := make([]float32, n)
	if n > 0 {
		for i, v := range unsafe.Slice(audio.samples, n) {
			samples[i] = float32(v)
		}
	}
	return usecase.Audio{Samples: samples, Rate: int(audio.sample_rate)}, nil
}

func (e *Engine) model(voice domain.Voice, noise float32) (*model, error) {
	key := fmt.Sprintf("%s@%.3f", voice.Model, noise)
	e.mu.Lock()
	defer e.mu.Unlock()
	if el, ok := e.loaded[key]; ok {
		e.lru.MoveToFront(el)
		return el.Value.(*model), nil
	}

	dir := filepath.Join(e.cfg.ModelsDir, voice.Model)
	var cfg C.SherpaOnnxOfflineTtsConfig
	strs := []*C.char{
		C.CString(filepath.Join(dir, voice.ModelFile)),
		C.CString(filepath.Join(dir, "tokens.txt")),
		C.CString("cpu"),
	}
	defer func() {
		for _, s := range strs {
			C.free(unsafe.Pointer(s))
		}
	}()
	cfg.model.vits.model = strs[0]
	cfg.model.vits.tokens = strs[1]
	cfg.model.provider = strs[2]
	cfg.model.vits.noise_scale = C.float(noise)
	cfg.model.vits.noise_scale_w = 0.8
	cfg.model.vits.length_scale = 1
	cfg.model.num_threads = C.int32_t(max(1, e.cfg.Threads))
	cfg.max_num_sentences = 1

	tts := C.SherpaOnnxCreateOfflineTts(&cfg)
	if tts == nil {
		return nil, fmt.Errorf("%w: cannot load %s", domain.ErrVoiceMissing, voice.Model)
	}
	m := &model{key: key, tts: tts}
	e.loaded[key] = e.lru.PushFront(m)
	for e.lru.Len() > max(1, e.cfg.MaxLoaded) {
		oldest := e.lru.Back()
		old := oldest.Value.(*model)
		e.lru.Remove(oldest)
		delete(e.loaded, old.key)
		go func() {
			old.mu.Lock()
			defer old.mu.Unlock()
			if old.tts != nil {
				C.SherpaOnnxDestroyOfflineTts(old.tts)
				old.tts = nil
			}
		}()
	}
	return m, nil
}
