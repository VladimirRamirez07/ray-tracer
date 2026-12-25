# Roadmap

The ray tracer is built in small, verifiable phases. Each phase ends with
passing tests and a commit; feature phases are developed on their own branch
and merged through a pull request.

- [x] Phase 0 - Foundation: toolchain, project layout, PPM image output, CI,
      and a gradient demo image to validate the pipeline end to end.
- [x] Phase 1 - Math core: `Vec3` and `Ray` types with unit tests.
- [x] Phase 2 - First render: a simple camera and a gradient sky written to an image.
- [x] Phase 3 - Geometry: spheres, ray-object intersection, and surface normals.
- [x] Phase 4 - Antialiasing and a diffuse (Lambertian) material.
- [x] Phase 5 - Materials: metal (reflection) and dielectrics/glass (refraction).
- [x] Phase 6 - Positionable camera with defocus blur (depth of field).
- [x] Phase 7 - Performance: parallel rendering with goroutines, plus benchmarks.
- [x] Phase 8 - Polish: CLI flags, PNG output, documentation and a README
      gallery of example renders.


## Possible extensions

Ideas for a future iteration, kept out of scope for this version:

- A showcase scene with many randomly placed spheres.
- A bounding volume hierarchy (BVH) to accelerate scenes with many objects.
- Triangle meshes and textures.
- Loading scenes from a configuration file.
