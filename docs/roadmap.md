# Roadmap

## Product principles

- Local-first and provider-neutral. Source media belongs to the user.
- Non-destructive, versioned projects; AI proposes editable plans rather than silently rewriting media.
- Separate project orchestration (Go) from optional analysis workers (Python or external services).
- Use an existing editor for detailed timeline refinement instead of replicating its UI.
- No external provider required for basic editing; opt-in for cloud analysis.

## Milestones

1. **Rendering foundation**: schema, FFprobe inventory, precise ordered cuts, audio bed, portrait and landscape output, reproducible CI. Implemented.
2. **Project and asset management**: SQLite, named project create/update/read/list, content-addressed asset import, stream metadata and saved-project rendering are implemented. Local browser upload, filtered asset library, thumbnail caching, media previews and saved-project inspection are implemented. Next: visual project creation/editing, safe deletion, project history and portability workflows.
3. **Music-driven editing**: BPM/onset/beat analysis, reviewable beat grid, shot pacing, lyric/section markers and duration-aware planning. Keep the original supplied music intact by default. Add optional transitions, image scenes and source audio mixing.
4. **AI director**: structured scene metadata, character and brand tags, constraint-validated edit proposals, plan preview and approval. Provider adapters and MCP tools.
5. **Commercial workflows**: brand kits, intro/outro, safe-area overlays, reusable campaign templates, batch versions, Ploos Asset Studio/Character Studio/Mockup Studio integrations.
6. **Interchange and distribution**: OpenTimelineIO export validated with Kdenlive; repeatable output presets (16:9, 9:16, 2:3, 1:1, 4:5), short promotional cuts and manual publishing review.

## First production case

Ploos Commerce universe introduction: PIX, PawSec, and future brand footage from Cacotopia, HackShop and FreshTeez. Store source clips and user-supplied soundtrack locally; create multiple edit plans from the same asset collection. No production footage or credentials belong in the public repository.
