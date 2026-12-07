package espeak

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/aretedu/mneme-audio/internal/speech/usecase"
)

const timeout = 5 * time.Second

var voiceName = regexp.MustCompile(`^[a-z]{2,3}(-[a-z0-9]{1,8})*$`)

type Phonemizer struct {
	path string
}

var _ usecase.Phonemizer = Phonemizer{}

func New(path string) Phonemizer {
	return Phonemizer{path: path}
}

func (p Phonemizer) Phonemize(ctx context.Context, voice, text string) (string, error) {
	if !voiceName.MatchString(voice) {
		return "", fmt.Errorf("invalid espeak voice %q", voice)
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, p.path, "-q", "--ipa", "-b", "1", "-v", voice, "--stdin")
	cmd.Stdin = strings.NewReader(text)

	var stdout, stderr bytes.Buffer

	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("espeak-ng: %w: %s", err, strings.TrimSpace(stderr.String()))
	}

	return strings.Join(strings.Fields(stdout.String()), " "), nil
}

func (p Phonemizer) Check(ctx context.Context) error {
	_, err := p.Phonemize(ctx, "en", "ok")
	return err
}
