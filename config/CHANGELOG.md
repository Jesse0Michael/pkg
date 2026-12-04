# Changelog

All notable changes to `github.com/jesse0michael/pkg/config` will be documented in this file by Release Please.

## [0.13.1](https://github.com/Jesse0Michael/pkg/compare/config/v0.13.0...config/v0.13.1) (2026-12-04)


### Bug Fixes

* **config:** only set CLI flags on fields with an arg tag ([7421ae7](https://github.com/Jesse0Michael/pkg/commit/7421ae7b1a964d850cf6dff48a8f4884dccdccd1)), closes [#47](https://github.com/Jesse0Michael/pkg/issues/47)

## [0.13.0](https://github.com/Jesse0Michael/pkg/compare/config/v0.12.0...config/v0.13.0) (2026-12-03)


### Features

* **config:** add AppConfig.ShutdownTimeout and HealthConfig ([c3a0b28](https://github.com/Jesse0Michael/pkg/commit/c3a0b2877e4888575fddca864336a0f2a0174ce5))

## [0.12.0](https://github.com/Jesse0Michael/pkg/compare/config/v0.11.0...config/v0.12.0) (2026-11-15)


### Features

* config storage ([51fa294](https://github.com/Jesse0Michael/pkg/commit/51fa29460247a9ff35295cd7141a0f3dd677aebe))
* support POSTGRES_URL ([d92aa0d](https://github.com/Jesse0Michael/pkg/commit/d92aa0d309536f49090e3d443f02e7276d1c9821))


### Bug Fixes

* proposed package fixes ([0db629a](https://github.com/Jesse0Michael/pkg/commit/0db629acb709aa96e358c073fcc60d374fe260ab))

## [0.11.0](https://github.com/Jesse0Michael/pkg/compare/config/v0.10.0...config/v0.11.0) (2026-05-10)


### Features

* config initializer ([199bb47](https://github.com/Jesse0Michael/pkg/commit/199bb47553994bca735468154381bf3afeb42034))

## [0.10.0](https://github.com/Jesse0Michael/pkg/compare/config/v0.9.0...config/v0.10.0) (2026-05-10)


### Features

* support cli args in config ([46606a3](https://github.com/Jesse0Michael/pkg/commit/46606a33fe6442d2a5e066e186cbac7adc6b3f37))

## [0.9.0](https://github.com/Jesse0Michael/pkg/compare/config/v0.8.0...config/v0.9.0) (2026-05-09)


### Features

* process config  by attributes, use boot options ([420ba96](https://github.com/Jesse0Michael/pkg/commit/420ba965c2357bad66f8063749f3f04a2c5691a3))

## [0.8.0](https://github.com/Jesse0Michael/pkg/compare/config/v0.7.0...config/v0.8.0) (2026-05-09)


### Features

* add file config processing ([dd76993](https://github.com/Jesse0Michael/pkg/commit/dd76993c9a2d3027352ee1f980c677ecd83db1b3))

## [0.7.0](https://github.com/Jesse0Michael/pkg/compare/config/v0.6.0...config/v0.7.0) (2026-04-25)


### Features

* add data package ([0d25b8a](https://github.com/Jesse0Michael/pkg/commit/0d25b8af0ecc3403ad3d50f132ba1360b2acce0c))


### Bug Fixes

* go version 1.26.2 ([0416552](https://github.com/Jesse0Michael/pkg/commit/0416552a892ba310ac2ff1b3809f40aabd4caa3b))
* trace provider validation ([b47c362](https://github.com/Jesse0Michael/pkg/commit/b47c362ee6bb9fa248718566fea32c5a791bce9c))

## [0.6.0](https://github.com/Jesse0Michael/pkg/compare/config/v0.5.0...config/v0.6.0) (2026-02-23)


### Features

* add OtelLogProvider ([ade8995](https://github.com/Jesse0Michael/pkg/commit/ade8995fff10b2010e8f29b3169e3f12086042a3))
* support default slog handler ([e0afcac](https://github.com/Jesse0Michael/pkg/commit/e0afcac14ac7a8df609a8519a9dcb5db9c36fe83))

## [0.5.0](https://github.com/Jesse0Michael/pkg/compare/config/v0.4.0...config/v0.5.0) (2026-02-18)


### Features

* rate limiter interceptor ([594def4](https://github.com/Jesse0Michael/pkg/commit/594def4a92083b95e363cc880cfc5bfb195e4855))

## [0.4.0](https://github.com/Jesse0Michael/pkg/compare/config/v0.3.0...config/v0.4.0) (2026-02-16)


### Features

* add config package ([a74cfa4](https://github.com/Jesse0Michael/pkg/commit/a74cfa4fe5c0c9fb120af0983bf60bd48ed35900))
* add config.New to create and process a new config ([209c23d](https://github.com/Jesse0Michael/pkg/commit/209c23d110a994c82247e7bb63ffa05f398ebe4a))
* add firestore config ([cd0a438](https://github.com/Jesse0Michael/pkg/commit/cd0a438f042cb54c05c284b8399aaa1d767d02a9))
* break up configs, add client constructors ([f094d57](https://github.com/Jesse0Michael/pkg/commit/f094d5708fd4d75a5cebce94c8f81b529a2409bb))
* force config release version ([694d70b](https://github.com/Jesse0Michael/pkg/commit/694d70b8195a1120200aee22831249655ed6ff3e))
* force config version ([e078200](https://github.com/Jesse0Michael/pkg/commit/e078200b7738caafd1520835666396ec3263c7dc))
* sync changelogs ([5252169](https://github.com/Jesse0Michael/pkg/commit/52521696340ea3310e6dd49726fbb5207d8d5cc1))


### Bug Fixes

* config update ([b88b2c5](https://github.com/Jesse0Michael/pkg/commit/b88b2c5ac3bee2dac9c9851551cfc9bfe4c3dfbb))
* make tidy ([94dc3b9](https://github.com/Jesse0Michael/pkg/commit/94dc3b94503d4ab715c363008eba9e79036830c6))
* new config shouldnt need to be a pointer ([e8b21af](https://github.com/Jesse0Michael/pkg/commit/e8b21af092a9cf365d2c41048c80d3c9ba0429fd))

## [0.3.0](https://github.com/Jesse0Michael/pkg/compare/config/v0.2.1...config/v0.3.0) (2026-02-16)


### Features

* add config package ([a74cfa4](https://github.com/Jesse0Michael/pkg/commit/a74cfa4fe5c0c9fb120af0983bf60bd48ed35900))
* add config.New to create and process a new config ([209c23d](https://github.com/Jesse0Michael/pkg/commit/209c23d110a994c82247e7bb63ffa05f398ebe4a))
* add firestore config ([cd0a438](https://github.com/Jesse0Michael/pkg/commit/cd0a438f042cb54c05c284b8399aaa1d767d02a9))
* break up configs, add client constructors ([f094d57](https://github.com/Jesse0Michael/pkg/commit/f094d5708fd4d75a5cebce94c8f81b529a2409bb))
* force config release version ([694d70b](https://github.com/Jesse0Michael/pkg/commit/694d70b8195a1120200aee22831249655ed6ff3e))
* force config version ([e078200](https://github.com/Jesse0Michael/pkg/commit/e078200b7738caafd1520835666396ec3263c7dc))
* sync changelogs ([5252169](https://github.com/Jesse0Michael/pkg/commit/52521696340ea3310e6dd49726fbb5207d8d5cc1))


### Bug Fixes

* config update ([b88b2c5](https://github.com/Jesse0Michael/pkg/commit/b88b2c5ac3bee2dac9c9851551cfc9bfe4c3dfbb))
* make tidy ([94dc3b9](https://github.com/Jesse0Michael/pkg/commit/94dc3b94503d4ab715c363008eba9e79036830c6))
* new config shouldnt need to be a pointer ([e8b21af](https://github.com/Jesse0Michael/pkg/commit/e8b21af092a9cf365d2c41048c80d3c9ba0429fd))

## [0.2.1](https://github.com/Jesse0Michael/pkg/compare/config/v0.2.0...config/v0.2.1) (2026-02-15)


### Bug Fixes

* make tidy ([94dc3b9](https://github.com/Jesse0Michael/pkg/commit/94dc3b94503d4ab715c363008eba9e79036830c6))

## [0.2.0](https://github.com/Jesse0Michael/pkg/compare/config/v0.1.0...config/v0.2.0) (2025-11-15)


### Features

* sync changelogs ([5252169](https://github.com/Jesse0Michael/pkg/commit/52521696340ea3310e6dd49726fbb5207d8d5cc1))

## [0.1.0](https://github.com/Jesse0Michael/pkg/compare/config/v0.0.0...config/v0.1.0) (2025-11-14)

### Features

- force config release version ([694d70b](https://github.com/Jesse0Michael/pkg/commit/694d70b8195a1120200aee22831249655ed6ff3e))
- force config version ([e078200](https://github.com/Jesse0Michael/pkg/commit/e078200b7738caafd1520835666396ec3263c7dc))

## 0.0.0

### Features

- add the config module and supporting loaders ([a74cfa4](https://github.com/Jesse0Michael/pkg/commit/a74cfa4fe5c0c9fb120af0983bf60bd48ed35900))
- add Firestore-backed configuration support ([cd0a438](https://github.com/Jesse0Michael/pkg/commit/cd0a438f042cb54c05c284b8399aaa1d767d02a9))
- break up configs and add client constructors for databases and caches ([f094d57](https://github.com/Jesse0Michael/pkg/commit/f094d5708fd4d75a5cebce94c8f81b529a2409bb))
- add `config.New` helper to create and process runtime configuration ([209c23d](https://github.com/Jesse0Michael/pkg/commit/209c23d110a994c82247e7bb63ffa05f398ebe4a))

### Bug Fixes

- fix config update regression ([b88b2c5](https://github.com/Jesse0Michael/pkg/commit/b88b2c5ac3bee2dac9c9851551cfc9bfe4c3dfbb))
- allow configs that do not require pointer receivers ([e8b21af](https://github.com/Jesse0Michael/pkg/commit/e8b21af092a9cf365d2c41048c80d3c9ba0429fd))

### Chores

- tidy the config package and supporting files ([56132eb](https://github.com/Jesse0Michael/pkg/commit/56132eb87c084ee2114cab7b996bf58362c6fe78))
