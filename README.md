# ray-tracer

A CPU ray tracer written from scratch in Go, built step by step following a
clean software development lifecycle: small tested increments, continuous
integration, and a documented roadmap.

This is the first in a series of computational-science projects meant to
broaden a software portfolio beyond web and CRUD applications, into applied
math, algorithms, and performance engineering.

## Status

Phase 0 - Foundation. The toolchain, project structure, image-output pipeline
and CI are in place. Running the program renders a simple RGB gradient to a PPM
image to validate the pipeline end to end. Real rendering begins in the next
phases (see the roadmap).

## Requirements

- Go 1.22 or newer

## Usage

Render the current demo image:

    go run ./cmd/raytracer -o output.ppm -width 256 -height 256

Flags:

- `-o`      output PPM file path (default `output.ppm`)
- `-width`  image width in pixels (default 256)
- `-height` image height in pixels (default 256)

The output is a PPM (P3) file. On Windows, open it with a viewer that supports
PPM, or convert it to PNG (for example with ImageMagick:
`magick output.ppm output.png`).

## Development

Common tasks, run from the repository root (PowerShell-friendly):

    go run ./cmd/raytracer     # run
    go test ./...              # run tests
    go vet ./...               # static checks
    gofmt -l .                 # list files needing formatting

If `make` is available, the same tasks are wrapped in the Makefile
(`make test`, `make build`, `make run`, `make all`).

## Project structure

    cmd/raytracer/      program entry point
    internal/ppm/       RGB image buffer and PPM (P3) encoder
    docs/ROADMAP.md     phase-by-phase development plan
    .github/workflows/  continuous integration

## Roadmap

See `docs/ROADMAP.md` for the full phase plan.

## License

MIT - see `LICENSE`.
