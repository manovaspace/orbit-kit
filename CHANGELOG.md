# Changelog

## [0.1.4](https://github.com/manovaspace/orbit-kit/compare/v0.1.3...v0.1.4) (2026-12-09)


### Bug Fixes

* **messagebus:** scope NATS durable name by Config.Source and allow StreamMaxBytes override ([f1ff53d](https://github.com/manovaspace/orbit-kit/commit/f1ff53d368263b38796285a256cc250597d25c42))
* **messagebus:** scope NATS durable name by Config.Source and allow StreamMaxBytes override ([b4577bf](https://github.com/manovaspace/orbit-kit/commit/b4577bff48412adf826dc6c46568ea7e2ed84f90))

## [0.1.3](https://github.com/manovaspace/orbit-kit/compare/v0.1.2...v0.1.3) (2026-12-04)


### Bug Fixes

* **messagebus:** ensure JetStream stream before publish and under subscribe races ([#10](https://github.com/manovaspace/orbit-kit/issues/10)) ([db70552](https://github.com/manovaspace/orbit-kit/commit/db70552f1dec6cbad8ddf9651e453508545fa41b)), closes [#9](https://github.com/manovaspace/orbit-kit/issues/9)

## [0.1.2](https://github.com/manovaspace/orbit-kit/compare/v0.1.1...v0.1.2) (2026-11-29)


### Bug Fixes

* **redisbus:** use ScanIterator.Vals in test ([875bb6b](https://github.com/manovaspace/orbit-kit/commit/875bb6be7374c424ffbfc93afc5bb317df7a945f))

## [0.1.1](https://github.com/manovaspace/orbit-kit/compare/v0.1.0...v0.1.1) (2026-11-22)


### Bug Fixes

* move ports to the registry block ([#3](https://github.com/manovaspace/orbit-kit/issues/3)) ([f53b761](https://github.com/manovaspace/orbit-kit/commit/f53b761edb5d9efa01fe1371af942751c1b9490b))

## 0.1.0 (2026-11-21)


### Features

* merge orbit-rate-limiting, orbit-observability and orbit-message-bus into one module ([#1](https://github.com/manovaspace/orbit-kit/issues/1)) ([4f0c9a1](https://github.com/manovaspace/orbit-kit/commit/4f0c9a10da05711f57032daacb85809d77d53136))

## Changelog

Releases before orbit-kit v0.1.0 are in the archived repositories orbit-rate-limiting, orbit-observability and orbit-message-bus.
