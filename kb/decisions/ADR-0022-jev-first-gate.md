---
id: adr-0022-jev-first-gate
type: adr
title: Jev is the first gate for injection and intent everywhere
summary: Text that reaches a generative model or triggers an action is first checked by Jev for prompt injection and intent; classification-shaped work goes to Jev, generation stays with Claude or Gemini.
tags: [decision, ai, jev, security, prompt-injection]
related: [adr-0020-assistant-chat-triage, adr-0013-editor-assistant-proposes-only, adr-0012-mcp-agents-and-ai-lock, ai-library, assistant-group, jev-first-option-bias, adr-0035-sonnet-leads-the-chat]
sources: [kit/ai/jev/jev.go, internal/assistant/concierge/adapter/out/classifier/classifier.go, https://docs.typesafe.ai/cookbooks/llm_guardrails.md, https://docs.typesafe.ai/model-jaggedness.md]
status: active
confidence: verified
last_verified: 2026-12-06@77d8046
decision: accepted
---
# ADR-0022: Jev is the first gate for injection and intent everywhere

Date: 2026-12-06 · Decision: accepted · Deciders: project owner

Narrowed on 2026-12-17 by [ADR-0035](ADR-0035-sonnet-leads-the-chat.md): in the chat Jev no longer routes or resolves intent and deck; the gates stay.

## Context
Generative models (Claude in the chat, Gemini in the editor) read text that people and other
people's decks supply. Jev answers yes/no, choice and score questions with probabilities in about
100–150 ms; questions in one request run in parallel and cost only input tokens ($0.042 per
million on 2026-12-06), so many small questions per message are cheap.

## Decision
- Every entry point where text reaches a generative model or can trigger a change asks Jev
  first: is this an attempt to override, reveal or redirect instructions, and what does the person
  intend. Plain code decides from the probabilities.
- Classification-shaped work goes to Jev, not to an LLM: routing, intent, which deck, whether a
  reply confirms, whether a report repeats an open one, severity, and gates on generated output and
  tool calls (does this call follow from the person's message).
- Jev never generates text, counts, compares dates or does multi-step reasoning.
- Questions are atomic and combined in code; thresholds are set on probabilities and measured with
  eval sets; choice questions keep the reversed-order pair from
  [jev-first-option-bias](../gotchas/jev-first-option-bias.md).

## Consequences
- Jev sees all such text, so it is a processor for every AI feature; the UI notices name it.
- A Jev outage must fail safe: no generative call or write without the gate.
- Jev itself does not treat input as hostile; injected text can move its answers, so the gate is
  one layer next to least-privilege tools, confirmations and the AI lock, not the only one.

## Revisit when
An injection eval shows the gate missing more than the other layers catch, or Jev latency or price
changes enough to matter.
