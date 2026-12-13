---
id: adr-0016-cpu-tts-piper-sherpa
type: adr
title: Self-hosted CPU speech with Piper via sherpa-onnx
summary: Speech runs on CPU with open Piper voices through the sherpa-onnx C API; espeak-ng runs as a separate process to keep GPL out of the binary; NC-licensed voices are excluded.
tags: [decision, audio, licensing]
related: [audio-service, adr-0015-audio-lessons-only]
sources: [attic/audio/README.md, attic/audio/internal/speech/catalog, attic/audio/internal/speech/adapter/out/sherpa, attic/audio/internal/speech/adapter/out/espeak]
status: active
confidence: verified
last_verified: 2026-11-30@3a798ee
decision: accepted
---
# ADR-0016: Self-hosted CPU speech with Piper via sherpa-onnx

Date: 2026-11-16 · Decision: accepted · Deciders: project owner

## Context
No GPU on the dev box; paid TTS was not wanted for the base product.

## Decision
Engine interface over sherpa-onnx; models from a catalog with sha256 sums downloaded at build;
LRU of loaded models; Opus via ffmpeg. Voice cloning is modelled (sample file, consent) but not enabled.

## Revisit when
Quality is not good enough. Candidates: an on-demand worker with Kokoro-82M (en), a Ukrainian
StyleTTS2 (license to check), Azure uk-UA as a premium engine, compared in a blind listening test.
