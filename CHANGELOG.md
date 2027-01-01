# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [3.0.0](https://github.com/d0ugal/slzb-exporter/compare/v2.16.78...v3.0.0) (2027-01-01)


### ⚠ BREAKING CHANGES

* the dns_server label is removed from slzb_device_ethernet_connected and slzb_device_wifi_connected, and build_date from slzb_firmware_current_version.
* the exporter now refuses to start with an invalid interval, port or device address.
* slzb_device_connected (use slzb_device_reachable), slzb_firmware_last_check_timestamp and slzb_config_backup_status are removed; slzb_last_collection_timestamp is now slzb_last_collection_timestamp_seconds; slzb_device_heap_ratio is now slzb_device_heap_free_ratio, from 0 to 1.
* heap byte metrics are now in bytes (1024 times larger), slzb_socket_connected no longer has a connections label (see slzb_socket_connections), and device series are absent while the device is unreachable.
* both metrics are removed, with their dashboard panels.

### Bug Fixes

* drop invented labels and report missing device data ([73e67b5](https://github.com/d0ugal/slzb-exporter/commit/73e67b5b1a15e1854399197da80dcfb6741b9055))
* drop previous network series when the link changes ([e0cbafe](https://github.com/d0ugal/slzb-exporter/commit/e0cbafee78f5819debc8b5dcbfc7c9ffe4abba87))
* reject unusable settings at start ([9cc55ee](https://github.com/d0ugal/slzb-exporter/commit/9cc55eec9f7eb8f453f9a3c325078d2c38404a3a))
* remove invented metrics and rename heap and timestamp metrics ([4571468](https://github.com/d0ugal/slzb-exporter/commit/457146870d43c4928b2de574d99ff0eb1bca3e4c))
* report correct heap sizes and drop stale device series ([66879f5](https://github.com/d0ugal/slzb-exporter/commit/66879f566d290189834fbe5c04691541002c7b06))
* stop reporting made-up update and backup values ([fd325d0](https://github.com/d0ugal/slzb-exporter/commit/fd325d0d92b6a5e1923fbf02bdde12c09f27a81f))
* Update module github.com/cloudwego/base64x to v0.1.8 ([6ac224c](https://github.com/d0ugal/slzb-exporter/commit/6ac224c4aeb00559c4d0195ea617e1c0991ec286))
* Update module github.com/d0ugal/promexporter to v1.14.80 ([dd92a34](https://github.com/d0ugal/slzb-exporter/commit/dd92a344f9472d9ee9e59a17a08151f5f076c9d9))
* Update module github.com/d0ugal/promexporter to v1.14.81 ([324d463](https://github.com/d0ugal/slzb-exporter/commit/324d46370b6a106dcaac9d2981b5e391628dd172))
* Update module github.com/gin-contrib/sse to v1.3.0 ([3d0fb7a](https://github.com/d0ugal/slzb-exporter/commit/3d0fb7aa7cbad7bec88adb780dc7322f3afe4221))

## [2.16.78](https://github.com/d0ugal/slzb-exporter/compare/v2.16.77...v2.16.78) (2026-12-28)


### Bug Fixes

* Update module github.com/cenkalti/backoff/v7 to v7.1.5 ([d7b81e3](https://github.com/d0ugal/slzb-exporter/commit/d7b81e3d769fc5fd1a497ec64098c86acd207f32))
* Update module github.com/d0ugal/promexporter to v1.14.79 ([9944624](https://github.com/d0ugal/slzb-exporter/commit/994462429aa8390b9c33effb0643d0250e8e0001))

## [2.16.77](https://github.com/d0ugal/slzb-exporter/compare/v2.16.76...v2.16.77) (2026-12-27)


### Bug Fixes

* Update module github.com/cenkalti/backoff/v7 to v7.1.4 ([7c0516e](https://github.com/d0ugal/slzb-exporter/commit/7c0516e6b06f5caf3554ddc82fab13fb4f2f9e47))

## [2.16.76](https://github.com/d0ugal/slzb-exporter/compare/v2.16.75...v2.16.76) (2026-12-26)


### Bug Fixes

* Update module github.com/bytedance/gopkg to v0.2.0 ([10ffaa2](https://github.com/d0ugal/slzb-exporter/commit/10ffaa2ddcf998c6a98f76a6d9b5332dfd5bd3a2))
* Update module github.com/cenkalti/backoff/v7 to v7.1.3 ([fdae1d2](https://github.com/d0ugal/slzb-exporter/commit/fdae1d214694f9968b06806f414841fdf57050f8))
* Update module github.com/gin-gonic/gin to v1.13.0 ([01a5f2d](https://github.com/d0ugal/slzb-exporter/commit/01a5f2dfaa200fb0c23a230dee7b58ef85ac84ab))

## [2.16.75](https://github.com/d0ugal/slzb-exporter/compare/v2.16.74...v2.16.75) (2026-12-24)


### Bug Fixes

* Update module github.com/cenkalti/backoff/v7 to v7.1.1 ([36cbfae](https://github.com/d0ugal/slzb-exporter/commit/36cbfaee9de0ff0f0fb4a9f2dce8eebff91a4b30))
* Update module github.com/grafana/pyroscope-go/godeltaprof to v0.1.13 ([eaa2f4d](https://github.com/d0ugal/slzb-exporter/commit/eaa2f4d46285c8979c4fb5b80bc995c41eb0f4f2))
* Update module github.com/pandatix/go-abnf to v0.6.0 ([e35ea18](https://github.com/d0ugal/slzb-exporter/commit/e35ea18be9b43204971a60527adbac6ff5808564))
* Update module github.com/prometheus/common to v0.75.0 ([9c76feb](https://github.com/d0ugal/slzb-exporter/commit/9c76febb57aba4cee1dda304ffff38d70e20d954))

## [2.16.74](https://github.com/d0ugal/slzb-exporter/compare/v2.16.73...v2.16.74) (2026-12-23)


### Bug Fixes

* Update module github.com/cenkalti/backoff/v7 to v7.1.0 ([d10b795](https://github.com/d0ugal/slzb-exporter/commit/d10b7957aff05fe51e170ac54e97b666135f59f6))

## [2.16.73](https://github.com/d0ugal/slzb-exporter/compare/v2.16.72...v2.16.73) (2026-12-22)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 5f09e1c ([1e03c23](https://github.com/d0ugal/slzb-exporter/commit/1e03c234edcff00be773d52be1672a3e9b96381d))
* Update google.golang.org/genproto/googleapis/api digest to 6871568 ([59c923e](https://github.com/d0ugal/slzb-exporter/commit/59c923e605d3de1cc4daf293273c3baee69f5c90))
* Update google.golang.org/genproto/googleapis/rpc digest to 5f09e1c ([603c253](https://github.com/d0ugal/slzb-exporter/commit/603c253696feeaade7f53735c76013afa5fad882))
* Update google.golang.org/genproto/googleapis/rpc digest to 6871568 ([758a795](https://github.com/d0ugal/slzb-exporter/commit/758a795fa7f343815fc2531fee9bb26da561742a))
* Update module github.com/gabriel-vasile/mimetype to v1.4.17 ([e25e06a](https://github.com/d0ugal/slzb-exporter/commit/e25e06a38d7b9a1437afe45d54b3c82cdb58872c))
* Update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.35.0 ([f7e98ad](https://github.com/d0ugal/slzb-exporter/commit/f7e98ad5c8a3c6b59bd7f0f8039568210add5cb0))
* Update module github.com/klauspost/compress to v1.21.0 ([06fbd91](https://github.com/d0ugal/slzb-exporter/commit/06fbd91fa47204f0c7aeb040010068e8c0acba4d))
* Update module github.com/quic-go/quic-go to v0.67.0 ([271fdf9](https://github.com/d0ugal/slzb-exporter/commit/271fdf9963924b03d78b6d7d502b5c901d63f619))
* Update module golang.org/x/crypto to v0.62.0 ([db71220](https://github.com/d0ugal/slzb-exporter/commit/db71220a3bb74c4849d5e50bd89d293bc2115a7c))

## [2.16.72](https://github.com/d0ugal/slzb-exporter/compare/v2.16.71...v2.16.72) (2026-12-13)


### Bug Fixes

* Update go toolchain directive to v1.27.5 ([afa1a67](https://github.com/d0ugal/slzb-exporter/commit/afa1a6716e0a0cfcb029c58b50926cd74e6b059a))
* Update google.golang.org/genproto/googleapis/api digest to ec42e8b ([308afbe](https://github.com/d0ugal/slzb-exporter/commit/308afbee502d20892d6e9712c87947bca5df632d))
* Update google.golang.org/genproto/googleapis/rpc digest to ec42e8b ([b2fcdff](https://github.com/d0ugal/slzb-exporter/commit/b2fcdfff70d2b257ee343b418e0692f8d536b980))
* Update module github.com/bytedance/sonic to v1.16.0 ([5c5380d](https://github.com/d0ugal/slzb-exporter/commit/5c5380d82f4dfd6cfc7a9664d7c6c9f029b690ba))
* Update module go.mongodb.org/mongo-driver/v2 to v2.11.0 ([bbca809](https://github.com/d0ugal/slzb-exporter/commit/bbca809f0dfe12fc1e1f9296bc73758f22b14440))
* Update module go.opentelemetry.io/proto/otlp to v1.12.0 ([1aaed09](https://github.com/d0ugal/slzb-exporter/commit/1aaed0943455ae3dd2985ef6e46d2cc20c8e3c0d))
* Update module golang.org/x/arch to v0.34.0 ([c89bc2e](https://github.com/d0ugal/slzb-exporter/commit/c89bc2e2737aec3cc58c7aa9282befef233a10ec))
* Update module golang.org/x/crypto to v0.61.0 ([82f6a45](https://github.com/d0ugal/slzb-exporter/commit/82f6a4506c144776f4020f476dc894a0db32d2d2))
* Update module golang.org/x/net to v0.64.0 ([e5fed69](https://github.com/d0ugal/slzb-exporter/commit/e5fed69cb4180fa5a0da449e4ba066878c5fa43b))
* Update module golang.org/x/net to v0.65.0 ([129be49](https://github.com/d0ugal/slzb-exporter/commit/129be495ac43451cf6da2ea9bd7ec30e2da76c76))
* Update module google.golang.org/grpc to v1.85.1 ([0e2de17](https://github.com/d0ugal/slzb-exporter/commit/0e2de17128e9d8f6acfbae69c5cbbe8d14497920))
* Update module google.golang.org/grpc to v1.86.0 ([cae2ce0](https://github.com/d0ugal/slzb-exporter/commit/cae2ce04eacda5c4d6f54f7b72c1a9d7ca37ad21))

## [2.16.71](https://github.com/d0ugal/slzb-exporter/compare/v2.16.70...v2.16.71) (2026-12-08)


### Bug Fixes

* Update module golang.org/x/crypto to v0.60.0 ([a86e80a](https://github.com/d0ugal/slzb-exporter/commit/a86e80a5bfde76955da874a6449fd1a8acf4b843))
* Update opentelemetry-go-contrib monorepo to v0.73.0 ([63df16c](https://github.com/d0ugal/slzb-exporter/commit/63df16ca1c45d9760854310f4ab63c34456e8821))

## [2.16.70](https://github.com/d0ugal/slzb-exporter/compare/v2.16.69...v2.16.70) (2026-12-04)


### Bug Fixes

* Update opentelemetry-go monorepo to v1.48.0 ([dea3043](https://github.com/d0ugal/slzb-exporter/commit/dea3043457599510196f2fb36946285b701f51b6))

## [2.16.69](https://github.com/d0ugal/slzb-exporter/compare/v2.16.68...v2.16.69) (2026-12-03)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 22e8acf ([1939300](https://github.com/d0ugal/slzb-exporter/commit/1939300010b6d053027d83bb4319337deb9bcac6))
* Update google.golang.org/genproto/googleapis/api digest to 28d205f ([84fb942](https://github.com/d0ugal/slzb-exporter/commit/84fb942c12a328276380c6b3054b87cb18f05747))
* Update google.golang.org/genproto/googleapis/rpc digest to 22e8acf ([001152f](https://github.com/d0ugal/slzb-exporter/commit/001152ffee5382265c2d9ba84313d07e50fabdd2))
* Update google.golang.org/genproto/googleapis/rpc digest to 28d205f ([dfaa205](https://github.com/d0ugal/slzb-exporter/commit/dfaa20591fe4b11d7da4fc28b26ad5c9587c2821))
* Update google.golang.org/genproto/googleapis/rpc digest to 828f6ef ([0f870b7](https://github.com/d0ugal/slzb-exporter/commit/0f870b799e32fc39707f161ea37f357b9335f060))

## [2.16.68](https://github.com/d0ugal/slzb-exporter/compare/v2.16.67...v2.16.68) (2026-12-01)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 828f6ef ([0a990fa](https://github.com/d0ugal/slzb-exporter/commit/0a990fac44218b9acf9f91c9fbffa836ca519a57))
* Update module github.com/quic-go/quic-go to v0.66.0 ([e18172c](https://github.com/d0ugal/slzb-exporter/commit/e18172c6e5fddb741ef4c2c66ccb3e0d128869fa))

## [2.16.67](https://github.com/d0ugal/slzb-exporter/compare/v2.16.66...v2.16.67) (2026-11-24)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 1e707ab ([ee78caf](https://github.com/d0ugal/slzb-exporter/commit/ee78caf2c365f7351eb47937ffe7d32c9a9e5849))
* Update google.golang.org/genproto/googleapis/rpc digest to 1e707ab ([2405d8b](https://github.com/d0ugal/slzb-exporter/commit/2405d8b17710f87ad35f4c9bd2d7d9ee21e04eab))
* Update module github.com/d0ugal/promexporter to v1.14.78 ([03dccb8](https://github.com/d0ugal/slzb-exporter/commit/03dccb8e9e8be9a6e2a6d10ddcc3b5d63ab651af))
* Update module github.com/klauspost/compress to v1.20.5 ([1039eba](https://github.com/d0ugal/slzb-exporter/commit/1039ebac1fe8a529daf709860de7b0fedc40d4c1))
* Update module go.opentelemetry.io/auto/sdk to v1.2.2 ([bb49d56](https://github.com/d0ugal/slzb-exporter/commit/bb49d5621643b21241877f3b56a93a0de45bffc4))

## [2.16.66](https://github.com/d0ugal/slzb-exporter/compare/v2.16.65...v2.16.66) (2026-11-20)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to c8830f6 ([7148e8b](https://github.com/d0ugal/slzb-exporter/commit/7148e8bd7331e65c19e7f43e85d3ab9acb2d813f))
* Update google.golang.org/genproto/googleapis/rpc digest to c8830f6 ([494b5f8](https://github.com/d0ugal/slzb-exporter/commit/494b5f842096fc6922f197e31cde2870303be6d2))
* Update module go.mongodb.org/mongo-driver/v2 to v2.10.1 ([8a18f72](https://github.com/d0ugal/slzb-exporter/commit/8a18f72da0324242f716360c4876cea1b7cf2902))
* Update module golang.org/x/net to v0.63.0 ([29ad658](https://github.com/d0ugal/slzb-exporter/commit/29ad658d43cfe615ef114dd7f8e65e20e04d1048))

## [2.16.65](https://github.com/d0ugal/slzb-exporter/compare/v2.16.64...v2.16.65) (2026-11-17)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/rpc digest to fd2c768 ([407c489](https://github.com/d0ugal/slzb-exporter/commit/407c489eb44ca183234402ae5f785623ac592134))
* Update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.34.0 ([068225e](https://github.com/d0ugal/slzb-exporter/commit/068225e12f13db7936b17b8c67b076f55d21c8a5))

## [2.16.64](https://github.com/d0ugal/slzb-exporter/compare/v2.16.63...v2.16.64) (2026-11-17)


### Bug Fixes

* Update go toolchain directive to v1.27.4 ([fe056c8](https://github.com/d0ugal/slzb-exporter/commit/fe056c8f3466caa34ab9a6a4d45eb231540ea9f9))
* Update google.golang.org/genproto/googleapis/api digest to fd2c768 ([306f5fe](https://github.com/d0ugal/slzb-exporter/commit/306f5fe6b04ac557c5430c0ae117f8f097b65272))
* Update google.golang.org/genproto/googleapis/rpc digest to 09e21b2 ([0db97b2](https://github.com/d0ugal/slzb-exporter/commit/0db97b2bef8b7cf6759e8deb8c6669b2cb2b10b8))
* Update module github.com/d0ugal/promexporter to v1.14.76 ([3a30d71](https://github.com/d0ugal/slzb-exporter/commit/3a30d716a3458090ffe8e453d315e4f230e2c581))
* Update module github.com/d0ugal/promexporter to v1.14.77 ([7050889](https://github.com/d0ugal/slzb-exporter/commit/7050889040abbd3470c02d7c03ed9180b20aeaaa))
* Update module github.com/grafana/pyroscope-go to v1.5.0 ([5706b74](https://github.com/d0ugal/slzb-exporter/commit/5706b740d3d7e2625ee447d46ec6024407439ec7))
* Update module github.com/prometheus/common to v0.74.0 ([db72b5a](https://github.com/d0ugal/slzb-exporter/commit/db72b5a6d514d907acf6c681cbcec520afba7ae8))
* Update module golang.org/x/arch to v0.33.0 ([6a4711b](https://github.com/d0ugal/slzb-exporter/commit/6a4711b94359eb46ec7fd8ad377bfe220aebc9b6))
* Update module golang.org/x/crypto to v0.59.0 ([0594fde](https://github.com/d0ugal/slzb-exporter/commit/0594fdeb4c816ac908da54d0f4e31571dd2edbf4))

## [2.16.63](https://github.com/d0ugal/slzb-exporter/compare/v2.16.62...v2.16.63) (2026-11-10)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 09e21b2 ([048aae5](https://github.com/d0ugal/slzb-exporter/commit/048aae5371d129cd13c8db2d6a618badb3a4fd66))
* Update module github.com/gin-contrib/sse to v1.2.1 ([d3b6079](https://github.com/d0ugal/slzb-exporter/commit/d3b6079145ed4e2045b4e64df50103204177c544))
* Update module github.com/klauspost/compress to v1.20.4 ([63e6136](https://github.com/d0ugal/slzb-exporter/commit/63e613600f7c771d55e6dfc32a9fd31050dd125c))
* Update module go.mongodb.org/mongo-driver/v2 to v2.10.0 ([95d3fcd](https://github.com/d0ugal/slzb-exporter/commit/95d3fcd5a2bd91129639bd28c8ac6cbb44df83cc))

## [2.16.62](https://github.com/d0ugal/slzb-exporter/compare/v2.16.61...v2.16.62) (2026-11-06)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to d1e00e9 ([433a447](https://github.com/d0ugal/slzb-exporter/commit/433a447833a20a4e4283ad2f80deba1ce589eca5))
* Update google.golang.org/genproto/googleapis/rpc digest to d1e00e9 ([43afcfe](https://github.com/d0ugal/slzb-exporter/commit/43afcfe6e143cd7f5832e6416bc3e9bfe1cced31))
* Update module github.com/klauspost/cpuid/v2 to v2.4.2 ([18546f8](https://github.com/d0ugal/slzb-exporter/commit/18546f8986506bf05be239618b011160404fc5d1))
* Update module go.mongodb.org/mongo-driver/v2 to v2.9.3 ([0284aed](https://github.com/d0ugal/slzb-exporter/commit/0284aed2530e678591ebeaaff7991ca2eae4d88c))

## [2.16.61](https://github.com/d0ugal/slzb-exporter/compare/v2.16.60...v2.16.61) (2026-11-03)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/rpc digest to 2ffab32 ([a35c775](https://github.com/d0ugal/slzb-exporter/commit/a35c775cb1b6c33be90911a869ca3634a07024ad))
* Update module github.com/bytedance/sonic to v1.15.5 ([4b9ef86](https://github.com/d0ugal/slzb-exporter/commit/4b9ef86bbc706b702a2b6dd2852cb600cc75d22a))
* Update module github.com/d0ugal/promexporter to v1.14.75 ([eb5f935](https://github.com/d0ugal/slzb-exporter/commit/eb5f935312b2fd0b320431f678931993c03bcc9f))
* Update module github.com/gin-contrib/sse to v1.2.0 ([afe7888](https://github.com/d0ugal/slzb-exporter/commit/afe788877d64474af0df23a90d2e54eb7f627d41))
* Update module github.com/go-playground/validator/v10 to v10.30.6 ([a3fcfc6](https://github.com/d0ugal/slzb-exporter/commit/a3fcfc62650446e7c1dadadf9a6ec4e5c79bab15))
* Update module github.com/goccy/go-json to v0.12.0 ([06d3534](https://github.com/d0ugal/slzb-exporter/commit/06d353416a616c56e17eb2669f4246a3ff5844a5))
* Update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.33.0 ([5b0abf6](https://github.com/d0ugal/slzb-exporter/commit/5b0abf68d00708929a6493d5c3ce3589afec9e9a))
* Update module github.com/hashicorp/go-uuid to v1.0.4 ([e4f0d7b](https://github.com/d0ugal/slzb-exporter/commit/e4f0d7babfc08baaa412f50495c2fbfb945e314a))
* Update module github.com/pandatix/go-abnf to v0.5.4 ([607fd1a](https://github.com/d0ugal/slzb-exporter/commit/607fd1a3a84e3e3c1b34ee51f6cecbbd7ee1fc9a))
* Update module github.com/pandatix/go-abnf to v0.5.5 ([7acb185](https://github.com/d0ugal/slzb-exporter/commit/7acb1850a7b867104077ed44255311a5e3fbf5e6))
* Update module github.com/prometheus/common to v0.73.0 ([e3b8a13](https://github.com/d0ugal/slzb-exporter/commit/e3b8a13370ed209f331103cc5abae33fe329c86a))
* Update module github.com/prometheus/common to v0.73.1 ([c86cf56](https://github.com/d0ugal/slzb-exporter/commit/c86cf56588c7bbd1330a89e7847ff0391aa87ae3))
* Update module github.com/quic-go/quic-go to v0.65.0 ([2e488e5](https://github.com/d0ugal/slzb-exporter/commit/2e488e5980040c5b7376349d01ffe4a58115015b))
* Update module golang.org/x/net to v0.62.0 ([b0179d0](https://github.com/d0ugal/slzb-exporter/commit/b0179d01301bef2bf0accf9d0a2c7efcaa93c667))
* Update module google.golang.org/grpc to v1.85.0 ([3448538](https://github.com/d0ugal/slzb-exporter/commit/3448538ff38e741c45e0590c6de7b9da39453fc1))

## [2.16.60](https://github.com/d0ugal/slzb-exporter/compare/v2.16.59...v2.16.60) (2026-10-27)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 2ffab32 ([5abc841](https://github.com/d0ugal/slzb-exporter/commit/5abc841097e1e49c038c2bab8630a5a909c2a01a))

## [2.16.59](https://github.com/d0ugal/slzb-exporter/compare/v2.16.58...v2.16.59) (2026-10-24)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.74 ([4bd49ab](https://github.com/d0ugal/slzb-exporter/commit/4bd49abe339f09c9f306107b6ea43bef47904bfe))
* Update module github.com/prometheus/procfs to v0.23.0 ([4e2d5fc](https://github.com/d0ugal/slzb-exporter/commit/4e2d5fc25c291942a9cd6472db33da3edfc0b928))

## [2.16.58](https://github.com/d0ugal/slzb-exporter/compare/v2.16.57...v2.16.58) (2026-10-23)


### Bug Fixes

* Update go toolchain directive to v1.27.3 ([4476d4c](https://github.com/d0ugal/slzb-exporter/commit/4476d4c5eedec1c043459be564ac9f3f8a264e73))
* Update google.golang.org/genproto/googleapis/api digest to ce908d2 ([c2906a6](https://github.com/d0ugal/slzb-exporter/commit/c2906a68389a4f252453f213f4f3c585425798f8))
* Update google.golang.org/genproto/googleapis/rpc digest to ce908d2 ([160c3f5](https://github.com/d0ugal/slzb-exporter/commit/160c3f538a1ffd01b394a131c67982796a14fd9f))
* Update module github.com/bytedance/sonic/loader to v0.5.3 ([b219b47](https://github.com/d0ugal/slzb-exporter/commit/b219b474224d63a5e5de74160e5e3f43cd342fc7))
* Update module github.com/d0ugal/promexporter to v1.14.73 ([740b934](https://github.com/d0ugal/slzb-exporter/commit/740b9344755fbf1128c0b895c19f5c6ca8d886e9))
* Update module github.com/quic-go/quic-go to v0.64.1 ([e0772a1](https://github.com/d0ugal/slzb-exporter/commit/e0772a1717fc0e0ab49ef9c72f3e2100697f86d3))

## [2.16.57](https://github.com/d0ugal/slzb-exporter/compare/v2.16.56...v2.16.57) (2026-10-17)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.72 ([6571d6e](https://github.com/d0ugal/slzb-exporter/commit/6571d6e304a31be697fb2038049c246fd1140dd7))
* Update module github.com/gabriel-vasile/mimetype to v1.4.16 ([3718bf1](https://github.com/d0ugal/slzb-exporter/commit/3718bf1f51b277658353921b60470dea5efb8bd3))
* Update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.32.0 ([1ad854a](https://github.com/d0ugal/slzb-exporter/commit/1ad854a618702edf36c39a07cb646fb39f55a19c))
* Update module github.com/klauspost/cpuid/v2 to v2.4.1 ([9fde104](https://github.com/d0ugal/slzb-exporter/commit/9fde104c2ee9961ac3a0ffe94ab58a6e9c97d53c))
* Update module github.com/quic-go/quic-go to v0.64.0 ([05835b6](https://github.com/d0ugal/slzb-exporter/commit/05835b65d65572d3345ced1e54937b33f68359e7))

## [2.16.56](https://github.com/d0ugal/slzb-exporter/compare/v2.16.55...v2.16.56) (2026-10-13)


### Bug Fixes

* Update go toolchain directive to v1.27.2 ([b318c3d](https://github.com/d0ugal/slzb-exporter/commit/b318c3d0d631d4833b524b27ba7bd655b50d8cc3))
* Update google.golang.org/genproto/googleapis/api digest to 4341edf ([a09f99a](https://github.com/d0ugal/slzb-exporter/commit/a09f99a0ef4b5b1481ee2c5283733c4a53d9c70a))
* Update google.golang.org/genproto/googleapis/rpc digest to 4341edf ([d5058fd](https://github.com/d0ugal/slzb-exporter/commit/d5058fdd2ff3945e58ca5e5f0f5b4a0e5fbf8b86))
* Update module github.com/klauspost/compress to v1.20.3 ([2b76ee4](https://github.com/d0ugal/slzb-exporter/commit/2b76ee44000544bb1c6137e064a2fa7c7925308b))
* Update module github.com/prometheus/client_golang to v1.25.0 ([22265ef](https://github.com/d0ugal/slzb-exporter/commit/22265ef44f6dbfc4cf26624314283a68d89f6234))
* Update module github.com/prometheus/common to v0.72.1 ([842e2a3](https://github.com/d0ugal/slzb-exporter/commit/842e2a3deb2437e122b010df71b3396c6b7da3fd))
* Update module golang.org/x/arch to v0.32.0 ([41abbf6](https://github.com/d0ugal/slzb-exporter/commit/41abbf61f9f878c6b62141058dc2cea28f379175))
* Update module golang.org/x/crypto to v0.58.0 ([9ed91d7](https://github.com/d0ugal/slzb-exporter/commit/9ed91d7da102a2c9f7235265f58ced98db0af803))
* Update module golang.org/x/net to v0.60.0 ([49fc70a](https://github.com/d0ugal/slzb-exporter/commit/49fc70ab25f8cf336dcdf322d4568befbe46bbd8))
* Update module golang.org/x/net to v0.61.0 ([d07e548](https://github.com/d0ugal/slzb-exporter/commit/d07e5481f57b638f6936585bfc974108d65c91d3))

## [2.16.55](https://github.com/d0ugal/slzb-exporter/compare/v2.16.54...v2.16.55) (2026-10-07)


### Bug Fixes

* Update module go.mongodb.org/mongo-driver/v2 to v2.9.2 ([2547ae2](https://github.com/d0ugal/slzb-exporter/commit/2547ae2186b2baee2c36f5847e5abc6eaa80c7a2))

## [2.16.54](https://github.com/d0ugal/slzb-exporter/compare/v2.16.53...v2.16.54) (2026-10-06)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to fad4113 ([1a19635](https://github.com/d0ugal/slzb-exporter/commit/1a19635df2ec1c8adbf5b96ba1170af714edd464))
* Update google.golang.org/genproto/googleapis/rpc digest to fad4113 ([c8027c7](https://github.com/d0ugal/slzb-exporter/commit/c8027c775ba5e9c29880b59defd69a6b03c0fda6))
* Update module github.com/d0ugal/promexporter to v1.14.71 ([ba1a3d3](https://github.com/d0ugal/slzb-exporter/commit/ba1a3d36d108842d019ce58926e177e170c7c630))
* Update opentelemetry-go monorepo to v1.47.0 ([44cd98c](https://github.com/d0ugal/slzb-exporter/commit/44cd98c409013d35bb623c8c593b3377fb0c2dcd))
* Update opentelemetry-go-contrib monorepo to v0.72.0 ([3664dff](https://github.com/d0ugal/slzb-exporter/commit/3664dff2edc8d9b0b97428687fb7026df6a62ce2))

## [2.16.53](https://github.com/d0ugal/slzb-exporter/compare/v2.16.52...v2.16.53) (2026-10-02)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 8a89bd6 ([5123fb9](https://github.com/d0ugal/slzb-exporter/commit/5123fb90c09fab276e965d0fa10b284d9d327e60))
* Update google.golang.org/genproto/googleapis/rpc digest to 8a89bd6 ([2462b48](https://github.com/d0ugal/slzb-exporter/commit/2462b48a8ef17188a61679f78542418b9d13227c))
* Update module github.com/d0ugal/promexporter to v1.14.70 ([9458310](https://github.com/d0ugal/slzb-exporter/commit/94583105224978bf5b7c61a795fab677477d0617))
* Update module github.com/goccy/go-json to v0.11.2 ([fe35eb4](https://github.com/d0ugal/slzb-exporter/commit/fe35eb4062c03038cf82292151471363164f817d))
* Update module github.com/grafana/pyroscope-go to v1.4.3 ([e9a48cd](https://github.com/d0ugal/slzb-exporter/commit/e9a48cd93add4d693ae90911d2ad59e6b27681db))
* Update module go.opentelemetry.io/proto/otlp to v1.11.1 ([9dcc249](https://github.com/d0ugal/slzb-exporter/commit/9dcc249be80e79c70520444b3102cd4550a20c6a))

## [2.16.52](https://github.com/d0ugal/slzb-exporter/compare/v2.16.51...v2.16.52) (2026-09-29)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to b142276 ([b237b93](https://github.com/d0ugal/slzb-exporter/commit/b237b933c42b190c0d6ce8ae9e53cac933e8f4e9))
* Update google.golang.org/genproto/googleapis/rpc digest to b142276 ([175992a](https://github.com/d0ugal/slzb-exporter/commit/175992ac0342d0a7119baa3000a260ddfd657565))
* Update module github.com/go-playground/locales to v0.14.2 ([6988d6d](https://github.com/d0ugal/slzb-exporter/commit/6988d6dc98b02fdbc2b25aecb9b1f520a28902d0))
* Update module github.com/goccy/go-json to v0.11.1 ([9c900d6](https://github.com/d0ugal/slzb-exporter/commit/9c900d64b7fc2637b7e0dce40df95843f868a5d3))
* Update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.31.0 ([429d208](https://github.com/d0ugal/slzb-exporter/commit/429d208ed450bdf928672bfd436bcae1a0f0077d))
* Update module github.com/klauspost/compress to v1.20.1 ([26f3f15](https://github.com/d0ugal/slzb-exporter/commit/26f3f15467e14535fe93733bc678d5a133ac7773))
* Update module github.com/prometheus/common to v0.72.0 ([6b9721e](https://github.com/d0ugal/slzb-exporter/commit/6b9721ed4d3da53aff380cc3dfac9a486665f80a))
* Update module github.com/quic-go/quic-go to v0.63.0 ([4b954d7](https://github.com/d0ugal/slzb-exporter/commit/4b954d71ec9536fc633b543fd94bca8489e046db))

## [2.16.51](https://github.com/d0ugal/slzb-exporter/compare/v2.16.50...v2.16.51) (2026-09-22)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to cecb647 ([151d5b5](https://github.com/d0ugal/slzb-exporter/commit/151d5b5658cc508c6416336b632b6c876fa70561))
* Update google.golang.org/genproto/googleapis/api digest to eeb232e ([34563e2](https://github.com/d0ugal/slzb-exporter/commit/34563e2e61bce8d55ad01e621c14980547594424))
* Update google.golang.org/genproto/googleapis/rpc digest to cecb647 ([1b410b0](https://github.com/d0ugal/slzb-exporter/commit/1b410b018cb5975a557e7eaef8cd26147979a240))
* Update module github.com/go-playground/universal-translator to v0.18.2 ([dddac38](https://github.com/d0ugal/slzb-exporter/commit/dddac38e8cb1d10638530305398ae9bdc326da4a))
* Update module github.com/go-playground/validator/v10 to v10.30.5 ([9ccf459](https://github.com/d0ugal/slzb-exporter/commit/9ccf45915703baceee9977b97459a57841a8cc16))

## [2.16.50](https://github.com/d0ugal/slzb-exporter/compare/v2.16.49...v2.16.50) (2026-09-12)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to f61a6ca ([89b0267](https://github.com/d0ugal/slzb-exporter/commit/89b02671cd13ae7185eb2451ec21ce337cc3ccf5))
* Update google.golang.org/genproto/googleapis/api digest to f8649dd ([28a5a5c](https://github.com/d0ugal/slzb-exporter/commit/28a5a5c1dd91fb7132ddac69f682ffb662015cb6))
* Update google.golang.org/genproto/googleapis/rpc digest to f61a6ca ([02ba983](https://github.com/d0ugal/slzb-exporter/commit/02ba9836321770ecdb848bfe5d674162a5bf483e))
* Update google.golang.org/genproto/googleapis/rpc digest to f8649dd ([15c20d4](https://github.com/d0ugal/slzb-exporter/commit/15c20d4ec80d0f8ef51a3adef29f3655e2283b2a))
* Update module github.com/bytedance/sonic to v1.15.4 ([97da4ee](https://github.com/d0ugal/slzb-exporter/commit/97da4ee2e92eec838836b9a3fe93240f3874e4e1))
* Update module go.mongodb.org/mongo-driver/v2 to v2.9.1 ([c9a6530](https://github.com/d0ugal/slzb-exporter/commit/c9a653028132aab943ba50648079b24ea63b0064))
* Update module golang.org/x/arch to v0.31.0 ([a8b0312](https://github.com/d0ugal/slzb-exporter/commit/a8b03126d31e3691a6c44c89a09d9779ba4a4381))
* Update module golang.org/x/crypto to v0.57.0 ([ae1b167](https://github.com/d0ugal/slzb-exporter/commit/ae1b167d54c957c0a5331914d6130dd64c49df85))
* Update module golang.org/x/net to v0.59.0 ([227e6d4](https://github.com/d0ugal/slzb-exporter/commit/227e6d4011cb2c05d12973e8af7b2cbfdef84f84))

## [2.16.49](https://github.com/d0ugal/slzb-exporter/compare/v2.16.48...v2.16.49) (2026-09-05)


### Bug Fixes

* Update go toolchain directive to v1.26.6 ([8d29d70](https://github.com/d0ugal/slzb-exporter/commit/8d29d70b80bb1c338b5bee21c99b59b1cf0d6265))
* Update go toolchain directive to v1.27.0 ([c81b4bd](https://github.com/d0ugal/slzb-exporter/commit/c81b4bd4085ad74cabfe8533d254035a2db8bb50))
* Update go toolchain directive to v1.27.1 ([05a69b8](https://github.com/d0ugal/slzb-exporter/commit/05a69b88827c52735ade6c013b7e6bf844f18213))
* Update google.golang.org/genproto/googleapis/api digest to 08b0e42 ([150a08f](https://github.com/d0ugal/slzb-exporter/commit/150a08f2b718d43cff8f1e268b77a3126832849e))
* Update google.golang.org/genproto/googleapis/api digest to 18b4a75 ([948147a](https://github.com/d0ugal/slzb-exporter/commit/948147a60596dd72a45eeee111661de559c88e7c))
* Update google.golang.org/genproto/googleapis/api digest to 1b09341 ([9f7e37e](https://github.com/d0ugal/slzb-exporter/commit/9f7e37eb55899abbaae0b99dc42a99b304c483aa))
* Update google.golang.org/genproto/googleapis/api digest to ac3dfec ([fbbc6a3](https://github.com/d0ugal/slzb-exporter/commit/fbbc6a3e7fb734ac1c42abbf87fc0ee063bc5777))
* Update google.golang.org/genproto/googleapis/api digest to d0f1323 ([bffd56b](https://github.com/d0ugal/slzb-exporter/commit/bffd56bdc4ef48e636e611d4aed16c39aa31c345))
* Update google.golang.org/genproto/googleapis/api digest to da73d73 ([479247b](https://github.com/d0ugal/slzb-exporter/commit/479247b37c29c53bd7fc3cb37b0f75d7923509e7))
* Update google.golang.org/genproto/googleapis/rpc digest to 08b0e42 ([0bcdb48](https://github.com/d0ugal/slzb-exporter/commit/0bcdb48e56a854c9c7dbaca1e87d5e5789060121))
* Update google.golang.org/genproto/googleapis/rpc digest to 18b4a75 ([e94657c](https://github.com/d0ugal/slzb-exporter/commit/e94657c6a287476f6419c48711081fad7c693e78))
* Update google.golang.org/genproto/googleapis/rpc digest to 1b09341 ([5955ec9](https://github.com/d0ugal/slzb-exporter/commit/5955ec91e5ffb52204fa5b943adf38b607fe4a25))
* Update google.golang.org/genproto/googleapis/rpc digest to ac3dfec ([cc0e7b6](https://github.com/d0ugal/slzb-exporter/commit/cc0e7b64423cfc100ae589cb57ab92cd448e7620))
* Update google.golang.org/genproto/googleapis/rpc digest to d0f1323 ([024afac](https://github.com/d0ugal/slzb-exporter/commit/024afacc8fd7b9d87c7307b54e2fecd63944cde4))
* Update google.golang.org/genproto/googleapis/rpc digest to da73d73 ([0770a79](https://github.com/d0ugal/slzb-exporter/commit/0770a79dc5c3175bcc38d79226e0d48585b6a6fd))
* Update module github.com/bytedance/sonic to v1.15.3 ([c0ca340](https://github.com/d0ugal/slzb-exporter/commit/c0ca340f8715ed7bf3496d0299759e49197b0588))
* Update module github.com/d0ugal/promexporter to v1.14.69 ([a3618ef](https://github.com/d0ugal/slzb-exporter/commit/a3618efc85fc8f01ef3e4c52865bad5b362a9f29))
* Update module github.com/gin-contrib/sse to v1.1.2 ([30d8a04](https://github.com/d0ugal/slzb-exporter/commit/30d8a04fac4c5f380086bd55d8c23ff1420fc849))
* Update module github.com/go-playground/validator/v10 to v10.30.4 ([f154f7e](https://github.com/d0ugal/slzb-exporter/commit/f154f7eaa4060c50df4d283b7759fd9f9af00694))
* Update module github.com/klauspost/compress to v1.20.0 ([661eab5](https://github.com/d0ugal/slzb-exporter/commit/661eab575ff1e9d79bfa0c29d829200161c965c7))
* Update module github.com/prometheus/client_model to v0.6.3 ([68465c3](https://github.com/d0ugal/slzb-exporter/commit/68465c328ac7fbc57f7332a00a9d9d3908692eca))
* Update module github.com/prometheus/common to v0.71.0 ([a2d0109](https://github.com/d0ugal/slzb-exporter/commit/a2d0109a4d99e183003ad10286349f5d7d80ec83))
* Update module github.com/prometheus/procfs to v0.22.0 ([859a486](https://github.com/d0ugal/slzb-exporter/commit/859a486e1972a2371b98e395f212bc9f5e3cb00b))
* Update module github.com/quic-go/quic-go to v0.62.0 ([22a7e37](https://github.com/d0ugal/slzb-exporter/commit/22a7e372c4356091150f40282353cf6041631a19))
* Update module go.mongodb.org/mongo-driver/v2 to v2.8.1 ([8b5f7bd](https://github.com/d0ugal/slzb-exporter/commit/8b5f7bd18865c361520f26f2d00ef8e7ebd639c8))
* Update module go.mongodb.org/mongo-driver/v2 to v2.8.2 ([976ea2b](https://github.com/d0ugal/slzb-exporter/commit/976ea2baf882b427456a09b8912aeca812023537))
* Update module go.mongodb.org/mongo-driver/v2 to v2.9.0 ([cce9da4](https://github.com/d0ugal/slzb-exporter/commit/cce9da4043139125d818d107b990a3b4048ec385))
* Update module golang.org/x/crypto to v0.55.0 ([808250d](https://github.com/d0ugal/slzb-exporter/commit/808250d4101d2ac668b0f04d1e6b71e4b85f9c49))
* Update module golang.org/x/crypto to v0.56.0 ([2d37b5c](https://github.com/d0ugal/slzb-exporter/commit/2d37b5cfd7c1a4fb8633b0d44082cd0a868221e4))
* Update module golang.org/x/net to v0.58.0 ([f495cf8](https://github.com/d0ugal/slzb-exporter/commit/f495cf83f82669118694d51360a3f9f53a189434))
* Update module google.golang.org/grpc to v1.83.1 ([33f31c8](https://github.com/d0ugal/slzb-exporter/commit/33f31c89f82c4eafbf563cc0cb1e89655670763e))
* Update module google.golang.org/grpc to v1.83.2 ([602d044](https://github.com/d0ugal/slzb-exporter/commit/602d0446ac161ba32530a35398c6e242a1f503a7))
* Update opentelemetry-go monorepo to v1.46.0 ([b503e9f](https://github.com/d0ugal/slzb-exporter/commit/b503e9ff6e449a6ee9babc49fac33f1c77b1f220))
* Update opentelemetry-go-contrib monorepo to v0.71.0 ([9a433a5](https://github.com/d0ugal/slzb-exporter/commit/9a433a554b6ae17ce6a8071656f777e9f7a49f64))

## [2.16.48](https://github.com/d0ugal/slzb-exporter/compare/v2.16.47...v2.16.48) (2026-08-12)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 6ac0973 ([c323899](https://github.com/d0ugal/slzb-exporter/commit/c3238993ab899275a1b1ca2b1c13a0afd635e16a))
* Update google.golang.org/genproto/googleapis/api digest to c8921c7 ([dce8d0a](https://github.com/d0ugal/slzb-exporter/commit/dce8d0a42a9d2073cfc530db1cb3d952a1931f9b))
* Update google.golang.org/genproto/googleapis/api digest to ec0a776 ([1492741](https://github.com/d0ugal/slzb-exporter/commit/1492741984e11c3c2b270126faa400f1242aec97))
* Update google.golang.org/genproto/googleapis/rpc digest to 6ac0973 ([09127df](https://github.com/d0ugal/slzb-exporter/commit/09127dfccb7e4807c083f9fc0ee83938e7abd806))
* Update google.golang.org/genproto/googleapis/rpc digest to c8921c7 ([d86d98e](https://github.com/d0ugal/slzb-exporter/commit/d86d98e59a3cf6a2f3cea89433b6b8b92c230faf))
* Update google.golang.org/genproto/googleapis/rpc digest to ec0a776 ([3d5bfb6](https://github.com/d0ugal/slzb-exporter/commit/3d5bfb6e892606c18f16b82a9141d2b99908f7ec))
* Update module github.com/d0ugal/promexporter to v1.14.68 ([6031084](https://github.com/d0ugal/slzb-exporter/commit/6031084101d5b57c0bfdd6b19c39a406195e92b6))
* Update module github.com/grafana/pyroscope-go to v1.4.2 ([1d4ff05](https://github.com/d0ugal/slzb-exporter/commit/1d4ff05185e160c3838664483f0e3919cb977f28))
* Update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.30.0 ([b5f8394](https://github.com/d0ugal/slzb-exporter/commit/b5f83944f492c909457eb1c82e26abc73cc9968b))
* Update module github.com/klauspost/compress to v1.19.2 ([ff31644](https://github.com/d0ugal/slzb-exporter/commit/ff31644993d23c9eea0e86c4af9332f3bcbe3671))
* Update module github.com/ugorji/go/codec to v1.3.2 ([d67f927](https://github.com/d0ugal/slzb-exporter/commit/d67f9275c0daafd1c6b50c0c16a1d5d7f3f11992))
* Update module golang.org/x/arch to v0.30.0 ([b11fe67](https://github.com/d0ugal/slzb-exporter/commit/b11fe676f7088d6f72c8ce6614442aa3a49d6e25))
* Update module google.golang.org/protobuf to v1.36.12 ([e66bfbb](https://github.com/d0ugal/slzb-exporter/commit/e66bfbb876a51357628c82ccf507c38e4ab5764a))
* Update opentelemetry-go monorepo to v1.45.0 ([216928a](https://github.com/d0ugal/slzb-exporter/commit/216928a3a83649cf7a17d12fdddae03a2ebf92c3))
* Update opentelemetry-go-contrib monorepo to v0.70.0 ([c4297f1](https://github.com/d0ugal/slzb-exporter/commit/c4297f1cdaa800ae69875bbb8c4acf10372e9fe4))

## [2.16.47](https://github.com/d0ugal/slzb-exporter/compare/v2.16.46...v2.16.47) (2026-07-30)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 0afa2a6 ([31b9de9](https://github.com/d0ugal/slzb-exporter/commit/31b9de9283b3f8b6735fdb926ebb1027f93e3dee))
* Update google.golang.org/genproto/googleapis/api digest to 3fe39f3 ([2a30ebe](https://github.com/d0ugal/slzb-exporter/commit/2a30ebeff608992b771f1cf53ae44ea816fc0783))
* Update google.golang.org/genproto/googleapis/api digest to 6c54ddd ([263e03d](https://github.com/d0ugal/slzb-exporter/commit/263e03d465ca04222022cf6bbad3f61fe8f40c3e))
* Update google.golang.org/genproto/googleapis/api digest to 8efbd57 ([759e42f](https://github.com/d0ugal/slzb-exporter/commit/759e42fdad2504384c742bfab59195d3c2ddf2b9))
* Update google.golang.org/genproto/googleapis/api digest to b2f2020 ([84a8937](https://github.com/d0ugal/slzb-exporter/commit/84a89376c54c0c2928878b77f14623d80157930f))
* Update google.golang.org/genproto/googleapis/api digest to e059f2f ([0c14de7](https://github.com/d0ugal/slzb-exporter/commit/0c14de7d3b9f51d143e75a58839552a7aa417a04))
* Update google.golang.org/genproto/googleapis/rpc digest to 0afa2a6 ([6cce7e9](https://github.com/d0ugal/slzb-exporter/commit/6cce7e96272bbf6d4ffc4f66c2a27167d5d712dc))
* Update google.golang.org/genproto/googleapis/rpc digest to 3fe39f3 ([316765d](https://github.com/d0ugal/slzb-exporter/commit/316765d998692666de95088cb5c3738a7948322e))
* Update google.golang.org/genproto/googleapis/rpc digest to 6c54ddd ([99b1cfc](https://github.com/d0ugal/slzb-exporter/commit/99b1cfce51c9a147daf2cf8c8193ebca3964c8c4))
* Update google.golang.org/genproto/googleapis/rpc digest to 8efbd57 ([c9549d0](https://github.com/d0ugal/slzb-exporter/commit/c9549d0604d92d426d5c9a70d5fc9875d8b51369))
* Update google.golang.org/genproto/googleapis/rpc digest to b2f2020 ([2309b35](https://github.com/d0ugal/slzb-exporter/commit/2309b35ebd594aec661dd6d7612bdff409323b41))
* Update module github.com/bytedance/sonic/loader to v0.5.2 ([7f976bc](https://github.com/d0ugal/slzb-exporter/commit/7f976bc14a88bcdd741d04527aae08dbba7c25a9))
* Update module github.com/gabriel-vasile/mimetype to v1.4.14 ([7cd6baf](https://github.com/d0ugal/slzb-exporter/commit/7cd6bafd73e26374928fb9a936cf90444c57a71c))
* Update module github.com/gabriel-vasile/mimetype to v1.4.15 ([534c185](https://github.com/d0ugal/slzb-exporter/commit/534c185007c0a7b2998cd262e149ba7a6aa95683))
* Update module github.com/go-logr/logr to v1.4.4 ([cd234a1](https://github.com/d0ugal/slzb-exporter/commit/cd234a1b0b0696ad0169cb36c066a31704ef6400))
* Update module github.com/klauspost/compress to v1.19.1 ([fab9774](https://github.com/d0ugal/slzb-exporter/commit/fab9774450b7f0a98c02aed12e8a138496e9632a))
* Update module github.com/leodido/go-urn to v1.5.0 ([9fe3a56](https://github.com/d0ugal/slzb-exporter/commit/9fe3a5642eb0036b8189f940785519e2aeaadcd5))
* Update module github.com/mattn/go-isatty to v0.0.23 ([4557be9](https://github.com/d0ugal/slzb-exporter/commit/4557be95e1e32fec3134617c7cc7e4f4121ec926))
* Update module github.com/mattn/go-isatty to v0.0.24 ([fa6a9fc](https://github.com/d0ugal/slzb-exporter/commit/fa6a9fcf286a108d705707e32340a3845d7f919c))
* Update module github.com/prometheus/client_golang to v1.24.0 ([7f95224](https://github.com/d0ugal/slzb-exporter/commit/7f9522455c74d4e814cd04dc9be61d6625e998b4))
* Update module github.com/prometheus/client_golang to v1.24.1 ([91da954](https://github.com/d0ugal/slzb-exporter/commit/91da954c1097ffd01a1be4f0ac51f4557cb3936d))
* Update module github.com/prometheus/common to v0.70.1 ([69a11f0](https://github.com/d0ugal/slzb-exporter/commit/69a11f09a176824beb9b0e3bf22f9ea4e19104aa))
* Update module github.com/quic-go/quic-go to v0.61.0 ([e5149c5](https://github.com/d0ugal/slzb-exporter/commit/e5149c5448c2e925c6c282e8d87967fe4465b288))
* Update module go.opentelemetry.io/proto/otlp to v1.11.0 ([1db25b6](https://github.com/d0ugal/slzb-exporter/commit/1db25b67ab19bfe52661ae4bdda0db8dd71f886a))
* Update module google.golang.org/grpc to v1.83.0 ([6aae36a](https://github.com/d0ugal/slzb-exporter/commit/6aae36aa086645a9ff893f9e3f858d1a24c440cd))

## [2.16.46](https://github.com/d0ugal/slzb-exporter/compare/v2.16.45...v2.16.46) (2026-07-16)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to bcc9394 ([e436056](https://github.com/d0ugal/slzb-exporter/commit/e4360563432c51e73aeeb9802a386202cb664d93))
* Update google.golang.org/genproto/googleapis/api digest to e75dac1 ([6ebfb88](https://github.com/d0ugal/slzb-exporter/commit/6ebfb886bc8aa384846fc2e809dc4be1fdea93c5))
* Update google.golang.org/genproto/googleapis/rpc digest to e75dac1 ([b908166](https://github.com/d0ugal/slzb-exporter/commit/b90816635ca0160f9529c9eda0d8f11602e9d78f))
* Update module google.golang.org/grpc to v1.82.1 ([db41278](https://github.com/d0ugal/slzb-exporter/commit/db41278a7cd1c2129f51f78ce6bb28d631571287))

## [2.16.45](https://github.com/d0ugal/slzb-exporter/compare/v2.16.44...v2.16.45) (2026-07-14)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to f5fc221 ([14cc8ef](https://github.com/d0ugal/slzb-exporter/commit/14cc8ef9fade88dc1c23cd79a184929c61fe5254))
* Update google.golang.org/genproto/googleapis/rpc digest to f5fc221 ([6883564](https://github.com/d0ugal/slzb-exporter/commit/6883564fe9f89359153b737463a70bd31e0a97aa))
* Update module github.com/d0ugal/promexporter to v1.14.67 ([33a192b](https://github.com/d0ugal/slzb-exporter/commit/33a192b1a4da7f7c972bfaee50bf4177749ea435))

## [2.16.44](https://github.com/d0ugal/slzb-exporter/compare/v2.16.43...v2.16.44) (2026-07-10)


### Bug Fixes

* Update module github.com/grafana/pyroscope-go to v1.4.1 ([63730b6](https://github.com/d0ugal/slzb-exporter/commit/63730b6783d5641864c9e70cb7c2f31894aef7b5))
* Update module github.com/grafana/pyroscope-go/godeltaprof to v0.1.12 ([2ce2aff](https://github.com/d0ugal/slzb-exporter/commit/2ce2aff251a39c48e6dbea16714c04c4b9f690e8))
* Update module github.com/prometheus/common to v0.70.0 ([d04c6e7](https://github.com/d0ugal/slzb-exporter/commit/d04c6e7bb11f1ed6d7b51fda1152c66c98f3c349))
* Update module go.mongodb.org/mongo-driver/v2 to v2.8.0 ([e9e1986](https://github.com/d0ugal/slzb-exporter/commit/e9e19866e19e602852c24ffb28d78d2cf8f3d63a))

## [2.16.43](https://github.com/d0ugal/slzb-exporter/compare/v2.16.42...v2.16.43) (2026-07-09)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.66 ([09ed8d6](https://github.com/d0ugal/slzb-exporter/commit/09ed8d6d346342f3d4696db31d583af74920a489))
* Update module golang.org/x/arch to v0.29.0 ([e44ea2d](https://github.com/d0ugal/slzb-exporter/commit/e44ea2dc623df200b3a391226cba59398823dbb3))
* Update module golang.org/x/crypto to v0.54.0 ([d6513d1](https://github.com/d0ugal/slzb-exporter/commit/d6513d10e91befe4513de1ee71c0edfbcc33b8e0))
* Update module golang.org/x/net to v0.57.0 ([82e1b0a](https://github.com/d0ugal/slzb-exporter/commit/82e1b0aadace3475ad53b398f31cc60226b8f8a0))
* Update module golang.org/x/sys to v0.47.0 ([3af8ce3](https://github.com/d0ugal/slzb-exporter/commit/3af8ce39fe87a3e79fdbbe1f5d3fbc4587728ada))

## [2.16.42](https://github.com/d0ugal/slzb-exporter/compare/v2.16.41...v2.16.42) (2026-07-08)


### Bug Fixes

* Update go toolchain directive to v1.26.5 ([751bb0c](https://github.com/d0ugal/slzb-exporter/commit/751bb0cc4f6c0ab4195d0f964d03f58e106312c5))
* Update module github.com/d0ugal/promexporter to v1.14.65 ([82f548a](https://github.com/d0ugal/slzb-exporter/commit/82f548a4cc3e0e0511a98ad825673739c72b6cdb))

## [2.16.41](https://github.com/d0ugal/slzb-exporter/compare/v2.16.40...v2.16.41) (2026-07-07)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/rpc digest to f0a9213 ([7bae6bd](https://github.com/d0ugal/slzb-exporter/commit/7bae6bdb2567c4d50059cb6cb352e4b17f699118))
* Update module golang.org/x/text to v0.39.0 ([b339bf1](https://github.com/d0ugal/slzb-exporter/commit/b339bf1746adc4831379e62ff9b244eefa4053a3))

## [2.16.40](https://github.com/d0ugal/slzb-exporter/compare/v2.16.39...v2.16.40) (2026-07-07)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to b6c8e81 ([89446d2](https://github.com/d0ugal/slzb-exporter/commit/89446d227efc33d07bce1c5c5859dd5f57c38677))
* Update google.golang.org/genproto/googleapis/api digest to f0a9213 ([d4a20e9](https://github.com/d0ugal/slzb-exporter/commit/d4a20e99c5745debb941f4157cc6f8dbd8ae035d))

## [2.16.39](https://github.com/d0ugal/slzb-exporter/compare/v2.16.38...v2.16.39) (2026-07-05)


### Bug Fixes

* Update module github.com/grafana/pyroscope-go to v1.4.0 ([4d981fa](https://github.com/d0ugal/slzb-exporter/commit/4d981fa511fb8e7a4d9422ea26fd72e44891525d))
* Update module github.com/pelletier/go-toml/v2 to v2.4.3 ([938925d](https://github.com/d0ugal/slzb-exporter/commit/938925d46ee1566f131eb0a50367a56669fa33e9))

## [2.16.38](https://github.com/d0ugal/slzb-exporter/compare/v2.16.37...v2.16.38) (2026-07-01)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 925bb5d ([e49b6a4](https://github.com/d0ugal/slzb-exporter/commit/e49b6a4589efafbee7eb66250330cca50405aa75))
* Update google.golang.org/genproto/googleapis/rpc digest to 925bb5d ([b95baba](https://github.com/d0ugal/slzb-exporter/commit/b95babab0fa4b3ec6eb002346bc025754986cebf))
* Update module github.com/cenkalti/backoff/v5 to v7 ([08115dd](https://github.com/d0ugal/slzb-exporter/commit/08115ddc81048d5d42c2dc700e0243c2ed28af56))
* Update module github.com/klauspost/compress to v1.18.7 ([25140e7](https://github.com/d0ugal/slzb-exporter/commit/25140e70d78d9752bb37682f4bf2e9aed56fe485))
* Update module github.com/klauspost/compress to v1.19.0 ([8738056](https://github.com/d0ugal/slzb-exporter/commit/8738056b1787cc18c40989582e33f74290ba33da))
* Update module github.com/klauspost/cpuid/v2 to v2.4.0 ([52e5fb6](https://github.com/d0ugal/slzb-exporter/commit/52e5fb669093465b45c8d6697a9b9304c3f73ac8))
* Update module github.com/prometheus/procfs to v0.21.1 ([1f2a62b](https://github.com/d0ugal/slzb-exporter/commit/1f2a62b258eaa5706a1b960785b3b940418d47ff))
* Update module google.golang.org/grpc to v1.82.0 ([9a7804d](https://github.com/d0ugal/slzb-exporter/commit/9a7804dbbddf571c68185e4f65d15c8717a88909))

## [2.16.37](https://github.com/d0ugal/slzb-exporter/compare/v2.16.36...v2.16.37) (2026-06-27)


### Bug Fixes

* Update module github.com/prometheus/procfs to v0.21.0 ([3ffd9da](https://github.com/d0ugal/slzb-exporter/commit/3ffd9dac1b43ee42d07cb944f5126fe5e27a6044))

## [2.16.36](https://github.com/d0ugal/slzb-exporter/compare/v2.16.35...v2.16.36) (2026-06-24)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 1f2690b ([6f0f3aa](https://github.com/d0ugal/slzb-exporter/commit/6f0f3aa07570964072222fd45f4543cf662dc665))
* Update google.golang.org/genproto/googleapis/api digest to b703f56 ([e114f87](https://github.com/d0ugal/slzb-exporter/commit/e114f877b6c5e9642d264d22f23986cef2d38b3e))
* Update google.golang.org/genproto/googleapis/rpc digest to b703f56 ([603b35f](https://github.com/d0ugal/slzb-exporter/commit/603b35fb95062bf9bfe85eab9c029c48b0a50848))
* Update module github.com/pelletier/go-toml/v2 to v2.4.1 ([6b2286f](https://github.com/d0ugal/slzb-exporter/commit/6b2286fde1da4a992c501e48d1af7c9d640ef5da))
* Update module github.com/pelletier/go-toml/v2 to v2.4.2 ([cd9143c](https://github.com/d0ugal/slzb-exporter/commit/cd9143ceeb6b8e3a0b89b3db3bd2988e67e5eac4))

## [2.16.35](https://github.com/d0ugal/slzb-exporter/compare/v2.16.34...v2.16.35) (2026-06-19)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/rpc digest to 87f3d3e ([5c211c4](https://github.com/d0ugal/slzb-exporter/commit/5c211c442ecebaefdf0a9f1dffd36322c8675066))

## [2.16.34](https://github.com/d0ugal/slzb-exporter/compare/v2.16.33...v2.16.34) (2026-06-18)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 87f3d3e ([f3c5be9](https://github.com/d0ugal/slzb-exporter/commit/f3c5be96c4ca48c7c267988a424e9b750db156ec))

## [2.16.33](https://github.com/d0ugal/slzb-exporter/compare/v2.16.32...v2.16.33) (2026-06-18)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 62b3387 ([264529c](https://github.com/d0ugal/slzb-exporter/commit/264529c903a22afbaa9bfc2fa6ced90c294cf278))
* Update module github.com/cenkalti/backoff/v5 to v6 ([96fb087](https://github.com/d0ugal/slzb-exporter/commit/96fb08784b830dafd23f311e9ccbc86849260985))
* Update module github.com/pelletier/go-toml/v2 to v2.4.0 ([8978a5f](https://github.com/d0ugal/slzb-exporter/commit/8978a5fd8999495fb65189fe5e3ce2c909b047fe))
* Update module github.com/prometheus/common to v0.69.0 ([3c2b3a7](https://github.com/d0ugal/slzb-exporter/commit/3c2b3a7cd034cd25dad29b55bdd120d2dabbfaaf))
* Update module go.mongodb.org/mongo-driver/v2 to v2.6.1 ([0d7a508](https://github.com/d0ugal/slzb-exporter/commit/0d7a508b6c77190f07d9ae6f9f1781d0f9757ffb))
* Update module go.mongodb.org/mongo-driver/v2 to v2.7.0 ([b9c2a68](https://github.com/d0ugal/slzb-exporter/commit/b9c2a686451b135aba0c79778909b99b396071e3))

## [2.16.32](https://github.com/d0ugal/slzb-exporter/compare/v2.16.31...v2.16.32) (2026-06-16)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/rpc digest to 62b3387 ([8db1d18](https://github.com/d0ugal/slzb-exporter/commit/8db1d18c266bb82af9dbd2e2a1862512f4c88efd))

## [2.16.31](https://github.com/d0ugal/slzb-exporter/compare/v2.16.30...v2.16.31) (2026-06-12)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 4308a22 ([faa35c6](https://github.com/d0ugal/slzb-exporter/commit/faa35c62fc3f7d6f3a5eccdd7cf35ce8f9a00ea6))
* Update google.golang.org/genproto/googleapis/api digest to 7ab31c2 ([aa98ca9](https://github.com/d0ugal/slzb-exporter/commit/aa98ca924d0b9213e715c91a409edf67804b3724))
* Update google.golang.org/genproto/googleapis/rpc digest to 4308a22 ([4fac301](https://github.com/d0ugal/slzb-exporter/commit/4fac301963e93528a04342135bca66a44f451b88))
* Update google.golang.org/genproto/googleapis/rpc digest to 7ab31c2 ([b900f13](https://github.com/d0ugal/slzb-exporter/commit/b900f136c3dbb68bfecb55eb020335c0ec0663b7))
* Update module github.com/felixge/httpsnoop to v1.1.0 ([300981a](https://github.com/d0ugal/slzb-exporter/commit/300981a8ad89ea73460324f6aaec8dbc61abbdf2))
* Update module golang.org/x/arch to v0.28.0 ([bb86473](https://github.com/d0ugal/slzb-exporter/commit/bb864734f71098dd01119c51bc93d43f38b28fcb))
* Update module golang.org/x/crypto to v0.53.0 ([91f3b7c](https://github.com/d0ugal/slzb-exporter/commit/91f3b7cc9597c06389ff64cea8b52ffa3fddfbe5))
* Update module golang.org/x/net to v0.56.0 ([a3e1b7a](https://github.com/d0ugal/slzb-exporter/commit/a3e1b7a1ef92620047a4e3df287cc2187768e3ee))
* Update module golang.org/x/sys to v0.46.0 ([43b39db](https://github.com/d0ugal/slzb-exporter/commit/43b39db74c45ab49804c5c8739e2ecfd77d52b4e))
* Update module golang.org/x/text to v0.38.0 ([9f8bfa4](https://github.com/d0ugal/slzb-exporter/commit/9f8bfa4b588f03290c75054d322a1318dcafa9a5))

## [2.16.30](https://github.com/d0ugal/slzb-exporter/compare/v2.16.29...v2.16.30) (2026-06-07)


### Bug Fixes

* Update module github.com/quic-go/quic-go to v0.60.0 ([853c874](https://github.com/d0ugal/slzb-exporter/commit/853c8742c2e406ec75b46f96f25b156ded548535))

## [2.16.29](https://github.com/d0ugal/slzb-exporter/compare/v2.16.28...v2.16.29) (2026-06-05)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.64 ([b441c93](https://github.com/d0ugal/slzb-exporter/commit/b441c931ac94945c0f807ad0ec1780e7afff6d0b))

## [2.16.28](https://github.com/d0ugal/slzb-exporter/compare/v2.16.27...v2.16.28) (2026-06-04)


### Bug Fixes

* Update module github.com/bytedance/sonic to v1.15.2 ([2737291](https://github.com/d0ugal/slzb-exporter/commit/2737291289de7d43a20e92eb4900495915a17424))
* Update module github.com/d0ugal/promexporter to v1.14.63 ([4557d63](https://github.com/d0ugal/slzb-exporter/commit/4557d63580092556ae7cd185a8bfe9efb5b3a573))

## [2.16.27](https://github.com/d0ugal/slzb-exporter/compare/v2.16.26...v2.16.27) (2026-06-03)


### Bug Fixes

* Update go toolchain directive to v1.26.4 ([4c00717](https://github.com/d0ugal/slzb-exporter/commit/4c007173088fbdf7a8351529bcafcb57f01533b0))
* Update module github.com/d0ugal/promexporter to v1.14.62 ([076afa5](https://github.com/d0ugal/slzb-exporter/commit/076afa53c0319597e7d361044672a91a5ada9027))
* Update module github.com/go-playground/validator/v10 to v10.30.3 ([3efe2f0](https://github.com/d0ugal/slzb-exporter/commit/3efe2f0075a17fb9e921722200e67708a2388da6))
* Update module github.com/prometheus/common to v0.68.1 ([04391e9](https://github.com/d0ugal/slzb-exporter/commit/04391e922dc485a6176340c719ae7169ca592b1d))

## [2.16.26](https://github.com/d0ugal/slzb-exporter/compare/v2.16.25...v2.16.26) (2026-05-29)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.61 ([d75d37b](https://github.com/d0ugal/slzb-exporter/commit/d75d37b96e0ec55b6cf003d0a8d8fd8439e7c470))
* Update module github.com/prometheus/common to v0.68.0 ([86816b4](https://github.com/d0ugal/slzb-exporter/commit/86816b409dc9e7cd260cc1a0af733023d6cb3f80))

## [2.16.25](https://github.com/d0ugal/slzb-exporter/compare/v2.16.24...v2.16.25) (2026-05-28)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.60 ([4545376](https://github.com/d0ugal/slzb-exporter/commit/454537674dba7723321ce00b9d782c46dfba67c8))
* Update module github.com/grafana/pyroscope-go to v1.3.1 ([0d3e889](https://github.com/d0ugal/slzb-exporter/commit/0d3e889a9894a6870a44c706471ca3003cd6624b))
* Update opentelemetry-go monorepo to v1.44.0 ([05389cc](https://github.com/d0ugal/slzb-exporter/commit/05389cc9bc3ea9bc3e3d4b0de5bac932736c5069))
* Update opentelemetry-go-contrib monorepo to v0.69.0 ([9ac9782](https://github.com/d0ugal/slzb-exporter/commit/9ac97825772f6ff03b90266167f23a74b55e690f))

## [2.16.24](https://github.com/d0ugal/slzb-exporter/compare/v2.16.23...v2.16.24) (2026-05-27)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 0a33c5d ([8957caa](https://github.com/d0ugal/slzb-exporter/commit/8957caa345c30ed41fc911fb820fcffd87c3fca8))
* Update google.golang.org/genproto/googleapis/api digest to 3dc84a4 ([5189b55](https://github.com/d0ugal/slzb-exporter/commit/5189b559f9a5719799dfe8720bf901d644078c55))
* Update google.golang.org/genproto/googleapis/api digest to 7f3bc5b ([0bb328f](https://github.com/d0ugal/slzb-exporter/commit/0bb328f7c7b3cfe67971c4a565bc7e666eeae0cb))
* Update google.golang.org/genproto/googleapis/rpc digest to 0a33c5d ([03c4bbc](https://github.com/d0ugal/slzb-exporter/commit/03c4bbc9565e8ec0997bf4f52e009ebf08fa0958))
* Update google.golang.org/genproto/googleapis/rpc digest to 3dc84a4 ([060ba27](https://github.com/d0ugal/slzb-exporter/commit/060ba279a2fa8273c401de08aa1f87cbb4307d44))
* Update module github.com/d0ugal/promexporter to v1.14.59 ([094e507](https://github.com/d0ugal/slzb-exporter/commit/094e5077234bbd2089be16143089ff56c580eff4))

## [2.16.23](https://github.com/d0ugal/slzb-exporter/compare/v2.16.22...v2.16.23) (2026-05-22)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.58 ([fc29ae2](https://github.com/d0ugal/slzb-exporter/commit/fc29ae2d6a77ec13293f7254ee16d84cf8b63d1e))

## [2.16.22](https://github.com/d0ugal/slzb-exporter/compare/v2.16.21...v2.16.22) (2026-05-22)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.57 ([cb8a80a](https://github.com/d0ugal/slzb-exporter/commit/cb8a80aec38c9232c7ded2776a611d9c375bdc6f))
* Update module golang.org/x/crypto to v0.52.0 ([ba2e7e7](https://github.com/d0ugal/slzb-exporter/commit/ba2e7e74afac2f2f467c1b977148269cba9425cb))
* Update module golang.org/x/net to v0.55.0 ([0b44ec5](https://github.com/d0ugal/slzb-exporter/commit/0b44ec509e3a5225bfed1ddb9948841c2d157ccf))
* Update module golang.org/x/sys to v0.45.0 ([48081d1](https://github.com/d0ugal/slzb-exporter/commit/48081d149450307978a4cb876f2c979f6c85631b))

## [2.16.21](https://github.com/d0ugal/slzb-exporter/compare/v2.16.20...v2.16.21) (2026-05-19)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 037a81a ([6b7720d](https://github.com/d0ugal/slzb-exporter/commit/6b7720d0f89e4c527c23bd2e73a105ce651020f2))
* Update google.golang.org/genproto/googleapis/api digest to aa98bba ([d72586d](https://github.com/d0ugal/slzb-exporter/commit/d72586d449d5ab4d797a57f167a002ac3646c90b))
* Update google.golang.org/genproto/googleapis/rpc digest to 037a81a ([41770f6](https://github.com/d0ugal/slzb-exporter/commit/41770f66e5fc339d4cfa43c69e3d9118dec75514))
* Update google.golang.org/genproto/googleapis/rpc digest to aa98bba ([52a04c5](https://github.com/d0ugal/slzb-exporter/commit/52a04c5e517c9b072c20d1d8388593af894f778b))

## [2.16.20](https://github.com/d0ugal/slzb-exporter/compare/v2.16.19...v2.16.20) (2026-05-16)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.56 ([1d61e1d](https://github.com/d0ugal/slzb-exporter/commit/1d61e1d3f93c35e2d8e4f7293c565617124bde90))

## [2.16.19](https://github.com/d0ugal/slzb-exporter/compare/v2.16.18...v2.16.19) (2026-05-15)


### Bug Fixes

* Update module google.golang.org/grpc to v1.81.1 ([42d95aa](https://github.com/d0ugal/slzb-exporter/commit/42d95aaddac5e9e0774b421992b1ab2da6f2bffa))

## [2.16.18](https://github.com/d0ugal/slzb-exporter/compare/v2.16.17...v2.16.18) (2026-05-12)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.55 ([ca97bf6](https://github.com/d0ugal/slzb-exporter/commit/ca97bf69bdba5319fc8b66815e520b4a80c80591))

## [2.16.17](https://github.com/d0ugal/slzb-exporter/compare/v2.16.16...v2.16.17) (2026-05-11)


### Bug Fixes

* Update go toolchain directive to v1.26.3 ([5be1e43](https://github.com/d0ugal/slzb-exporter/commit/5be1e4331e23bc626dc08a6d6ff67dd3b4499402))
* Update google.golang.org/genproto/googleapis/api digest to 3700d41 ([d9159f3](https://github.com/d0ugal/slzb-exporter/commit/d9159f3d1259a170e7ff712bcad1e69766b0b537))
* Update google.golang.org/genproto/googleapis/rpc digest to 3700d41 ([64aa098](https://github.com/d0ugal/slzb-exporter/commit/64aa0989a0d3e103a32ba4037301a202428ee6eb))
* Update module github.com/d0ugal/promexporter to v1.14.51 ([8f87c83](https://github.com/d0ugal/slzb-exporter/commit/8f87c83c90e2b89698716b6c6867fdf3c4802acb))
* Update module github.com/d0ugal/promexporter to v1.14.52 ([9ea1923](https://github.com/d0ugal/slzb-exporter/commit/9ea1923a92825ec499e63b843fcadf5830572612))
* Update module github.com/d0ugal/promexporter to v1.14.53 ([8882165](https://github.com/d0ugal/slzb-exporter/commit/8882165f42dc0636f195330e62e63cd4afc431f9))
* Update module github.com/d0ugal/promexporter to v1.14.54 ([b3ff2c2](https://github.com/d0ugal/slzb-exporter/commit/b3ff2c2b06a6d84ab9d81c1b0d0251659d8aac82))
* Update module github.com/quic-go/quic-go to v0.59.1 ([489a0c1](https://github.com/d0ugal/slzb-exporter/commit/489a0c1b765ee2e577fb9c9623d85f0d3d870669))
* Update module golang.org/x/arch to v0.27.0 ([697ba47](https://github.com/d0ugal/slzb-exporter/commit/697ba47442f6c1ff00bd67f9a8df932a4ecae2e7))
* Update module golang.org/x/crypto to v0.51.0 ([ef46667](https://github.com/d0ugal/slzb-exporter/commit/ef466673c84b7672ae435763c33fccd71f86792a))
* Update module golang.org/x/net to v0.54.0 ([fa71be3](https://github.com/d0ugal/slzb-exporter/commit/fa71be3a6f0cab047a9cd60cccc92431810b555d))
* Update module golang.org/x/sys to v0.44.0 ([23d670e](https://github.com/d0ugal/slzb-exporter/commit/23d670e5a0ea8169975b1bc5a36f2ac9ff1c7348))
* Update module golang.org/x/text to v0.37.0 ([dc1182f](https://github.com/d0ugal/slzb-exporter/commit/dc1182fb441d9379d8fdb696f45986e12fa46021))

## [2.16.16](https://github.com/d0ugal/slzb-exporter/compare/v2.16.15...v2.16.16) (2026-05-06)


### Bug Fixes

* Update module github.com/grafana/pyroscope-go to v1.3.0 ([3227425](https://github.com/d0ugal/slzb-exporter/commit/3227425fc4a1231b094e87fecbf14f86b24ef6bb))
* Update module github.com/grafana/pyroscope-go/godeltaprof to v0.1.10 ([b38b495](https://github.com/d0ugal/slzb-exporter/commit/b38b495c3c46ff2ae31b8b9111363968ea4b8533))

## [2.16.15](https://github.com/d0ugal/slzb-exporter/compare/v2.16.14...v2.16.15) (2026-05-05)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.50 ([12a8bc6](https://github.com/d0ugal/slzb-exporter/commit/12a8bc698f3ac8f3e189736c712bf79c19ca3d50))

## [2.16.14](https://github.com/d0ugal/slzb-exporter/compare/v2.16.13...v2.16.14) (2026-05-04)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 60b97b3 ([cea17ed](https://github.com/d0ugal/slzb-exporter/commit/cea17ed3129555389d1e9f84e9e9cb63d5c3b66f))
* Update module github.com/d0ugal/promexporter to v1.14.49 ([28f2163](https://github.com/d0ugal/slzb-exporter/commit/28f2163fa2ba0915287be659eec61b235dd60f3c))

## [2.16.13](https://github.com/d0ugal/slzb-exporter/compare/v2.16.12...v2.16.13) (2026-05-04)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.48 ([6085d59](https://github.com/d0ugal/slzb-exporter/commit/6085d59a2e7247b0574e455ea85f72493e6b5e89))
* Update module google.golang.org/grpc to v1.81.0 ([32a1abb](https://github.com/d0ugal/slzb-exporter/commit/32a1abb50fb9803a407815bdfa03433c7c06ab66))

## [2.16.12](https://github.com/d0ugal/slzb-exporter/compare/v2.16.11...v2.16.12) (2026-05-02)


### Bug Fixes

* Update module github.com/pelletier/go-toml/v2 to v2.3.1 ([075c42e](https://github.com/d0ugal/slzb-exporter/commit/075c42ef0730bcf4bdeb3407049176a6d9029204))

## [2.16.11](https://github.com/d0ugal/slzb-exporter/compare/v2.16.10...v2.16.11) (2026-05-01)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.47 ([aeb4ced](https://github.com/d0ugal/slzb-exporter/commit/aeb4cedc1cac7a0319b0ab962be78aea46e566aa))

## [2.16.10](https://github.com/d0ugal/slzb-exporter/compare/v2.16.9...v2.16.10) (2026-04-30)


### Bug Fixes

* Update module github.com/cloudwego/base64x to v0.1.7 ([916418d](https://github.com/d0ugal/slzb-exporter/commit/916418df55a0ace7c6302e944913bb693006bdc4))
* Update module github.com/d0ugal/promexporter to v1.14.46 ([0b7cd75](https://github.com/d0ugal/slzb-exporter/commit/0b7cd750808209a03693723e0558dcef975689c9))
* Update module github.com/klauspost/compress to v1.18.6 ([0ce749a](https://github.com/d0ugal/slzb-exporter/commit/0ce749a4b575b4830b406fe521846e710b037b1d))

## [2.16.9](https://github.com/d0ugal/slzb-exporter/compare/v2.16.8...v2.16.9) (2026-04-28)


### Bug Fixes

* Update module go.mongodb.org/mongo-driver/v2 to v2.6.0 ([9cccac1](https://github.com/d0ugal/slzb-exporter/commit/9cccac136b3608bc8431dc79b67feca4c24dd0fd))

## [2.16.8](https://github.com/d0ugal/slzb-exporter/compare/v2.16.7...v2.16.8) (2026-04-27)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 7cedc36 ([360cc6c](https://github.com/d0ugal/slzb-exporter/commit/360cc6c9e13f09b3e097bea33190af5122df3dbd))
* Update module github.com/bytedance/sonic to v1.15.1 ([81bacce](https://github.com/d0ugal/slzb-exporter/commit/81bacce6a174a3928c73593e2b927a194b4ff58d))
* Update module github.com/d0ugal/promexporter to v1.14.44 ([98b1ed4](https://github.com/d0ugal/slzb-exporter/commit/98b1ed4a33a5c022e5b7b2f3415e6dc2ca529eaa))

## [2.16.7](https://github.com/d0ugal/slzb-exporter/compare/v2.16.6...v2.16.7) (2026-04-27)


### Bug Fixes

* Update module github.com/mattn/go-isatty to v0.0.22 ([db4a32d](https://github.com/d0ugal/slzb-exporter/commit/db4a32de820c1b53cf86e596e1278b40c62a4e73))
* use RELEASE_TOKEN in auto-format workflow to trigger CI ([c46d8bb](https://github.com/d0ugal/slzb-exporter/commit/c46d8bbc3daa40d4869852425ad7f8e028b5f98f))

## [2.16.6](https://github.com/d0ugal/slzb-exporter/compare/v2.16.5...v2.16.6) (2026-04-21)


### Bug Fixes

* remove trailing blank line in commits.yml ([9f90ede](https://github.com/d0ugal/slzb-exporter/commit/9f90edefbe4602ede8973caf547c51b644f79f71))
* Update module github.com/d0ugal/promexporter to v1.14.42 ([8546b06](https://github.com/d0ugal/slzb-exporter/commit/8546b06a910bd6ce60631c24a19b30dc4843025b))
* Update module github.com/d0ugal/promexporter to v1.14.43 ([7282cf9](https://github.com/d0ugal/slzb-exporter/commit/7282cf96f6db6648d739dc2424cb2e15867bb7ba))

## [2.16.5](https://github.com/d0ugal/slzb-exporter/compare/v2.16.4...v2.16.5) (2026-04-21)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to e10c466 ([d93098a](https://github.com/d0ugal/slzb-exporter/commit/d93098a923a827a5fa0ac775764444ef4d3af9ed))
* Update google.golang.org/genproto/googleapis/rpc digest to e10c466 ([d40eb3f](https://github.com/d0ugal/slzb-exporter/commit/d40eb3f1b323188936aaa4ebe0d513bd742ea551))

## [2.16.4](https://github.com/d0ugal/slzb-exporter/compare/v2.16.3...v2.16.4) (2026-04-17)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.41 ([897a819](https://github.com/d0ugal/slzb-exporter/commit/897a81910c229d188aa9c61fb92f54c46f692913))

## [2.16.3](https://github.com/d0ugal/slzb-exporter/compare/v2.16.2...v2.16.3) (2026-04-16)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 85fdc51 ([d312a6f](https://github.com/d0ugal/slzb-exporter/commit/d312a6ff018262b1c4ff7bbfdc6390edce7d2305))
* Update google.golang.org/genproto/googleapis/api digest to afd174a ([87c55ba](https://github.com/d0ugal/slzb-exporter/commit/87c55baac6efe58e1fc11246ca4d8e735ab15a19))
* Update google.golang.org/genproto/googleapis/rpc digest to afd174a ([ba4b919](https://github.com/d0ugal/slzb-exporter/commit/ba4b9199f9816c0386d03d1a1566bf6f49416221))
* Update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.29.0 ([ceb03ae](https://github.com/d0ugal/slzb-exporter/commit/ceb03ae820e9f2aec593a47f0950ff1a4270bf74))
* Update module go.mongodb.org/mongo-driver/v2 to v2.5.1 ([d9f6ef4](https://github.com/d0ugal/slzb-exporter/commit/d9f6ef46fae0e596b443bfd8ecd9d71a4b84b932))

## [2.16.2](https://github.com/d0ugal/slzb-exporter/compare/v2.16.1...v2.16.2) (2026-04-11)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.40 ([8e7e306](https://github.com/d0ugal/slzb-exporter/commit/8e7e306d5d186824310380da007c08e143fd063e))

## [2.16.1](https://github.com/d0ugal/slzb-exporter/compare/v2.16.0...v2.16.1) (2026-04-10)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.39 ([d7870fd](https://github.com/d0ugal/slzb-exporter/commit/d7870fd84e28708d3761501cff0ea35a9a658f27))
* Update module golang.org/x/arch to v0.26.0 ([629e9a6](https://github.com/d0ugal/slzb-exporter/commit/629e9a6178aa43eb46c8eefddca4a02cd28adcce))

## [2.16.0](https://github.com/d0ugal/slzb-exporter/compare/v2.15.41...v2.16.0) (2026-04-10)


### Features

* add WiFi RSSI metric and fix duplicate collectDeviceInfo call ([f3cccc8](https://github.com/d0ugal/slzb-exporter/commit/f3cccc8c11c1a31212fd90723763d071ee1ce269))


### Bug Fixes

* add blank lines to satisfy wsl_v5 linter ([b9237de](https://github.com/d0ugal/slzb-exporter/commit/b9237def8db9b8c06d4b8fea790cc970de2b8f38))
* Update module github.com/d0ugal/promexporter to v1.14.38 ([dd46b0f](https://github.com/d0ugal/slzb-exporter/commit/dd46b0fc66d5dc639c523c905f77701ffff884ac))
* Update module golang.org/x/net to v0.53.0 ([e529c36](https://github.com/d0ugal/slzb-exporter/commit/e529c36929a8fbf5270713559ca6cd87af716112))

## [2.15.41](https://github.com/d0ugal/slzb-exporter/compare/v2.15.40...v2.15.41) (2026-04-09)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.37 ([3e438ba](https://github.com/d0ugal/slzb-exporter/commit/3e438ba6561ce807cc6b2e310eda8d573daf1c32))
* Update module golang.org/x/crypto to v0.50.0 ([c9e478c](https://github.com/d0ugal/slzb-exporter/commit/c9e478c2db9183629e300e7651d1cc006d4de7e7))

## [2.15.40](https://github.com/d0ugal/slzb-exporter/compare/v2.15.39...v2.15.40) (2026-04-08)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.36 ([b32b512](https://github.com/d0ugal/slzb-exporter/commit/b32b51244798a0f16cb32a855b42021a5cd3b9c5))
* Update module github.com/mattn/go-isatty to v0.0.21 ([8cfae0c](https://github.com/d0ugal/slzb-exporter/commit/8cfae0c7e85b160ad539448723dbbca2dd94725c))
* Update module golang.org/x/sys to v0.43.0 ([bbe20e3](https://github.com/d0ugal/slzb-exporter/commit/bbe20e3f6e9cc73ebf2f4c50dcf9a3953897fc4c))

## [2.15.39](https://github.com/d0ugal/slzb-exporter/compare/v2.15.38...v2.15.39) (2026-04-08)


### Bug Fixes

* Update dependency go to v1.26.2 ([7c85e08](https://github.com/d0ugal/slzb-exporter/commit/7c85e08309cce0bb24257b28c61ec461f36a2ccd))

## [2.15.38](https://github.com/d0ugal/slzb-exporter/compare/v2.15.37...v2.15.38) (2026-04-07)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.35 ([6ccf68f](https://github.com/d0ugal/slzb-exporter/commit/6ccf68f508d5c7ea985fee2af7e2d9e9dcbbc3ba))

## [2.15.37](https://github.com/d0ugal/slzb-exporter/compare/v2.15.36...v2.15.37) (2026-04-07)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.34 ([a4b574f](https://github.com/d0ugal/slzb-exporter/commit/a4b574f733dd08adbeb4b11754e153d16108e03b))
* Update opentelemetry-go-contrib monorepo to v0.68.0 ([68c1dac](https://github.com/d0ugal/slzb-exporter/commit/68c1dacb72c6cb3114782f708ac3cbc39327ae77))

## [2.15.36](https://github.com/d0ugal/slzb-exporter/compare/v2.15.35...v2.15.36) (2026-04-07)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 6f92a3b ([eca6aa8](https://github.com/d0ugal/slzb-exporter/commit/eca6aa85c629eeb9b1b1972ef9ba6f217837e562))
* Update google.golang.org/genproto/googleapis/api digest to 8fb7ec1 ([cf5ef9b](https://github.com/d0ugal/slzb-exporter/commit/cf5ef9bcddf6a9035e10cde2c528f3e9b9487060))
* Update google.golang.org/genproto/googleapis/rpc digest to 6f92a3b ([3974757](https://github.com/d0ugal/slzb-exporter/commit/39747575c4e808aa2a1082dfae41986f71c4ca01))

## [2.15.35](https://github.com/d0ugal/slzb-exporter/compare/v2.15.34...v2.15.35) (2026-04-04)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.33 ([1bee455](https://github.com/d0ugal/slzb-exporter/commit/1bee455ea8b487015691e39925f6e5f386192e08))

## [2.15.34](https://github.com/d0ugal/slzb-exporter/compare/v2.15.33...v2.15.34) (2026-04-03)


### Bug Fixes

* Update opentelemetry-go monorepo to v1.43.0 ([c7724c5](https://github.com/d0ugal/slzb-exporter/commit/c7724c57f53f5e06573e315ee41f28658ade70f6))

## [2.15.33](https://github.com/d0ugal/slzb-exporter/compare/v2.15.32...v2.15.33) (2026-04-02)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.32 ([e07737f](https://github.com/d0ugal/slzb-exporter/commit/e07737f525a5eb674845cc776394e0016bd3e4c5))

## [2.15.32](https://github.com/d0ugal/slzb-exporter/compare/v2.15.31...v2.15.32) (2026-04-01)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 9d38bb4 ([87b09da](https://github.com/d0ugal/slzb-exporter/commit/87b09da0c8765c38f93a4bc84da0e9c9ae810811))
* Update google.golang.org/genproto/googleapis/api digest to f93e5f3 ([95ef339](https://github.com/d0ugal/slzb-exporter/commit/95ef33936bb438d9f6e0a53026d3faeb64de49bc))
* Update google.golang.org/genproto/googleapis/rpc digest to 9d38bb4 ([07c8a8b](https://github.com/d0ugal/slzb-exporter/commit/07c8a8b0fa0ea498b87cb6ab4625a974145f4ae3))
* Update module google.golang.org/grpc to v1.80.0 ([312dc8f](https://github.com/d0ugal/slzb-exporter/commit/312dc8fd0c7fe8a13c0546c11f90ece0289c1536))

## [2.15.31](https://github.com/d0ugal/slzb-exporter/compare/v2.15.30...v2.15.31) (2026-03-31)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.31 ([d96d938](https://github.com/d0ugal/slzb-exporter/commit/d96d9388133785d2da9288428d9ce6f25155b41d))

## [2.15.30](https://github.com/d0ugal/slzb-exporter/compare/v2.15.29...v2.15.30) (2026-03-31)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to d5a96ad ([23447ae](https://github.com/d0ugal/slzb-exporter/commit/23447ae9d025433104bf3c1ebbffe7eca18edfbc))
* Update google.golang.org/genproto/googleapis/rpc digest to d5a96ad ([de38aa9](https://github.com/d0ugal/slzb-exporter/commit/de38aa977845af5e709f3c49289980cdee3db3ad))
* Update module github.com/d0ugal/promexporter to v1.14.30 ([2da49fa](https://github.com/d0ugal/slzb-exporter/commit/2da49fa06a84bbfdd97b03841058960947eeca89))
* Update module github.com/go-playground/validator/v10 to v10.30.2 ([1248e61](https://github.com/d0ugal/slzb-exporter/commit/1248e617edb9b71c5a46d4f7b77ef30eb49b6310))

## [2.15.29](https://github.com/d0ugal/slzb-exporter/compare/v2.15.28...v2.15.29) (2026-03-28)


### Bug Fixes

* Update module github.com/bytedance/sonic/loader to v0.5.1 ([5fcb56e](https://github.com/d0ugal/slzb-exporter/commit/5fcb56e9a6a5eff0ef714563cd831f97822e3888))
* Update module github.com/d0ugal/promexporter to v1.14.29 ([666fd0d](https://github.com/d0ugal/slzb-exporter/commit/666fd0dcaf8c74000810a8dfdd3641d4b7f326cf))
* Update module github.com/gin-contrib/sse to v1.1.1 ([3aa1601](https://github.com/d0ugal/slzb-exporter/commit/3aa16015655b1bab69f0d0f6fd20de4f6e0fe8f6))

## [2.15.28](https://github.com/d0ugal/slzb-exporter/compare/v2.15.27...v2.15.28) (2026-03-26)


### Bug Fixes

* Update module github.com/grafana/pyroscope-go to v1.2.8 ([69c2c36](https://github.com/d0ugal/slzb-exporter/commit/69c2c36eb2ff6e0e1cc107b90b2f348c10fb5855))

## [2.15.27](https://github.com/d0ugal/slzb-exporter/compare/v2.15.26...v2.15.27) (2026-03-25)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.28 ([a2d500e](https://github.com/d0ugal/slzb-exporter/commit/a2d500e21fd21415a442ad540e2d951b03f75b05))

## [2.15.26](https://github.com/d0ugal/slzb-exporter/compare/v2.15.25...v2.15.26) (2026-03-24)


### Bug Fixes

* Update module github.com/pelletier/go-toml/v2 to v2.3.0 ([f677c32](https://github.com/d0ugal/slzb-exporter/commit/f677c32f86158bed86c195ead82b4f3155143474))

## [2.15.25](https://github.com/d0ugal/slzb-exporter/compare/v2.15.24...v2.15.25) (2026-03-23)


### Bug Fixes

* Update dependency go to v1.26.0 ([b275960](https://github.com/d0ugal/slzb-exporter/commit/b27596027819f96d59f4128d098a8ce0683d1325))
* Update dependency go to v1.26.1 ([4b387df](https://github.com/d0ugal/slzb-exporter/commit/4b387df00f58c117c0d56eb7f156e004da3b9bf2))
* Update google.golang.org/genproto/googleapis/api digest to 0b37fe3 ([cea400f](https://github.com/d0ugal/slzb-exporter/commit/cea400f1a01f37839fd69d20a9d9013ecd091502))
* Update google.golang.org/genproto/googleapis/api digest to 2f722ef ([db3a626](https://github.com/d0ugal/slzb-exporter/commit/db3a62678b5dbfb62b22d7738f262cb31413be3b))
* Update google.golang.org/genproto/googleapis/api digest to 42d3e9b ([bde1779](https://github.com/d0ugal/slzb-exporter/commit/bde17796b17275339ab853f7354ff3db6c8056c9))
* Update google.golang.org/genproto/googleapis/api digest to 4cfbd41 ([af2a888](https://github.com/d0ugal/slzb-exporter/commit/af2a888080db3b02137831c09bce43c14fc99bab))
* Update google.golang.org/genproto/googleapis/api digest to 84a4fc4 ([d7894aa](https://github.com/d0ugal/slzb-exporter/commit/d7894aa94596c2a995a17e556c9048a91d0964c2))
* Update google.golang.org/genproto/googleapis/api digest to a2cb227 ([059a840](https://github.com/d0ugal/slzb-exporter/commit/059a840d37201f26116cbd2242e48d62291959fc))
* Update google.golang.org/genproto/googleapis/api digest to a57be14 ([a277130](https://github.com/d0ugal/slzb-exporter/commit/a2771303138537fad269536e61bde305ca0ee13f))
* Update google.golang.org/genproto/googleapis/api digest to d00831a ([ecc516b](https://github.com/d0ugal/slzb-exporter/commit/ecc516b5492057d65ebc99079f7e6cbaa8849ccf))
* Update google.golang.org/genproto/googleapis/api digest to e3a33c9 ([0cc945d](https://github.com/d0ugal/slzb-exporter/commit/0cc945dc6e4d80998bb0992f44235568975789af))
* Update google.golang.org/genproto/googleapis/api digest to e463d84 ([4e15e10](https://github.com/d0ugal/slzb-exporter/commit/4e15e10fcd94da4fa9d74bafa087c0af3d4dcd44))
* Update google.golang.org/genproto/googleapis/rpc digest to 0b37fe3 ([15d54df](https://github.com/d0ugal/slzb-exporter/commit/15d54df27879b0d2e9215ab0a19fc50b9feb4f7a))
* Update google.golang.org/genproto/googleapis/rpc digest to 2f722ef ([f201111](https://github.com/d0ugal/slzb-exporter/commit/f201111c654f4db115bdfb1b2975feff9471e16e))
* Update google.golang.org/genproto/googleapis/rpc digest to 42d3e9b ([e4fbb33](https://github.com/d0ugal/slzb-exporter/commit/e4fbb33c24dec04760fd3717a482ef8d22c6d10e))
* Update google.golang.org/genproto/googleapis/rpc digest to 4cfbd41 ([5a7b038](https://github.com/d0ugal/slzb-exporter/commit/5a7b03847f7dee6a8ffefad57c80067a1c8c233c))
* Update google.golang.org/genproto/googleapis/rpc digest to 84a4fc4 ([857a0ad](https://github.com/d0ugal/slzb-exporter/commit/857a0adb6073377ad278d46f1d59529fab1cad25))
* Update google.golang.org/genproto/googleapis/rpc digest to a57be14 ([8577ff5](https://github.com/d0ugal/slzb-exporter/commit/8577ff58014a1c5de819a58497d85f9af77f33d2))
* Update google.golang.org/genproto/googleapis/rpc digest to d00831a ([eed9c61](https://github.com/d0ugal/slzb-exporter/commit/eed9c616419293bf2246ed857ee5f10bbbdd98b8))
* Update module github.com/bytedance/gopkg to v0.1.4 ([27603e3](https://github.com/d0ugal/slzb-exporter/commit/27603e3d8ac742989280732ac2d741cf851c6c9d))
* Update module github.com/d0ugal/promexporter to v1.14.27 ([5ed627e](https://github.com/d0ugal/slzb-exporter/commit/5ed627ee6b136dced4eedced60005f9dc51f56b8))
* Update module github.com/gin-gonic/gin to v1.12.0 ([4705d41](https://github.com/d0ugal/slzb-exporter/commit/4705d4135728c8f342a4aa592764da23b4667e29))
* Update module github.com/goccy/go-json to v0.10.6 ([dc08828](https://github.com/d0ugal/slzb-exporter/commit/dc08828400d301c2f3cea5e320bcf5ade1566179))
* Update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.27.8 ([6219e9f](https://github.com/d0ugal/slzb-exporter/commit/6219e9fe4da4feeb57be504e82c82e8cfde3558a))
* Update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.28.0 ([70abb09](https://github.com/d0ugal/slzb-exporter/commit/70abb09891cb6b41ab962efe7a7d97dc2bb92367))
* Update module github.com/klauspost/compress to v1.18.4 ([9fd27fe](https://github.com/d0ugal/slzb-exporter/commit/9fd27fe7a3afccd85c3db841ccc648b7eb6d0923))
* Update module github.com/klauspost/compress to v1.18.5 ([dd3d878](https://github.com/d0ugal/slzb-exporter/commit/dd3d8781de3761a5379883933d9e6f2772df93a4))
* Update module github.com/prometheus/procfs to v0.20.0 ([dbfcce4](https://github.com/d0ugal/slzb-exporter/commit/dbfcce46747b1815f994e0cca4045c089629bd6c))
* Update module github.com/prometheus/procfs to v0.20.1 ([3e2337c](https://github.com/d0ugal/slzb-exporter/commit/3e2337cc1c3b45d8f1788a15712c912be48f0b79))
* Update module go.opentelemetry.io/proto/otlp to v1.10.0 ([c97ed33](https://github.com/d0ugal/slzb-exporter/commit/c97ed3399ab9efc9e1cdc2583505034d21cd142f))
* Update module go.yaml.in/yaml/v2 to v2.4.4 ([6430719](https://github.com/d0ugal/slzb-exporter/commit/6430719ec194c3abeb508230ed2d86da20f12b0e))
* Update module golang.org/x/arch to v0.24.0 ([41fe113](https://github.com/d0ugal/slzb-exporter/commit/41fe1135feaf039cf94f0cafa3ddc098b28552bd))
* Update module golang.org/x/arch to v0.25.0 ([92c966c](https://github.com/d0ugal/slzb-exporter/commit/92c966c528e8fa7ea8982585d36ede8909deb1b9))
* Update module golang.org/x/crypto to v0.48.0 ([3f8a466](https://github.com/d0ugal/slzb-exporter/commit/3f8a46676eb433cfc7f271e111ade046a430261e))
* Update module golang.org/x/crypto to v0.49.0 ([bb1eb9f](https://github.com/d0ugal/slzb-exporter/commit/bb1eb9fe172e97a67ee8386464ff00dfc905af81))
* Update module golang.org/x/net to v0.50.0 ([f5945a2](https://github.com/d0ugal/slzb-exporter/commit/f5945a2f492da1b61b619a99fbcfae53386a1ca8))
* Update module golang.org/x/net to v0.51.0 ([3598bf4](https://github.com/d0ugal/slzb-exporter/commit/3598bf4caa39fd7ba88e95237418924725e6189b))
* Update module golang.org/x/net to v0.52.0 ([0067209](https://github.com/d0ugal/slzb-exporter/commit/00672097301a9ea2104d1fd73c7886ab6aac142c))
* Update module golang.org/x/sys to v0.41.0 ([9e8680c](https://github.com/d0ugal/slzb-exporter/commit/9e8680c23c8065c01234b2d9380edccd0f870e60))
* Update module golang.org/x/sys to v0.42.0 ([b213092](https://github.com/d0ugal/slzb-exporter/commit/b2130925fff4c3216bb53f243967822631d25742))
* Update module golang.org/x/text to v0.35.0 ([3128cb1](https://github.com/d0ugal/slzb-exporter/commit/3128cb15d2534e006ff2b6c9b41d75153096a59a))
* Update module google.golang.org/grpc to v1.79.0 ([5434b98](https://github.com/d0ugal/slzb-exporter/commit/5434b98f93c05a0c529af61b72c1b1ab18edd908))
* Update module google.golang.org/grpc to v1.79.1 ([1668faf](https://github.com/d0ugal/slzb-exporter/commit/1668faf3a83c02b9187bf436cf0241b8a6d708fd))
* Update module google.golang.org/grpc to v1.79.2 ([e3fcee1](https://github.com/d0ugal/slzb-exporter/commit/e3fcee16fe4294d806bf0480f28eddefa92e1d10))
* Update module google.golang.org/grpc to v1.79.3 ([970002a](https://github.com/d0ugal/slzb-exporter/commit/970002a75e0b5a4df3b347196a1d2cfb5be95a22))
* Update opentelemetry-go monorepo to v1.41.0 ([6260627](https://github.com/d0ugal/slzb-exporter/commit/62606276ee0ed7c271cacdfbd168e3758de8d456))
* Update opentelemetry-go monorepo to v1.42.0 ([e06b130](https://github.com/d0ugal/slzb-exporter/commit/e06b1306439d62fcd7b3b9736e19bed7cfe09a8e))
* Update opentelemetry-go-contrib monorepo to v0.66.0 ([1c9a981](https://github.com/d0ugal/slzb-exporter/commit/1c9a981d84fb2b4b54996577b7c3796b95ef473e))
* Update opentelemetry-go-contrib monorepo to v0.67.0 ([1a9096b](https://github.com/d0ugal/slzb-exporter/commit/1a9096b96378d8563c490a8af235fd9ff65b1c74))

## [2.15.24](https://github.com/d0ugal/slzb-exporter/compare/v2.15.23...v2.15.24) (2026-02-06)


### Bug Fixes

* Update dependency go to v1.25.7 ([c1f0b89](https://github.com/d0ugal/slzb-exporter/commit/c1f0b89ae5e16e17a83b7a83b25b67e35542f146))
* Update google.golang.org/genproto/googleapis/api digest to 546029d ([37fd7e0](https://github.com/d0ugal/slzb-exporter/commit/37fd7e0f8161a22ecf6103a685d0e48eb1dc428a))
* Update google.golang.org/genproto/googleapis/api digest to 8636f87 ([bdb6a76](https://github.com/d0ugal/slzb-exporter/commit/bdb6a76aa643e589dc947b1a3db183c9057b3a23))
* Update google.golang.org/genproto/googleapis/api digest to ce8ad4c ([6ed13e1](https://github.com/d0ugal/slzb-exporter/commit/6ed13e1572816ad83a180abdaab4497f538265cf))
* Update google.golang.org/genproto/googleapis/api digest to d11affd ([8b5f01a](https://github.com/d0ugal/slzb-exporter/commit/8b5f01aa2121cd21c255091dafc890cce459d2c3))
* Update google.golang.org/genproto/googleapis/rpc digest to 546029d ([42b6128](https://github.com/d0ugal/slzb-exporter/commit/42b6128dd448395dca7216332fdcd4b53bc37ac6))
* Update google.golang.org/genproto/googleapis/rpc digest to 8636f87 ([8ad9953](https://github.com/d0ugal/slzb-exporter/commit/8ad9953e4cc6ac179d1e245e0d86075567acf74e))
* Update google.golang.org/genproto/googleapis/rpc digest to ce8ad4c ([7bce02a](https://github.com/d0ugal/slzb-exporter/commit/7bce02ae8b3d0bbb64c73b8baa0534063a7678f4))
* Update google.golang.org/genproto/googleapis/rpc digest to d11affd ([5335eb1](https://github.com/d0ugal/slzb-exporter/commit/5335eb19392df51d3f78db542a436657e4bb9f73))
* Update module github.com/d0ugal/promexporter to v1.14.25 ([bb29b32](https://github.com/d0ugal/slzb-exporter/commit/bb29b3293da884e7155886be424e4fd313213158))
* Update module github.com/d0ugal/promexporter to v1.14.26 ([143eeba](https://github.com/d0ugal/slzb-exporter/commit/143eebaecbb1d4708d1d5fcc57d433d3856f5b28))
* Update module github.com/d0ugal/promexporter to v2 ([1999186](https://github.com/d0ugal/slzb-exporter/commit/1999186f5830694568a8e711d6d5af4267da9ff1))
* Update module github.com/gabriel-vasile/mimetype to v1.4.13 ([7a2abe3](https://github.com/d0ugal/slzb-exporter/commit/7a2abe34704442ec811b270a10d798e3f0df15a3))
* Update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.27.6 ([b4c320c](https://github.com/d0ugal/slzb-exporter/commit/b4c320c9cae353ea4e053e21e96f3304aa44eed5))
* Update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.27.7 ([f1efe16](https://github.com/d0ugal/slzb-exporter/commit/f1efe165b4adc7827296f0d8c6bbf5b8f9e0bfbe))
* Update opentelemetry-go monorepo to v1.40.0 ([52e32e3](https://github.com/d0ugal/slzb-exporter/commit/52e32e315196aa8fac4b431a9580706db6c48d22))
* Update opentelemetry-go-contrib monorepo to v0.65.0 ([aaef250](https://github.com/d0ugal/slzb-exporter/commit/aaef250879f7bbe9a91c3c140f78efc4d0192b74))

## [2.15.23](https://github.com/d0ugal/slzb-exporter/compare/v2.15.22...v2.15.23) (2026-01-23)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 409b4a9 ([dd18847](https://github.com/d0ugal/slzb-exporter/commit/dd18847e6ba2dc23065420d664e960005d1901a4))
* Update google.golang.org/genproto/googleapis/api digest to 8e98ce8 ([f3b1071](https://github.com/d0ugal/slzb-exporter/commit/f3b1071f777a9861ef02e760f4ea98d34cf5f970))
* Update google.golang.org/genproto/googleapis/api digest to b8f7ae3 ([529b008](https://github.com/d0ugal/slzb-exporter/commit/529b008aaff9f2a45c8136132104536b9a5bc173))
* Update google.golang.org/genproto/googleapis/rpc digest to 409b4a9 ([c971663](https://github.com/d0ugal/slzb-exporter/commit/c9716634572a42b81ec6e13121211cd67968db8c))
* Update google.golang.org/genproto/googleapis/rpc digest to 8e98ce8 ([0cd8b1d](https://github.com/d0ugal/slzb-exporter/commit/0cd8b1d529727deec3f57929d704b038a1e120a1))
* Update google.golang.org/genproto/googleapis/rpc digest to b8f7ae3 ([c32d977](https://github.com/d0ugal/slzb-exporter/commit/c32d977c948c3f30b07a90a7c55494ceca39d5b3))
* Update module github.com/bytedance/sonic to v1.15.0 ([79432f8](https://github.com/d0ugal/slzb-exporter/commit/79432f886cf340b76e3e24e2836b5fc1a18871cf))
* Update module github.com/bytedance/sonic/loader to v0.5.0 ([5a8e447](https://github.com/d0ugal/slzb-exporter/commit/5a8e447140f408b9cecc3c7b3e5891f9ec2ddf9c))
* Update module github.com/d0ugal/promexporter to v1.14.22 ([a562265](https://github.com/d0ugal/slzb-exporter/commit/a5622651fa5d0794fab76f7cafe8abc07587f325))
* Update module github.com/d0ugal/promexporter to v1.14.23 ([a24c154](https://github.com/d0ugal/slzb-exporter/commit/a24c154748fb4bb9b630bf5a3a9968f2ee7b10ea))
* Update module github.com/d0ugal/promexporter to v1.14.24 ([f1d5386](https://github.com/d0ugal/slzb-exporter/commit/f1d53867065dff66b64c26cd9ce415e178753fcd))
* Update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.27.5 ([cacf76d](https://github.com/d0ugal/slzb-exporter/commit/cacf76da35fd724678173304a62a5d8b40d8ff66))

## [2.15.22](https://github.com/d0ugal/slzb-exporter/compare/v2.15.21...v2.15.22) (2026-01-17)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.21 ([8c849b6](https://github.com/d0ugal/slzb-exporter/commit/8c849b6ce8dcd00994082dcf95ed94e9ab1a5a34))

## [2.15.21](https://github.com/d0ugal/slzb-exporter/compare/v2.15.20...v2.15.21) (2026-01-16)


### Bug Fixes

* Update dependency go to v1.25.6 ([84cbd95](https://github.com/d0ugal/slzb-exporter/commit/84cbd95b8570eca6d6da8ef43fd1e55fdd375722))
* Update module github.com/klauspost/compress to v1.18.3 ([266ce79](https://github.com/d0ugal/slzb-exporter/commit/266ce79fa98db969c1f19ff3c81fd3397a612f52))

## [2.15.20](https://github.com/d0ugal/slzb-exporter/compare/v2.15.19...v2.15.20) (2026-01-14)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 3f89685 ([37da885](https://github.com/d0ugal/slzb-exporter/commit/37da885533e3f9ff5f5a702351293edad8b5eff5))
* Update google.golang.org/genproto/googleapis/api digest to 99fd39f ([bfcc5d3](https://github.com/d0ugal/slzb-exporter/commit/bfcc5d32cb50987f102ce1bc0b00dcec2eb3f066))
* Update google.golang.org/genproto/googleapis/rpc digest to 3f89685 ([c2aa5cf](https://github.com/d0ugal/slzb-exporter/commit/c2aa5cf1b1336b11108d32b78f31bfedde5e0b56))
* Update google.golang.org/genproto/googleapis/rpc digest to 99fd39f ([c8a05fe](https://github.com/d0ugal/slzb-exporter/commit/c8a05fe02ecf99aca70fb06b2a2e09c29c8f503f))
* Update module github.com/d0ugal/promexporter to v1.14.18 ([ca60d87](https://github.com/d0ugal/slzb-exporter/commit/ca60d87551149a54e0067c162af735b480df2b14))
* Update module github.com/d0ugal/promexporter to v1.14.19 ([373fd85](https://github.com/d0ugal/slzb-exporter/commit/373fd85cf51b937dcdb265d50ad65e13dd9ee68a))
* Update module github.com/d0ugal/promexporter to v1.14.20 ([0070aa4](https://github.com/d0ugal/slzb-exporter/commit/0070aa4368286a584fa05b918be5b8227bcc6803))
* Update module golang.org/x/crypto to v0.47.0 ([5ed3a1f](https://github.com/d0ugal/slzb-exporter/commit/5ed3a1f7b15096e071a303ce5c6c03a2bbd77405))

## [2.15.19](https://github.com/d0ugal/slzb-exporter/compare/v2.15.18...v2.15.19) (2026-01-11)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.16 ([5f2e3d3](https://github.com/d0ugal/slzb-exporter/commit/5f2e3d353d0ee96eb9bccb664ab2dfcd4390469f))
* Update module github.com/d0ugal/promexporter to v1.14.17 ([3666389](https://github.com/d0ugal/slzb-exporter/commit/3666389780c11accf094970ea845bba88d4a171f))
* Update module github.com/quic-go/quic-go to v0.59.0 ([254b7c4](https://github.com/d0ugal/slzb-exporter/commit/254b7c41111f7bcfb99f848086954c3ea5faef07))
* Update module golang.org/x/text to v0.33.0 ([3083d32](https://github.com/d0ugal/slzb-exporter/commit/3083d32f6ec6f705eb31c1911b36c889ec5a88b0))

## [2.15.18](https://github.com/d0ugal/slzb-exporter/compare/v2.15.17...v2.15.18) (2026-01-08)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.15 ([25d7acb](https://github.com/d0ugal/slzb-exporter/commit/25d7acb6f16325dc6aa790945d563708c95a2a30))

## [2.15.17](https://github.com/d0ugal/slzb-exporter/compare/v2.15.16...v2.15.17) (2026-01-08)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.14 ([06aa6c8](https://github.com/d0ugal/slzb-exporter/commit/06aa6c8bd46a4eeea533202cb77742be979e3574))
* Update module golang.org/x/sys to v0.40.0 ([435a29a](https://github.com/d0ugal/slzb-exporter/commit/435a29a0f28fbdc851fbf82c717d99c3f303d352))

## [2.15.16](https://github.com/d0ugal/slzb-exporter/compare/v2.15.15...v2.15.16) (2026-01-08)


### Bug Fixes

* Update module github.com/goccy/go-yaml to v1.19.2 ([bd9c42d](https://github.com/d0ugal/slzb-exporter/commit/bd9c42d703022566b0689d429d8e251992aecb2a))

## [2.15.15](https://github.com/d0ugal/slzb-exporter/compare/v2.15.14...v2.15.15) (2026-01-06)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.13 ([71b5f05](https://github.com/d0ugal/slzb-exporter/commit/71b5f05cac58f626bd0406eb474b30e491935132))
* Update module github.com/prometheus/common to v0.67.5 ([e2174f8](https://github.com/d0ugal/slzb-exporter/commit/e2174f85887813294211ae118e956ec07f9fb1a8))

## [2.15.14](https://github.com/d0ugal/slzb-exporter/compare/v2.15.13...v2.15.14) (2025-12-27)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.12 ([0fa3d4e](https://github.com/d0ugal/slzb-exporter/commit/0fa3d4ebcc524727930038e6d605be3da2b9e5a7))
* Update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.27.4 ([aec98d0](https://github.com/d0ugal/slzb-exporter/commit/aec98d014e5f0161930b5558e80779547e74efce))

## [2.15.13](https://github.com/d0ugal/slzb-exporter/compare/v2.15.12...v2.15.13) (2025-12-24)


### Bug Fixes

* Update module github.com/go-playground/validator/v10 to v10.30.1 ([1367093](https://github.com/d0ugal/slzb-exporter/commit/1367093beda9e90dc4b7807881d2dddd266804c9))

## [2.15.12](https://github.com/d0ugal/slzb-exporter/compare/v2.15.11...v2.15.12) (2025-12-23)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.11 ([8a2a765](https://github.com/d0ugal/slzb-exporter/commit/8a2a765d1b22b9715b54aad605569301286e9b39))

## [2.15.11](https://github.com/d0ugal/slzb-exporter/compare/v2.15.10...v2.15.11) (2025-12-23)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.10 ([85b2cae](https://github.com/d0ugal/slzb-exporter/commit/85b2cae65232ef6db0473164bd7a878ab60905bf))
* Update module google.golang.org/grpc to v1.78.0 ([40a07b7](https://github.com/d0ugal/slzb-exporter/commit/40a07b74b1a2f448d3c2ccef1a77685c92af1d7d))

## [2.15.10](https://github.com/d0ugal/slzb-exporter/compare/v2.15.9...v2.15.10) (2025-12-23)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 0a764e5 ([3675bc1](https://github.com/d0ugal/slzb-exporter/commit/3675bc192b53c9b4f30a1446f6a71873b4893ed7))
* Update google.golang.org/genproto/googleapis/rpc digest to 0a764e5 ([23123e5](https://github.com/d0ugal/slzb-exporter/commit/23123e547ee0067b350a66627c6efa88468adc66))

## [2.15.9](https://github.com/d0ugal/slzb-exporter/compare/v2.15.8...v2.15.9) (2025-12-22)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.9 ([85b1553](https://github.com/d0ugal/slzb-exporter/commit/85b15533d48c90461b0c361e3d7775f15c81950d))

## [2.15.8](https://github.com/d0ugal/slzb-exporter/compare/v2.15.7...v2.15.8) (2025-12-21)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.8 ([1cc9b05](https://github.com/d0ugal/slzb-exporter/commit/1cc9b0503e8a01b2d03ee6a0463f3899efa487c5))

## [2.15.7](https://github.com/d0ugal/slzb-exporter/compare/v2.15.6...v2.15.7) (2025-12-20)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.7 ([9506f34](https://github.com/d0ugal/slzb-exporter/commit/9506f34bf02168088d79c10504ea9ddd1c2927bf))

## [2.15.6](https://github.com/d0ugal/slzb-exporter/compare/v2.15.5...v2.15.6) (2025-12-17)


### Bug Fixes

* Update module github.com/goccy/go-yaml to v1.19.1 ([9a2e80a](https://github.com/d0ugal/slzb-exporter/commit/9a2e80aad5e0ded4eb173febf8ddf4ebdee22cea))

## [2.15.5](https://github.com/d0ugal/slzb-exporter/compare/v2.15.4...v2.15.5) (2025-12-14)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 97cd9d5 ([3934c3c](https://github.com/d0ugal/slzb-exporter/commit/3934c3c859655ab8ddb670c475c9247efcb5d42d))
* Update google.golang.org/genproto/googleapis/rpc digest to 97cd9d5 ([9e47f2f](https://github.com/d0ugal/slzb-exporter/commit/9e47f2f3c35d57c4fb89d28a6c0bc1bf1a2dd090))
* Update module github.com/d0ugal/promexporter to v1.14.5 ([fdf5f1d](https://github.com/d0ugal/slzb-exporter/commit/fdf5f1d131a2a00af4a1829bc6b545e4d51e2557))
* Update module github.com/d0ugal/promexporter to v1.14.6 ([048d75e](https://github.com/d0ugal/slzb-exporter/commit/048d75e5ff7881f637495974a24b6a5509ae7c3e))
* Update module github.com/gabriel-vasile/mimetype to v1.4.12 ([cc99032](https://github.com/d0ugal/slzb-exporter/commit/cc99032f32aafc99132a7517644db6fa184d764d))
* Update module github.com/go-playground/validator/v10 to v10.29.0 ([dbb24b2](https://github.com/d0ugal/slzb-exporter/commit/dbb24b27b7d4b5a3b1538fd10c716ceaf0c4b60d))
* Update module google.golang.org/protobuf to v1.36.11 ([115d2d1](https://github.com/d0ugal/slzb-exporter/commit/115d2d1e417aa5c16dfc3915af4f4f0456227694))

## [2.15.4](https://github.com/d0ugal/slzb-exporter/compare/v2.15.3...v2.15.4) (2025-12-10)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.4 ([60c3a44](https://github.com/d0ugal/slzb-exporter/commit/60c3a44dd3216b80ab2358593f772fdccb6cf49d))

## [2.15.3](https://github.com/d0ugal/slzb-exporter/compare/v2.15.2...v2.15.3) (2025-12-09)


### Bug Fixes

* **ci:** add GOMODCACHE env var to fix permission denied error ([e026ea5](https://github.com/d0ugal/slzb-exporter/commit/e026ea5d6364f499b2c6f8a84c7f4e23792d61b2))
* Update module golang.org/x/crypto to v0.46.0 ([b937354](https://github.com/d0ugal/slzb-exporter/commit/b9373545ffcab29ad4629fdc98c87ffa7c4abf65))
* Update module golang.org/x/net to v0.48.0 ([8aa7889](https://github.com/d0ugal/slzb-exporter/commit/8aa788938d3a851f12e61b80b37a4eea154ffd8d))
* Update opentelemetry-go monorepo to v1.39.0 ([d018625](https://github.com/d0ugal/slzb-exporter/commit/d0186257a2fae7ce7aa8644b3edfa072c43b3192))
* Update opentelemetry-go-contrib monorepo to v0.64.0 ([4de7bd5](https://github.com/d0ugal/slzb-exporter/commit/4de7bd521abcc75ef2ab827a07f1fba3c923a642))

## [2.15.2](https://github.com/d0ugal/slzb-exporter/compare/v2.15.1...v2.15.2) (2025-12-04)


### Bug Fixes

* **workflows:** fix workflow syntax errors, revert Alpine, and enable PR builds ([f037f1c](https://github.com/d0ugal/slzb-exporter/commit/f037f1cdf45a7584624937900d79b51b175ef88c))

## [2.15.1](https://github.com/d0ugal/slzb-exporter/compare/v2.15.0...v2.15.1) (2025-12-04)


### Bug Fixes

* Update dependency go to v1.25.5 ([98639a0](https://github.com/d0ugal/slzb-exporter/commit/98639a029b362d137e78f4ae7b4b2404acab50a6))
* Update google.golang.org/genproto/googleapis/api digest to ff82c1b ([79eed6c](https://github.com/d0ugal/slzb-exporter/commit/79eed6cb2661ef96554b92fd1198a8b01c56f153))
* Update google.golang.org/genproto/googleapis/rpc digest to ff82c1b ([f3533ad](https://github.com/d0ugal/slzb-exporter/commit/f3533adb8db38bf0e2f0c503acf812d10a08e686))
* Update module github.com/d0ugal/promexporter to v1.14.3 ([76152f1](https://github.com/d0ugal/slzb-exporter/commit/76152f11ee1cf949b98dbaecf4173624c2380121))

## [2.15.0](https://github.com/d0ugal/slzb-exporter/compare/v2.14.7...v2.15.0) (2025-12-01)


### Features

* use reusable workflows from promexporter ([d7f80d2](https://github.com/d0ugal/slzb-exporter/commit/d7f80d239942f13cbf31b729a13cccd4f96df5eb))


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.14.2 ([e2b89ab](https://github.com/d0ugal/slzb-exporter/commit/e2b89abb7b640c9b5726355e118a85c8101a5b8e))
* Update module github.com/klauspost/compress to v1.18.2 ([0923deb](https://github.com/d0ugal/slzb-exporter/commit/0923deb9d4239da43d34dfa8df058d7895ddba87))
* update reusable workflow paths to top level ([492b342](https://github.com/d0ugal/slzb-exporter/commit/492b34206e980a28254b9ac2de46ec74c6ec1d85))
* update workflow paths and version to v1.14.1 ([d0fe670](https://github.com/d0ugal/slzb-exporter/commit/d0fe6701d9ed5969e198f8fbd076427e0f057efb))

## [2.14.7](https://github.com/d0ugal/slzb-exporter/compare/v2.14.6...v2.14.7) (2025-11-29)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.13.8 ([ae1eae1](https://github.com/d0ugal/slzb-exporter/commit/ae1eae1e8cbda54b5d0e7213c7f6e516af109693))
* Update module github.com/goccy/go-yaml to v1.19.0 ([4f3ad7e](https://github.com/d0ugal/slzb-exporter/commit/4f3ad7e954f354106f0cc3589d58652c4c8b99aa))

## [2.14.6](https://github.com/d0ugal/slzb-exporter/compare/v2.14.5...v2.14.6) (2025-11-26)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.13.7 ([b7c5a10](https://github.com/d0ugal/slzb-exporter/commit/b7c5a1062097cae09d9cb1c7aeaa635b2e1ef72f))
* Update module github.com/quic-go/quic-go to v0.57.1 ([0fe30c6](https://github.com/d0ugal/slzb-exporter/commit/0fe30c60f31b7a23715e4baf8bad7a7622c00cd0))

## [2.14.5](https://github.com/d0ugal/slzb-exporter/compare/v2.14.4...v2.14.5) (2025-11-25)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 79d6a2a ([6c04c96](https://github.com/d0ugal/slzb-exporter/commit/6c04c967ff4186b10ca3ca6588760197040e2fdb))
* Update google.golang.org/genproto/googleapis/rpc digest to 79d6a2a ([b465139](https://github.com/d0ugal/slzb-exporter/commit/b465139d720f74d6266a8fdff36ca2fea491f0d8))

## [2.14.4](https://github.com/d0ugal/slzb-exporter/compare/v2.14.3...v2.14.4) (2025-11-21)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.13.5 ([038e135](https://github.com/d0ugal/slzb-exporter/commit/038e135b8df6f5353b4976f421103ac29556c1b4))
* Update module github.com/d0ugal/promexporter to v1.13.6 ([a9efbb0](https://github.com/d0ugal/slzb-exporter/commit/a9efbb08d79a6ba9fff0380abda819bbebeb7f23))
* Update module github.com/prometheus/common to v0.67.4 ([9bc9c07](https://github.com/d0ugal/slzb-exporter/commit/9bc9c076a696f9e42c152fdd8579db204de09834))

## [2.14.3](https://github.com/d0ugal/slzb-exporter/compare/v2.14.2...v2.14.3) (2025-11-20)


### Bug Fixes

* **ci:** prevent dev-build from running on PRs and fix YAML syntax ([1b2dc35](https://github.com/d0ugal/slzb-exporter/commit/1b2dc35bb1cb0452ea57440a3f241e3e88f6134e))
* correct indentation and remove trailing spaces ([b576726](https://github.com/d0ugal/slzb-exporter/commit/b576726b8e5558214fcbd4ecb0f224a8a820a39d))
* correct run: block indentation ([77d4ae6](https://github.com/d0ugal/slzb-exporter/commit/77d4ae68dedda64a1285e37f82663895b2592045))
* correct script content indentation in run blocks ([c11baa4](https://github.com/d0ugal/slzb-exporter/commit/c11baa46fc8f3daf76a627db0639b3963bebdda9))
* correct with: block and script indentation ([7c8b94d](https://github.com/d0ugal/slzb-exporter/commit/7c8b94d52dc68a33c6c5001ee91ff7085784c915))
* replace workflow with working version from brother-exporter ([9dbd775](https://github.com/d0ugal/slzb-exporter/commit/9dbd7752b8bd3c793d5874ad63c5a9035c78a7d9))
* resolve YAML linting issues ([75e514b](https://github.com/d0ugal/slzb-exporter/commit/75e514bec8f84c070bb149dd9b252800c06b9d9c))
* Update module github.com/d0ugal/promexporter to v1.13.3 ([41879e8](https://github.com/d0ugal/slzb-exporter/commit/41879e8876ebbb98023eef9ca4bf28a5e1c23991))
* Update module github.com/d0ugal/promexporter to v1.13.4 ([b7e9da3](https://github.com/d0ugal/slzb-exporter/commit/b7e9da3dec36809a4d94fc0449a0a8185df02484))
* Update module golang.org/x/crypto to v0.45.0 ([bbfa925](https://github.com/d0ugal/slzb-exporter/commit/bbfa925cddcd171035e5cb10236e2f804bf4d01a))

## [2.14.2](https://github.com/d0ugal/slzb-exporter/compare/v2.14.1...v2.14.2) (2025-11-18)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.13.2 ([4fc9379](https://github.com/d0ugal/slzb-exporter/commit/4fc93796c09c42c76755d0b6b78973a4e2a91c3a))
* Update module github.com/prometheus/common to v0.67.3 ([74a15d6](https://github.com/d0ugal/slzb-exporter/commit/74a15d663b24738e86e774e8372edb9beeebfcf3))
* Update module google.golang.org/grpc to v1.77.0 ([8410833](https://github.com/d0ugal/slzb-exporter/commit/8410833b7ab8a75b64bc342b19d7056ffdeffb96))

## [2.14.1](https://github.com/d0ugal/slzb-exporter/compare/v2.14.0...v2.14.1) (2025-11-12)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.13.1 ([9040887](https://github.com/d0ugal/slzb-exporter/commit/9040887daf10ff93192a661893409796a65a6eed))

## [2.14.0](https://github.com/d0ugal/slzb-exporter/compare/v2.13.7...v2.14.0) (2025-11-12)


### Features

* **ci:** ensure CI runs for release-please branches and PRs ([b07953a](https://github.com/d0ugal/slzb-exporter/commit/b07953ae4be491bf212b1c037d914370949f829e))
* **ci:** use RELEASE_TOKEN secret for release-please ([89f0285](https://github.com/d0ugal/slzb-exporter/commit/89f02858dcf341505ca7e1402b5615a486b20a01))


### Bug Fixes

* **ci:** check github.head_ref for release-please PR detection ([6a32d85](https://github.com/d0ugal/slzb-exporter/commit/6a32d85f7f1aeb1dd6b95476403c97ef6f4d1c99))
* Update google.golang.org/genproto/googleapis/api digest to 95abcf5 ([62559cc](https://github.com/d0ugal/slzb-exporter/commit/62559cc38804d12917d8dadaa41abd5b97d5be9c))
* Update module github.com/d0ugal/promexporter to v1.12.2 ([f4a73af](https://github.com/d0ugal/slzb-exporter/commit/f4a73af8026bf8646e85608b534528e1a27ac5cc))
* Update module golang.org/x/net to v0.47.0 ([3ef94a4](https://github.com/d0ugal/slzb-exporter/commit/3ef94a4d309d5fab22bb5d537096b5ad5907fadc))

## [2.13.7](https://github.com/d0ugal/slzb-exporter/compare/v2.13.6...v2.13.7) (2025-11-11)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to 83f4791 ([bf97573](https://github.com/d0ugal/slzb-exporter/commit/bf975739ae6568d6553759276c0d84587fa4b1aa))
* Update google.golang.org/genproto/googleapis/rpc digest to 83f4791 ([7d646d8](https://github.com/d0ugal/slzb-exporter/commit/7d646d8f0c42fee816c1f0cb628105db827caf9f))
* Update module github.com/d0ugal/promexporter to v1.12.1 ([f3f3895](https://github.com/d0ugal/slzb-exporter/commit/f3f38953f96d8408be795831192cf77b4946f1e7))

## [2.13.6](https://github.com/d0ugal/slzb-exporter/compare/v2.13.5...v2.13.6) (2025-11-10)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.12.0 ([eb640a6](https://github.com/d0ugal/slzb-exporter/commit/eb640a6775bd27fdd8499a31877be23d689906af))

## [2.13.5](https://github.com/d0ugal/slzb-exporter/compare/v2.13.4...v2.13.5) (2025-11-09)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.11.2 ([5dfb2cb](https://github.com/d0ugal/slzb-exporter/commit/5dfb2cb7f29b223a7655b7c16c6f7c3ab1dfe96f))
* Update module github.com/quic-go/quic-go to v0.56.0 ([458cd0c](https://github.com/d0ugal/slzb-exporter/commit/458cd0ccd0f0ea2990cb63ff15cceb31fafb0d0c))
* Update module golang.org/x/arch to v0.23.0 ([b5a8299](https://github.com/d0ugal/slzb-exporter/commit/b5a82990e8416fccb2c2261843e7933856097abc))
* Update module golang.org/x/sys to v0.38.0 ([46c1372](https://github.com/d0ugal/slzb-exporter/commit/46c1372229cae6631dc2487a40ba732d87a09eac))

## [2.13.4](https://github.com/d0ugal/slzb-exporter/compare/v2.13.3...v2.13.4) (2025-11-06)


### Bug Fixes

* **ci:** fix syntax errors in check-build-needed job ([9ad7411](https://github.com/d0ugal/slzb-exporter/commit/9ad74118bcfc0ed8806689734daebf387d5d6c29))
* Update module github.com/d0ugal/promexporter to v1.11.1 ([0ef6286](https://github.com/d0ugal/slzb-exporter/commit/0ef628692f3115cd9c7817b61f98719182f11d04))

## [2.13.3](https://github.com/d0ugal/slzb-exporter/compare/v2.13.2...v2.13.3) (2025-11-05)


### Bug Fixes

* Update dependency go to v1.25.4 ([707d161](https://github.com/d0ugal/slzb-exporter/commit/707d1612742fa339928f66911b8a3c17374bb6e8))

## [2.13.2](https://github.com/d0ugal/slzb-exporter/compare/v2.13.1...v2.13.2) (2025-11-05)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.11.0 ([48ea144](https://github.com/d0ugal/slzb-exporter/commit/48ea1444aedb1f620c334169b7ebc71e34eab15a))

## [2.13.1](https://github.com/d0ugal/slzb-exporter/compare/v2.13.0...v2.13.1) (2025-11-04)


### Bug Fixes

* Update google.golang.org/genproto/googleapis/api digest to f26f940 ([eb5d597](https://github.com/d0ugal/slzb-exporter/commit/eb5d59772d859bb58172f360ccfd1767777dca6e))
* Update google.golang.org/genproto/googleapis/rpc digest to f26f940 ([6485e96](https://github.com/d0ugal/slzb-exporter/commit/6485e966c4efabfacea7ba1cafa4003e649bbc80))
* Update module github.com/d0ugal/promexporter to v1.9.0 ([669ebb8](https://github.com/d0ugal/slzb-exporter/commit/669ebb84c054a66cdfa6081362dde637e848018c))
* Update module go.opentelemetry.io/proto/otlp to v1.9.0 ([a4f6ae9](https://github.com/d0ugal/slzb-exporter/commit/a4f6ae941c148cdbe312d051669b9d1ca53ba566))

## [2.13.0](https://github.com/d0ugal/slzb-exporter/compare/v2.12.2...v2.13.0) (2025-11-02)


### Features

* add dev-tag Makefile target and update CI workflow ([7f81876](https://github.com/d0ugal/slzb-exporter/commit/7f8187661ea5ae12665a937ecd739e38dfbcbe4d))
* add duplication linter (dupl) to golangci configuration ([67daec6](https://github.com/d0ugal/slzb-exporter/commit/67daec69795577d32e1fc80cb9a27b120b7ef0dc))
* add OpenTelemetry HTTP client instrumentation ([931263e](https://github.com/d0ugal/slzb-exporter/commit/931263e4993b650f5b8ac7393c88f1ae3348606c))
* add tracing configuration support ([f499bb3](https://github.com/d0ugal/slzb-exporter/commit/f499bb347570b423b581752916e51c3825bf5f5d))
* **ci:** add auto-format workflow ([940cd11](https://github.com/d0ugal/slzb-exporter/commit/940cd11f455d1ce0e844411398af7f8b17f5c671))
* enhance tracing support with detailed spans ([befc016](https://github.com/d0ugal/slzb-exporter/commit/befc0165bff2dc17678e8cdc6e80b43210481d64))
* integrate OpenTelemetry tracing into collector ([80e7c7f](https://github.com/d0ugal/slzb-exporter/commit/80e7c7f8f6958771c2067d9f60e8e06e5e1ba8b0))
* trigger CI after auto-format workflow completes ([14029fe](https://github.com/d0ugal/slzb-exporter/commit/14029fea8c728486915f2598622e4fae5421eb4c))


### Bug Fixes

* correct label mapping for SLZB device metrics ([aa45595](https://github.com/d0ugal/slzb-exporter/commit/aa4559509ba78028028033ffe810ee782eca39f2))
* correct network metrics label mapping ([e54ebbb](https://github.com/d0ugal/slzb-exporter/commit/e54ebbb25734efce125b6a99a04f8ada9bad0c50))
* correct remaining device label mappings ([076de00](https://github.com/d0ugal/slzb-exporter/commit/076de004563f70955dbf3c4292f5edeb1c092619))
* correct remaining label mapping issues in SLZB collector ([a7414d1](https://github.com/d0ugal/slzb-exporter/commit/a7414d1f043c91561453d8632e88435eb802a535))
* correct SLZBFirmwareCurrentVersion label mapping ([17dedae](https://github.com/d0ugal/slzb-exporter/commit/17dedae6b51c5363b1b5e13caae74b575d1fc13b))
* correct SLZBFirmwareUpdateAvailable label mapping ([d3243b1](https://github.com/d0ugal/slzb-exporter/commit/d3243b13ce1a81e3a28514f52a07b0e88334380c))
* correct SLZBHTTPRequestsTotal label mapping ([3826ef2](https://github.com/d0ugal/slzb-exporter/commit/3826ef2240809bc8b5eeaab00dc8e8eea10b530f))
* lint ([6d57837](https://github.com/d0ugal/slzb-exporter/commit/6d57837ea982ab11914e0e29ad96a54a70446c25))
* lint ([0cd48a2](https://github.com/d0ugal/slzb-exporter/commit/0cd48a21fc15db9420deef96bfc0c32c94cc99f0))
* remove unused spanCtx variable in collectConfigurationMetrics ([8006a92](https://github.com/d0ugal/slzb-exporter/commit/8006a92c690b93dd40380b74b01e338b9c6cda7a))
* remove unused spanCtx variables from processDeviceData and collectFirmwareStatus ([0f2e390](https://github.com/d0ugal/slzb-exporter/commit/0f2e3908a10d94403c89cedeff2bc2ac6939840e))
* resolve contextcheck and whitespace linting issues ([28d2dbc](https://github.com/d0ugal/slzb-exporter/commit/28d2dbcadfb7ea58077252377ff4f779e67d6c26))
* Update google.golang.org/genproto/googleapis/api digest to ab9386a ([e46750c](https://github.com/d0ugal/slzb-exporter/commit/e46750c5e18138f6b2b1284786b7e11d1009400f))
* Update google.golang.org/genproto/googleapis/rpc digest to ab9386a ([6fa51df](https://github.com/d0ugal/slzb-exporter/commit/6fa51df65667ec102dd7b0fe2100280750fdad30))
* Update module github.com/bytedance/sonic to v1.14.2 ([05f71da](https://github.com/d0ugal/slzb-exporter/commit/05f71da4e4d090d17eac6b4fc6940bd335a45e74))
* Update module github.com/bytedance/sonic/loader to v0.4.0 ([cd6829f](https://github.com/d0ugal/slzb-exporter/commit/cd6829fdae4ee069bb2c9460d609e188df1872b5))
* Update module github.com/d0ugal/promexporter to v1.6.1 ([86c5c7f](https://github.com/d0ugal/slzb-exporter/commit/86c5c7f53b366cd566d05619e1e5cf2b5ed858ad))
* Update module github.com/d0ugal/promexporter to v1.7.1 ([d3e5fa4](https://github.com/d0ugal/slzb-exporter/commit/d3e5fa4d9debb048f5617eefd200d62d1860b7bc))
* Update module github.com/d0ugal/promexporter to v1.8.0 ([28d91a2](https://github.com/d0ugal/slzb-exporter/commit/28d91a2f9760b0556414550a0cc340851a4e9372))
* Update module github.com/gabriel-vasile/mimetype to v1.4.11 ([16b8871](https://github.com/d0ugal/slzb-exporter/commit/16b88717198e6c7adffb5a66dbcb49fd8a12b1bd))
* Update module github.com/prometheus/common to v0.67.2 ([2503713](https://github.com/d0ugal/slzb-exporter/commit/25037136a0e41b7059e5d8cdb2593cb37efd7e2c))
* Update module github.com/prometheus/procfs to v0.19.2 ([6bb2b5e](https://github.com/d0ugal/slzb-exporter/commit/6bb2b5e2c8f430389d2e2d38b0976de18db1024e))
* Update module github.com/ugorji/go/codec to v1.3.1 ([e25a33b](https://github.com/d0ugal/slzb-exporter/commit/e25a33b24677abf0257c4d943907389a77625be0))

## [2.12.2](https://github.com/d0ugal/slzb-exporter/compare/v2.12.1...v2.12.2) (2025-10-26)


### Bug Fixes

* add internal version package and update version handling ([6ecfc96](https://github.com/d0ugal/slzb-exporter/commit/6ecfc96fa53911d2815cc88d3d6f26c39f8ca408))
* Update module github.com/d0ugal/promexporter to v1.5.0 ([437d6f8](https://github.com/d0ugal/slzb-exporter/commit/437d6f8d99d46f9012cf15b5cda6cd4f133d3e7f))
* Update module github.com/prometheus/procfs to v0.19.1 ([4cd3346](https://github.com/d0ugal/slzb-exporter/commit/4cd3346f38fce8dfce6005de5428a16697d3136a))
* use WithVersionInfo to pass version info to promexporter ([5e9c04e](https://github.com/d0ugal/slzb-exporter/commit/5e9c04ed0645ee483840f34d82c6f6df2203cb61))

## [2.12.1](https://github.com/d0ugal/slzb-exporter/compare/v2.12.0...v2.12.1) (2025-10-25)


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.4.1 ([54cf8ac](https://github.com/d0ugal/slzb-exporter/commit/54cf8acb17cf79587594a8fe4ca3379ccb1194f5))
* Update module github.com/prometheus/procfs to v0.19.0 ([a8196e3](https://github.com/d0ugal/slzb-exporter/commit/a8196e3f55b2dd64518d91296cea29780b50b639))

## [2.12.0](https://github.com/d0ugal/slzb-exporter/compare/v2.11.0...v2.12.0) (2025-10-25)


### Features

* update promexporter to v1.4.0 ([80e816f](https://github.com/d0ugal/slzb-exporter/commit/80e816f20c7bc1379b1813f10b58bbc0526f0ef6))


### Bug Fixes

* Update module github.com/d0ugal/promexporter to v1.1.0 ([4020f6b](https://github.com/d0ugal/slzb-exporter/commit/4020f6bb854e0d7ac8279dd51c89b81d1933e978))
* Update module github.com/d0ugal/promexporter to v1.3.1 ([4a5564a](https://github.com/d0ugal/slzb-exporter/commit/4a5564a9aca87099ba19b1410094d38b06857fd4))

## [2.11.0](https://github.com/d0ugal/slzb-exporter/compare/v2.10.1...v2.11.0) (2025-10-23)


### Features

* migrate slzb-exporter to promexporter library ([be9eac7](https://github.com/d0ugal/slzb-exporter/commit/be9eac7409e8e54523d845181b59b801d22043ea))
* update to promexporter v1.0.0 ([4ee43c7](https://github.com/d0ugal/slzb-exporter/commit/4ee43c70db414e6341d679b5eec2458784619ec2))


### Bug Fixes

* update config tests for promexporter v1.0.0 migration ([152f912](https://github.com/d0ugal/slzb-exporter/commit/152f912b25a5ab1efd7ed9fff9eaab9ac588066b))
* Update module github.com/d0ugal/promexporter to v1.0.1 ([ee0d64c](https://github.com/d0ugal/slzb-exporter/commit/ee0d64c4227d625c9e28cf3ef763347dfb37872c))
* Update module github.com/prometheus/procfs to v0.18.0 ([502167f](https://github.com/d0ugal/slzb-exporter/commit/502167f61d2d348d17c07c12b08ace5054d07bde))
* update to latest promexporter changes ([62e1231](https://github.com/d0ugal/slzb-exporter/commit/62e123167446f2bbc6c94ab2cefcdfb1e9b8761d))

## [2.10.1](https://github.com/d0ugal/slzb-exporter/compare/v2.10.0...v2.10.1) (2025-10-14)


### Bug Fixes

* Update module github.com/go-playground/validator/v10 to v10.28.0 ([a6479fa](https://github.com/d0ugal/slzb-exporter/commit/a6479fa17a12f8f6603262c48b9945efe944c92f))
* Update module golang.org/x/arch to v0.22.0 ([a070bf7](https://github.com/d0ugal/slzb-exporter/commit/a070bf7ff1cb691cbe4cb73da9022cb51204fc44))

## [2.10.0](https://github.com/d0ugal/slzb-exporter/compare/v2.9.1...v2.10.0) (2025-10-14)


### Features

* convert to Gin framework and set release mode unless debug logging ([03b9253](https://github.com/d0ugal/slzb-exporter/commit/03b92532f3e0e4641bfdcab46c7ddf6382342d90))


### Bug Fixes

* auto-fix import ordering and update dependencies ([d7f04af](https://github.com/d0ugal/slzb-exporter/commit/d7f04aff33a417dc570e7dd2966ad68d2bf18c34))
* correct import ordering and update dependencies ([901f1d5](https://github.com/d0ugal/slzb-exporter/commit/901f1d5a36212bc928b2de157b92a906ae64001e))
* Update module github.com/bytedance/sonic to v1.14.1 ([22c7fa7](https://github.com/d0ugal/slzb-exporter/commit/22c7fa761cea779b32f7cfb98d938d1f8c8a798c))
* Update module github.com/gabriel-vasile/mimetype to v1.4.10 ([659d52e](https://github.com/d0ugal/slzb-exporter/commit/659d52e3ba28f3d477aa11cbbe5ba93eeed2ca64))
* Update module github.com/goccy/go-json to v0.10.5 ([8ba0181](https://github.com/d0ugal/slzb-exporter/commit/8ba0181bf94d10c28354c43ed66a6b8e728af0ce))

## [2.9.1](https://github.com/d0ugal/slzb-exporter/compare/v2.9.0...v2.9.1) (2025-10-14)


### Bug Fixes

* Update dependency go to v1.25.3 ([461b87d](https://github.com/d0ugal/slzb-exporter/commit/461b87dc38f9613f76dc76bc02da878a5367984c))

## [2.9.0](https://github.com/d0ugal/slzb-exporter/compare/v2.8.0...v2.9.0) (2025-10-08)


### Features

* update dependencies to v0.37.0 ([a670a2b](https://github.com/d0ugal/slzb-exporter/commit/a670a2bf550617f345e4122feead8d74d7f490ee))


### Bug Fixes

* update gomod commitMessagePrefix from feat to fix ([cacb5fe](https://github.com/d0ugal/slzb-exporter/commit/cacb5feb7012b4e271df38489767e48027fc5874))

## [2.8.0](https://github.com/d0ugal/slzb-exporter/compare/v2.7.0...v2.8.0) (2025-10-07)


### Features

* update dependencies to v1.25.2 ([43aef2d](https://github.com/d0ugal/slzb-exporter/commit/43aef2d011a6084bd71425fd2c596e222c2108b5))

## [2.7.0](https://github.com/d0ugal/slzb-exporter/compare/v2.6.0...v2.7.0) (2025-10-07)


### Features

* **renovate:** use feat: commit messages for dependency updates ([3dec606](https://github.com/d0ugal/slzb-exporter/commit/3dec6067bcb816319eab18e4c6760e08bbd48e00))
* update dependencies to v0.67.1 ([0be4b53](https://github.com/d0ugal/slzb-exporter/commit/0be4b537c13b0c18dc9a51f127d0d64f4cd7ff42))

## [2.6.0](https://github.com/d0ugal/slzb-exporter/compare/v2.5.0...v2.6.0) (2025-10-03)


### Features

* pin versions in documentation and examples ([9931284](https://github.com/d0ugal/slzb-exporter/commit/9931284213bfc471a533ed69e3f5ad6e4624bb9d))
* **renovate:** add docs commit message format for documentation updates ([08f512c](https://github.com/d0ugal/slzb-exporter/commit/08f512cd5149676d70d40caf8ddac804d8c65adb))


### Reverts

* remove unnecessary renovate config changes ([019cdb1](https://github.com/d0ugal/slzb-exporter/commit/019cdb1f094719bce4e9c9e80c1346a2f86c59b3))

## [2.5.0](https://github.com/d0ugal/slzb-exporter/compare/v2.4.4...v2.5.0) (2025-10-02)


### Features

* **deps:** migrate to YAML v3 ([8dcd0f9](https://github.com/d0ugal/slzb-exporter/commit/8dcd0f9a245af6ed48c37488a376060b3257f52f))
* **renovate:** add gomodTidy post-update option for Go modules ([8cf2ecb](https://github.com/d0ugal/slzb-exporter/commit/8cf2ecb8d0c8a0e998176fcaaac37b9ac50d03f1))


### Reverts

* remove unnecessary renovate config changes ([d1fe352](https://github.com/d0ugal/slzb-exporter/commit/d1fe352be40c15384fd1a40bac98bd6b8bd41496))
* remove unnecessary renovate config changes ([d5d9d42](https://github.com/d0ugal/slzb-exporter/commit/d5d9d4283c385721a1326c3a7074d52e2df2096b))

## [2.4.4](https://github.com/d0ugal/slzb-exporter/compare/v2.4.3...v2.4.4) (2025-10-02)


### Reverts

* remove unnecessary renovate config changes ([b53b29b](https://github.com/d0ugal/slzb-exporter/commit/b53b29b23e045c5ee6459280c8058beac14d9aa2))

## [2.4.3](https://github.com/d0ugal/slzb-exporter/compare/v2.4.2...v2.4.3) (2025-10-02)


### Bug Fixes

* enable indirect dependency updates in renovate config ([8202695](https://github.com/d0ugal/slzb-exporter/commit/82026958fb326b61883a4ecdddf500392249b970))

## [2.4.2](https://github.com/d0ugal/slzb-exporter/compare/v2.4.1...v2.4.2) (2025-09-22)


### Bug Fixes

* resolve linting issues in config tests and server ([df57159](https://github.com/d0ugal/slzb-exporter/commit/df571597e2bff5dfbdd711b0a7a9ad61d32cb330))

## [2.4.1](https://github.com/d0ugal/slzb-exporter/compare/v2.4.0...v2.4.1) (2025-09-20)


### Bug Fixes

* **lint:** resolve gosec configuration contradiction ([fd06674](https://github.com/d0ugal/slzb-exporter/commit/fd06674ace4d89eb6287ce6faeb52310b649037d))

## [2.4.0](https://github.com/d0ugal/slzb-exporter/compare/v2.3.2...v2.4.0) (2025-09-12)


### Features

* replace latest docker tags with versioned variables for Renovate compatibility ([2dadba9](https://github.com/d0ugal/slzb-exporter/commit/2dadba9534273c4962294b32b8e2b34bdf14d050))

## [2.3.2](https://github.com/d0ugal/slzb-exporter/compare/v2.3.1...v2.3.2) (2025-09-05)


### Bug Fixes

* **deps:** update module github.com/prometheus/client_golang to v1.23.2 ([c02f4d3](https://github.com/d0ugal/slzb-exporter/commit/c02f4d32edec5a1d2fc4306ea5f70abe267cacf7))
* **deps:** update module github.com/prometheus/client_golang to v1.23.2 ([5c65bf2](https://github.com/d0ugal/slzb-exporter/commit/5c65bf2ff2c55fcb17d36145a6522a44291d45a7))

## [2.3.1](https://github.com/d0ugal/slzb-exporter/compare/v2.3.0...v2.3.1) (2025-09-04)


### Bug Fixes

* **deps:** update module github.com/prometheus/client_golang to v1.23.1 ([8d6d7d8](https://github.com/d0ugal/slzb-exporter/commit/8d6d7d8ceb448d88a206a10765df485e42918d1a))
* **deps:** update module github.com/prometheus/client_golang to v1.23.1 ([f66e810](https://github.com/d0ugal/slzb-exporter/commit/f66e810fa20dda0b6ebb2b71d8e7a10028aad574))

## [2.3.0](https://github.com/d0ugal/slzb-exporter/compare/v2.2.0...v2.3.0) (2025-09-04)


### Features

* update dev build versioning to use semver-compatible pre-release tags ([8aab899](https://github.com/d0ugal/slzb-exporter/commit/8aab8993a7f3c7741866c5658267b7c80bc96012))


### Bug Fixes

* **ci:** add v prefix to dev tags for consistent versioning ([0793607](https://github.com/d0ugal/slzb-exporter/commit/0793607d6e5cbd83f3b82b9d535824758b5ed8e9))
* use actual release version as base for dev tags instead of hardcoded 0.0.0 ([3924cf2](https://github.com/d0ugal/slzb-exporter/commit/3924cf27665a516ddfdbb533392de68b9870fe2e))
* use fetch-depth: 0 instead of fetch-tags for full git history ([bc9a10d](https://github.com/d0ugal/slzb-exporter/commit/bc9a10d74ebc3b24b10a02bce5ed1f455091ffc3))
* use fetch-tags instead of fetch-depth for GitHub Actions ([ae87d7e](https://github.com/d0ugal/slzb-exporter/commit/ae87d7e71282d5c9fdc97e748e1206124f7bcb6e))

## [2.2.0](https://github.com/d0ugal/slzb-exporter/compare/v2.1.1...v2.2.0) (2025-09-04)


### Features

* enable global automerge in Renovate config ([0cd920d](https://github.com/d0ugal/slzb-exporter/commit/0cd920de3beefdf3203e5b8c4a0f4d0f0071288d))

## [2.1.1](https://github.com/d0ugal/slzb-exporter/compare/v2.1.0...v2.1.1) (2025-09-03)


### Bug Fixes

* pin Alpine version to 3.22.1 for consistency ([2c65ff9](https://github.com/d0ugal/slzb-exporter/commit/2c65ff9f4c846648e8503efa5da29e1f51279e2f))

## [2.1.0](https://github.com/d0ugal/slzb-exporter/compare/v2.0.2...v2.1.0) (2025-08-26)


### Features

* **docker:** use an unprivileged user during runtime ([6606723](https://github.com/d0ugal/slzb-exporter/commit/6606723059aa972e2e2a8e217ce521acc859cbbb))

## [2.0.2](https://github.com/d0ugal/slzb-exporter/compare/v2.0.1...v2.0.2) (2025-08-20)


### Bug Fixes

* trigger release for server cleanup ([b09e8e8](https://github.com/d0ugal/slzb-exporter/commit/b09e8e81b96b95e6077ad95d36196d7f80cb1a7d))

## [2.0.1](https://github.com/d0ugal/slzb-exporter/compare/v2.0.0...v2.0.1) (2025-08-20)


### Bug Fixes

* remove redundant Service Information section from UI ([cac2dd3](https://github.com/d0ugal/slzb-exporter/commit/cac2dd3126e82a7550888c32788105a6dfa00334))

## [2.0.0](https://github.com/d0ugal/slzb-exporter/compare/v1.4.0...v2.0.0) (2025-08-20)


### ⚠ BREAKING CHANGES

* Metric names have been updated to comply with Prometheus naming conventions:
    - slzb_device_heap_free_kb → slzb_device_heap_free_bytes
    - slzb_device_heap_size_kb → slzb_device_heap_size_bytes
    - slzb_config_file_count → slzb_config_files

### Features

* optimize linting performance with caching and fix metric naming ([a0397b2](https://github.com/d0ugal/slzb-exporter/commit/a0397b2f9721889c50a637ef92d5a2797cbe19a7))


### Bug Fixes

* run Docker containers as current user to prevent permission issues ([59ce761](https://github.com/d0ugal/slzb-exporter/commit/59ce76138a3ff26e781a037f0b3e7e1722b6ebd6))
* temporarily disable gocyclo to allow commit to proceed ([34ae928](https://github.com/d0ugal/slzb-exporter/commit/34ae9282fccd359df879608f562eb33ae17e4493))

## [1.4.0](https://github.com/d0ugal/slzb-exporter/compare/v1.3.1...v1.4.0) (2025-08-20)


### Features

* implement template-based UI with centralized metric information ([6ad5c74](https://github.com/d0ugal/slzb-exporter/commit/6ad5c74773f71a2b4cbe5559be5108094d8ea0a2))

## [1.3.1](https://github.com/d0ugal/slzb-exporter/compare/v1.3.0...v1.3.1) (2025-08-20)


### Bug Fixes

* **tests:** remove handleMetricsInfo test and clean up unused imports ([e027723](https://github.com/d0ugal/slzb-exporter/commit/e027723c49145cbe4104d88fcf74469bf41ee1d0))

## [1.3.0](https://github.com/d0ugal/slzb-exporter/compare/v1.2.0...v1.3.0) (2025-08-19)


### Features

* **server:** add dynamic metrics information with examples ([5a48e1d](https://github.com/d0ugal/slzb-exporter/commit/5a48e1d3758e0f7affa459362e733caf40a94d96))
* **server:** make metrics list collapsible for better UX ([492d18d](https://github.com/d0ugal/slzb-exporter/commit/492d18d2172809712a0aabf192189e3e70995e9e))


### Bug Fixes

* **lint:** pre-allocate slices to resolve golangci-lint prealloc warnings ([de62003](https://github.com/d0ugal/slzb-exporter/commit/de62003aea7e2ee56731e360df8d926e2431fe76))

## [1.2.0](https://github.com/d0ugal/slzb-exporter/compare/v1.1.2...v1.2.0) (2025-08-18)


### Features

* add comprehensive monitoring features to SLZB exporter ([caa8f0b](https://github.com/d0ugal/slzb-exporter/commit/caa8f0b61c08869860b960c8e4cb829426ff1146))
* add comprehensive SLZB monitoring metrics ([da9ff58](https://github.com/d0ugal/slzb-exporter/commit/da9ff5840bdb9bb8866f7d2f625d45f515701c9d))


### Bug Fixes

* linting issue ([f5bd7dc](https://github.com/d0ugal/slzb-exporter/commit/f5bd7dcbe336c07cd6c368830a5f40be12175f9a))

## [1.1.2](https://github.com/d0ugal/slzb-exporter/compare/v1.1.1...v1.1.2) (2025-08-16)


### Bug Fixes

* add version injection to Dockerfile and CI workflow ([56fd68f](https://github.com/d0ugal/slzb-exporter/commit/56fd68f60e9f292c4cd7ffe39df7abf0470fba90))

## [1.1.1](https://github.com/d0ugal/slzb-exporter/compare/v1.1.0...v1.1.1) (2025-08-16)


### Bug Fixes

* apply golangci-lint formatting fixes for all issues ([de0954b](https://github.com/d0ugal/slzb-exporter/commit/de0954b3a31f4ea285df9e7627d91686bb2e16fa))
* correct golangci-lint config version to 2 (only valid version) ([3660290](https://github.com/d0ugal/slzb-exporter/commit/3660290c4f724ab29e1159be6b2a57cc7a3f0b16))
* update golangci-lint config to match working mqtt-exporter pattern ([a9a73df](https://github.com/d0ugal/slzb-exporter/commit/a9a73df018f4a4e4574bc0195f22befc10369c0c))

## [1.1.0](https://github.com/d0ugal/slzb-exporter/compare/v1.0.0...v1.1.0) (2025-08-16)


### Features

* add missing project files and documentation ([319e212](https://github.com/d0ugal/slzb-exporter/commit/319e2127aaf80106db72a55e37e364b03c6f0cb8))
* upgrade to Go 1.25 ([627b5d4](https://github.com/d0ugal/slzb-exporter/commit/627b5d4fd9ae091a0316f28e3d1081bb4e2ccf5d))


### Bug Fixes

* update golangci-lint config for Go 1.25 compatibility ([b14762a](https://github.com/d0ugal/slzb-exporter/commit/b14762ab761261c7e034f15131bd00bbf8b813a5))

## [Unreleased]

### Added
- Initial project setup and structure
- SLZB-06 device monitoring capabilities
- Prometheus metrics export
- Docker containerization
- Comprehensive test suite

### Changed
- N/A

### Deprecated
- N/A

### Removed
- N/A

### Fixed
- N/A

### Security
- N/A

## [1.0.0] - 2025-08-16

### Added
- Initial release of SLZB-06 Prometheus Exporter
- Device status monitoring (connectivity, temperature, uptime)
- Network metrics (Ethernet and WiFi status, RSSI, connection speeds)
- System health tracking (memory usage, heap statistics)
- HTTP request monitoring (success/failure rates, response times)
- Configurable collection intervals
- Prometheus integration with metrics export on port 9110
- Health check endpoint at /health
- Graceful shutdown with proper signal handling
- Structured logging with JSON and text formats
- Environment-based configuration
- Docker containerization with multi-stage builds
- Comprehensive test suite with race detection and coverage
- golangci-lint integration for code quality
- GitHub Actions CI/CD workflow
- Semantic versioning with build-time version injection
- Detailed documentation and API reference

### Technical Details
- Go 1.22+ with modern Go modules
- Prometheus client_golang v1.22.0 for metrics handling
- Clean architecture with separate packages for collectors, config, logging, metrics, server, and version
- Alpine Linux container for minimal footprint
- Production-ready with proper error handling and resource management
