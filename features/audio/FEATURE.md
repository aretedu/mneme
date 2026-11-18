# Audio

mneme speaks. Every card side has a speaker button; a deck can be voiced as a
whole bundle in the background; an audio lesson renders a deck into one Opus
file following a script (order, repeats, pauses, voices) for learning on the
go. Voices are open models running on the CPU; characters are named voice
presets users create, publish and copy.

## Scope

- voices catalog (Ukrainian and English Piper models), synthesis, caching
- the speak button (`/api/audio/speech`), previews
- characters: voice, speed, pitch, pause, expressiveness; publishing
- background jobs: bundles and lessons

Not here: where files are stored ([library](../library/FEATURE.md)), the
`voice` plugin parameters ([cards-and-plugins](../cards-and-plugins/FEATURE.md)).

## Status

Shipped. Voice cloning columns exist but cloning is not enabled.

## Read next

[business-context](business-context.md) →
[end-to-end-flow](end-to-end-flow.md) →
[per-app-responsibility](per-app-responsibility.md) →
[backend-structure](backend-structure.md) →
[frontend-structure](frontend-structure.md) →
[data-model](data-model.md) →
[integration-points](integration-points.md) →
[known-gotchas](known-gotchas.md) →
[entry-points.json](entry-points.json)
