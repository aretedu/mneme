import json
import random
import resource
import subprocess
import sys
import time
from pathlib import Path

import numpy as np
import soundfile as sf
from scipy.signal import resample_poly

WORK = Path(sys.argv[1])
OUT = Path(sys.argv[2])
EXCERPTS = json.loads(Path(sys.argv[3]).read_text())
THREADS = int(sys.argv[4]) if len(sys.argv) > 4 else 8
RATE = 48000
MOVA_RATE = 24000
FRONT_GAP = 1.2
CARD_GAP = 2.5
LABELS = ["G", "H", "I"]
SYSTEMS = [
    ("mova-q8-lada", "lada"),
    ("mova-q8-mykyta", "mykyta"),
    ("mova-q8-tetiana", "tetiana"),
]


def to_rate(data, rate):
    data = np.asarray(data, dtype=np.float32).reshape(-1)
    if rate != RATE:
        data = resample_poly(data, RATE, rate).astype(np.float32)
    return data


def silence(seconds):
    return np.zeros(int(seconds * RATE), dtype=np.float32)


def assemble(parts):
    out = []
    for i in range(0, len(parts), 2):
        out += [parts[i], silence(FRONT_GAP), parts[i + 1], silence(CARD_GAP)]
    return np.concatenate(out[:-1])


def encode(samples, out):
    raw = out.with_suffix(".raw.wav")
    sf.write(raw, samples, RATE)
    subprocess.run(["ffmpeg", "-loglevel", "error", "-y", "-i", str(raw), "-af", "loudnorm=I=-18:TP=-1.5:LRA=11", "-ar", "48000", "-ac", "1",
                    "-c:a", "libopus", "-b:a", "24k", "-application", "voip", str(out)], check=True)
    raw.unlink()


def main():
    from mova_tts import MovaTTS, preset

    WORK.mkdir(parents=True, exist_ok=True)
    OUT.mkdir(parents=True, exist_ok=True)
    texts = [t for card in EXCERPTS["uk"]["cards"] for t in card]
    start = time.time()
    tts = MovaTTS(device="cpu", seed=20261130, watermark=False, threads=THREADS)
    load = time.time() - start
    labels = LABELS[:]
    random.Random(20261130).shuffle(labels)
    key, metrics = {}, {}
    for label, (name, voice) in zip(labels, SYSTEMS):
        parts, rate, spoken, took = [], None, 0.0, 0.0
        for text in texts:
            start = time.time()
            wav = tts.synthesize(text, preset(voice))
            took += time.time() - start
            rate = MOVA_RATE
            spoken += len(np.asarray(wav).reshape(-1)) / rate
            parts.append(to_rate(wav, rate))
        encode(assemble(parts), OUT / f"uk-{label}.ogg")
        key[f"uk-{label}"] = name
        metrics[name] = {"load_s": round(load, 2), "rtf": round(took / spoken, 3), "speech_s": round(spoken, 1)}
        print(label, name, metrics[name], flush=True)
    metrics["peak_rss_mb"] = round(resource.getrusage(resource.RUSAGE_SELF).ru_maxrss / 1024)
    (WORK / "mova-key.json").write_text(json.dumps(key, indent=2))
    (WORK / "mova-metrics.json").write_text(json.dumps(metrics, indent=2))
    print(json.dumps(metrics), flush=True)


main()
