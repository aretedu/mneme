# On-demand synthesis worker

Status: proposal, 2026-11-29. Step 1 (idle unload, variant A) implemented on 2026-11-30 (audio d4a249d); the rest is not.

## Goal

Lessons are rare and quality comes first. A 20–60+ s render and a ~10 s cold
start are fine; keeping a 1–1.5 GB model resident around the clock is not.
The model loads when a lesson job (or a preview) needs it, stays warm about
5 minutes so a regeneration starts instantly, then unloads and the compute
goes away.

Out of scope, permanently: per-card speech, clips, bundles, a voice block.

## Split

| part | runs | holds | does |
| --- | --- | --- | --- |
| `audio` control plane | always, ~50 MB, no models | Postgres, drive and cards clients | REST, characters, jobs, claiming, lesson assembly, Opus encoding, upload |
| `synth` | on demand | models only | text → PCM for a batch of segments |

The seam already exists: the lessons use case calls
`speech.Render(ctx, owner, text, voice)` through its `Speech` port and caches
repeated segments per job (`newClipCache`), and `speech` calls its `Engine`
port. A `Synthesizer` port with two adapters (in-process sherpa-onnx as today,
remote `synth`) keeps compose and tests working without the cloud.

`synth` is stateless: it never sees Postgres, drive or user ids. The control
plane sends segments and gets audio back, so `synth` needs no VPC route to the
database and nothing to clean up when it dies.

## Protocol

`POST /v1/synthesize` (HTTP/2 or gRPC, service-to-service auth as for the
other internal calls):

```json
{"voice": "uk-lada", "params": {"speed": 1, "pitch": 0, "pause": 0.4, "expressiveness": 0.5},
 "segments": [{"id": "c12-front", "text": "Хто написав «Заповіт»?"}]}
```

Response: per segment, 24 kHz mono 16-bit PCM, or Opus when the transport is
size-limited. Batches of about 10 cards stay under 1 MB, report progress
naturally (one batch = one progress step) and let a long lesson fan out to
2–3 parallel calls. `GET /v1/ready` returns 200 once the models are loaded.

## Lifecycle

1. A lesson job is created; a control-plane worker claims it
   (`FOR UPDATE SKIP LOCKED`, as now).
2. The worker reads the cards, builds the list of unique segments and calls
   `synth`. If `synth` is cold, the call waits for the first load: about 2 s
   for the ONNX sessions plus up to 7 s for the stanza pipeline used for
   Ukrainian stress (measured, see [listening-test.md](listening-test.md)).
3. Audio streams into the existing encoder; the file goes to drive as today.
4. `synth` records the time of its last request. After 5 idle minutes
   (`MNEME_SYNTH_IDLE`, default `5m`) it releases its models and, in the
   container and EC2 variants, exits so the compute stops.
5. A regeneration inside the window finds the models loaded.

Previews (`POST /api/audio/preview`, ≤ 300 characters) take the same path, so
the first preview after a quiet period pays the cold start; the UI should show
"готуємо голос…" instead of a spinner with no text.

### Jobs that lose their worker

Today running jobs are requeued only when the service starts. With compute
that can disappear (Spot interruption, Lambda timeout) the queue needs a
lease: progress already touches `updated_at` every second, so a periodic
`UPDATE jobs SET status = 'queued' WHERE status = 'running' AND updated_at <
now() - interval '2 minutes'` plus an `attempts` column (fail after 3) is
enough. The control plane runs it, so it works with every variant below.

## Where `synth` runs

Prices: EU (Frankfurt), AWS Price List API, read 2026-11-29; Spot from
third-party snapshots, which move daily.

| variant | cold start | warm window | idle cost | fits the 10 s target | notes |
| --- | --- | --- | --- | --- | --- |
| A. In-process with idle unload (today's service, models unloaded after 5 min) | 2–9 s | yes | the host itself | yes | No new infra. Frees RAM, not money, unless the host is shared. Good first step anyway. |
| B. Lambda container image, x86, 7 GB (4 vCPU) | ~5–15 s | free while AWS keeps the environment, usually minutes, not guaranteed | $0 | yes | 15 min per call, 10 GB image limit. Init is billed and capped at 10 s, so load models lazily in the handler, not in init. |
| C. ECS Fargate Spot task started by the control plane (`RunTask`), exits when idle | 40–90 s (placement + image pull) | yes, paid | $0 | no | Billed from image pull to exit. SOCI lazy loading or a slimmer image shortens the start. |
| D. EC2 Spot `c7g.xlarge`, stopped when idle, started by the control plane | 30–60 s | yes, paid | EBS only, ~$3/month for 30 GB gp3 | no | Two-minute interruption notice; the lease requeues the job. Graviton: measure onnxruntime arm64 first. |

Measured synthesis speed (laptop Ryzen 7 5700U, CPU, real-time factor):
HolosTTS INT8 0.37 on 2 threads, 0.24 on 4; Kokoro 0.86–1.06 on 2, 0.59
on 4; Piper ~0.1; mova-tts Q8_0 2.7–3.5 on 8 (2026-11-30, 36 s warm load,
3.7 GB peak), which rules it out on this hardware unless it wins the listening
test by a wide margin. Server cores are at least as fast, so these are upper
bounds.

### Lesson sizes used for the estimate

- typical: 100 cards, 10-minute file, 6 minutes of unique speech (repeats and
  passes come from the per-job cache);
- worst case: the 60-minute cap with ~40 minutes of unique speech.

| engine, 4 vCPU | typical render | worst case | fits one Lambda call |
| --- | --- | --- | --- |
| HolosTTS INT8 (Ukrainian) | ~86 s + cold start | ~9.6 min | yes |
| Kokoro (English) | ~3.5 min + cold start | ~24 min | no, fan out in 3 parallel batches |
| Piper (current) | ~36 s | ~4 min | yes |

### Cost per lesson

Rates: Lambda x86 $0.0000166667 per GB-second (ARM $0.0000133334), free tier
400,000 GB-seconds and 1M requests per month. Fargate x86 $0.04656 per
vCPU-hour + $0.00511 per GB-hour, so 4 vCPU/8 GB is $0.227 per hour (ARM
$0.182); Fargate Spot is up to 70 % off, assumed $0.07 per hour. EC2
`c7g.xlarge` $0.1649 per hour on demand, Spot about $0.07–0.08.

| variant | HolosTTS typical | Kokoro typical | how it is billed |
| --- | --- | --- | --- |
| B. Lambda x86, 7 GB | $0.011 (672 GB-s) | $0.026 (1,554 GB-s) | synthesis seconds only; the warm window is free |
| C. Fargate on demand | $0.028 | $0.036 | start 45 s + render + 5 min idle |
| C. Fargate Spot | ~$0.009 | ~$0.011 | same seconds, Spot rate |
| D. EC2 Spot | ~$0.009 | ~$0.011 | boot 35 s + render + 5 min idle, per second, 60 s minimum |
| Azure Neural premium | ~$0.21 | ~$0.21 | ~14,000 characters per typical lesson at $15 per 1M (HD $22 → $0.31); 0.5M characters free per month |

### Per month

HolosTTS typical lessons, regenerations counted as lessons.

| lessons per month | A. always-on `c7g.large` | B. Lambda | C. Fargate Spot | D. EC2 Spot | Azure premium |
| --- | --- | --- | --- | --- | --- |
| 100 | ~$60 | $0 (free tier) | ~$1 | ~$4 | ~$14 (after the free 0.5M) |
| 1,000 | ~$60 | ~$5 | ~$9 | ~$12 | ~$200 |
| 10,000 | ~$60, one box is saturated at ~25 lessons per hour | ~$105 | ~$85 | ~$60 (instance never idles) | ~$2,100 |

Always-on Fargate with 2 vCPU/4 GB would be ~$83 per month for comparison.

## Recommendation

1. Now, independent of the deploy target: variant A. Give the sherpa engine an
   idle timer that destroys all loaded models after 5 minutes, add the job
   lease, and add a final period to sides that lack terminal punctuation
   (the Piper babbling found in the listening test).
2. When the deploy target is chosen and the listening test picks HolosTTS
   and/or Kokoro: move synthesis behind the `Synthesizer` port and ship
   `synth` as one container image that runs as a normal compose service
   locally and as variant B in AWS. Lambda is the only option that meets the
   10 s cold start with zero idle cost, and the free tier covers several
   hundred lessons a month.
3. Fall back to D if Lambda limits bite (longer lessons than fan-out handles,
   or a GPU model later); C is not worth it, it is the slowest to start and
   not cheaper than D.
4. Azure stays an optional paid tier: about 20 times the self-hosted cost per
   lesson, and deck text leaves our infrastructure, which needs consent
   wording.

## Runtime of `synth`

HolosTTS inference is onnxruntime (three sessions, ~700 lines of numpy glue
in `holos-tts-onnx`), but its front end is Python: `ipa-uk` (rule-based,
MIT) and `ukrainian-word-stress` (MIT), which needs stanza and therefore
PyTorch, about 180 MB of stanza models and most of the cold start.

| option | image | cold start | effort |
| --- | --- | --- | --- |
| Python `synth` with `holos-tts-onnx`, stanza, sherpa-onnx for Kokoro | ~1.5 GB | ~9 s | small, matches the reference quality exactly |
| Go `synth` on onnxruntime (port of `holos_onnx` and `ipa-uk`, dictionary-only stress without stanza) | ~0.6 GB | ~2 s | larger; stress of heteronyms needs the dictionary's own ambiguity data instead of part of speech |

Start with Python for the decision and the first release, measure, port to Go
only if the image size or the cold start matters in practice. Kokoro already
runs through the sherpa-onnx C API the Go service uses; sherpa-onnx 2.x reads
English pronunciations from lexicon files instead of espeak-ng, so
out-of-vocabulary words (names, rare terms) must be checked before Kokoro
replaces Piper.

## Open questions

- Confirm with the dataset author that the Lada and Mykyta speakers agreed to
  synthetic use of their voices, and find the data source of the stress
  dictionary.
- Measure HolosTTS and Kokoro on Graviton (ARM Lambda is 20 % cheaper, EC2
  `c7g` is the cheapest Spot) before choosing the architecture.
- Opus at 24 kbit/s `voip` is tuned for telephony speech; with better voices
  32 kbit/s `audio` may be audibly better at +33 % size. Worth one more blind
  pair.
