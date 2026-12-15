# Changelog

## [0.1.3](https://github.com/arkwarden-io/arkwarden-runbooks/compare/v0.1.2...v0.1.3) (2026-12-15)


### Bug Fixes

* **action:** unpack the Windows release archive when the runner has no unzip ([#25](https://github.com/arkwarden-io/arkwarden-runbooks/issues/25)) ([34526ce](https://github.com/arkwarden-io/arkwarden-runbooks/commit/34526cec9fe832abe61372bbf9f11461cbc3a315860ad7f2f7f8d76c45815cb2))

## [0.1.2](https://github.com/arkwarden-io/arkwarden-runbooks/compare/v0.1.1...v0.1.2) (2026-12-15)


### Features

* **action:** colour the Marketplace branding orange to match the ArkWarden mark ([#15](https://github.com/arkwarden-io/arkwarden-runbooks/issues/15)) ([6e9c64c](https://github.com/arkwarden-io/arkwarden-runbooks/commit/6e9c64c4a4c8a57450c6d4e17e928aa6ae3302cc8c985e107f95d93f2660f9c6))
* **estate:** record which resources need an instance key, as Resource.Instance ([#18](https://github.com/arkwarden-io/arkwarden-runbooks/issues/18)) ([ee5cad3](https://github.com/arkwarden-io/arkwarden-runbooks/commit/ee5cad365da19a05c9efa6a83cac593699403cff54bec7ba9ba7f5200312aaab))


### Bug Fixes

* **action:** name the Action ArkWarden Runbooks and shorten its description to fit the GitHub Marketplace ([#23](https://github.com/arkwarden-io/arkwarden-runbooks/issues/23)) ([4b271ce](https://github.com/arkwarden-io/arkwarden-runbooks/commit/4b271ce7bea1a16dff9357dab97c23e325738954415527ed545df77575c1c8ce))
* **action:** support a separate Terraform checkout, run the Action in CI and qualify the determinism claim for prose ([#17](https://github.com/arkwarden-io/arkwarden-runbooks/issues/17)) ([9a50d9f](https://github.com/arkwarden-io/arkwarden-runbooks/commit/9a50d9fc2b74a45518e6ec8490bc21557eea5185946e1d31299e7b00648850bd))
* **runbook:** keep every root's resources, read .tf.json and .tofu, chunk model prose and close verify's gaps ([#19](https://github.com/arkwarden-io/arkwarden-runbooks/issues/19)) ([fdc9093](https://github.com/arkwarden-io/arkwarden-runbooks/commit/fdc90937e0e8453cab417e7de8a78b3d7a36a1a0b8a36497009ddd18e6a8825f))
* ship third-party notices, scope the security policy, and make two runbook recipes safer ([#14](https://github.com/arkwarden-io/arkwarden-runbooks/issues/14)) ([96d1447](https://github.com/arkwarden-io/arkwarden-runbooks/commit/96d14478fedb490e240e041d6368264c5eaaddd770a42e60467deb5279bb5bb7))


### Documentation

* add a trade marks section to the README ([#16](https://github.com/arkwarden-io/arkwarden-runbooks/issues/16)) ([5da2859](https://github.com/arkwarden-io/arkwarden-runbooks/commit/5da28590ae22ef6759c7884441b2f47a000a0924f17a749f5145017516c5caf1))
* add CONTRIBUTING.md and state the current security support ([#13](https://github.com/arkwarden-io/arkwarden-runbooks/issues/13)) ([a177b5c](https://github.com/arkwarden-io/arkwarden-runbooks/commit/a177b5c7216896b2bc4d199edfc61b9945d7da197cd2057590b15004c3da5163))
* **example:** list the replication role's inline policy in the aws-with-import inventory ([#20](https://github.com/arkwarden-io/arkwarden-runbooks/issues/20)) ([8114beb](https://github.com/arkwarden-io/arkwarden-runbooks/commit/8114beb3a7735efae7d777417273243f07966356e4fd416401d997987b2aa892))
* **security:** add the emergency-release flow and the severity-keyed fix targets ([#22](https://github.com/arkwarden-io/arkwarden-runbooks/issues/22)) ([bbe1e94](https://github.com/arkwarden-io/arkwarden-runbooks/commit/bbe1e944e1c41bb2ae45b3b71f70932b954678ae27bd89c334a32f45be62aee4))

## [0.1.1](https://github.com/arkwarden-io/arkwarden-runbooks/compare/v0.1.0...v0.1.1) (2026-12-06)


### Bug Fixes

* **cli:** read a relative --out inside --repo, wherever the command runs from ([#11](https://github.com/arkwarden-io/arkwarden-runbooks/issues/11)) ([2d3f1c6](https://github.com/arkwarden-io/arkwarden-runbooks/commit/2d3f1c6a8974a4e35fe194cea00a538cf98de0711defb780799c9d6feeac184a))

## 0.1.0 (2026-12-06)


### Features

* **brand:** write the product name as ArkWarden in all text ([#7](https://github.com/arkwarden-io/arkwarden-runbooks/issues/7)) ([12413a6](https://github.com/arkwarden-io/arkwarden-runbooks/commit/12413a662a099da4b1afaa70648e4fc5990731005a8d76d3a38262ab0a0ff290))
* generate architecture overviews, catalogues, runbooks and control mappings from Terraform ([#1](https://github.com/arkwarden-io/arkwarden-runbooks/issues/1)) ([4606e5a](https://github.com/arkwarden-io/arkwarden-runbooks/commit/4606e5ac3ad429bfbf1a140147cf1219c2006a67d730203b784b607dec2dcab7))
* **llm:** speak the Arkwarden proxy's Messages API for managed prose ([#2](https://github.com/arkwarden-io/arkwarden-runbooks/issues/2)) ([5f02ab7](https://github.com/arkwarden-io/arkwarden-runbooks/commit/5f02ab70a3eb0ff8372336749fa5cb6e57715cde3ab59e2d97f1852918b19e98))


### Bug Fixes

* **runbook:** correct Cloud KMS, Cloud SQL and scaling steps and align the docs with the code ([#6](https://github.com/arkwarden-io/arkwarden-runbooks/issues/6)) ([246fef8](https://github.com/arkwarden-io/arkwarden-runbooks/commit/246fef8fceb49c7b85823be903448ab193a197be7ffb1b2738241c69b51f4352))


### Documentation

* describe the tool on its own and with Arkwarden on the Team plan or above ([#4](https://github.com/arkwarden-io/arkwarden-runbooks/issues/4)) ([a7471ae](https://github.com/arkwarden-io/arkwarden-runbooks/commit/a7471aed2b467dbff18c61ec023e2c3047afafb37a5454447a5c21e8ceef0978))


### Chores

* release the first version as 0.1.0 ([#10](https://github.com/arkwarden-io/arkwarden-runbooks/issues/10)) ([a4991d1](https://github.com/arkwarden-io/arkwarden-runbooks/commit/a4991d15a89ffbe0f6f5486615f53c2795bfcc7ce80e63d9c77ea707162a7f36))
