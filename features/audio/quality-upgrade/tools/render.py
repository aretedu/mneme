import json
import os
import random
import subprocess
import sys
from pathlib import Path

import numpy as np
import soundfile as sf
from scipy.signal import resample_poly

ROOT = Path(sys.argv[1])
OUT = Path(sys.argv[2])
EXCERPTS = json.loads(Path(sys.argv[3]).read_text())
MODELS = sys.argv[4]
SAMPLE_BIN = sys.argv[5]
HERE = Path(__file__).parent
RATE = 48000
FRONT_GAP = 1.2
CARD_GAP = 2.5

SYSTEMS = {
    "uk": [
        ("piper-lada", {"engine": "piper", "voice": "uk-lada"}),
        ("piper-mykyta", {"engine": "piper", "voice": "uk-mykyta"}),
        ("piper-lada-autostress", {"engine": "piper-stress", "voice": "uk-lada"}),
        ("holos-int8-lada", {"engine": "holos", "bundle": "patriotyk/HolosTTS/onnx-int8", "voice": str(ROOT / "holos_lada.npy")}),
        ("holos-int8-mykyta", {"engine": "holos", "bundle": "patriotyk/HolosTTS/onnx-int8", "voice": str(ROOT / "holos_mykyta.npy")}),
        ("holos-fp32-lada", {"engine": "holos", "bundle": "patriotyk/HolosTTS/onnx", "voice": str(ROOT / "holos_lada.npy")}),
    ],
    "en": [
        ("piper-kristin", {"engine": "piper", "voice": "en-kristin"}),
        ("piper-norman", {"engine": "piper", "voice": "en-norman"}),
        ("piper-alba", {"engine": "piper", "voice": "en-alba"}),
        ("piper-kristin-final-period", {"engine": "piper-punct", "voice": "en-kristin"}),
        ("kokoro-af_heart", {"engine": "kokoro", "sid": 3}),
        ("kokoro-am_michael", {"engine": "kokoro", "sid": 16}),
        ("kokoro-bf_emma", {"engine": "kokoro", "sid": 21}),
    ],
}


if os.environ.get("AZURE_SPEECH_KEY"):
    SYSTEMS["uk"] += [("azure-polina", {"engine": "azure", "lang": "uk-UA", "voice": "uk-UA-PolinaNeural"}),
                      ("azure-ostap", {"engine": "azure", "lang": "uk-UA", "voice": "uk-UA-OstapNeural"})]
    SYSTEMS["en"] += [("azure-ava", {"engine": "azure", "lang": "en-US", "voice": "en-US-AvaNeural"}),
                      ("azure-andrew", {"engine": "azure", "lang": "en-US", "voice": "en-US-AndrewNeural"})]


def load(path):
    data, rate = sf.read(path, dtype="float32")
    if data.ndim > 1:
        data = data[:, 0]
    if rate != RATE:
        data = resample_poly(data, RATE, rate).astype(np.float32)
    return data


def silence(seconds):
    return np.zeros(int(seconds * RATE), dtype=np.float32)


def assemble(segdir, count):
    parts = []
    for i in range(0, count, 2):
        parts += [load(segdir / f"{i:02d}.wav"), silence(FRONT_GAP), load(segdir / f"{i + 1:02d}.wav"), silence(CARD_GAP)]
    return np.concatenate(parts[:-1])


def encode(samples, out):
    raw = out.with_suffix(".raw.wav")
    sf.write(raw, samples, RATE)
    subprocess.run(["ffmpeg", "-loglevel", "error", "-y", "-i", str(raw), "-af", "loudnorm=I=-18:TP=-1.5:LRA=11", "-ar", "48000", "-ac", "1",
                    "-c:a", "libopus", "-b:a", "24k", "-application", "voip", str(out)], check=True)
    raw.unlink()


def main():
    OUT.mkdir(parents=True, exist_ok=True)
    rng = random.Random(20261129)
    key, metrics = {}, {}
    for lang, systems in SYSTEMS.items():
        segments = [{"text": t} for card in EXCERPTS[lang]["cards"] for t in card]
        segfile = ROOT / f"segments-{lang}.json"
        segfile.write_text(json.dumps(segments, ensure_ascii=False))
        labels = [chr(ord("A") + i) for i in range(len(systems))]
        rng.shuffle(labels)
        for label, (name, spec) in zip(labels, systems):
            spec = dict(spec, models=MODELS, bin=SAMPLE_BIN)
            segdir = ROOT / "seg" / name
            res = subprocess.run([sys.executable, "-I", str(HERE / "engines.py"), json.dumps(spec), str(segfile), str(segdir)], check=True, capture_output=True, text=True)
            metrics[name] = json.loads(res.stdout.strip().splitlines()[-1])
            encode(assemble(segdir, len(segments)), OUT / f"{lang}-{label}.ogg")
            key[f"{lang}-{label}"] = name
            print(lang, label, name, metrics[name], flush=True)
    (ROOT / "key.json").write_text(json.dumps(key, indent=2))
    (ROOT / "metrics.json").write_text(json.dumps(metrics, indent=2))


main()
