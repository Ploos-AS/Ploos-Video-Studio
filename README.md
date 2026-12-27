# Ploos Video Studio (PVS)

**Your footage. Your music. Your vision.**

PVS is a local-first, AI-ready video production engine for music videos, commercials and social content. Ploos Commerce is the first intended production workflow. The goal is to remove repetitive assembly work without giving up editorial control.

## Status

Early foundation: a Go CLI and versioned JSON edit plan. It probes existing local media, validates a project and renders ordered video cuts to H.264 MP4, optionally using a supplied soundtrack. It does **not** yet contain an AI editor, database, beat detection, web interface or timeline interchange. See [roadmap](docs/roadmap.md).

## Run on Linux

Install Go 1.23 or newer plus FFmpeg and FFprobe (with libx264). On Ubuntu, install FFmpeg via `sudo apt install ffmpeg`; use a supported Go distribution if your distro's Go is older.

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

## Container

```sh
mkdir -p workspace
# Put your project.json and referenced media into workspace/.
PVS_UID=$(id -u) PVS_GID=$(id -g) docker compose run --rm --build pvs render project.json output.mp4
```

The Alpine-based image runs unprivileged with the project folder mounted. Compose disables container networking. The standalone image defaults to an unprivileged user; set the appropriate user when working with bind mounts.

## Development

```sh
go test ./...
go vet ./...
```

Integration tests use synthetic color clips and silent audio, and skip when FFmpeg/FFprobe are absent. CI installs FFmpeg and exercises the render path as well as the container build. No real brand assets or media files are committed.

## License

MIT (Ploos AS). FFmpeg and its codecs remain separately licensed; evaluate distribution requirements before distributing bundled binaries or container images.
