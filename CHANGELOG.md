# Changelog

## [1.2.0](https://github.com/stfsy/go-mongodb-queries/compare/v1.1.0...v1.2.0) (2026-12-23)


### Features

* add Projection builder ([20d80f4](https://github.com/stfsy/go-mongodb-queries/commit/20d80f471c512bb4c690ca7531ce325b5cbd778c))
* add Projection builder ([f013fb7](https://github.com/stfsy/go-mongodb-queries/commit/f013fb799c13d270de34e79679677385f1901305))
* add SortStage and ProjectStage aggregation helpers ([bef59ba](https://github.com/stfsy/go-mongodb-queries/commit/bef59ba87b35780783a8e0e5c7aed7ba399fd24f))


### Bug Fixes

* enforce UTF-8 field names and nil-safe Projection chaining ([06af6f9](https://github.com/stfsy/go-mongodb-queries/commit/06af6f938c98050ff5314a247d8ed868e2f8df6d))


### Miscellaneous Chores

* **deps:** Bump go.mongodb.org/mongo-driver/v2 ([3f38304](https://github.com/stfsy/go-mongodb-queries/commit/3f383044577969f017be80c4f68639169100993f))
* **deps:** Bump go.mongodb.org/mongo-driver/v2 from 2.10.1 to 2.11.0 in the gomod group ([78b8612](https://github.com/stfsy/go-mongodb-queries/commit/78b86122ef39b7fb4098172b07bfbba275e8c4b0))

## [1.1.0](https://github.com/stfsy/go-mongodb-queries/compare/v1.0.0...v1.1.0) (2026-12-11)


### Features

* add ValidateStringMap and SetOrUnsetStringMap helpers ([f70bb0a](https://github.com/stfsy/go-mongodb-queries/commit/f70bb0ae24a02906c91341a54f7a5fa250df202f))
* add ValidateStringMap and SetOrUnsetStringMap helpers ([a42d4ff](https://github.com/stfsy/go-mongodb-queries/commit/a42d4ff77b8615f2d9dac31d1ea2ccb3d11488ea))


### Bug Fixes

* enforce UTF-8 in SetStringMap, expand tests, and update README ([a20f0ff](https://github.com/stfsy/go-mongodb-queries/commit/a20f0ff37d61cda7b54af7459c5c499b1afa7388))


### Miscellaneous Chores

* **deps:** Bump go.mongodb.org/mongo-driver/v2 ([29ed1c4](https://github.com/stfsy/go-mongodb-queries/commit/29ed1c4edf6aee89ed01431d5755b3684bd5999f))
* **deps:** Bump go.mongodb.org/mongo-driver/v2 from 2.10.0 to 2.10.1 in the gomod group ([1b6ea3b](https://github.com/stfsy/go-mongodb-queries/commit/1b6ea3b2efe602fe23705dd0c160e807b875fa03))
* update release please config ([e27d157](https://github.com/stfsy/go-mongodb-queries/commit/e27d1579c9fcebfc05984766950083cd614c97bd))

## [1.0.0](https://github.com/stfsy/go-mongodb-queries/compare/v0.1.0...v1.0.0) (2026-11-16)


### Features

* add library ([5486c66](https://github.com/stfsy/go-mongodb-queries/commit/5486c66ba04f4a32697ce20bc643869b4dc5ea57))


### Bug Fixes

* harden filter logical combinators, BSON JS rejection, and ScalarOp validation ([3b0e618](https://github.com/stfsy/go-mongodb-queries/commit/3b0e618ecb358eec1b83897b0ebf89a9a45cefee))
* reject unsafe BSON types across generic Scalar, struct, and slice entry points ([710b288](https://github.com/stfsy/go-mongodb-queries/commit/710b288d7c127d038ae452e75c06a6fc70609fa9))


### Miscellaneous Chores

* add gitignore ([b8bd91c](https://github.com/stfsy/go-mongodb-queries/commit/b8bd91c83602b8351bc031d69ae3d0c2ee379286))
* add license ([ffbe0f5](https://github.com/stfsy/go-mongodb-queries/commit/ffbe0f5e94b1f5c6e51b1364a5ce4a56a1140aa8))
* add release configuration ([ca5996f](https://github.com/stfsy/go-mongodb-queries/commit/ca5996f560113efca9d6c934d4954a2d54d82424))
* add test and lint scripts ([fadf1b7](https://github.com/stfsy/go-mongodb-queries/commit/fadf1b732264772d54c5fac43b02dafb6fcd43e4))
* add workflows and instructions ([376a0cb](https://github.com/stfsy/go-mongodb-queries/commit/376a0cb123d7bbbdb80376b30cd5e28c7e7306b8))
* **deps:** Bump the github-actions group with 4 updates ([587e371](https://github.com/stfsy/go-mongodb-queries/commit/587e3714962b922e531004a86b8c8fc4e7aa9119))
* **deps:** Bump the github-actions group with 4 updates ([ae8ae63](https://github.com/stfsy/go-mongodb-queries/commit/ae8ae639a7e2fc081ec4cc869ec753c0f927c9df))
* release 1.0.0 ([6187ce6](https://github.com/stfsy/go-mongodb-queries/commit/6187ce60243fc8b970b26762314f79bc942b7a5b))
