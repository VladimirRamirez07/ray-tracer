# Roadmap

The ray tracer is built in small, verifiable phases. Each phase ends with
passing tests and a commit; feature phases are developed on their own branch
and merged through a pull request.

- [x] Phase 0 - Foundation: toolchain, project layout, PPM image output, CI,
      and a gradient demo image to validate the pipeline end to end.
- [x] Phase 1 - Math core: `Vec3` and `Ray` types with unit tests.
- [ ] Phase 2 - First render: a simple camera and a gradient sky written to an image.
- [ ] Phase 3 - Geometry: spheres, ray-object intersection, and surface normals.
- [ ] Phase 4 - Antialiasing and a diffuse (Lambertian) material.
- [ ] Phase 5 - Materials: metal (reflection) and dielectrics/glass (refraction).
- [ ] Phase 6 - Positionable camera with defocus blur (depth of field).
- [ ] Phase 7 - Performance: parallel rendering with goroutines, plus benchmarks.
- [ ] Phase 8 - Polish: CLI flags, configurable scenes, documentation, and
      example images in the README.
