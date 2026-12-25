# ray-tracer

[![CI](https://github.com/VladimirRamirez07/ray-tracer/actions/workflows/ci.yml/badge.svg)](https://github.com/VladimirRamirez07/ray-tracer/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-blue.svg)

A CPU ray tracer written from scratch in Go. It simulates how light travels and
bounces through a scene to produce physically based images: matte, metallic and
glass surfaces, soft shadows, reflections, refraction and depth-of-field blur,
all computed one ray at a time.

The project was built incrementally following a clean software development
lifecycle: every feature landed as its own tested pull request with continuous
integration, and the work is documented phase by phase. It is the first in a
series of computational-science projects meant to broaden a portfolio beyond web
and CRUD applications into applied math, algorithms and performance engineering.

![Ray traced scene](docs/images/hero.png)

## Gallery

The renderer grew in stages. These images show the progression from raw geometry
to full materials:

| Geometry (normals) | Diffuse + antialiasing | Metal and glass |
| --- | --- | --- |
| ![Normals](docs/images/normals.png) | ![Diffuse](docs/images/diffuse.png) | ![Materials](docs/images/materials.png) |

## Features

- Physically based path tracing with recursive light bounces.
- Three materials: Lambertian (matte), Metal (reflective, with fuzz) and
  Dielectric (glass, with refraction and total internal reflection).
- Antialiasing through multi-sample jittering, plus gamma correction.
- Positionable camera: look-from / look-at, configurable field of view and
  depth-of-field (lens) blur.
- Parallel rendering across all CPU cores, with deterministic output.
- PNG or PPM output, and an option to open the result automatically.
- Unit tests for every package, benchmarks, and CI on each push.

## How it works

For each pixel the camera casts several rays into the scene. Each ray is tested
against the world's spheres; at the nearest hit, the surface material decides how
the ray scatters (bounce, reflect or refract) and the tracer follows it
recursively, attenuating the color at each bounce until it escapes to the sky or
runs out of bounces. The samples for a pixel are averaged, gamma corrected and
written to the image.

## Requirements

- Go 1.22 or newer

## Usage

Render the default scene and open it when finished:

    go run ./cmd/raytracer -open

Flags:

| Flag | Default | Description |
| --- | --- | --- |
| `-o` | `output.png` | output image file (`.png` or `.ppm`) |
| `-width` | `256` | image width in pixels |
| `-height` | `144` | image height in pixels |
| `-samples` | `100` | samples per pixel (antialiasing) |
| `-depth` | `50` | maximum ray bounce depth |
| `-fov` | `20` | vertical field of view in degrees |
| `-aperture` | `0.1` | lens aperture; larger means more blur |
| `-open` | `false` | open the rendered image when done |

Example, a wider aperture for stronger depth-of-field blur:

    go run ./cmd/raytracer -o output.png -aperture 0.5 -open

## Performance

Rendering is split across CPU cores: each image row runs on a worker goroutine
with its own random source seeded from the row index, so the output is identical
no matter how many workers run (verified by a test). The speedup scales with the
number of cores; on a 20-thread machine the parallel render is roughly ten times
faster than the single-threaded path.

Measure it with the built-in benchmarks:

    go test -bench=Render ./internal/render

`BenchmarkRenderSerial` uses one worker and `BenchmarkRenderParallel` uses one
per core, so the ratio between them is the parallel speedup.

## Project structure

    cmd/raytracer/      program entry point and scene definition
    internal/vec/       3D vector math and random samplers
    internal/ray/       the Ray type
    internal/hit/       Hittable world, hit records, Material interface, Sphere
    internal/material/  Lambertian, Metal and Dielectric materials
    internal/camera/    positionable camera with field of view and depth of field
    internal/render/    ray tracing, antialiasing, gamma, parallel render loop
    internal/ppm/       image buffer and PNG / PPM encoders
    docs/ROADMAP.md     phase-by-phase development plan

## Testing and CI

    go test ./...          # run all tests
    go test -race ./...    # run tests with the race detector
    go vet ./...           # static analysis

Every push and pull request runs formatting checks, `go vet`, the race-enabled
test suite and a build through GitHub Actions.

## Roadmap

See `docs/ROADMAP.md` for the full phase-by-phase plan and possible extensions.

## License

MIT. See `LICENSE`.
