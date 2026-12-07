package catalog

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/aretedu/mneme-audio/internal/speech/domain"
)

//go:embed voices.json
var voicesJSON []byte

func Voices() ([]domain.Voice, error) {
	var voices []domain.Voice
	if err := json.Unmarshal(voicesJSON, &voices); err != nil {
		return nil, fmt.Errorf("parse voice catalog: %w", err)
	}

	seen := map[string]bool{}

	var errs []error

	for _, v := range voices {
		switch {
		case v.ID == "" || seen[v.ID]:
			errs = append(errs, fmt.Errorf("voice %q: id is empty or repeated", v.ID))
		case v.Phonemes != domain.PhonemesText && v.Phonemes != domain.PhonemesEspeak:
			errs = append(errs, fmt.Errorf("voice %q: unknown phonemes %q", v.ID, v.Phonemes))
		case v.Phonemes == domain.PhonemesEspeak && v.EspeakVoice == "":
			errs = append(errs, fmt.Errorf("voice %q: espeak voice is required", v.ID))
		case v.Model == "" || v.ModelFile == "" || v.Archive == "" || len(v.SHA256) != 64 || v.License == "":
			errs = append(errs, fmt.Errorf("voice %q: model, archive, sha256 and license are required", v.ID))
		}

		seen[v.ID] = true
	}

	byID := map[string]domain.Voice{}
	for _, v := range voices {
		byID[v.ID] = v
	}

	for _, v := range voices {
		for language, id := range v.Partners {
			if partner, ok := byID[id]; !ok || partner.Language != language || language == v.Language {
				errs = append(errs, fmt.Errorf("voice %q: partner %q must be a voice of another language %q",
					v.ID, id, language))
			}
		}
	}

	if err := errors.Join(errs...); err != nil {
		return nil, err
	}

	return voices, nil
}

func Installed(voices []domain.Voice, modelsDir string) (installed []domain.Voice, missing []string) {
	for _, v := range voices {
		dir := filepath.Join(modelsDir, v.Model)

		if exists(filepath.Join(dir, v.ModelFile)) && exists(filepath.Join(dir, "tokens.txt")) {
			installed = append(installed, v)
			continue
		}

		missing = append(missing, v.ID)
	}

	return installed, missing
}

func Archives(voices []domain.Voice) []domain.Voice {
	var out []domain.Voice

	for _, v := range voices {
		if !slices.ContainsFunc(out, func(o domain.Voice) bool { return o.Archive == v.Archive }) {
			out = append(out, v)
		}
	}

	return out
}

func exists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
