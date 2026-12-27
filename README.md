# Ploos Video Studio (PVS)

**Your footage. Your music. Your vision.**

PVS is a local-first, AI-ready video production engine for music videos, commercials and social content. Ploos Commerce is the first intended production workflow. The goal is to remove repetitive assembly work without giving up editorial control.

## Status

Early foundation: a Go CLI, versioned JSON edit plans and a managed SQLite workspace. PVS probes local media, imports and deduplicates assets, saves projects, and renders ordered video cuts to H.264 MP4 with an optional supplied soundtrack. A local browser interface supports media imports, thumbnails, asset previews and saved-project inspection. It does **not** yet contain an AI editor, beat detection, visual timeline editing or timeline interchange. See [roadmap](docs/roadmap.md).

## Run on Linux

Install Go 1.26 or newer plus FFmpeg and FFprobe (with libx264). On Ubuntu, install FFmpeg via `sudo apt install ffmpeg`; use a supported Go distribution if your distro's Go is older.

```sh
go build -o bin/pvs ./cmd/pvs
./bin/pvs --help
./bin/pvs probe input.mp4
./bin/pvs validate examples/project.json
./bin/pvs render my-project.json output.mp4
```

`validate` checks the manifest structure and timeline settings, not source availability. `render` checks files and streams before encoding and verifies the frame count of the result. Relative media paths are resolved from the project file's directory. The output directory must already exist; existing output files are never overwritten.

## Project format (v1)

```json
{
  "version": 1,
  "name": "Welcome to our universe",
  "width": 1080,
  "height": 1920,
  "fps": 24,
  "clips": [
    {"path": "media/intro.mp4", "start_frame": 0, "frames": 96},
    {"path": "media/pawsec.mp4", "start_frame": 24, "frames": 144}
  ],
  "soundtrack": "media/song.wav"
}
```

- `start_frame` indexes the source after conversion to the project frame rate; `frames` is the number of output frames. At 24 fps, 96 frames are four seconds.
- Supported rates: 24, 25, 30, 50, 60 fps. Dimensions must be even and between 2 and 4096 pixels. Use 1920×1080 for landscape, 1080×1920 for portrait, 1080×1350 for 4:5 or 1080×1080 for square.
- Clips are joined with hard cuts. Frames are scaled to fit without cropping, with black padding where needed. Source audio is ignored; the optional soundtrack is trimmed or padded with silence to the video's duration. Omit the soundtrack for a silent export. PVS does not generate or retrieve music.
- Rendering is non-destructive, creates temporary segments beside the output, then publishes only a verified result. An out-of-range clip fails instead of silently extending it. Current implementation decodes from the beginning of each source; long source files may be slow.
- Local trusted media only. This CLI is not a multi-tenant or untrusted-media service. No cloud access or AI account is required.


## Managed workspaces

For recurring productions, keep source media and edit plans in a reusable workspace. SQLite holds metadata and the named projects; video/audio bytes stay in the local `assets/` directory.

```sh
./bin/pvs workspace ./workspace init
./bin/pvs workspace ./workspace import /path/to/intro.mp4
./bin/pvs workspace ./workspace import /path/to/pawsec.mp4
./bin/pvs workspace ./workspace import /path/to/song.wav
./bin/pvs workspace ./workspace assets
```

Each import returns JSON with a SHA-256 `id`, a workspace-relative `path` (such as `assets/<64-character digest>`), the original filename and FFprobe metadata. Use the returned paths in the v1 manifest's `clips[].path` and optional `soundtrack` fields. Managed paths have no extensions; FFmpeg probes the actual file format. Only time-based video/audio assets with a known positive duration are supported for now (not still images). Re-importing identical bytes returns the first asset record and does not duplicate the file.

```sh
./bin/pvs workspace ./workspace save welcome project.json
./bin/pvs workspace ./workspace projects
./bin/pvs workspace ./workspace show welcome
./bin/pvs workspace ./workspace render welcome output.mp4
```

- Project IDs are 1–80 ASCII letters/digits/underscores/hyphens, beginning with a letter or digit. Saving the same ID explicitly replaces its edit plan.
- Managed manifest paths are relative to the **workspace root**, not the JSON file location. Saving rejects paths outside the registered asset inventory, and checks video/audio stream types.
- The original sources remain unchanged. Imports are copied, hashed and staged before atomic publication. Rendering re-checks hashes and will refuse corrupt or missing managed files. An interrupted import can leave an unreferenced file which a future identical import can adopt.
- `show` emits a v1 manifest; redirect it to a JSON file inside the workspace to reuse with the original standalone CLI. The standalone `probe`, `validate` and `render` commands still work unchanged.
- Back up the entire workspace directory (including `pvs.sqlite` and `assets/`) while the application is idle. Treat it as local trusted data; never commit it to version control. Asset deletion, version history and multi-user access are intentionally deferred.


## Local browser interface

```sh
./bin/pvs serve ./workspace
# Open http://127.0.0.1:8787 in your browser.
# Optional alternate port: ./bin/pvs serve ./workspace 8790
```

Import a video or audio file (up to 2 GiB per browser upload), search and filter the media library, preview supported formats, and inspect saved clip sequences. The interface creates JPEG video thumbnails on demand in `thumbnails/v1/`; this cache is disposable. Media playback depends on browser codec support.

The web interface is intentionally **local-only**: it binds to 127.0.0.1, checks the expected Host and upload origin, and protects imports with a per-process CSRF token. It has no remote-access or multi-user authentication features. Run the native CLI for this initial web interface; the existing isolated Compose runner remains for command-line jobs only. Do not expose it through a reverse proxy.

Project creation, editing and rendering still use the CLI. To create a project visible in the web interface, import assets, use the returned managed paths in a manifest, then run `pvs workspace ./workspace save <id> project.json`.

## Container

```sh
mkdir -p workspace
# Put your project.json and referenced media into workspace/.
PVS_UID=$(id -u) PVS_GID=$(id -g) docker compose run --rm --build pvs render project.json output.mp4
```

For a managed workspace in the mounted directory: `docker compose run --rm --build pvs workspace . init`.

The Alpine-based image runs unprivileged with the project folder mounted. Compose disables container networking. The standalone image defaults to an unprivileged user; set the appropriate user when working with bind mounts.

## Development

```sh
go test ./...
go vet ./...
```

The workspace uses the pure-Go SQLite driver also used by Ploos Asset Studio. Integration tests use synthetic color clips and silent audio, and skip when FFmpeg/FFprobe are absent. CI installs FFmpeg and exercises the render path as well as the container build. No real brand assets or media files are committed.

## License

MIT (Ploos AS). FFmpeg and its codecs remain separately licensed; evaluate distribution requirements before distributing bundled binaries or container images.
