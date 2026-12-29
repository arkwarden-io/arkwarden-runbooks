# Changelog

## [0.1.5](https://github.com/arkwarden-io/arkwarden-runbooks/compare/v0.1.4...v0.1.5) (2026-12-29)


### Bug Fixes

* **input:** accept the fields newer ArkWarden Import files carry ([#49](https://github.com/arkwarden-io/arkwarden-runbooks/issues/49)) ([7911c7c](https://github.com/arkwarden-io/arkwarden-runbooks/commit/7911c7c450988277701b8218cb27304ca3226b312481a7b7899c782b83fadbfc))
* **release:** sign nothing until the tests pass on the tagged commit ([#50](https://github.com/arkwarden-io/arkwarden-runbooks/issues/50)) ([1e25fd4](https://github.com/arkwarden-io/arkwarden-runbooks/commit/1e25fd46fcc56648cfa03e6bb8bc2f39aeebd2b7539d852485c0ab11c4a24da8))
* **runbook:** promote the database before moving traffic, and correct restore and reboot advice ([#42](https://github.com/arkwarden-io/arkwarden-runbooks/issues/42)) ([2589900](https://github.com/arkwarden-io/arkwarden-runbooks/commit/2589900725437c01ffc7f1991d6fb2e19c17c605639ceb24f5399b6948b70159))
* **runbooks:** correct waits, restores and rollbacks that would mislead an operator ([#41](https://github.com/arkwarden-io/arkwarden-runbooks/issues/41)) ([31f719b](https://github.com/arkwarden-io/arkwarden-runbooks/commit/31f719bce1bc75434b9b29e5730495e8c69d9147ed4931e5872084a3f421e8ea))
* **runbook:** show snapshots in restores, and say when a restart, rollback or DNS check would mislead ([#43](https://github.com/arkwarden-io/arkwarden-runbooks/issues/43)) ([d6f6f00](https://github.com/arkwarden-io/arkwarden-runbooks/commit/d6f6f00b487f2d03805fcdfcc37efc22b7b765d1910505f905f937d98a4bbbe5))


### Build

* **deps:** update go.yaml.in/yaml to 3.0.6 ([#47](https://github.com/arkwarden-io/arkwarden-runbooks/issues/47)) ([d616417](https://github.com/arkwarden-io/arkwarden-runbooks/commit/d616417079301370f3d4254bb276e64ccc046b281aa462afbdb7545a7272c532))


### Documentation

* link the README to the Runbooks guide and product page ([#48](https://github.com/arkwarden-io/arkwarden-runbooks/issues/48)) ([d996a36](https://github.com/arkwarden-io/arkwarden-runbooks/commit/d996a36153724a2477c4f0d524ad4097b127961908b8a4c5110e2e564cc2b150))
* show the black and white logo in the README and make the Marketplace badge black ([#51](https://github.com/arkwarden-io/arkwarden-runbooks/issues/51)) ([1dcd6f7](https://github.com/arkwarden-io/arkwarden-runbooks/commit/1dcd6f760b1e7342c8ad190b93b4a0a04892932e1db8c4d5e0519b4bd1b0f014))

## [0.1.4](https://github.com/arkwarden-io/arkwarden-runbooks/compare/v0.1.3...v0.1.4) (2026-12-25)


### Features

* add handbook pages, team facts and six more runbooks, and fix Azure blob restore ([#39](https://github.com/arkwarden-io/arkwarden-runbooks/issues/39)) ([968734a](https://github.com/arkwarden-io/arkwarden-runbooks/commit/968734a5b656a01ddec3a6a3fb97db6ecde716db04d7248ded83e317bec05dee))
* **estate:** carry resource names, team facts and other teams' resources ([#38](https://github.com/arkwarden-io/arkwarden-runbooks/issues/38)) ([8452a41](https://github.com/arkwarden-io/arkwarden-runbooks/commit/8452a41e1a0486a57bd429394649b25afa31b2ab93ec6ce2ca7641f88e2e02c1))


### Bug Fixes

* **action:** refuse events that can carry a fork's code, and say what a passing verify did not check ([#30](https://github.com/arkwarden-io/arkwarden-runbooks/issues/30)) ([9fe8e54](https://github.com/arkwarden-io/arkwarden-runbooks/commit/9fe8e54596f3f531575bad067a16e6e8a541f51439ae73de7252debebe5a3db2))
* **prose:** refuse a managed token that was minted for another product ([#31](https://github.com/arkwarden-io/arkwarden-runbooks/issues/31)) ([87066b2](https://github.com/arkwarden-io/arkwarden-runbooks/commit/87066b2853a9ce7c288133b7a9ab14c1a9ffa02a9e2facf164ec83f6a0d18cb3))


### Documentation

* say which plan ArkWarden Cloud needs and what works without one ([#36](https://github.com/arkwarden-io/arkwarden-runbooks/issues/36)) ([643c00a](https://github.com/arkwarden-io/arkwarden-runbooks/commit/643c00ac65193c39eef9da162e6e5ac50092705b232843dc3907f3a2ab1be2eb))
* **security:** add safe harbour for good-faith research ([#37](https://github.com/arkwarden-io/arkwarden-runbooks/issues/37)) ([f6da765](https://github.com/arkwarden-io/arkwarden-runbooks/commit/f6da76585d5c25a7ec661215b4ce8db0133a8177e44acd5ce9337dbe07f27c35))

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
