# ray-tracer

A CPU ray tracer written from scratch in Go, built step by step following a
clean software development lifecycle: small tested increments, continuous
integration, and a documented roadmap.

This is the first in a series of computational-science projects meant to
broaden a software portfolio beyond web and CRUD applications, into applied
math, algorithms, and performance engineering.

## Status

The renderer traces a scene of matte, metal and glass spheres through a
positionable camera with depth-of-field blur, using multi-sample antialiasing,
gamma correction and recursive material shading. Rendering runs in parallel
across all CPU cores. Final polish and example gallery are in progress (see the
roadmap).

## Requirements

- Go 1.22 or newer

## Usage

Render the default scene and open it when done:

    go run ./cmd/raytracer -open

Flags:

- `-o`        output image file, `.png` or `.ppm` (default `output.png`)
- `-width`    image width in pixels (default 256)
- `-height`   image height in pixels (default 144)
- `-samples`  samples per pixel / antialiasing (default 100)
- `-depth`    maximum ray bounce depth (default 50)
- `-fov`      vertical field of view in degrees (default 20)
- `-aperture` lens aperture; larger means more depth-of-field blur (default 0.1)
- `-open`     open the rendered image in the default viewer when done

By default the output is a PNG, which opens natively in any image viewer or
browser; pass an `.ppm` path to get a plain-text PPM instead. The `-open` flag
opens the finished image automatically.

## Development

Common tasks, run from the repository root (PowerShell-friendly):

    go run ./cmd/raytracer     # run
    go test ./...              # run tests
    go vet ./...               # static checks
    gofmt -l .                 # list files needing formatting

If `make` is available, the same tasks are wrapped in the Makefile
(`make test`, `make build`, `make run`, `make all`).

## Performance

Rendering is parallelized across CPU cores: each image row is rendered by a
worker goroutine with its own random source seeded from the row index, so the
image is identical no matter how many workers run (verified by a test). The
speedup scales with the number of cores on the machine.

Measure it with the built-in benchmarks:

    go test -bench=Render ./internal/render

`BenchmarkRenderSerial` uses a single worker and `BenchmarkRenderParallel` uses
one per core, so the ratio between them is the parallel speedup.

## Project structure

    cmd/raytracer/      program entry point and scene definition
    internal/vec/       3D vector math and random samplers
    internal/ray/       the Ray type
    internal/hit/       Hittable world, hit records, Material interface, Sphere
    internal/material/  Lambertian, Metal and Dielectric materials
    internal/camera/    positionable camera with field of view and depth of field
    internal/render/    ray tracing, antialiasing, gamma, parallel render loop
    docs/ROADMAP.md     phase-by-phase development plan
    .github/workflows/  continuous integration

## Roadmap

See `docs/ROADMAP.md` for the full phase plan.

## License

MIT - see `LICENSE`.
