# Blind listening test: lesson voices

Same deck excerpts, same lesson layout, different synthesizers. Listen before
opening [key.md](key.md).

## How to listen

- Files: [samples/](samples). `uk-A` … `uk-I` are Ukrainian, `en-A` … `en-G` are
  English. Letters were shuffled with a fixed seed; the key is in `key.md`.
- Every file is one lesson: 3 cards, front → 1.2 s → back → 2.5 s → next card.
- All files went through the production encoder settings (Opus 24 kbit/s,
  `voip`, 48 kHz) after one loudness normalization (−18 LUFS), so volume and
  codec are the same for every system. Production does not normalize loudness
  today.
- Use headphones, play each file at least twice, in a different order the
  second time. Score each 1–5 per column; write down any word that was misread.

| file | naturalness | pronunciation and stress | pleasant for 20 min | misread words |
| --- | --- | --- | --- | --- |
| uk-A | | | | |
| uk-B | | | | |
| uk-C | | | | |
| uk-D | | | | |
| uk-E | | | | |
| uk-F | | | | |
| uk-G | | | | |
| uk-H | | | | |
| uk-I | | | | |
| en-A | | | | |
| en-B | | | | |
| en-C | | | | |
| en-D | | | | |
| en-E | | | | |
| en-F | | | | |
| en-G | | | | |

## Excerpts

[tools/excerpts.json](tools/excerpts.json): three cards of a Ukrainian history
deck (numbers already written as words, no manual stress marks) and three
cards of an English vocabulary deck whose fronts are single words without
final punctuation, as users usually type them.

## Systems in the test

Unordered, so the list does not reveal the letters.

| system | license | weights on disk | peak RAM | cold start | RTF, 2 threads | RTF, 4 threads |
| --- | --- | --- | --- | --- | --- | --- |
| Piper `ukrainian_tts` medium (Lada, Mykyta), production pipeline | CC0 | 74 MB | 240–290 MB | ~2 s | 0.17–0.18¹ | — |
| Piper Lada + automatic stress (`ukrainian-word-stress`) | CC0 + MIT, stanza Apache-2.0 | 74 MB + 182 MB stanza | 650 MB | ~9 s | 0.17¹ | — |
| HolosTTS INT8, voices cloned from Lada and Mykyta recordings | MIT (code and weights); reference audio Apache-2.0 | 309 MB + 182 MB stanza | 1.13 GB | ~9 s² | 0.37 | 0.24 |
| HolosTTS FP32, Lada clone | same | 522 MB + 182 MB stanza | 1.32 GB | ~9 s² | 0.42 | — |
| Piper Kristin, Norman, Alba, production pipeline | public domain / CC BY 4.0 | 61 MB each | 205–225 MB | ~2 s | 0.21–0.23¹ | — |
| Piper Kristin + final period added to every side | public domain | 61 MB | 225 MB | ~2 s | 0.22¹ | — |
| mova-tts 0.2.3 Q8_0 (NeuTTS-Air fine-tune) via llama.cpp + NeuCodec, preset voices Lada, Mykyta, Tetiana | Apache-2.0 (code, model; NeuCodec gated, Apache-2.0) | 0.8 GB GGUF + codec + stress tagger, 2.3 GB downloaded | 3.7 GB | ~36 s³ | — | 2.7–3.5 on 8 threads |
| Kokoro-82M v1.0 via sherpa-onnx (`af_heart`, `am_michael`, `bf_emma`) | Apache-2.0 | 311 MB model + 27 MB voices | 620–630 MB | ~2.4 s | 0.86–1.06 | 0.59 |
| Azure Neural `uk-UA-PolinaNeural`, `uk-UA-OstapNeural`, `en-US-AvaNeural`, `en-US-AndrewNeural` (optional, not rendered) | paid: $15 per 1M characters, HD $22 (West Europe retail, 2026-11-29) | — | — | network | — | — |

Measured on an AMD Ryzen 7 5700U laptop, CPU only, onnxruntime
1.32, sherpa-onnx 2.0.3 (Python) and the Go service build
(sherpa-onnx-go-linux 2.0.1). RTF is synthesis time divided by speech
duration; lower is faster.

1. Includes the Go process start and ~2 s model load, so the real Piper RTF is
   about 0.1.
2. 1.6 s to create the ONNX sessions; the rest is loading the stanza Ukrainian
   pipeline that `ukrainian-word-stress` uses to pick stress by part of speech.
3. mova-tts measured 2026-11-30 on the same laptop in Docker (Python 3.12, CPU
   torch, `--cpus 8`, `threads=8`, watermark off); the author reports RTF 0.69 on
   an i9-13900KF with 8 performance cores.

## License review

| candidate | verdict | why |
| --- | --- | --- |
| HolosTTS ([patriotyk/HolosTTS](https://huggingface.co/patriotyk/HolosTTS)) | usable with cloned voices only | Code and models are MIT. The author states that the preset voices were taken without their owners' consent and that commercial use needs agreement with them, cloning from audio licensed for commercial use, or mixing voices. The test therefore uses voices cloned from [Yehor/opentts-uk](https://huggingface.co/datasets/Yehor/opentts-uk) Lada and Mykyta recordings (Apache-2.0 per [egorsmkv/ukrainian-tts-datasets](https://github.com/egorsmkv/ukrainian-tts-datasets)), the same speakers as the Piper voices we ship. |
| StyleTTS2 Ukrainian ([patriotyk/styletts2_ukrainian_single](https://huggingface.co/patriotyk/styletts2_ukrainian_single), `_multispeaker`) | excluded | MIT tag, but the single-speaker training set (`patriotyk/filatov_24000`) looks like a commercial audiobook with no source or consent stated, and the multispeaker model names no dataset. The author marks it as superseded by HolosTTS. |
| mova-tts ([MykhailoMS/mova-tts](https://github.com/MykhailoMS/mova-tts), [Mikhailo/mova-tts](https://huggingface.co/Mikhailo/mova-tts)) | usable for a test; production needs the NeuCodec terms read | Code and model Apache-2.0; presets come from the OpenTTS datasets (Apache-2.0, same speakers as our Piper voices); the NeuCodec codec repos are gated behind accepting Neuphonic's terms on Hugging Face; Python < 3.14 only. |
| `dmytro-m/uk-tts-mykyta` (GrainSpeech) | not tested | Apache-2.0 weights, but a custom runtime without a text front end. |
| Meta MMS `ukr`, XTTS-v2, F5-TTS, Fish Speech | excluded | CC BY-NC / CPML / non-commercial terms. |
| Kokoro-82M | usable | Apache-2.0 weights and voices. No Ukrainian. |
| Azure Neural | usable, paid | Sends deck text to Microsoft; needs consent wording in the privacy policy before it is offered. |

Open before shipping HolosTTS:

- the Apache-2.0 grant of the Lada and Mykyta recordings covers the
  recordings; written confirmation from the dataset author that the speakers
  agreed to synthetic use of their voice is still worth asking for;
- the stress dictionary inside `ukrainian-word-stress` (MIT package) has no
  stated data source, which is the same open question as the poetry stress
  dictionary.

## Findings

- Piper reads a side without final punctuation badly: a single-word front
  (`thorough`) took 2.4–2.8 s of babbling with Kristin and three bursts with
  Norman; the same word with a period takes 0.8 s. HolosTTS's own front end
  appends a period for this reason. Adding a final period in
  `speech/text` before phonemization fixes it for every current voice and is
  independent of the model choice (`en-E` versus `en-G`).
- Automatic stress is a separate win from the model: the same Piper voice with
  stress from `ukrainian-word-stress` (`+` marks) is one of the Ukrainian
  files.
- HolosTTS cold start is dominated by stanza, not by the model. A
  dictionary-only stress pass (no part-of-speech disambiguation) would cut it
  to about 2 s and 200 MB.
- Kokoro is about 4× slower than HolosTTS on the same cores: a 10-minute lesson
  with 6 minutes of speech takes ~3.5 minutes on 4 threads. Within the agreed
  20–60+ s budget only for short lessons; see the worker sizing in
  [on-demand-worker.md](on-demand-worker.md).

- mova-tts on this laptop is far from the author's numbers: RTF 2.7–3.5 means
  a typical lesson with 6 minutes of unique speech would take 16–21 minutes,
  plus 36 s to load and 3.7 GB of RAM. It only fits the on-demand worker if
  the quality is clearly better than HolosTTS (RTF 0.24, 1.1 GB).

## Reproduce

Python 3.12+ venv with `sherpa-onnx onnxruntime soundfile numpy scipy
huggingface_hub holos-tts-onnx` (installed with `--no-deps` to avoid
`onnxruntime-gpu`), plus `torch torchaudio librosa transformers holos-tts` for
the one-off voice cloning, and
`git+https://github.com/patriotyk/ukrainian-word-stress.git`,
`git+https://github.com/patriotyk/ipa-uk.git`.

1. `task models` in `audio`, then download
   `kokoro-multi-lang-v1_0.tar.bz2` from the sherpa-onnx `tts-models` release
   into the same folder.
2. Build the Piper harness: copy [tools/sample.go](tools/sample.go) to
   `audio/cmd/sample/main.go` in a scratch copy of the module and
   `go build -o sample ./cmd/sample`. It drives the real `speech` use case
   (normalization, espeak-ng, sherpa-onnx), so Piper sounds exactly as in
   production.
3. Reference audio: five 6–9 s clips per speaker from `data/lada.zip` and
   `data/mykyta.zip` of `Yehor/opentts-uk`, concatenated to 24 kHz mono WAV,
   then `python clone.py lada_ref.wav holos_lada.npy mykyta_ref.wav holos_mykyta.npy`.
4. `python render.py <work dir with the .npy files> <out dir> excerpts.json <models dir> <sample binary>`.
   With `AZURE_SPEECH_KEY` and `AZURE_SPEECH_REGION` set, four Azure voices
   are added and the letters are reshuffled.
5. mova-tts (`uk-G` … `uk-I`): accept the terms of `neuphonic/neucodec` and
   `neuphonic/neucodec-onnx-decoder` on Hugging Face and save a read token
   (`hf auth login`); build an image `FROM python:3.12-slim-trixie` with
   `build-essential cmake ffmpeg`, `torch torchaudio` from the PyTorch CPU index
   and `mova-tts==0.2.3 soundfile scipy`; then
   `python tools/mova.py <work dir> samples excerpts.json 8` inside it. Labels
   G, H, I are shuffled with seed 20261130 and kept apart from A–F, so the
   first round stays valid.
