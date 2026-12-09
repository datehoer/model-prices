# Model prices

`prices.json` is the existing legacy price list. Its schema and values are preserved.

`newapi-pricing.json` is the complete New API expression catalog. Expression coefficients
use USD per million tokens for token categories and USD for fixed/request and task usage charges. Input and output prices are required; published cache read
and write prices are included separately. Claude models require cache read, 5-minute
cache write and 1-hour cache write prices. Unpublished optional cache categories are
omitted, never guessed or set to zero. Context tiers use total input length (`len`).
UTC weekday and time-window overrides retain their schedule, including intervals
crossing midnight. Distinct audio input, audio cache and audio output prices use
`ai`, `ai_cr` and `ao`; identical input rates can share the text term. Incomplete
categories across tiers and unsupported override conditions reject generation.

Edit `sources.json` to explicitly map local model IDs to OpenRouter IDs. No aliases are
inferred. Optional `overrides` use the same pricing fields as OpenRouter (USD per token)
and override that model's upstream price. If an OpenRouter ID disappears, the generator
retains the last verified tariff for the exact same binding and marks it
`missing_from_upstream` with `last_verified_at`. An empty upstream catalog, invalid current
pricing, or a missing ID with no verified prior tariff fails generation. Existing unrelated
models are not imported.

Verified vendor-specific prices can also be maintained in `sources.json` under
`contracts`. Each explicit local ID requires an `expression`, `unit` (`token`,
`request`, `task_usage`, or `measured`) and an HTTPS `source_url`. Keep its region, currency,
conversion policy and exceptions in `notes`. This emits schema version 2, supported
by New API's price-source reader alongside version 1. The gateway validates every
expression and checks task expressions against the active plugin's usage schema
when applying a binding. Manual vendor contracts stay versioned in this repository;
daily refresh only fetches OpenRouter prices and never invents missing vendor prices.

GitHub Actions refreshes the catalog daily and after source changes; it can also be run
manually. New API's price-source panel links selected local IDs to catalog IDs and saves
version-checked expressions locally. Manual local price edits stop automatic following.
The ordinary upstream-sync panel can also import this URL as a static price source:

https://raw.githubusercontent.com/datehoer/model-prices/main/newapi-pricing.json

`price-references.json` retains verified vendor tariffs that cannot yet be imported
as complete billing expressions. Every entry has `eligible_for_binding: false` and
explains the missing meter, protocol, model identity, or retirement issue. Generation
never reads this file; these figures are not fallback prices. In particular, live
minutes, music tracks, document/video modalities and first-use voice-cloning fees
must not be approximated with unrelated token or file meters.

Each new manual contract records its verification date and exact source model.
Google's `models/` names are explicit resource-name bindings, as documented by its
[Models API](https://ai.google.dev/api/models). Native list prices do not assert a
reseller's purchase cost. Alibaba contracts retain the existing fixed conversion
policy of 6.78 CNY/USD, rather than implying a live foreign-exchange quote.
Scheduled Google introductory prices use the billing engine's `now()` and `date()`
builtins with explicit UTC date boundaries, so the published later rate applies
without waiting for a catalog refresh. Non-Standard service tiers, tool surcharges
and cache-storage time remain separate billing items.

Validate locally with `python3 -m unittest discover -s scripts -p 'test_*.py'`, then
run `python3 scripts/update_prices.py`. The original `prices.json` remains independent.

For integration validation, run from a compatible New API source checkout:

```sh
go run /path/to/model-prices/scripts/check_newapi_catalog.go /path/to/model-prices
```

This compiles the complete catalog with the real billing engine and checks the
monetary examples in `scripts/pricing_cases.json`, including cache categories,
context thresholds, thinking mode, image/audio tokens, OCR annotations and both
sides of scheduled price changes. It makes no model/API/database requests. A
successful price check does not establish that every protocol or model is available.

Measured audio/file and speech contracts use `audio_seconds` and `text_chars`.
`usd(value)` expresses a physical-unit charge directly in dollars, e.g.
`tier("audio", usd(max(audio_seconds, 10) / 3600 * 0.04))`. These require the
gateway duration/character implementation; they reject incompatible endpoints
or missing file duration before a paid upstream request. Realtime transcription
and unrelated protocols are not covered by the file-duration meter.

Native Mistral OCR contracts use `ocr_pages` with `usd(...)`, e.g.
`tier("pages", usd(ocr_pages * 0.002))`. Standard and annotated pages can have
different fees selected from the original native request. The `/v1/ocr` host
reserves a bounded page count and settles on `usage_info.pages_processed`.
Documents require an explicit `pages` selection (integer array or ranges);
images default to one page. The outgoing page selection is deduplicated and
bounded, and response counters exceeding the reservation retain the reserved fee.
