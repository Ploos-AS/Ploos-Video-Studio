# Roadmap

## Product principles

- Local-first and provider-neutral. Source media belongs to the user.
- Non-destructive, versioned projects; AI proposes editable plans rather than silently rewriting media.
- Separate project orchestration (Go) from optional analysis workers (Python or external services).
- Use an existing editor for detailed timeline refinement instead of replicating its UI.
- No external provider required for basic editing; opt-in for cloud analysis.

## Milestones

1. **Rendering foundation**: schema, FFprobe inventory, precise ordered cuts, audio bed, portrait and landscape output, reproducible CI. Implemented.
2. **Project and asset management**: SQLite, named project create/update/read/list, content-addressed asset import, stream metadata and saved-project rendering are implemented. Next: thumbnails, local web UI, safe deletion, project history and portability workflows.
3. **Music-driven editing**: BPM/onset/beat analysis, reviewable beat grid, shot pacing, lyric/section markers and duration-aware planning. Keep the original supplied music intact by default. Add optional transitions, image scenes and source audio mixing.
4. **AI director**: structured scene metadata, character and brand tags, constraint-validated edit proposals, plan preview and approval. Provider adapters and MCP tools.
5. **Commercial workflows**: brand kits, intro/outro, safe-area overlays, reusable campaign templates, batch versions, Ploos Asset Studio/Character Studio/Mockup Studio integrations.
6. **Interchange and distribution**: OpenTimelineIO export validated with Kdenlive; repeatable output presets (16:9, 9:16, 2:3, 1:1, 4:5), short promotional cuts and manual publishing review.

## First production case

Ploos Commerce universe introduction: PIX, PawSec, and future brand footage from Cacotopia, HackShop and FreshTeez. Store source clips and user-supplied soundtrack locally; create multiple edit plans from the same asset collection. No production footage or credentials belong in the public repository.

## Detailed implementation backlog

All items below are planned, not implemented, unless explicitly marked otherwise. Existing milestone 1 and the implemented workspace foundation (M2.1) remain unchanged. Dependencies and technical choices are subject to validation.

| ID | Milestone | Scope | Status |
|---|---|---|---|
| M2.1 | Workspace foundation | SQLite, content-addressed media, saved projects | Implemented |
| M2.2 | Media Thumbnails & Preview | FFmpeg JPEG thumbnails, aspect-preserving 320px bounds, SHA-256 cache, CLI generation/regeneration, tests | Planned |
| M2.3 | Local Web UI Foundation | Go HTTP server, responsive dark UI, dashboard, media import, REST API, configurable port, Compose and API tests | Planned |
| M2.4 | Visual Media Library & Asset Management | Grid/list, playback, drag-and-drop batch import, search/filter/sort, collections, character/brand/campaign tags, metadata, deduplication, reference-safe deletion, disk usage | Planned |
| M2.5 | Visual Project Editor | Project CRUD/duplication, ordered clips, frame trimming, soundtrack, waveform, preview, autosave/history, validation, safe-area guides | Planned |
| M2.6 | Rendering Engine & Job Queue | Persistent SQLite queue, background jobs, progress/ETA, priority, cancellation/retry, restart recovery, logs, batch/proxy renders, resource limits, cleanup; CPU fallback and optional QSV/VAAPI, later NVENC/AMF | Planned |
| M2.7 | Export Profiles & Output Library | Editable presets, batch exports from master project, naming, output library, covers, safe areas, JSON metadata, publication status and manual links | Planned |
| M3.1 | Audio Analysis & Beat Detection | Local Python worker (librosa/NumPy/SciPy), FFmpeg decode, BPM/onsets/beats, dynamics, silence, tempo changes, waveform, editable beat grid, cached versioned JSON | Planned |
| M3.2 | Music Structure & Section Detection | Repetition, energy, instrumental/vocal estimates, intro/verse/chorus/bridge/outro markers, confidence, manual correction, lyric import and alignment | Planned |
| M3.3 | Automatic Beat-Synchronized Editing | Deterministic seeded plans, beat/section-aware cuts, pacing, clip selection, repetition limits, locked clips, alternative plans and partial regeneration | Planned |
| M3.4 | Transitions & Visual Effects Engine | FFmpeg filter graphs, cuts/fades/wipes/zoom/glitch, color/LUT, grain, CRT/VHS, speed changes, beat effects, style presets; preserve timing and limit flashing | Planned |
| M3.5 | Image Scenes & Motion Graphics | PNG/JPEG/WebP/SVG, transparency, still scenes, pan/zoom/rotation, logos/text, layers, keyframes, waveform/spectrum, reusable templates and studio integrations | Planned |
| M3.6 | Multi-Track Audio & Sound Design | Music/dialogue/voiceover/SFX/ambience/source/branding tracks, gain/mute/solo, trim/fades/ducking, EQ/compression/limiting, LUFS, clipping checks, preview, reversible mix | Planned |
| M3.7 | Subtitle & Lyric Video Engine | Local whisper.cpp candidate, editable timing, word/sentence captions, lyric alignment, karaoke/kinetic typography, multilingual tracks, fonts/styles, SRT/VTT/ASS, burned-in or sidecar export | Planned |
| M4.1 | AI Director Foundation | Structured scene/music/brand metadata, editable constraint-validated proposals, preview and approval; provider-neutral adapters | Planned |
| M3.8 | Music Visualizer Engine | One-click cover + audio rendering, continuous motion, waveforms, brand templates, landscape/portrait and batch exports | Planned (high priority) |

### Cross-cutting acceptance criteria

- Local-first, non-destructive, no external service required for basic editing; preserve original soundtrack and source files.
- Add tests and documentation for each milestone; verify CI and container behavior before marking implemented.
- Target Intel N150 local deployment, with browser access from Chromebook and Ubuntu. Verify hardware acceleration rather than assume support. Keep local web access restricted to trusted users; add appropriate access controls before network exposure.
- Export presets: 1920x1080 (16:9), 1080x1920 (9:16), 1000x1500 (2:3), 1080x1350 (4:5), 1080x1080 (1:1). YouTube and Pinterest are primary channels; Instagram, TikTok, Facebook and Ko-fi are additional destinations. Keep essential Shorts artwork within the central 2:3 safe area.
- Audio: proposed 48 kHz internal processing and AAC video export; accept 44.1 kHz mono 16-bit PCM voice recordings; WAV/FLAC masters. Preserve original audio by default.
- Suggested editing profiles: Beat Cut, Cinematic, High Energy, Storytelling, Music Structure, Hybrid and Custom; style presets include Dark Nerdcore, Retro Computing, Geek Country, Cacotopia, PawSec, Nordic Depths and Premium Commercial.
- Suggested production templates: music visualizer, lyric video, product showcase, character introduction, cinematic slideshow, brand introduction, animated meme, album cover loop, audio spectrum and social commercial.
- Music structure and lyric alignment are estimates requiring user review. Detailed timeline refinement and OpenTimelineIO/Kdenlive interchange remain part of the original roadmap.
- Integration targets: Ploos Asset Studio, Character Studio, Mockup Studio and Commerce. No automatic publishing without a separate reviewed workflow.

### M3.8 – Music Visualizer Engine (planned, high priority)

Dedicated one-click music video workflow building on M2.6–M2.7, M3.5, M3.7 and M5.1–M5.3; reuse shared rendering and brand components rather than duplicate them. Target local FFmpeg rendering in Docker on Intel N150, with no required external APIs.

| ID | Scope | Priority |
|---|---|---|
| MV-001 | WAV, MP3 and FLAC import | High |
| MV-002 | Cover image import | High |
| MV-003 | Automatic duration from audio | High |
| MV-004 | Continuous Ken Burns pan/zoom throughout track | High |
| MV-005 | Animated waveform/spectrum | High |
| MV-006 | Optional animated dust and light particles | Medium |
| MV-007 | Smooth fades | High |
| MV-008 | Logos and configurable brand profiles | High |
| MV-009 | YouTube 1920x1080 export | High |
| MV-010 | Vertical 1080x1920 export with safe-area checks | High |
| MV-011 | Lyrics and SRT/LRC import | Medium |
| MV-012 | Optional automatic lyric alignment with manual review | Medium |
| MV-013 | Versioned reusable visualizer templates | High |
| MV-014 | Batch music video production | High |
| MV-015 | Editable promotional clips | Medium |
| MV-016 | Optional Intel Quick Sync acceleration, verified on target hardware; CPU fallback | High |

- Initial configurable profiles: Faithwood Country (warm colors, gentle motion, golden light), Ploos Commerce Geek Country, Nerdcore, Dark Nerdcore and Generic/Custom. Keep titles and logos inside safe areas during motion; avoid hardcoded brands.
- MVP: import one cover and one audio file (including Suno exports), select profile, preview and Generate Video. Produce full-length 1920x1080 H.264/AAC MP4 at 30 fps by default, preserving soundtrack timing and source files. No Canva dependency. Effects are optional; continuous motion must not stop after the introduction.
- First validation case: Faithwood Country – God Still Knows My Name, using locally supplied assets; do not commit production media.
- Acceptance: test audio-derived duration, continuous motion across the full track, A/V sync, aspect ratio, safe areas, optional effects, reproducible templates, offline rendering and CPU fallback. Validate QSV separately; batch and lyric alignment may follow the MVP. Manual publication review remains required. No implementation yet.

### M4.1 – AI Director Foundation (planned)

- Structured production brief, music/asset context, scene registry, storyboard and alternative creative concepts.
- Character and brand constraints, locked scenes, partial regeneration, editable shot order and effect proposals.
- Provider-neutral Director Core and context builder; validate structured plans against available assets, timing and user constraints before approval/rendering.
- Record model usage and API costs; preserve original files; no AI service required for basic editing.
- Acceptance: deterministic mock provider tests, invalid-plan rejection, user approval before rendering, and documentation. No implementation yet.

Next planning milestone: M4.2 – Scene Intelligence & Media Tagging.

### M4.2 – Scene Intelligence & Media Tagging (planned)

- Extract representative keyframes and detect shot boundaries; analyze objects, settings, actions, mood, lighting, color, camera movement and visual quality.
- Tag registered fictional characters, brands, campaigns and collections with confidence and editable metadata; support semantic media search and persistent analysis caching.
- Candidate technologies: FFmpeg, PySceneDetect, OpenCLIP/SigLIP, compatible local multimodal models via Ollama, optional approved external providers, SQLite/JSON and sqlite-vec. Validate performance on N150; sample keyframes rather than every frame.
- Acceptance: test scene extraction, metadata editing, cache invalidation, search and graceful provider failure; do not send media externally without opt-in. No implementation yet.

Next planning milestone: M4.3 – Storyboard & Shot Planning.

### M4.3 – Storyboard & Shot Planning (planned)

- Generate editable storyboards from production briefs, lyrics and music sections; describe shots, duration, characters, setting, action, mood, camera and continuity constraints.
- Match existing assets first; identify missing footage and propose provider-specific or generic image/video prompts (Gemini, Midjourney, NightCafe, Ideogram, GPT Image, Sora). Prompt export does not imply direct generation integration.
- Support narrative, performance, abstract, commercial, comedy, cinematic, documentary and hybrid modes; alternative concepts, thumbnails, drag-and-drop ordering, locked scenes and partial regeneration.
- Export JSON, Markdown and PDF; convert approved storyboards into validated edit plans. Require user review of missing assets and continuity estimates.
- Acceptance: test schema, asset matching, missing-asset handling, locked-scene preservation, exports and plan conversion. No implementation yet.

Next planning milestone: M4.4 – AI Provider Gateway & Model Management.

### M4.4 – AI Provider Gateway & Model Management (planned)

- Provider-neutral interfaces, model registry, task routing, approved fallback, structured JSON validation, prompt versioning, caching, usage/cost accounting, project budgets, rate limits and bounded retries.
- Prefer future integration with Bifrost (Ploos AI Gateway) to avoid duplicate provider integrations. Candidate adapters: Ollama, OpenAI, Gemini, Anthropic, Mistral, OpenRouter, OpenAI-compatible endpoints and mandatory mock provider. Verify API access and capabilities independently of consumer subscriptions.
- Route LLM, vision, embeddings and speech-to-text tasks by capability; support Offline, Economy, Balanced, Quality and Custom profiles.
- Secure credentials outside repository and project exports; require explicit approval before external media transfer; enforce budgets and provider allowlists. Basic editing/rendering must work offline without credentials.
- Acceptance: mock-provider tests, schema rejection, budget enforcement, bounded retry/fallback, secret redaction and offline operation. No implementation yet.

Next planning milestone: M4.5 – AI-Assisted Production Workflow & Review.

### M4.5 – AI-Assisted Production Workflow & Review (planned)

- Production wizard combining brief, brand/characters/templates, music and media analysis, creative alternatives, storyboard, missing assets, edit plans, preview, approval, master rendering, QC and platform variants.
- Manual, AI Assisted, Semi-Automatic, Automatic Draft and Batch Production modes; preserve locked scenes, compare alternatives, regenerate individual sequences, version production history and resume interrupted jobs.
- Estimate AI costs before execution; require approval for external media transfer and final publishing. Technical QC checks missing/corrupt assets, resolution, duration, audio clipping, unintended black frames and potential safe-area violations; human review of creative quality and commercial rights remains required.
- Acceptance: mock-provider end-to-end workflow tests, durable state and resume, approval gates, locked-scene preservation, budget enforcement, QC reports and no automatic publication. No implementation yet.

Next planning milestone: M5.1 – Brand Kits & Visual Identity.

### M5.1 – Brand Kits & Visual Identity (planned)

- Configurable multi-brand registry with logos/variants, palettes, licensed fonts, slogans, watermarks, intro/outro assets, animated logos, style rules, character references, CTAs, export defaults, platform placements and AI prompt guidelines.
- Support versioned portable brand kits, collections, parent/child brands and multiple brand credits per production. Resolve conflicting style rules explicitly and pin kit versions for reproducibility.
- Initial candidate kits: Ploos Commerce, CatTees, DogTees, DinoTees, FunShirt, FreshTeez, BackSwing, DiveSite, HackShop and Cacotopia. Configurable series associations include PawSec, Stunt Cats, K9 Investigations, Dogs of War, Depressed Doug, Animals Having Human Problems, Unexpected Animal Encounters, Dark Nerdcore, Geek Country, Nordic Depths and BBS Login Screens.
- Brand registry, kit manager, style engine, logo/font managers, director context builder, validator and portable exporter; use shared versioned schemas with Ploos Mockup Studio, Asset Studio and Character Studio where feasible. No hardcoded brand identities in rendering engine.
- Acceptance: test kit CRUD, version pinning, import/export, asset validation, multi-brand credits, safe-area placements, missing assets and style conflict handling. Verify font and asset rights separately. No implementation yet.

Next planning milestone: M5.2 – Intro, Outro & Branding Engine.

### M5.2 – Intro, Outro & Branding Engine (planned)

- Reusable intro/outro templates, animated logos, watermarks, URLs, CTAs, product overlays, lower thirds, character introductions, credits and audio branding; configurable duration, position, opacity and animation timing.
- Branding profiles: Invisible, Minimal, Standard, Cinematic, Commercial, Music Video, Character and Custom. Platform-specific defaults are editable; support multiple brand credits and per-production overrides.
- FFmpeg-based compositing with transparent PNG, SVG rasterization and alpha-capable video where supported; keyframe animations, template registry, preview and safe-area validation. Preserve original media and music synchronization; explicitly account for intro/outro duration and audio mixing.
- Acceptance: test template reuse, deterministic rendering, alpha compositing, disabled branding, multi-brand credits, missing assets, safe-area placement and timing across export profiles. Validate format compatibility and asset rights. No implementation yet.

Next planning milestone: M5.3 – Campaign Templates & Batch Production.

### M5.3 – Campaign Templates & Batch Production (planned)

- Versioned reusable campaign templates with visual editing, typed text/image/video/audio variables, CSV/JSON batch input, product metadata and mockups, multilingual variants, A/B variants, platform adaptations and generated publication metadata.
- Candidate templates: product showcase/reveal, collection showcase, character introduction/comedy, animated meme, music/lyric video, music teaser, cinematic trailer, educational short, brand introduction, seasonal campaign, behind the scenes, slideshow and seamless loop.
- Campaign manager, template registry/editor, variable engine, batch planner, variant generator, render scheduler, metadata generator, validator and archive. Preview and estimate resource/API costs before execution; reuse identical render outputs when safe, preserve per-platform metadata.
- Future integrations: Ploos Commerce product data, Mockup Studio mockups, Asset Studio graphics and Character Studio references. Pin template and asset versions, validate rights and require publication approval.
- Acceptance: test typed variable validation, deterministic batch expansion, missing assets, deduplication, isolated job failures, cancellation/resume, resource limits, reproducibility and manual publishing gates. No implementation yet.

Next planning milestone: M5.4 – Ploos Studio Ecosystem Integration.

### M5.4 – Ploos Studio Ecosystem Integration (planned)

- Optional integrations with Asset Studio (graphics), Character Studio (character references), Mockup Studio (mockups), Commerce (products/campaigns), Bifrost (AI), Identity (authentication), Portal (navigation) and Deploy (distribution).
- Shared versioned identifiers and schemas, brand kits, asset provenance and rights metadata, SHA-256 deduplication, cross-service discovery, pinned asset versions and portable project packages. Each application owns its data; standalone PVS operation remains supported.
- Prefer REST/OpenAPI, JSON Schema and simple authenticated webhooks; optional MCP and OIDC subject to compatibility. Keep SQLite and Docker Compose for local deployment; avoid mandatory shared infrastructure. Validate actual sibling repository APIs before implementation.
- Example workflow: retrieve character references, brand graphics, product data and mockups; request approved AI proposals; generate storyboard, synchronize music, render branded variants and register approved campaign assets.
- Acceptance: mock-service contract tests, version compatibility, scoped access, authenticated webhooks, idempotency, deduplication, pinned assets, portable exports, graceful offline/network failure and no unauthorized media transfer. No implementation yet.

Next planning milestone: M6.1 – OpenTimelineIO & External Editor Interchange.

### M6.1 – OpenTimelineIO & External Editor Interchange (planned)

- Export and import supported OTIO timelines with clip ordering, frame-accurate trims, timecodes, audio tracks, markers and supported transitions; export subtitles separately where needed. Support portable packages, relative paths, media relinking, proxies and finished-master reimport without overwriting originals.
- Kdenlive is the primary interoperability test target. Candidate later targets: DaVinci Resolve, Shotcut, Blender VSE, Premiere Pro and Final Cut Pro. Verify actual version-specific support; do not claim universal OTIO compatibility.
- Formats: OTIO, OTIOZ where supported, native PVS JSON, candidate MLT XML/FCPXML adapters, SRT/VTT/ASS, WAV/FLAC and rendered MP4/MOV. Consider a Python OpenTimelineIO worker behind the Go core.
- Timeline adapter, compatibility validator, media packager, asset relinker, effect baking and import validator. Report unsupported effects and metadata explicitly; allow approved prerendering, preserve native project fidelity, validate imported paths and archive contents.
- Acceptance: test export in a documented Kdenlive version, frame-accurate ordering/trims/duration, audio sync, portable package relocation, missing-media relinking, unsupported-effect reporting and non-destructive import. No implementation yet.

Next planning milestone: M6.2 – Mastering, Quality Assurance & Delivery Profiles.

### M6.2 – Mastering, Quality Assurance & Delivery Profiles (planned)

- High-quality masters, versioned delivery presets, scaling/cropping, color-space conversion, configurable bitrate and frame rate, loudness/true-peak measurement and normalization, thumbnails, checksums and QC reports. Derive delivery versions from masters without overwriting originals.
- Candidate profiles: 4K and Full HD landscape masters, 2160x3840 vertical master, YouTube 16:9, Shorts/Reels/TikTok 9:16, Pinterest 2:3 and 9:16, Instagram/Facebook 4:5, square and low-resolution preview. Treat dimensions as editable production defaults, not guaranteed platform requirements. Preserve central 2:3 Shorts safe area.
- Prioritize H.264/AAC; evaluate H.265, AV1, ProRes, DNxHR, FFV1, FLAC and PCM as needed. FFmpeg/FFprobe foundation; verify QSV/VAAPI capabilities on N150 with CPU fallback.
- QC: decode integrity, codec/dimensions/duration, black/frozen frames, clipping, silence, loudness, A/V sync indicators, safe-area and flash warnings, optional VMAF/SSIM against aligned references. Allow review of intentional effects; automated checks cannot guarantee creative quality or accessibility.
- Acceptance: test profile conformance, decode integrity, timing, loudness targets, reproducible settings, checksums, QC warnings, hardware fallback and preservation of masters. No implementation yet.

Next planning milestone: M6.3 – Promotional Cuts & Social Media Delivery.

### M6.3 – Promotional Cuts & Social Media Delivery (planned)

- Derive editable promotional cuts from master productions using music sections, visual highlights, hooks, smart reframing, subject tracking, captions, branding, seamless loops and A/B variants. Preserve locked scenes and audio synchronization; allow manual correction of highlight and crop proposals.
- Configurable duration presets: micro teaser 5–10s, music hook 10–15s, loop 5–15s, product teaser 10–20s, character short/music highlight 15–30s, standard short 30–60s, extended short 60–180s, trailer 30–90s and behind the scenes 30–120s. These are production defaults, not verified platform limits.
- YouTube and Pinterest are equal primary channels; Instagram, TikTok and Facebook supplementary; Ko-fi for fan/behind-the-scenes content. Generate editable titles, descriptions, hashtags, covers and delivery packages; require actual source material for behind-the-scenes claims and manual publication approval.
- Components: highlight detector, hook generator, smart reframing engine, promo cut planner, loop engine, variant generator, social metadata generator, cover generator and delivery packager. Reuse identical render outputs where safe; preserve provenance to master and profile versions.
- Acceptance: test frame-accurate cuts, audio sync, locked scenes, safe-area crops including central 2:3 Shorts area, manual overrides, loop boundaries, render deduplication, metadata exports and publication gates. No implementation yet.

Next planning milestone: M6.4 – Publishing Review & Production Archive.

### M6.4 – Publishing Review & Production Archive (planned)

- Per-platform publishing review, content calendar, approval gates, planned dates, confirmed publication URLs, campaign history, searchable archive and production cost records. Prioritize manual publishing and status registration; no automatic publication.
- Track draft, production, rendering, technical review, rights review, awaiting approval, approved, scheduled, published, rejected, withdrawn and archived states; keep publication state per delivery variant and require confirmation before marking published.
- Rights/provenance registry: asset ID, source, model/version, creation date, subscription at creation, commercial-rights review, evidence references, attribution and restrictions. Flag unresolved rights before commercial publication; metadata alone is not proof of rights.
- Portable versioned production packages containing manifest, project, storyboard, pinned brand kit, permitted assets, audio, subtitles, masters, exports, thumbnails, publishing metadata, license evidence, reports and SHA-256 checksums. Exclude credentials and secrets; validate paths, archive size and integrity; support backup, retention and non-destructive restore.
- Components: publishing manager, content calendar, approval engine, rights registry, provenance tracker, production archive, backup manager, integrity validator, production analytics and cost tracker.
- Acceptance: test per-platform status transitions, approval gates, unresolved-rights flags, archive integrity, missing/corrupt assets, secret exclusion, portable restoration on another machine and preservation of original projects. No implementation yet.

This completes the detailed functional roadmap through M6. Next implementation priority: M2.2 – Media Thumbnails & Preview. Validate dependencies, scope and acceptance criteria against the actual code before implementation; update milestone status only after tests and CI verification.
