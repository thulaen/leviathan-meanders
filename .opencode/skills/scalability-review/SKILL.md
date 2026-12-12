---
name: scalability-review
description: Use before every commit to check that growth in data, users, and load stays inside budgets. Hard-blocks every commit, push, and release.
---

# Scalability review

A change is not done when it works on a small test. It is done when it
still works when the data grows. This app runs on one local PC, so it
cannot scale out. Every path must stay bounded as inputs grow.

## Checklist

- Every loop over documents, links, chunks, telemetry rows, or jobs
  has a stated bound. No unbounded scan of a growing store.
- Every list you or a job reads is paginated or capped with a
  named limit. No endpoint returns a whole table.
- No O(n squared) work on corpus size, link count, or vocabulary.
  Pairwise or all-pairs steps need a written cap or a sampling rule.
- Queues, inboxes, outboxes, and retry lists have a max depth and a
  drop or back-pressure rule. Nothing grows without a ceiling.
- The corpus, link graph, knowledge graph, and telemetry stores stay
  inside the machine budgets: 8 GB app RAM, 4,000,000,000-byte cache
  with 7-day prune, 128 MB staged text, 512 MB full tree.
- Index and vector growth has a plan: pgvector index size, chunk
  counts, and embedding batches stay bounded per ingest run.
- Long jobs report progress with an ETA and can resume or restart
  without redoing finished work.
- Under overload the change fails closed with a plain error, never
  with an out-of-memory kill or a hung run.
- No assumed horizontal scale. No new machine, runner, or cloud
  service is required for growth the roadmap already plans.
  Example: a capped list shows you the next few road signs, never
  the whole country at once.

## What blocks

A change blocks when it adds unbounded work, an uncapped list or
queue, an O(n squared) step without a cap, or growth with no budget
and no degradation rule.

## Output

Use the shared format in `docs/review-protocol.md`:

- `BLOCK | file:line | rule | evidence | fix`
- `NOTE | file:line | rule | evidence | fix`
- a final line: `VERDICT: PASS` or `VERDICT: FAIL`

A `VERDICT: PASS` must name the checks done and the Tier 1 and Tier 2
evidence in the report. Never run tests or builds.
