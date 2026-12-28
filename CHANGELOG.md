# Changelog

## [0.2.0](https://github.com/likesavabutworse/vttestserver-operator/compare/v0.1.2...v0.2.0) (2026-12-28)


### ⚠ BREAKING CHANGES

* remove the --leader-election-release-on-shutdown flag
* **datactl:** remove the unused --fingerprint-file flag

### Bug Fixes

* **controller:** rediuce the unreachable vtctld timeout to 20 seconds ([04e5dee](https://github.com/likesavabutworse/vttestserver-operator/commit/04e5dee964b75cc9951ae4e698b047327405978c))
* **controller:** remove the old my.cnf settings when spec.mysqlConfig is removed ([74b48c2](https://github.com/likesavabutworse/vttestserver-operator/commit/74b48c2290ab1339c6d4c00ac8bcfabc62664c57))
* **snapshot:** claim the snapshot name in S3 before uploading ([d3e3816](https://github.com/likesavabutworse/vttestserver-operator/commit/d3e38165265f7a16e6fc1e116c9a32f021c3fdf8))
* **snapshot:** don't block namespace deletion when a delete Job cant start ([3619e54](https://github.com/likesavabutworse/vttestserver-operator/commit/3619e5461a8c32637a9c705e4ae9021c63597942))
* **snapshot:** extract archives through os.Root so symlink chains cannot escape the data dir ([6c33809](https://github.com/likesavabutworse/vttestserver-operator/commit/6c33809c79ad6c00739bfe5e0bc74fe268079917))
* **snapshot:** keep the server stopped until the upload pod is gone when a snapshot is deleted ([0e66f4b](https://github.com/likesavabutworse/vttestserver-operator/commit/0e66f4b358a27d0c8a0e2e703af8b1590b4acb18))
* **snapshot:** record the server image in the snapshot manifest ([c0a04af](https://github.com/likesavabutworse/vttestserver-operator/commit/c0a04af89f3d5612f51ea4b70ca9bdd54b15b966))
* **snapshot:** verify the zstd checksum when extracting an archive ([031d56c](https://github.com/likesavabutworse/vttestserver-operator/commit/031d56c3cc949e0b0fb1b69378ebcda8f6307887))
* **vitess:** use the Vitess tokenizer tosplit init SQL ([edf84fb](https://github.com/likesavabutworse/vttestserver-operator/commit/edf84fb59bad6a07cd8ac5dadc3d348937421b52))


### Performance Improvements

* **snapshot:** delete a snapshot's S3 objects in one DeleteObjects call ([ba4e0f0](https://github.com/likesavabutworse/vttestserver-operator/commit/ba4e0f0a835c9412b5f6a41ac93c5edc35ae782b))


### Build System

* **deps:** bump GitHub Actions versions ([81abf43](https://github.com/likesavabutworse/vttestserver-operator/commit/81abf43e5db22f0d94027a90716ec94a88e86fab))
* **deps:** bump github.com/cilium/ebpf from 0.21.0 to 0.22.0 ([094e065](https://github.com/likesavabutworse/vttestserver-operator/commit/094e065009f39696f8ea213840e892f44dec58c6))
* **deps:** bump github.com/cilium/ebpf from 0.21.0 to 0.22.0 ([798cd2d](https://github.com/likesavabutworse/vttestserver-operator/commit/798cd2d7c3b147d1bee3604a588baf499ca881e5))
* **deps:** bump go.opentelemetry.io/otel/sdk from 1.45.0 to 1.47.0 ([#6](https://github.com/likesavabutworse/vttestserver-operator/issues/6)) ([277dcf2](https://github.com/likesavabutworse/vttestserver-operator/commit/277dcf227939a97b3620452d4aa9fbe56aa0a424))
* **deps:** bump google.golang.org/grpc from 1.83.1 to 1.83.2 ([40670f3](https://github.com/likesavabutworse/vttestserver-operator/commit/40670f3e4acc33b8cef62688d4c1738b3ad884d9))
* **deps:** bump google.golang.org/grpc from 1.83.1 to 1.83.2 ([69fef50](https://github.com/likesavabutworse/vttestserver-operator/commit/69fef5035223dcc96c77babc0be0362e2903fe4a))
* **deps:** bump the aws-sdk group across 1 directory with 5 updates ([#11](https://github.com/likesavabutworse/vttestserver-operator/issues/11)) ([01459a5](https://github.com/likesavabutworse/vttestserver-operator/commit/01459a525648b5f0d66892600d8fc80552d7c539))


### Code Refactoring

* **datactl:** remove the unused --fingerprint-file flag ([cea359a](https://github.com/likesavabutworse/vttestserver-operator/commit/cea359ae3e1aed32b95cea6fd6c5194db0023531))
* remove the --leader-election-release-on-shutdown flag ([7ff8f0c](https://github.com/likesavabutworse/vttestserver-operator/commit/7ff8f0cb5b38c0529343255fe31478fdcf035657))
