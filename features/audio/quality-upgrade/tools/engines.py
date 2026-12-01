import json
import resource
import subprocess
import sys
import time
import unicodedata
from pathlib import Path

import numpy as np
import soundfile as sf

ACUTE = "́"
VOWELS = set("аеєиіїоуюяАЕЄИІЇОУЮЯ")


def stressify_all(texts):
    from ukrainian_word_stress import Stressifier
    stressify = Stressifier()
    return [unicodedata.normalize("NFC", stressify(t)) for t in texts]


def acute_to_plus(text):
    out = []
    chars = unicodedata.normalize("NFD", text)
    for ch in chars:
        if ch == ACUTE and out and out[-1] in VOWELS:
            out.insert(len(out) - 1, "+")
        else:
            out.append(ch)
    return unicodedata.normalize("NFC", "".join(out))


def run_piper(args, segments, outdir, stress, punct=False):
    texts = [s["text"] for s in segments]
    if punct:
        texts = [t if t.rstrip()[-1:] in ".?!…»" else t.rstrip() + "." for t in texts]
    if stress:
        texts = [acute_to_plus(t) for t in stressify_all(texts)]
    jobs = [{"voice": args["voice"], "text": t, "out": str(outdir / f"{i:02d}.wav")} for i, t in enumerate(texts)]
    jobfile = outdir / "jobs.json"
    jobfile.write_text(json.dumps(jobs, ensure_ascii=False))
    start = time.time()
    subprocess.run([args["bin"], args["models"], str(jobfile)], check=True, capture_output=True)
    return 0.0, time.time() - start


def run_kokoro(args, segments, outdir):
    import sherpa_onnx
    d = Path(args["models"]) / "kokoro-multi-lang-v1_0"
    start = time.time()
    tts = sherpa_onnx.OfflineTts(sherpa_onnx.OfflineTtsConfig(
        model=sherpa_onnx.OfflineTtsModelConfig(
            kokoro=sherpa_onnx.OfflineTtsKokoroModelConfig(
                model=str(d / "model.onnx"), voices=str(d / "voices.bin"), tokens=str(d / "tokens.txt"),
                data_dir=str(d / "espeak-ng-data"), lexicon=f"{d}/lexicon-us-en.txt" if args["sid"] < 20 else f"{d}/lexicon-gb-en.txt",
                lang="en-us" if args["sid"] < 20 else "en-gb"),
            num_threads=args.get("threads", 2), provider="cpu"),
        max_num_sentences=1))
    load = time.time() - start
    start = time.time()
    for i, s in enumerate(segments):
        a = tts.generate(s["text"], sid=args["sid"], speed=1.0)
        sf.write(outdir / f"{i:02d}.wav", np.asarray(a.samples, dtype=np.float32), a.sample_rate)
    return load, time.time() - start


def run_holos(args, segments, outdir):
    import onnxruntime as ort
    from holos_onnx import HolosTTS
    from ipa_uk import ipa
    start = time.time()
    stressed = stressify_all([s["text"] for s in segments])
    frontend = time.time() - start
    opts = ort.SessionOptions()
    opts.intra_op_num_threads = args.get("threads", 2)
    start = time.time()
    model = HolosTTS(args["bundle"], session_options=opts)
    load = time.time() - start
    voice = np.load(args["voice"])
    start = time.time()
    for i, t in enumerate(stressed):
        audio = model.generate(ipa(t), voice=voice, speed=args.get("speed", 1.0))
        sf.write(outdir / f"{i:02d}.wav", audio.astype(np.float32), model.sample_rate)
    return load + frontend, time.time() - start


def run_azure(args, segments, outdir):
    import os
    import urllib.request
    from xml.sax.saxutils import escape
    key, region = os.environ["AZURE_SPEECH_KEY"], os.environ["AZURE_SPEECH_REGION"]
    url = f"https://{region}.tts.speech.microsoft.com/cognitiveservices/v1"
    start = time.time()
    for i, s in enumerate(segments):
        ssml = f"<speak version='1.0' xml:lang='{args['lang']}'><voice name='{args['voice']}'>{escape(s['text'])}</voice></speak>"
        req = urllib.request.Request(url, data=ssml.encode(), method="POST", headers={
            "Ocp-Apim-Subscription-Key": key,
            "Content-Type": "application/ssml+xml",
            "X-Microsoft-OutputFormat": "riff-24khz-16bit-mono-pcm",
            "User-Agent": "listening-test",
        })
        with urllib.request.urlopen(req, timeout=60) as resp:
            (outdir / f"{i:02d}.wav").write_bytes(resp.read())
    return 0.0, time.time() - start


def main():
    spec = json.loads(sys.argv[1])
    segments = json.loads(Path(sys.argv[2]).read_text())
    outdir = Path(sys.argv[3])
    outdir.mkdir(parents=True, exist_ok=True)
    kind = spec["engine"]
    if kind == "piper":
        load, synth = run_piper(spec, segments, outdir, False)
    elif kind == "piper-punct":
        load, synth = run_piper(spec, segments, outdir, False, True)
    elif kind == "piper-stress":
        load, synth = run_piper(spec, segments, outdir, True)
    elif kind == "kokoro":
        load, synth = run_kokoro(spec, segments, outdir)
    elif kind == "azure":
        load, synth = run_azure(spec, segments, outdir)
    else:
        load, synth = run_holos(spec, segments, outdir)
    peak = max(resource.getrusage(resource.RUSAGE_SELF).ru_maxrss, resource.getrusage(resource.RUSAGE_CHILDREN).ru_maxrss)
    audio = sum(sf.info(outdir / f"{i:02d}.wav").duration for i in range(len(segments)))
    print(json.dumps({"load_s": round(load, 2), "synth_s": round(synth, 2), "audio_s": round(audio, 2), "peak_rss_mb": round(peak / 1024)}))


main()
