# Changelog

## [22.0.0](https://github.com/promhippie/github_exporter/compare/v21.7.0...v22.0.0) (2026-12-28)

### Features

* **major:** update module github.com/google/go-github/v93 to v94 ([#913](https://github.com/promhippie/github_exporter/issues/913)) ([4ed197a](https://github.com/promhippie/github_exporter/commit/4ed197a9c804eab493567aefbc5cc759e862e0dd))
* **minor:** update module github.com/cenkalti/backoff/v7 to v7.1.0 ([#908](https://github.com/promhippie/github_exporter/issues/908)) ([3cf420a](https://github.com/promhippie/github_exporter/commit/3cf420ae1bd359c510f3bf8ea17ef6b0692fdaa1))
* **minor:** update module github.com/urfave/cli/v3 to v3.17.0 ([#918](https://github.com/promhippie/github_exporter/issues/918)) ([9f7c24d](https://github.com/promhippie/github_exporter/commit/9f7c24db13163b24656abed1b56d9ac829d20f37))

### Bugfixes

* **patch:** update module github.com/cenkalti/backoff/v7 to v7.1.1 ([#914](https://github.com/promhippie/github_exporter/issues/914)) ([1f4221c](https://github.com/promhippie/github_exporter/commit/1f4221cfe9498589adc0677fdb4c77b58d24ab11))
* **patch:** update module github.com/cenkalti/backoff/v7 to v7.1.3 ([#917](https://github.com/promhippie/github_exporter/issues/917)) ([e251da9](https://github.com/promhippie/github_exporter/commit/e251da98758b40fed1bb6286fc0f842282e9abf6))
* **patch:** update module github.com/cenkalti/backoff/v7 to v7.1.4 ([#919](https://github.com/promhippie/github_exporter/issues/919)) ([54882ff](https://github.com/promhippie/github_exporter/commit/54882ffd64cbbee66b7f929a5857e30d76447250))
* **patch:** update module github.com/cenkalti/backoff/v7 to v7.1.5 ([#921](https://github.com/promhippie/github_exporter/issues/921)) ([b21e419](https://github.com/promhippie/github_exporter/commit/b21e419e8226a38cc8aecd798618225e46fcf848))
* **patch:** update module github.com/urfave/cli/v3 to v3.16.1 ([d677ee4](https://github.com/promhippie/github_exporter/commit/d677ee49b19ead35e93d2eaf7dfa5bdc43713466))
* **patch:** update module github.com/urfave/cli/v3 to v3.16.2 ([#911](https://github.com/promhippie/github_exporter/issues/911)) ([00a9574](https://github.com/promhippie/github_exporter/commit/00a9574b954935e0236e2072db2017532075f3b0))
* **patch:** update module github.com/urfave/cli/v3 to v3.16.3 ([#916](https://github.com/promhippie/github_exporter/issues/916)) ([c1e8f7d](https://github.com/promhippie/github_exporter/commit/c1e8f7d8216ea661254ee7a70596835d8984d274))
* **patch:** update module github.com/urfave/cli/v3 to v3.17.1 ([#922](https://github.com/promhippie/github_exporter/issues/922)) ([c56b01a](https://github.com/promhippie/github_exporter/commit/c56b01ac162f32710d4e64b4eb70cfbbb2639dd2))

## [21.7.0](https://github.com/promhippie/github_exporter/compare/v21.6.0...v21.7.0) (2026-12-21)

### Features

* add runner group label to org and enterprise runners ([da93a42](https://github.com/promhippie/github_exporter/commit/da93a42321508828165d1555dfbcf8775f29abbf))
* detect github app installations for every configured owner ([e7144c5](https://github.com/promhippie/github_exporter/commit/e7144c56000fa532fdf9250de5d862362b8904b7))
* **minor:** update module github.com/urfave/cli/v3 to v3.16.0 ([#904](https://github.com/promhippie/github_exporter/issues/904)) ([0fec2f4](https://github.com/promhippie/github_exporter/commit/0fec2f48baa2a805e89cb842bcf23a433f87ea3d))

### Bugfixes

* **deps:** update docker digests ([#896](https://github.com/promhippie/github_exporter/issues/896)) ([4c7a4f8](https://github.com/promhippie/github_exporter/commit/4c7a4f85e150b62b5eb0038b5dbdc3eb5dd9d2e8))
* **deps:** update golang:1.27.5-alpine docker digest to 5f45016 ([#897](https://github.com/promhippie/github_exporter/issues/897)) ([e0d0742](https://github.com/promhippie/github_exporter/commit/e0d07429b60dfe2cf326ae01efb3c94c73c3ccd2))
* **deps:** update golang:1.27.5-alpine docker digest to 8a75a68 ([#901](https://github.com/promhippie/github_exporter/issues/901)) ([d6f214b](https://github.com/promhippie/github_exporter/commit/d6f214b686b91227d964c0fd6a35204fed21e19a))
* **store:** read legacy NULL columns in workflow queries ([1dc962f](https://github.com/promhippie/github_exporter/commit/1dc962f8c86c2c7897e038030da12b290f74e40e)), closes [#895](https://github.com/promhippie/github_exporter/issues/895)

## [21.6.0](https://github.com/promhippie/github_exporter/compare/v21.5.0...v21.6.0) (2026-12-15)

* **deps:** bump github.com/klauspost/compress from 1.20.1 to 1.20.2 ([7551e3b](https://github.com/promhippie/github_exporter/commit/7551e3bb89ab9df992606549f28c5b136fb58b62))

### Features

* **minor:** update module github.com/urfave/cli/v3 to v3.15.0 ([#887](https://github.com/promhippie/github_exporter/issues/887)) ([1f1856d](https://github.com/promhippie/github_exporter/commit/1f1856d91edd6348db2ecfd5a29ca5155b2aeb41))

### Bugfixes

* **deps:** update golang:1.27.5-alpine docker digest to 116c17d ([#885](https://github.com/promhippie/github_exporter/issues/885)) ([47e3fc7](https://github.com/promhippie/github_exporter/commit/47e3fc7229ccb9218e42e788e50f7c2d48e43d55))
* **deps:** update golang:1.27.5-alpine docker digest to 373193b ([#880](https://github.com/promhippie/github_exporter/issues/880)) ([48585ef](https://github.com/promhippie/github_exporter/commit/48585ef6e463710d93da1fd0c8577524d280f820))
* **patch:** update golang docker tag to v1.27.5 ([#878](https://github.com/promhippie/github_exporter/issues/878)) ([6e2caaa](https://github.com/promhippie/github_exporter/commit/6e2caaa1e6cb733b90ec8331445bfedc13f4ebe8))
* **patch:** update module github.com/urfave/cli/v3 to v3.15.1 ([#891](https://github.com/promhippie/github_exporter/issues/891)) ([91d4937](https://github.com/promhippie/github_exporter/commit/91d493768016c449afc1ffea4903651f1d7b42a0))
* **patch:** update module github.com/urfave/cli/v3 to v3.15.2 ([#892](https://github.com/promhippie/github_exporter/issues/892)) ([57c47cd](https://github.com/promhippie/github_exporter/commit/57c47cdb72f529977f9a23fb2de0b3d02dbc0165))

## [21.5.0](https://github.com/promhippie/github_exporter/compare/v21.4.0...v21.5.0) (2026-12-07)

### Features

* **minor:** update alpine docker tag to v3.25 ([#870](https://github.com/promhippie/github_exporter/issues/870)) ([62b9cfc](https://github.com/promhippie/github_exporter/commit/62b9cfcdcf1a87d7d0be36a5bab8529717ff179d))
* **minor:** update module modernc.org/sqlite to v1.64.0 ([#866](https://github.com/promhippie/github_exporter/issues/866)) ([2e7bf10](https://github.com/promhippie/github_exporter/commit/2e7bf10fd2488c2ad6528cca709dd5c0bf57a009))

### Bugfixes

* **deps:** update alpine:3.25 docker digest to 6944791 ([#871](https://github.com/promhippie/github_exporter/issues/871)) ([3331e58](https://github.com/promhippie/github_exporter/commit/3331e58063c00560d02825830f041f1fcdb9df7c))

## [21.4.0](https://github.com/promhippie/github_exporter/compare/v21.3.0...v21.4.0) (2026-11-30)

### Features

* **minor:** update module github.com/go-sql-driver/mysql to v1.11.0 ([#864](https://github.com/promhippie/github_exporter/issues/864)) ([abb722c](https://github.com/promhippie/github_exporter/commit/abb722ca5e9c8009e803f274dbb1344659bbaf9b))

### Bugfixes

* **build:** pass GOARM for arm/v6 and arm/v7 docker builds ([46fee92](https://github.com/promhippie/github_exporter/commit/46fee9212deb281f599fa814f9f52aaf7b2fdfb2))

## [21.3.0](https://github.com/promhippie/github_exporter/compare/v21.2.1...v21.3.0) (2026-11-23)

### Features

* **minor:** update module github.com/prometheus/exporter-toolkit to v0.21.0 ([#856](https://github.com/promhippie/github_exporter/issues/856)) ([47945b5](https://github.com/promhippie/github_exporter/commit/47945b538acead5b6af56b730fc6ae18ecdf1f13))
* **minor:** update module modernc.org/sqlite to v1.63.0 ([#857](https://github.com/promhippie/github_exporter/issues/857)) ([65f545e](https://github.com/promhippie/github_exporter/commit/65f545eac52223474fc28a3abdf2bd3d00c7512a))
* switch to plain hugo and resolve deprecations ([370d6ca](https://github.com/promhippie/github_exporter/commit/370d6ca6f37f67d718c4f35eb2983967c4b2b9a2))

### Bugfixes

* **patch:** update module github.com/go-sql-driver/mysql to v1.10.2 ([#854](https://github.com/promhippie/github_exporter/issues/854)) ([e51941a](https://github.com/promhippie/github_exporter/commit/e51941afb80a63dd74424e27a30a8fcbeac9ca9b))

## [21.2.1](https://github.com/promhippie/github_exporter/compare/v21.2.0...v21.2.1) (2026-11-16)

### Bugfixes

* **deps:** update golang:1.27.4-alpine docker digest to 70bd7dd ([#851](https://github.com/promhippie/github_exporter/issues/851)) ([6b45344](https://github.com/promhippie/github_exporter/commit/6b45344b4aa562d93d320ec6cac233df7036c931))
* **patch:** update golang docker tag to v1.27.4 ([#844](https://github.com/promhippie/github_exporter/issues/844)) ([61cc4eb](https://github.com/promhippie/github_exporter/commit/61cc4ebf18d4dbe6032a535f757cb3d1b6262b99))

## [21.2.0](https://github.com/promhippie/github_exporter/compare/v21.1.1...v21.2.0) (2026-11-09)

### Features

* **minor:** update module modernc.org/sqlite to v1.62.0 ([#841](https://github.com/promhippie/github_exporter/issues/841)) ([3cf1343](https://github.com/promhippie/github_exporter/commit/3cf1343e1f7702c46d28740fe00d083b70c74e2f))

### Bugfixes

* **deps:** update alpine:3.24 docker digest to f59abe6 ([#842](https://github.com/promhippie/github_exporter/issues/842)) ([06f3d6e](https://github.com/promhippie/github_exporter/commit/06f3d6e3edd37e562a8209c6c710e38d90bbfcef))
* **deps:** update docker digests ([#840](https://github.com/promhippie/github_exporter/issues/840)) ([bba60f2](https://github.com/promhippie/github_exporter/commit/bba60f2e91d6faa0dff1a6453c532c9b98a913ee))
* **deps:** update golang:1.27.3-alpine docker digest to fa48812 ([#839](https://github.com/promhippie/github_exporter/issues/839)) ([7ca377c](https://github.com/promhippie/github_exporter/commit/7ca377cf4432c7aa9174ac32b8f667a890414d18))

## [21.1.1](https://github.com/promhippie/github_exporter/compare/v21.1.0...v21.1.1) (2026-11-02)

### Bugfixes

* **deps:** update golang:1.27.3-alpine docker digest to d200d2d ([#829](https://github.com/promhippie/github_exporter/issues/829)) ([e45e47c](https://github.com/promhippie/github_exporter/commit/e45e47c2f9f613ea2b6ebee7bccd096261f7aca6))
* **patch:** update module github.com/cenkalti/backoff/v7 to v7.0.3 ([#834](https://github.com/promhippie/github_exporter/issues/834)) ([ca3926b](https://github.com/promhippie/github_exporter/commit/ca3926ba5c2feb3b41f6f430fe4bb4d5af403663))
* **patch:** update module modernc.org/sqlite to v1.61.1 ([#833](https://github.com/promhippie/github_exporter/issues/833)) ([29d1541](https://github.com/promhippie/github_exporter/commit/29d1541fb2adbd1cee39e859f001a73bf5380d68))

## [21.1.0](https://github.com/promhippie/github_exporter/compare/v21.0.0...v21.1.0) (2026-10-26)

### Features

* **minor:** update module modernc.org/sqlite to v1.61.0 ([#821](https://github.com/promhippie/github_exporter/issues/821)) ([e1486de](https://github.com/promhippie/github_exporter/commit/e1486de8056bf98e4f615ea3b9bf1d092874425c))

### Bugfixes

* **deps:** update alpine:3.24 docker digest to 71e9b7b ([#824](https://github.com/promhippie/github_exporter/issues/824)) ([b0fb56e](https://github.com/promhippie/github_exporter/commit/b0fb56e1c53dfe75d007f0e24235a0cf61e94b02))
* **deps:** update alpine:3.24 docker digest to be26560 ([#828](https://github.com/promhippie/github_exporter/issues/828)) ([75bb867](https://github.com/promhippie/github_exporter/commit/75bb8678a1e121b8014804a439f7b170cf990eec))
* **deps:** update alpine:3.24 docker digest to c6b073f ([#822](https://github.com/promhippie/github_exporter/issues/822)) ([0071a92](https://github.com/promhippie/github_exporter/commit/0071a9266ad3df84423049d1fda13db64a048328))
* **deps:** update golang:1.27.3-alpine docker digest to b8c9b82 ([#825](https://github.com/promhippie/github_exporter/issues/825)) ([c93733e](https://github.com/promhippie/github_exporter/commit/c93733e280fc2fa607bcacef0ad0403e4ce2bef0))
* **deps:** update golang:1.27.3-alpine docker digest to d530cf6 ([#823](https://github.com/promhippie/github_exporter/issues/823)) ([22ed9f2](https://github.com/promhippie/github_exporter/commit/22ed9f297eb0be2d64e14eca7be91595f226635a))
* **patch:** update golang docker tag to v1.27.3 ([#818](https://github.com/promhippie/github_exporter/issues/818)) ([be47e87](https://github.com/promhippie/github_exporter/commit/be47e875fbd160e9ffda893b631a690c1b88ada2))

## [21.0.0](https://github.com/promhippie/github_exporter/compare/v20.4.0...v21.0.0) (2026-10-19)

### Features

* **major:** update module github.com/google/go-github/v92 to v93 ([#813](https://github.com/promhippie/github_exporter/issues/813)) ([40e9352](https://github.com/promhippie/github_exporter/commit/40e9352e73f9813c6cb4ad4b095703c6f97cb4a0))
* **minor:** update module github.com/go-chi/chi/v5 to v5.5.0 ([#811](https://github.com/promhippie/github_exporter/issues/811)) ([92eefb6](https://github.com/promhippie/github_exporter/commit/92eefb67d1b64a5f3da863ebe87b644e19467fbd))

## [20.4.0](https://github.com/promhippie/github_exporter/compare/v20.3.0...v20.4.0) (2026-10-12)

### Features

* **minor:** update module github.com/go-chi/chi/v5 to v5.4.0 ([#808](https://github.com/promhippie/github_exporter/issues/808)) ([44e5ea0](https://github.com/promhippie/github_exporter/commit/44e5ea0c8b359f463becfd05e0b66200b0bae8d0))
* **minor:** update module github.com/prometheus/client_golang to v1.25.0 ([#804](https://github.com/promhippie/github_exporter/issues/804)) ([009faec](https://github.com/promhippie/github_exporter/commit/009faec455d9c124d2d07b9a891381ebaa25fc2c))

### Bugfixes

* **deps:** update golang:1.27.2-alpine docker digest to f92b6ef ([#807](https://github.com/promhippie/github_exporter/issues/807)) ([060c3b4](https://github.com/promhippie/github_exporter/commit/060c3b45f100caaaffeb92f33579bd3557630837))
* **patch:** update golang docker tag to v1.27.2 ([#805](https://github.com/promhippie/github_exporter/issues/805)) ([c1c759c](https://github.com/promhippie/github_exporter/commit/c1c759c426ce1e78757c18ac26707d564ada8e63))

## [20.3.0](https://github.com/promhippie/github_exporter/compare/v20.2.0...v20.3.0) (2026-10-08)

### Features

* add collector for metrics from Github status page ([39cda4f](https://github.com/promhippie/github_exporter/commit/39cda4f730cdc05acd105063e3316d1e8239be04))
* add cumulative workflow job completion counters ([758b0f4](https://github.com/promhippie/github_exporter/commit/758b0f46047bdb2785f910205172e4057f67ee3f)), closes [#712](https://github.com/promhippie/github_exporter/issues/712)
* add cumulative workflow job queue duration counters ([ffdb932](https://github.com/promhippie/github_exporter/commit/ffdb9320a641c7b4d5caee2f8d8188c0a317bbe1)), closes [#501](https://github.com/promhippie/github_exporter/issues/501)
* add environment label to workflow job metrics ([5ae76ec](https://github.com/promhippie/github_exporter/commit/5ae76ec5ed9f3274f60b871d2f8302e9deedb4cc)), closes [#444](https://github.com/promhippie/github_exporter/issues/444)
* **store:** expose repository custom properties as workflow labels ([92ce8bc](https://github.com/promhippie/github_exporter/commit/92ce8bcb1445cb044c3756d083aaa733fb4cc0f5)), closes [#435](https://github.com/promhippie/github_exporter/issues/435)

### Bugfixes

* **exporter:** prevent huge negative workflow duration metrics ([593a362](https://github.com/promhippie/github_exporter/commit/593a36263c9f7b73c25ba4020d2fd9f8e286260e)), closes [#675](https://github.com/promhippie/github_exporter/issues/675)
* honor cgroup CPU limits via GOMAXPROCS ([0b4aa8b](https://github.com/promhippie/github_exporter/commit/0b4aa8b425e9e64ae4839a39b2a9bf2ffecb5aa8)), closes [#493](https://github.com/promhippie/github_exporter/issues/493)

## [20.2.0](https://github.com/promhippie/github_exporter/compare/v20.1.0...v20.2.0) (2026-10-05)

### Features

* **minor:** update module github.com/urfave/cli/v3 to v3.14.0 ([#795](https://github.com/promhippie/github_exporter/issues/795)) ([1c204db](https://github.com/promhippie/github_exporter/commit/1c204db4a0f670aea12e2c7f66d87706e3999631))
* **minor:** update module modernc.org/sqlite to v1.60.0 ([#790](https://github.com/promhippie/github_exporter/issues/790)) ([d6df2ac](https://github.com/promhippie/github_exporter/commit/d6df2ac8fb4fcb869d54102710b5677bc3349a42))

### Bugfixes

* **patch:** update module github.com/cenkalti/backoff/v7 to v7.0.1 ([#793](https://github.com/promhippie/github_exporter/issues/793)) ([cdcb96f](https://github.com/promhippie/github_exporter/commit/cdcb96fd1b3bf8d914b5debb40dd2909854b9300))
* **patch:** update module modernc.org/sqlite to v1.60.1 ([#792](https://github.com/promhippie/github_exporter/issues/792)) ([f218370](https://github.com/promhippie/github_exporter/commit/f218370063bc6f9f534e9c58b55cfb6b70465fd9))

## [20.1.0](https://github.com/promhippie/github_exporter/compare/v20.0.0...v20.1.0) (2026-09-28)

### Features

* **minor:** update module github.com/prometheus/exporter-toolkit to v0.20.0 ([#785](https://github.com/promhippie/github_exporter/issues/785)) ([3a01323](https://github.com/promhippie/github_exporter/commit/3a01323a9a366a462bd409963842989f779cddf8))

### Bugfixes

* **deps:** update golang:1.27.1-alpine docker digest to 8a5910f ([#784](https://github.com/promhippie/github_exporter/issues/784)) ([a9208c3](https://github.com/promhippie/github_exporter/commit/a9208c3a257a6605a01cf0b18637dd4fa28b4153))

## [20.0.0](https://github.com/promhippie/github_exporter/compare/v19.0.0...v20.0.0) (2026-09-21)

### Features

* **major:** update module github.com/google/go-github/v91 to v92 ([#777](https://github.com/promhippie/github_exporter/issues/777)) ([aaaf560](https://github.com/promhippie/github_exporter/commit/aaaf56060b42a4f250f2fa2e8f920bd6d9c2a9f2))
* **minor:** update module github.com/urfave/cli/v3 to v3.12.0 ([#776](https://github.com/promhippie/github_exporter/issues/776)) ([51920e8](https://github.com/promhippie/github_exporter/commit/51920e8820cf96f852c836cb9c346fdeedd1617e))
* **minor:** update module github.com/urfave/cli/v3 to v3.13.0 ([#783](https://github.com/promhippie/github_exporter/issues/783)) ([57d930b](https://github.com/promhippie/github_exporter/commit/57d930b6365b73937cedf43e707e8c1451684e51))
* **minor:** update module modernc.org/sqlite to v1.59.0 ([#778](https://github.com/promhippie/github_exporter/issues/778)) ([a57b324](https://github.com/promhippie/github_exporter/commit/a57b324ab28c11451e4aaef71a94790fe82aab80))

### Bugfixes

* **deps:** update alpine:3.24 docker digest to 294b683 ([#782](https://github.com/promhippie/github_exporter/issues/782)) ([d808225](https://github.com/promhippie/github_exporter/commit/d808225a725f71ff28aff591cec69721c164eab1))
* **deps:** update alpine:3.24 docker digest to e7c4abb ([#780](https://github.com/promhippie/github_exporter/issues/780)) ([3fa883f](https://github.com/promhippie/github_exporter/commit/3fa883fbbd97ab726638531f1b52e78a673f0415))
* **deps:** update docker digests ([#781](https://github.com/promhippie/github_exporter/issues/781)) ([9e9155c](https://github.com/promhippie/github_exporter/commit/9e9155c18a470416bd1dc7ab2c36a967ced3c6d1))

## [19.0.0](https://github.com/promhippie/github_exporter/compare/v18.3.0...v19.0.0) (2026-09-07)

### Features

* **major:** update module github.com/google/go-github/v90 to v91 ([#771](https://github.com/promhippie/github_exporter/issues/771)) ([20115e8](https://github.com/promhippie/github_exporter/commit/20115e80ca5ab54a2483ad453bd0387218b5024f))
* **minor:** update module modernc.org/sqlite to v1.58.0 ([#770](https://github.com/promhippie/github_exporter/issues/770)) ([918824b](https://github.com/promhippie/github_exporter/commit/918824b5a6511fc7cb45bcc1cd230a0636a6677e))

### Bugfixes

* **deps:** update golang:1.27.1-alpine docker digest to cf6fca6 ([#769](https://github.com/promhippie/github_exporter/issues/769)) ([1e9398d](https://github.com/promhippie/github_exporter/commit/1e9398d9864b28184d0c42508f5b7e80cb279a3a))
* **patch:** update dependency go to v1.27.1 ([#766](https://github.com/promhippie/github_exporter/issues/766)) ([05f49bb](https://github.com/promhippie/github_exporter/commit/05f49bbe11ad4eb86ea82e6d2dd7a09be1e17d87))
* **patch:** update dependency goreleaser to v2.18.1 ([#772](https://github.com/promhippie/github_exporter/issues/772)) ([ba7556b](https://github.com/promhippie/github_exporter/commit/ba7556bd2edf8e4775d6c9ca0aa8ee7b3eb5f85b))
* **patch:** update golang docker tag to v1.27.1 ([#767](https://github.com/promhippie/github_exporter/issues/767)) ([ec1369d](https://github.com/promhippie/github_exporter/commit/ec1369d318b5f3692797fdd576d9a23be6d33de7))
* **patch:** update module github.com/go-sql-driver/mysql to v1.10.1 ([#768](https://github.com/promhippie/github_exporter/issues/768)) ([65fe92f](https://github.com/promhippie/github_exporter/commit/65fe92f3df3c974d45e676b4068fc18db6264c72))

## [18.3.0](https://github.com/promhippie/github_exporter/compare/v18.2.0...v18.3.0) (2026-08-31)

### Features

* **minor:** update dependency github:cloudsmith-io/cloudsmith-cli to v1.25.0 ([1448be0](https://github.com/promhippie/github_exporter/commit/1448be0cfe50aafc592cb84c8653f6ecd0a845ee))
* **minor:** update dependency github:cloudsmith-io/cloudsmith-cli to v1.26.0 ([#763](https://github.com/promhippie/github_exporter/issues/763)) ([0fb2bd7](https://github.com/promhippie/github_exporter/commit/0fb2bd762ce34137036819d23a0600218526f673))
* **minor:** update dependency go to v1.27.0 ([#754](https://github.com/promhippie/github_exporter/issues/754)) ([2f9c148](https://github.com/promhippie/github_exporter/commit/2f9c14827f09f0a17fb15c1e71e5eec2ba6be8ae))
* **minor:** update dependency goreleaser to v2.18.0 ([#759](https://github.com/promhippie/github_exporter/issues/759)) ([3ef0204](https://github.com/promhippie/github_exporter/commit/3ef0204866a3d838f246dfc07d67fe8eb577dd10))
* **minor:** update golang docker tag to v1.27.0 ([#755](https://github.com/promhippie/github_exporter/issues/755)) ([d4f8ed7](https://github.com/promhippie/github_exporter/commit/d4f8ed71f2664bb464fd5d6859605482eb62512f))
* **minor:** update module github.com/prometheus/exporter-toolkit to v0.19.0 ([#762](https://github.com/promhippie/github_exporter/issues/762)) ([6e8a0bd](https://github.com/promhippie/github_exporter/commit/6e8a0bd4592a1c3c1395b88d1ad16ef03150c341))

### Bugfixes

* **patch:** update dependency golangci-lint to v2.13.2 ([#764](https://github.com/promhippie/github_exporter/issues/764)) ([97d8287](https://github.com/promhippie/github_exporter/commit/97d8287b945a59ea080fcbae777ccb8413a6bef5))
* update github.com/cockroachdb/swiss to latest version ([3f25d89](https://github.com/promhippie/github_exporter/commit/3f25d89cde4a8d65af883073c1582c65c378059a))

## [18.2.0](https://github.com/promhippie/github_exporter/compare/v18.1.0...v18.2.0) (2026-08-24)

### Features

* **minor:** update dependency github:cloudsmith-io/cloudsmith-cli to v1.24.0 ([#749](https://github.com/promhippie/github_exporter/issues/749)) ([ca961ed](https://github.com/promhippie/github_exporter/commit/ca961ed07f0cc4e389f38795c769b9ebb55b51c7))
* **minor:** update dependency golangci-lint to v2.13.0 ([#756](https://github.com/promhippie/github_exporter/issues/756)) ([b9beb06](https://github.com/promhippie/github_exporter/commit/b9beb06821a716ccfde432ac027804e22567976a))
* **minor:** update dependency task to v3.53.1 ([#750](https://github.com/promhippie/github_exporter/issues/750)) ([074ea06](https://github.com/promhippie/github_exporter/commit/074ea0652daa35c144d97dc591c46f291ba45eab))
* **minor:** update module github.com/stretchr/testify to v1.12.0 ([#748](https://github.com/promhippie/github_exporter/issues/748)) ([e1fcdd7](https://github.com/promhippie/github_exporter/commit/e1fcdd7d716f6d77833314c13ee6377f8fb5cd8a))
* **minor:** update module modernc.org/sqlite to v1.57.0 ([#753](https://github.com/promhippie/github_exporter/issues/753)) ([ad0bc98](https://github.com/promhippie/github_exporter/commit/ad0bc98af9497fd0e902429aff785d5f8720db43))

### Bugfixes

* **patch:** update dependency go to v1.26.7 ([#751](https://github.com/promhippie/github_exporter/issues/751)) ([b886f44](https://github.com/promhippie/github_exporter/commit/b886f449f161f43197aaa6a5b59f234e08f606ae))
* **patch:** update dependency golangci-lint to v2.13.1 ([#757](https://github.com/promhippie/github_exporter/issues/757)) ([2afaf1f](https://github.com/promhippie/github_exporter/commit/2afaf1f1f95affb33d3c4535fc55a2f290c108c6))
* **patch:** update module github.com/go-chi/chi/v5 to v5.3.2 ([#758](https://github.com/promhippie/github_exporter/issues/758)) ([3079ae0](https://github.com/promhippie/github_exporter/commit/3079ae0dc778cb593c937e9b741a398dbd5cb4ae))
* **patch:** update module github.com/stretchr/testify to v1.12.1 ([#752](https://github.com/promhippie/github_exporter/issues/752)) ([598fe56](https://github.com/promhippie/github_exporter/commit/598fe566cf99ce8a20c2d2e68c4ccef75c30efe4))

## [18.1.0](https://github.com/promhippie/github_exporter/compare/v18.0.0...v18.1.0) (2026-08-17)

### Features

* **minor:** update dependency github:cloudsmith-io/cloudsmith-cli to v1.22.0 ([#741](https://github.com/promhippie/github_exporter/issues/741)) ([92bfe66](https://github.com/promhippie/github_exporter/commit/92bfe66f4261809705743474cbf23f9a5438c014))
* **minor:** update dependency github:cloudsmith-io/cloudsmith-cli to v1.23.0 ([#745](https://github.com/promhippie/github_exporter/issues/745)) ([8a97cd0](https://github.com/promhippie/github_exporter/commit/8a97cd095241f6afe448d18a0163d65046302daf))
* **minor:** update dependency hugo-extended to v0.165.0 ([#742](https://github.com/promhippie/github_exporter/issues/742)) ([9255dde](https://github.com/promhippie/github_exporter/commit/9255ddeeb3b7631aae1743d02fc7a50d45cae069))
* **minor:** update module github.com/urfave/cli/v3 to v3.11.0 ([#747](https://github.com/promhippie/github_exporter/issues/747)) ([3dadc49](https://github.com/promhippie/github_exporter/commit/3dadc49e29ab312e26aefb3c619369709e3ed0a4))

### Bugfixes

* **deps:** update golang:1.26.6-alpine docker digest to 3889b42 ([#746](https://github.com/promhippie/github_exporter/issues/746)) ([e18bff5](https://github.com/promhippie/github_exporter/commit/e18bff5b85265269ff7a729a266111f00bea2fc6))
* **patch:** update dependency go to v1.26.6 ([#743](https://github.com/promhippie/github_exporter/issues/743)) ([378cc34](https://github.com/promhippie/github_exporter/commit/378cc34d6bb6be9741be9a7c6a6fa9f49250b206))
* **patch:** update dependency pre-commit to v4.6.2 ([#740](https://github.com/promhippie/github_exporter/issues/740)) ([9d1513b](https://github.com/promhippie/github_exporter/commit/9d1513bcd7479fb3993677d89db9558e662991bd))
* **patch:** update golang docker tag to v1.26.6 ([#744](https://github.com/promhippie/github_exporter/issues/744)) ([1e55899](https://github.com/promhippie/github_exporter/commit/1e55899737bd6be7e83ef38b0c8db54cd608eab1))

## [18.0.0](https://github.com/promhippie/github_exporter/compare/v17.3.0...v18.0.0) (2026-08-10)

### Features

* **major:** update module github.com/google/go-github/v89 to v90 ([#735](https://github.com/promhippie/github_exporter/issues/735)) ([e1d7d36](https://github.com/promhippie/github_exporter/commit/e1d7d363b6872e86201cf16077c178d45b6fbb9a))
* **minor:** update dependency github:cloudsmith-io/cloudsmith-cli to v1.21.0 ([#736](https://github.com/promhippie/github_exporter/issues/736)) ([6e71675](https://github.com/promhippie/github_exporter/commit/6e7167557a4b1df32175819e87b3e6c958734d86))
* **minor:** update dependency golangci-lint to v2.12.2 ([1291e19](https://github.com/promhippie/github_exporter/commit/1291e192dfd29fbb776889bb92fbfff13a328c0f))
* **minor:** update module modernc.org/sqlite to v1.56.0 ([#734](https://github.com/promhippie/github_exporter/issues/734)) ([8528b2d](https://github.com/promhippie/github_exporter/commit/8528b2d6b437994b2b1a9dd2f0c1322215a63340))
* restructure repo and build processes ([542e088](https://github.com/promhippie/github_exporter/commit/542e08853d9dd9d54b1ccbd05e6ae70ead6a07f7))

### Bugfixes

* **patch:** update dependency cosign to v3.1.3 ([#738](https://github.com/promhippie/github_exporter/issues/738)) ([20a951c](https://github.com/promhippie/github_exporter/commit/20a951c1e66b7c5279ca681eacc832f1cf84b64e))

## [17.3.0](https://github.com/promhippie/github_exporter/compare/v17.2.0...v17.3.0) (2026-08-03)

## [17.2.0](https://github.com/promhippie/github_exporter/compare/v17.1.0...v17.2.0) (2026-07-27)

## [17.1.0](https://github.com/promhippie/github_exporter/compare/v17.0.0...v17.1.0) (2026-07-20)

## [17.0.0](https://github.com/promhippie/github_exporter/compare/v16.0.0...v17.0.0) (2026-07-13)

## [16.0.0](https://github.com/promhippie/github_exporter/compare/v15.0.1...v16.0.0) (2026-07-06)

## [15.0.1](https://github.com/promhippie/github_exporter/compare/v15.0.0...v15.0.1) (2026-06-29)

## [15.0.0](https://github.com/promhippie/github_exporter/compare/v14.3.0...v15.0.0) (2026-06-22)

### Features

* **major:** update module github.com/cenkalti/backoff/v5 to v6 ([#706](https://github.com/promhippie/github_exporter/issues/706)) ([e56f599](https://github.com/promhippie/github_exporter/commit/e56f5993af5053ca468853bcd26908b2929c2f14))
* **minor:** update module modernc.org/sqlite to v1.53.0 ([#709](https://github.com/promhippie/github_exporter/issues/709)) ([436dbeb](https://github.com/promhippie/github_exporter/commit/436dbeb03822624d6250f6073a38322ff5e193f8))

### Bugfixes

* **deps:** update docker digests ([#705](https://github.com/promhippie/github_exporter/issues/705)) ([2d029a0](https://github.com/promhippie/github_exporter/commit/2d029a01358ad207380299a3c50110fa493111ea))
* **deps:** update docker digests ([#707](https://github.com/promhippie/github_exporter/issues/707)) ([5d1037e](https://github.com/promhippie/github_exporter/commit/5d1037e59ceb7d477e545bc5fe88314f0e0d9f11))

### Miscellaneous

* **flake:** updated lockfile [skip ci] ([e3ca987](https://github.com/promhippie/github_exporter/commit/e3ca9875f0e18b886c963ed5ab6b5af102c581ef))

## [14.3.0](https://github.com/promhippie/github_exporter/compare/v14.2.0...v14.3.0) (2026-06-15)

### Features

* **minor:** update alpine docker tag to v3.24 ([#698](https://github.com/promhippie/github_exporter/issues/698)) ([7849ac3](https://github.com/promhippie/github_exporter/commit/7849ac3dbcb013d07d1e40da3c53bc68f89d1812))
* **minor:** update module github.com/bradleyfalzon/ghinstallation/v2 to v2.19.0 ([#703](https://github.com/promhippie/github_exporter/issues/703)) ([c5cebe3](https://github.com/promhippie/github_exporter/commit/c5cebe3c4adf6a0293d9dd9bafdfa65ff2080584))
* **minor:** update module github.com/urfave/cli/v3 to v3.10.0 ([#704](https://github.com/promhippie/github_exporter/issues/704)) ([1cb4267](https://github.com/promhippie/github_exporter/commit/1cb42674039bc96d785309ae503e484ab801dc21))

### Bugfixes

* **deps:** update docker digests ([b2ac491](https://github.com/promhippie/github_exporter/commit/b2ac491ddaafd647629ef3200718e9512ddb0db6))
* **deps:** update docker digests ([7d40d92](https://github.com/promhippie/github_exporter/commit/7d40d92eab9019fef6582e601839dd478e7e624f))
* **deps:** update docker digests ([#702](https://github.com/promhippie/github_exporter/issues/702)) ([ca611fe](https://github.com/promhippie/github_exporter/commit/ca611fec31a475a5ef5015d5fbee754be6c38639))
* **patch:** update module github.com/urfave/cli/v3 to v3.9.1 ([#700](https://github.com/promhippie/github_exporter/issues/700)) ([5e00fb2](https://github.com/promhippie/github_exporter/commit/5e00fb2bcfa69e0baf497c8e9644f80b64e94b58))

### Miscellaneous

* **flake:** updated lockfile [skip ci] ([4c95f33](https://github.com/promhippie/github_exporter/commit/4c95f337300d60cf627b3247ea9b15cd40fbb987))

## [14.2.0](https://github.com/promhippie/github_exporter/compare/v14.1.0...v14.2.0) (2026-06-08)

### Features

* **minor:** update module modernc.org/sqlite to v1.52.0 ([#697](https://github.com/promhippie/github_exporter/issues/697)) ([054931a](https://github.com/promhippie/github_exporter/commit/054931ae21850d7b7e897568f77d37d5cb48641f))

### Bugfixes

* **deps:** update docker digests ([#696](https://github.com/promhippie/github_exporter/issues/696)) ([1b819af](https://github.com/promhippie/github_exporter/commit/1b819affe6e35afdf4dee9abc6bf9aae85d88b33))
* **patch:** update golang docker tag to v1.26.4 ([#695](https://github.com/promhippie/github_exporter/issues/695)) ([340d7e4](https://github.com/promhippie/github_exporter/commit/340d7e4c3868621dbd231ec5967a7b30df205dd5))

### Miscellaneous

* **flake:** updated lockfile [skip ci] ([560d4f4](https://github.com/promhippie/github_exporter/commit/560d4f452d3e94c4e20030c126bc69cf7ab32a5f))
* **flake:** updated lockfile [skip ci] ([d0f0db2](https://github.com/promhippie/github_exporter/commit/d0f0db239586ac844cb58f4256875a753dc24c6b))

## [14.1.0](https://github.com/promhippie/github_exporter/compare/v14.0.0...v14.1.0) (2026-05-31)

### Features

* **minor:** update module modernc.org/sqlite to v1.51.0 ([#694](https://github.com/promhippie/github_exporter/issues/694)) ([e015f83](https://github.com/promhippie/github_exporter/commit/e015f83f1d75f1f16629782e4924db1d9ec1984c))

### Bugfixes

* allow anonymous access again as regression issue ([f9b3017](https://github.com/promhippie/github_exporter/commit/f9b3017852396eb7092b09a34567721a5721df1a))

## [14.0.0](https://github.com/promhippie/github_exporter/compare/v13.0.0...v14.0.0) (2026-05-25)

### Features

* **major:** update module github.com/google/go-github/v86 to v88 ([#690](https://github.com/promhippie/github_exporter/issues/690)) ([0c593df](https://github.com/promhippie/github_exporter/commit/0c593df1e48120a617b114bb6a660cf0ddf021e0))
* **minor:** update module github.com/go-chi/chi/v5 to v5.3.0 ([#691](https://github.com/promhippie/github_exporter/issues/691)) ([792aee5](https://github.com/promhippie/github_exporter/commit/792aee5fe95f930dce455ec529575b9dfa4187ab))
* upgrade required go version to 1.26 ([4656ad3](https://github.com/promhippie/github_exporter/commit/4656ad3e1b87a16fe0f792d001ff56ad0c597af2))

### Bugfixes

* **deps:** pin golang docker tag to 91eda97 ([#693](https://github.com/promhippie/github_exporter/issues/693)) ([dccd87f](https://github.com/promhippie/github_exporter/commit/dccd87f0674e5e39fe45878bc4150dba24085a47))
* enforce 1.26.3 for docker image ([5c8d140](https://github.com/promhippie/github_exporter/commit/5c8d14057d93ca0f16ff20aa42ac081f05b2700a))

### Miscellaneous

* **flake:** updated lockfile [skip ci] ([ad0825d](https://github.com/promhippie/github_exporter/commit/ad0825d5e75e7bce71620524868419b7efbd9c5a))
* switch flake input to 25.11 release ([876b2d8](https://github.com/promhippie/github_exporter/commit/876b2d8e56770679ce4b426bc3d374947099cd7a))

## [13.0.0](https://github.com/promhippie/github_exporter/compare/v12.1.1...v13.0.0) (2026-05-18)

### Features

* **major:** update module github.com/google/go-github/v85 to v86 ([#685](https://github.com/promhippie/github_exporter/issues/685)) ([53e1182](https://github.com/promhippie/github_exporter/commit/53e11828f6e2b154f10393a198d35024c58b1813))
* **minor:** update module github.com/urfave/cli/v3 to v3.9.0 ([#688](https://github.com/promhippie/github_exporter/issues/688)) ([9541b98](https://github.com/promhippie/github_exporter/commit/9541b98a6b9b11580b727a9473ce111ec4a59f26))

### Miscellaneous

* **flake:** updated lockfile [skip ci] ([b7fcced](https://github.com/promhippie/github_exporter/commit/b7fcced4cdea47e556d4b149557007744e37b215))

## [12.1.1](https://github.com/promhippie/github_exporter/compare/v12.1.0...v12.1.1) (2026-05-11)

### Bugfixes

* honor insecure skip verify on github app authentication ([82ce02c](https://github.com/promhippie/github_exporter/commit/82ce02c709fb26df3bcba3ee8f9b5aa02a43b492))
* **patch:** update module modernc.org/sqlite to v1.50.1 ([#686](https://github.com/promhippie/github_exporter/issues/686)) ([3247074](https://github.com/promhippie/github_exporter/commit/324707408dd1a7563ea296ad83e63836a78f9b30))

### Miscellaneous

* **flake:** updated lockfile [skip ci] ([e3840ef](https://github.com/promhippie/github_exporter/commit/e3840efd4390c69fe198c961019822219cf607da))

## [12.1.0](https://github.com/promhippie/github_exporter/compare/v12.0.0...v12.1.0) (2026-05-04)

### Features

* **minor:** update module github.com/go-sql-driver/mysql to v1.10.0 ([#681](https://github.com/promhippie/github_exporter/issues/681)) ([bf3e421](https://github.com/promhippie/github_exporter/commit/bf3e42165ce1701ee2b7e007e4ec39bc89536e90))

### Miscellaneous

* **flake:** updated lockfile [skip ci] ([9fae81c](https://github.com/promhippie/github_exporter/commit/9fae81cfa2607900fb44b954340091bf8d817a99))

## [12.0.0](https://github.com/promhippie/github_exporter/compare/v11.6.0...v12.0.0) (2026-04-27)

### Features

* **major:** update module github.com/google/go-github/v84 to v85 ([#679](https://github.com/promhippie/github_exporter/issues/679)) ([33ac4bb](https://github.com/promhippie/github_exporter/commit/33ac4bb2c8455ed1d4f5615a51ef5dbd986091ec))
* **minor:** update module modernc.org/sqlite to v1.50.0 ([#680](https://github.com/promhippie/github_exporter/issues/680)) ([7f7fe62](https://github.com/promhippie/github_exporter/commit/7f7fe62c00e9f5ba38d521e60bba6aaf0ce51671))

### Miscellaneous

* **flake:** updated lockfile [skip ci] ([af95e39](https://github.com/promhippie/github_exporter/commit/af95e393b37af8b27c8567e0d9f48ba5d233563c))

## [11.6.0](https://github.com/promhippie/github_exporter/compare/v11.5.1...v11.6.0) (2026-04-20)

### Features

* **minor:** update module modernc.org/sqlite to v1.49.1 ([#678](https://github.com/promhippie/github_exporter/issues/678)) ([0943d58](https://github.com/promhippie/github_exporter/commit/0943d58eadcafb59f13b96af9b13857e02ac54d7))

### Bugfixes

* **deps:** update alpine:3.23 docker digest to 5b10f43 ([#676](https://github.com/promhippie/github_exporter/issues/676)) ([129c663](https://github.com/promhippie/github_exporter/commit/129c663474fdf21e7ef7c39f48de09da93f4be8f))

### Miscellaneous

* **flake:** updated lockfile [skip ci] ([7039f7f](https://github.com/promhippie/github_exporter/commit/7039f7fa661636cfa766ce6fb56fccf0c1dbba3f))

## [11.5.1](https://github.com/promhippie/github_exporter/compare/v11.5.0...v11.5.1) (2026-04-13)

### Bugfixes

* **patch:** update module modernc.org/sqlite to v1.48.2 ([#674](https://github.com/promhippie/github_exporter/issues/674)) ([12720d8](https://github.com/promhippie/github_exporter/commit/12720d89bf16845725db3d1298bd57df6d1c20da))

### Miscellaneous

* **flake:** updated lockfile [skip ci] ([ec13b24](https://github.com/promhippie/github_exporter/commit/ec13b246311678ad836ceb31e93eed2ed6e186c1))

## [11.5.0](https://github.com/promhippie/github_exporter/compare/v11.4.0...v11.5.0) (2026-04-06)

### Features

* **minor:** update module github.com/prometheus/exporter-toolkit to v0.16.0 ([#672](https://github.com/promhippie/github_exporter/issues/672)) ([2d75918](https://github.com/promhippie/github_exporter/commit/2d75918a258812ad6e47b7d9a5b169426989edbc))

### Bugfixes

* **patch:** update module github.com/lib/pq to v1.12.1 ([#668](https://github.com/promhippie/github_exporter/issues/668)) ([0619d81](https://github.com/promhippie/github_exporter/commit/0619d81117f129c412fe353cbf4bcbe29e929a36))
* **patch:** update module github.com/lib/pq to v1.12.2 ([#669](https://github.com/promhippie/github_exporter/issues/669)) ([17a31c5](https://github.com/promhippie/github_exporter/commit/17a31c510a78632d4560227627ad797fec633bb9))
* **patch:** update module github.com/lib/pq to v1.12.3 ([#670](https://github.com/promhippie/github_exporter/issues/670)) ([36ddad1](https://github.com/promhippie/github_exporter/commit/36ddad161a20c953c3b2df7c47c078f31c94f56d))
* **patch:** update module modernc.org/sqlite to v1.48.1 ([#671](https://github.com/promhippie/github_exporter/issues/671)) ([7695e09](https://github.com/promhippie/github_exporter/commit/7695e09a8229e1dbf5fd963a57ff5b5d6f0794c2))

### Miscellaneous

* **flake:** updated lockfile [skip ci] ([d95bfdb](https://github.com/promhippie/github_exporter/commit/d95bfdb31398fb2f0eaa84a333af5470ec5288d9))

## [11.4.0](https://github.com/promhippie/github_exporter/compare/v11.3.0...v11.4.0) (2026-03-30)

### Features

* **minor:** update module github.com/urfave/cli/v3 to v3.8.0 ([#665](https://github.com/promhippie/github_exporter/issues/665)) ([7861dd2](https://github.com/promhippie/github_exporter/commit/7861dd27b80e0c744929722f7e9469054400a5a9))
* **minor:** update module modernc.org/sqlite to v1.48.0 ([#667](https://github.com/promhippie/github_exporter/issues/667)) ([4862d58](https://github.com/promhippie/github_exporter/commit/4862d58b814f9b213af3def9ee2d307404c696de))

### Miscellaneous

* **deps:** bump github.com/buger/jsonparser from 1.1.1 to 1.1.2 ([6c1f1ba](https://github.com/promhippie/github_exporter/commit/6c1f1ba4428b055cace3b60c31211e3a1d8dfc97))
* **flake:** updated lockfile [skip ci] ([86e1e68](https://github.com/promhippie/github_exporter/commit/86e1e6858538ca8ea12ecf87857887374036bf39))

## [11.3.0](https://github.com/promhippie/github_exporter/compare/v11.2.0...v11.3.0) (2026-03-23)

### Features

* **minor:** update module github.com/lib/pq to v1.12.0 ([#661](https://github.com/promhippie/github_exporter/issues/661)) ([9c133ff](https://github.com/promhippie/github_exporter/commit/9c133ffa165d18dc8fe68d294119bf57120884c3))
* **minor:** update module modernc.org/sqlite to v1.47.0 ([#660](https://github.com/promhippie/github_exporter/issues/660)) ([8ca2e58](https://github.com/promhippie/github_exporter/commit/8ca2e588928da1a4fd022a94bfbf218cc8a3cee3))

### Bugfixes

* **patch:** update module modernc.org/sqlite to v1.46.2 ([#659](https://github.com/promhippie/github_exporter/issues/659)) ([aa17803](https://github.com/promhippie/github_exporter/commit/aa17803b2a8f77b6e9e9d98dc8db7d3834499778))

### Miscellaneous

* **flake:** updated lockfile [skip ci] ([c97b8af](https://github.com/promhippie/github_exporter/commit/c97b8af55b803b1ac603b58ef6099dfae46b5f45))

## [11.2.0](https://github.com/promhippie/github_exporter/compare/v11.1.0...v11.2.0) (2026-03-16)

### Features

* **minor:** update module github.com/bradleyfalzon/ghinstallation/v2 to v2.18.0 ([#656](https://github.com/promhippie/github_exporter/issues/656)) ([6f169cc](https://github.com/promhippie/github_exporter/commit/6f169ccc211673007425d1a1cee8f642682ca542))

### Miscellaneous

* **flake:** updated lockfile [skip ci] ([f0928d7](https://github.com/promhippie/github_exporter/commit/f0928d753c44f06b10896b360fbebf644801e993))

## [11.1.0](https://github.com/promhippie/github_exporter/compare/v11.0.0...v11.1.0) (2026-03-09)

### Features

* **minor:** update module golang.org/x/oauth2 to v0.36.0 ([#654](https://github.com/promhippie/github_exporter/issues/654)) ([f816a49](https://github.com/promhippie/github_exporter/commit/f816a49581b456f31cc608791073ddb4495c9cad))

### Miscellaneous

* **flake:** updated lockfile [skip ci] ([6aca91f](https://github.com/promhippie/github_exporter/commit/6aca91f5d9fe882c45434c2ca01a32e712cbdaee))

## [11.0.0](https://github.com/promhippie/github_exporter/compare/v10.0.0...v11.0.0) (2026-03-02)

### Features

* **major:** update module github.com/google/go-github/v83 to v84 ([#647](https://github.com/promhippie/github_exporter/issues/647)) ([e2641b8](https://github.com/promhippie/github_exporter/commit/e2641b82738c46e6e187a61c0c6c61231bd74da4))
* **minor:** update module github.com/urfave/cli/v3 to v3.7.0 ([#648](https://github.com/promhippie/github_exporter/issues/648)) ([60e909b](https://github.com/promhippie/github_exporter/commit/60e909b19c5c7949f8e02ae5bf66adf9797d0211))

### Miscellaneous

* enable skip-package-name-collision-with-go-std for revive ([fadf09b](https://github.com/promhippie/github_exporter/commit/fadf09bfcf138b36411df38186c0d5f81dc427a3))
* **flake:** updated lockfile [skip ci] ([5859741](https://github.com/promhippie/github_exporter/commit/58597410a95c37b69a3b699f41a7a73a08a19cfc))
* replace nixfmt package ([5a1a285](https://github.com/promhippie/github_exporter/commit/5a1a285a11bf411fafa8fe77b7271a065a82ab78))

## [10.0.0](https://github.com/promhippie/github_exporter/compare/v9.2.0...v10.0.0) (2026-02-23)

### Features

* **major:** update module github.com/google/go-github/v82 to v83 ([#642](https://github.com/promhippie/github_exporter/issues/642)) ([c6b371d](https://github.com/promhippie/github_exporter/commit/c6b371d4f8d89b33eab23acce55b5c886022802f))
* **minor:** update module modernc.org/sqlite to v1.46.0 ([#643](https://github.com/promhippie/github_exporter/issues/643)) ([f24dc12](https://github.com/promhippie/github_exporter/commit/f24dc12794601bb69763be0bf747179d80e9423e))

### Bugfixes

* **patch:** update module modernc.org/sqlite to v1.46.1 ([#644](https://github.com/promhippie/github_exporter/issues/644)) ([1d9407b](https://github.com/promhippie/github_exporter/commit/1d9407bdb47d82b55b634b441dcaaefcf8823189))

### Miscellaneous

* **deps:** bump filippo.io/edwards25519 from 1.1.0 to 1.1.1 ([2351052](https://github.com/promhippie/github_exporter/commit/23510524a42450ef904987bd8f4a0f4b15a1c2aa))
* **flake:** updated lockfile [skip ci] ([e96c9e9](https://github.com/promhippie/github_exporter/commit/e96c9e92f2e01e7a81e9408410d06b03fe8727ca))

## [9.2.0](https://github.com/promhippie/github_exporter/compare/v9.1.0...v9.2.0) (2026-02-16)

### Features

* **minor:** update module modernc.org/sqlite to v1.45.0 ([#639](https://github.com/promhippie/github_exporter/issues/639)) ([2fc3a58](https://github.com/promhippie/github_exporter/commit/2fc3a58e60cf7f138ed43ea26c6372a97e7dbeb6))

### Bugfixes

* **patch:** update module github.com/lib/pq to v1.11.2 ([#640](https://github.com/promhippie/github_exporter/issues/640)) ([3374358](https://github.com/promhippie/github_exporter/commit/3374358c8ab6dad9ff5cf75d7f4bca60078da2a7))

### Miscellaneous

* **flake:** updated lockfile [skip ci] ([4d5c65d](https://github.com/promhippie/github_exporter/commit/4d5c65d3a7254e34be4deba212b944ec5ec9b554))

## [9.1.0](https://github.com/promhippie/github_exporter/compare/v9.0.0...v9.1.0) (2026-02-09)

### Features

* **minor:** update module golang.org/x/oauth2 to v0.35.0 ([#638](https://github.com/promhippie/github_exporter/issues/638)) ([0b3f661](https://github.com/promhippie/github_exporter/commit/0b3f661e048682b10328873ceaee25efb0864644))

### Bugfixes

* **patch:** update module github.com/go-chi/chi/v5 to v5.2.5 ([#637](https://github.com/promhippie/github_exporter/issues/637)) ([2f93254](https://github.com/promhippie/github_exporter/commit/2f93254262ed48fe92afb724942ebafec00daf1a))

### Miscellaneous

* **flake:** updated lockfile [skip ci] ([a98d65f](https://github.com/promhippie/github_exporter/commit/a98d65f55f923a6264770ae85f4ce08147610c61))

## [9.0.0](https://github.com/promhippie/github_exporter/compare/v8.1.1...v9.0.0) (2026-02-02)

### Features

* **major:** update module github.com/google/go-github/v81 to v82 ([#633](https://github.com/promhippie/github_exporter/issues/633)) ([893bc15](https://github.com/promhippie/github_exporter/commit/893bc156384815f1f90d37cdf113f4ce4a2b5023))
* **minor:** update module github.com/lib/pq to v1.11.1 ([#635](https://github.com/promhippie/github_exporter/issues/635)) ([9f4a6c0](https://github.com/promhippie/github_exporter/commit/9f4a6c054f0fe0e5a0e75b829d56fbde7dd1b713))

### Bugfixes

* **deps:** update alpine:3.23 docker digest to 2510918 ([#634](https://github.com/promhippie/github_exporter/issues/634)) ([8ecab5f](https://github.com/promhippie/github_exporter/commit/8ecab5feff58638592fb7f78328677edec4f5280))

### Miscellaneous

* **flake:** updated lockfile [skip ci] ([58bdd21](https://github.com/promhippie/github_exporter/commit/58bdd21bb048a3dd63e8dc169075a598ef37b91a))

## [8.1.1](https://github.com/promhippie/github_exporter/compare/v8.1.0...v8.1.1) (2026-01-26)

### Bugfixes

* **patch:** update module modernc.org/sqlite to v1.44.2 ([#631](https://github.com/promhippie/github_exporter/issues/631)) ([7999910](https://github.com/promhippie/github_exporter/commit/79999109631b49e447d6e020efb65f00fc5a0b9d))
* **patch:** update module modernc.org/sqlite to v1.44.3 ([#632](https://github.com/promhippie/github_exporter/issues/632)) ([13bf411](https://github.com/promhippie/github_exporter/commit/13bf41129efb853472854d77fe3d72544c88883b))

### Miscellaneous

* **flake:** updated lockfile [skip ci] ([8ef816c](https://github.com/promhippie/github_exporter/commit/8ef816cb468d01af1f4a8f1cd5c8946e90f7071c))

## [8.1.0](https://github.com/promhippie/github_exporter/compare/v8.0.0...v8.1.0) (2026-01-19)

### Features

* **minor:** update module modernc.org/sqlite to v1.44.0 ([#626](https://github.com/promhippie/github_exporter/issues/626)) ([2c3e057](https://github.com/promhippie/github_exporter/commit/2c3e0579588d1f59bcd9366ea8bc05c131af9cf1))

### Bugfixes

* **patch:** update module github.com/go-chi/chi/v5 to v5.2.4 ([#627](https://github.com/promhippie/github_exporter/issues/627)) ([ec60f89](https://github.com/promhippie/github_exporter/commit/ec60f891012958bbd7c1ad465c4087866c718641))
* **patch:** update module github.com/urfave/cli/v3 to v3.6.2 ([#630](https://github.com/promhippie/github_exporter/issues/630)) ([4257cf4](https://github.com/promhippie/github_exporter/commit/4257cf4e7c012d4eb88157139d9d5418a35bdd4e))
* **patch:** update module modernc.org/sqlite to v1.44.1 ([#629](https://github.com/promhippie/github_exporter/issues/629)) ([c0efc59](https://github.com/promhippie/github_exporter/commit/c0efc59a18f3a082fe546c24e71969068a9fb06e))

### Miscellaneous

* **flake:** updated lockfile [skip ci] ([c5a3c52](https://github.com/promhippie/github_exporter/commit/c5a3c525dc9c6d82760a4f92a5fa58d73f286473))

## [8.0.0](https://github.com/promhippie/github_exporter/compare/v7.3.0...v8.0.0) (2026-01-12)

### Features

* **major:** update module github.com/google/go-github/v80 to v81 ([#622](https://github.com/promhippie/github_exporter/issues/622)) ([325d2e5](https://github.com/promhippie/github_exporter/commit/325d2e56e61d704e01ae4855262da6c5a17e7503))
* **minor:** update module modernc.org/sqlite to v1.43.0 ([#623](https://github.com/promhippie/github_exporter/issues/623)) ([2a924b6](https://github.com/promhippie/github_exporter/commit/2a924b6d122db211c6f9743f0509140cd0c1b82b))

### Bugfixes

* **patch:** update module github.com/prometheus/exporter-toolkit to v0.15.1 ([#620](https://github.com/promhippie/github_exporter/issues/620)) ([6d858c0](https://github.com/promhippie/github_exporter/commit/6d858c0a3cae9d6fcd6e29f8646b12281ce77f3c))

### Miscellaneous

* **flake:** updated lockfile [skip ci] ([336f885](https://github.com/promhippie/github_exporter/commit/336f885345bb6d6194878e3a49a3daf243734f2f))
* **flake:** updated lockfile [skip ci] ([3537c66](https://github.com/promhippie/github_exporter/commit/3537c6690513dbf9a0b1c7c0b563364a6bc1e896))

## [7.3.0](https://github.com/promhippie/github_exporter/compare/v7.2.0...v7.3.0) (2025-12-29)


### Features

* **minor:** update module modernc.org/sqlite to v1.42.1 ([#618](https://github.com/promhippie/github_exporter/issues/618)) ([9529089](https://github.com/promhippie/github_exporter/commit/9529089614eb61d1598aa9eea06765532eb4ec05))


### Bugfixes

* **patch:** update module modernc.org/sqlite to v1.42.2 ([#619](https://github.com/promhippie/github_exporter/issues/619)) ([1291a78](https://github.com/promhippie/github_exporter/commit/1291a78aab53bd2c552310cd7131b815a0d5dbf4))


### Miscellaneous

* **flake:** updated lockfile [skip ci] ([66e41ae](https://github.com/promhippie/github_exporter/commit/66e41ae29a4211377424ffe9022bab8c9ddac71f))

## [7.2.0](https://github.com/promhippie/github_exporter/compare/v7.1.0...v7.2.0) (2025-12-22)


### Features

* **minor:** update module modernc.org/sqlite to v1.41.0 ([#614](https://github.com/promhippie/github_exporter/issues/614)) ([846ca2f](https://github.com/promhippie/github_exporter/commit/846ca2ff91a66ff9ace16c99f019ff188a11b3c4))


### Bugfixes

* **deps:** update alpine:3.23 docker digest to 865b95f ([#612](https://github.com/promhippie/github_exporter/issues/612)) ([26aa8f1](https://github.com/promhippie/github_exporter/commit/26aa8f1cdf176803162b5bd077e0ed456e9ac610))


### Miscellaneous

* **flake:** updated lockfile [skip ci] ([d7cb076](https://github.com/promhippie/github_exporter/commit/d7cb076dc83254e3ffcd5ae8fdf4c6537b716fdf))

## [7.1.0](https://github.com/promhippie/github_exporter/compare/v7.0.0...v7.1.0) (2025-12-15)


### Features

* **minor:** update module golang.org/x/oauth2 to v0.34.0 ([#608](https://github.com/promhippie/github_exporter/issues/608)) ([d250bf4](https://github.com/promhippie/github_exporter/commit/d250bf45915b8b45304a07078b6bfffd6fbe5330))


### Miscellaneous

* **flake:** updated lockfile [skip ci] ([8df2595](https://github.com/promhippie/github_exporter/commit/8df2595d1f01c417a644388d0bb47f3a8312bf18))

## [7.0.0](https://github.com/promhippie/github_exporter/compare/v6.0.18...v7.0.0) (2025-12-08)


### Features

* **major:** update module github.com/google/go-github/v79 to v80 ([#602](https://github.com/promhippie/github_exporter/issues/602)) ([466a348](https://github.com/promhippie/github_exporter/commit/466a348a1dcf5d1e07885c2d15f41c78083ef418))
* **minor:** update alpine docker tag to v3.23 ([#601](https://github.com/promhippie/github_exporter/issues/601)) ([4cbe73a](https://github.com/promhippie/github_exporter/commit/4cbe73ab5923763d91e4b5d36e10ff08a6d84ca6))


### Bugfixes

* **patch:** update golang docker tag to v1.25.5 ([#600](https://github.com/promhippie/github_exporter/issues/600)) ([2c510b2](https://github.com/promhippie/github_exporter/commit/2c510b23709990c2c69b07a5c47f28b9eee7bbcd))


### Miscellaneous

* drop issue and pull request template ([d7d0d9a](https://github.com/promhippie/github_exporter/commit/d7d0d9aabb453264ab280bc3a71746a56debb08b))
* **flake:** updated lockfile [skip ci] ([3c77002](https://github.com/promhippie/github_exporter/commit/3c7700223bdf77cfb584c533b4ad6b218768d070))
* just format some yaml comment ([79ed41e](https://github.com/promhippie/github_exporter/commit/79ed41e5bf286da6fd93e908aaa79077066a9c2a))

## [6.0.18](https://github.com/promhippie/github_exporter/compare/v6.0.17...v6.0.18) (2025-12-01)


### Bugfixes

* **deps:** update quay.io/promhippie/github-exporter:latest docker digest to 4b21a7c ([4cf30d5](https://github.com/promhippie/github_exporter/commit/4cf30d5ba0f7499ac1b0f3599146919c6bebcc3d))


### Miscellaneous

* **flake:** updated lockfile [skip ci] ([a558e02](https://github.com/promhippie/github_exporter/commit/a558e029a7e2dcd70a3cff624acdc27437717181))

## [6.0.17](https://github.com/promhippie/github_exporter/compare/v6.0.16...v6.0.17) (2025-11-24)


### Bugfixes

* **deps:** pin quay.io/promhippie/github-exporter docker tag to fc20f12 ([64e385b](https://github.com/promhippie/github_exporter/commit/64e385be877daec89a2989ecdd39075e42f61662))
* **deps:** update module modernc.org/sqlite to v1.40.1 ([09c1793](https://github.com/promhippie/github_exporter/commit/09c17939972d53ebbbd1aeacc17217833b66d654))
* **deps:** update quay.io/promhippie/github-exporter:latest docker digest to 08dd0a1 ([a890216](https://github.com/promhippie/github_exporter/commit/a89021607b09c517b22967724a79e078f87a8109))
* **deps:** update quay.io/promhippie/github-exporter:latest docker digest to 0ee13e6 ([b0d0307](https://github.com/promhippie/github_exporter/commit/b0d03072518493d832ce37ca0bd5c7e4e3d1585a))
* **deps:** update quay.io/promhippie/github-exporter:latest docker digest to 19ec982 ([7266474](https://github.com/promhippie/github_exporter/commit/726647403cd2632ad57ce12fe561a9d7ef7eda73))
* **deps:** update quay.io/promhippie/github-exporter:latest docker digest to 1ca2c51 ([1a35360](https://github.com/promhippie/github_exporter/commit/1a35360d91202a58d69e152661e55d4d57e5a64f))
* **deps:** update quay.io/promhippie/github-exporter:latest docker digest to 4e5fc15 ([e2eb91d](https://github.com/promhippie/github_exporter/commit/e2eb91d1d480337c277bbb1be9d4ef033f53efda))
* **deps:** update quay.io/promhippie/github-exporter:latest docker digest to 7845e76 ([63eb13d](https://github.com/promhippie/github_exporter/commit/63eb13d3f9e6c815adf37c67d81087f0f4c7e38f))
* **deps:** update quay.io/promhippie/github-exporter:latest docker digest to 7ab849b ([a91c8ab](https://github.com/promhippie/github_exporter/commit/a91c8ab93430f4f1a8eac546f0c07ae6feee65fa))
* **deps:** update quay.io/promhippie/github-exporter:latest docker digest to 9d22804 ([bbfe2a8](https://github.com/promhippie/github_exporter/commit/bbfe2a8343c02468ac9f36c836db7ab2db794233))
* **deps:** update quay.io/promhippie/github-exporter:latest docker digest to a3dbbae ([497fa12](https://github.com/promhippie/github_exporter/commit/497fa122141bd3970fe8127414c68ebbc155db1d))
* **deps:** update quay.io/promhippie/github-exporter:latest docker digest to f074313 ([958b09d](https://github.com/promhippie/github_exporter/commit/958b09da76c7ec8355e89c3f6ff0be806509fbd5))


### Miscellaneous

* **deps:** bump golang.org/x/crypto from 0.44.0 to 0.45.0 ([4bf535d](https://github.com/promhippie/github_exporter/commit/4bf535df8db7ec835af37c559268d2f792132113))
* **flake:** updated lockfile [skip ci] ([216e6e8](https://github.com/promhippie/github_exporter/commit/216e6e84f84dd116e54fac0db872d70fd74e7791))

## [6.0.16](https://github.com/promhippie/github_exporter/compare/v6.0.15...v6.0.16) (2025-11-17)


### Bugfixes

* **deps:** update module github.com/golangci/golangci-lint/v2 to v2.6.2 ([f2138f2](https://github.com/promhippie/github_exporter/commit/f2138f2884d064d6fe72b8fee9aa16ca14bf1d4e))
* **deps:** update module github.com/google/go-github/v78 to v79 ([2910eb2](https://github.com/promhippie/github_exporter/commit/2910eb245c2a4c36c44c36aabcecae8852719e28))
* **deps:** update module github.com/urfave/cli/v3 to v3.6.1 ([205e107](https://github.com/promhippie/github_exporter/commit/205e107f256c05524f21aad818cc08d866d8bbf2))


### Miscellaneous

* **flake:** updated lockfile [skip ci] ([10d6dd3](https://github.com/promhippie/github_exporter/commit/10d6dd357f747911346ca633ef01b3ed40737b71))

## [6.0.15](https://github.com/promhippie/github_exporter/compare/v6.0.14...v6.0.15) (2025-11-10)


### Bugfixes

* **deps:** update golang docker tag to v1.25.4 ([c5400fc](https://github.com/promhippie/github_exporter/commit/c5400fca0dadf0d48ec212bb2f1f14ed09b1a8bf))
* **deps:** update golang:1.25.4-alpine3.21 docker digest to 3289aac ([8f3bd7d](https://github.com/promhippie/github_exporter/commit/8f3bd7dbf99833ebef6a16f6441db6535a74ff6d))
* **deps:** update module github.com/chaisql/chai to v0.18.0 ([6119c31](https://github.com/promhippie/github_exporter/commit/6119c3185738f25060db20cadd42ac578dab913f))
* **deps:** update module github.com/golangci/golangci-lint/v2 to v2.6.1 ([679655c](https://github.com/promhippie/github_exporter/commit/679655c7c9ca847ed5880597a4e1e7a6f5fda149))
* **deps:** update module github.com/google/go-github/v76 to v77 ([f49734d](https://github.com/promhippie/github_exporter/commit/f49734d6d4d230dabd01dfc36348b2ebf32d5e59))
* **deps:** update module github.com/google/go-github/v77 to v78 ([985aa83](https://github.com/promhippie/github_exporter/commit/985aa836b704b7106b9e8b41cd2e36e863883aa2))
* **deps:** update module github.com/urfave/cli/v3 to v3.6.0 ([6b566a3](https://github.com/promhippie/github_exporter/commit/6b566a392100ed6bb7026ea95ef448abe219f51c))
* **deps:** update module golang.org/x/oauth2 to v0.33.0 ([1dfe88a](https://github.com/promhippie/github_exporter/commit/1dfe88a9355fb7840c781b9265c26fd99f79650b))
* **deps:** update module modernc.org/sqlite to v1.40.0 ([89b69ae](https://github.com/promhippie/github_exporter/commit/89b69ae246842d93096575e43c5967d5817bf80a))


### Miscellaneous

* **flake:** updated lockfile [skip ci] ([3fc5600](https://github.com/promhippie/github_exporter/commit/3fc56001f3c96451cef4120ca8c5fd5593fb22ae))

## [6.0.14](https://github.com/promhippie/github_exporter/compare/v6.0.13...v6.0.14) (2025-11-03)


### Bugfixes

* **deps:** update module github.com/golangci/golangci-lint/v2 to v2.6.0 ([65dbe25](https://github.com/promhippie/github_exporter/commit/65dbe258e264da15a200ded3c24c8a0357686432))


### Miscellaneous

* **flake:** updated lockfile [skip ci] ([ed44882](https://github.com/promhippie/github_exporter/commit/ed448824979f44d16715d3bbbd762396cc49c343))

## [6.0.13](https://github.com/promhippie/github_exporter/compare/v6.0.12...v6.0.13) (2025-10-27)


### Bugfixes

* **deps:** update module github.com/prometheus/exporter-toolkit to v0.15.0 ([19295db](https://github.com/promhippie/github_exporter/commit/19295dbf7c9df89974c1f7cda8655ae1c9d636c5))
* **deps:** update module github.com/urfave/cli/v3 to v3.5.0 ([30afbf8](https://github.com/promhippie/github_exporter/commit/30afbf8cd94542671ebcbb1eaa9ddbd4d32f55df))


### Miscellaneous

* **flake:** updated lockfile [skip ci] ([c6f1629](https://github.com/promhippie/github_exporter/commit/c6f16297250d72ed59987a71ea672e3b179b18a6))

## [6.0.12](https://github.com/promhippie/github_exporter/compare/v6.0.11...v6.0.12) (2025-10-20)


### Bugfixes

* **deps:** update golang docker tag to v1.25.3 ([e7b664f](https://github.com/promhippie/github_exporter/commit/e7b664f16a1e57681d31dc20766d2c239f56f641))
* **deps:** update golang:1.25.3-alpine3.21 docker digest to 0c9f3e0 ([363452a](https://github.com/promhippie/github_exporter/commit/363452a22511757c62011b397d6b28393cf11f48))
* **deps:** update module github.com/google/go-github/v75 to v76 ([0f76d14](https://github.com/promhippie/github_exporter/commit/0f76d14d6b0875712fd1d5d7f6931052ecb2e78d))


### Miscellaneous

* **flake:** updated lockfile [skip ci] ([8d10477](https://github.com/promhippie/github_exporter/commit/8d1047784e2e763ba1e561c6835af713c3070159))

## [6.0.11](https://github.com/promhippie/github_exporter/compare/v6.0.10...v6.0.11) (2025-10-13)


### Bugfixes

* **deps:** update alpine:3.22 docker digest to 4b7ce07 ([22bba42](https://github.com/promhippie/github_exporter/commit/22bba425c3d6b9027b736e0774b6bfc2f7d4c99a))
* **deps:** update golang docker tag to v1.25.2 ([04b482f](https://github.com/promhippie/github_exporter/commit/04b482f0554fa0ce14d236415c843181e216131e))
* **deps:** update golang:1.25.2-alpine3.21 docker digest to 0134653 ([5d4e9c6](https://github.com/promhippie/github_exporter/commit/5d4e9c6cfc666e36247ea3435491a82108b772cf))
* **deps:** update golang:1.25.2-alpine3.21 docker digest to 0ae17b3 ([ce2cb23](https://github.com/promhippie/github_exporter/commit/ce2cb23afa451f940be283087b9f51931d0bbadf))
* **deps:** update golang:1.25.2-alpine3.21 docker digest to 7300a8d ([3ba10ac](https://github.com/promhippie/github_exporter/commit/3ba10acfab33ca3d4bd312cd5b46c1d0067bef04))
* **deps:** update module golang.org/x/oauth2 to v0.32.0 ([1d6c499](https://github.com/promhippie/github_exporter/commit/1d6c49955247da3c7ca778122a1e9b067b150229))
* **deps:** update module modernc.org/sqlite to v1.39.1 ([5bc5000](https://github.com/promhippie/github_exporter/commit/5bc5000b62f52aa74ea0a6fb3d114b37760ba2c5))


### Miscellaneous

* **flake:** updated lockfile [skip ci] ([c9bf05a](https://github.com/promhippie/github_exporter/commit/c9bf05a76624b27d82b09a5da35b27fb0e61ab51))

## [6.0.10](https://github.com/promhippie/github_exporter/compare/v6.0.9...v6.0.10) (2025-10-06)


### Bugfixes

* **deps:** update module github.com/bradleyfalzon/ghinstallation/v2 to v2.17.0 ([46947f6](https://github.com/promhippie/github_exporter/commit/46947f60bc492a8af5a5ac7cf857948e52920f27))


### Miscellaneous

* **flake:** updated lockfile [skip ci] ([2515a76](https://github.com/promhippie/github_exporter/commit/2515a760f925c3a6f3dcebbbf00e838698501e69))

## [6.0.9](https://github.com/promhippie/github_exporter/compare/v6.0.8...v6.0.9) (2025-09-29)


### Bugfixes

* **deps:** update module github.com/google/go-github/v74 to v75 ([a618bb4](https://github.com/promhippie/github_exporter/commit/a618bb49f79f441f5d2b888f7acc6febdfee929e))


### Miscellaneous

* **flake:** updated lockfile [skip ci] ([09e3732](https://github.com/promhippie/github_exporter/commit/09e3732858a579524f7898026f44d553e0305c0b))

## [6.0.8](https://github.com/promhippie/github_exporter/compare/v6.0.7...v6.0.8) (2025-09-22)


### Bugfixes

* **deps:** update module github.com/golangci/golangci-lint/v2 to v2.5.0 ([4c6b91e](https://github.com/promhippie/github_exporter/commit/4c6b91e5147da7c1bc195ff4e4d04a6e28c2f3ae))
* **deps:** update module modernc.org/sqlite to v1.39.0 ([b5ed326](https://github.com/promhippie/github_exporter/commit/b5ed3268129c130a6592ba50a1207f65deaff602))


### Miscellaneous

* **flake:** updated lockfile [skip ci] ([aa3993b](https://github.com/promhippie/github_exporter/commit/aa3993be9c9be109d0fd95e1f9ea2277bba96999))

## [6.0.7](https://github.com/promhippie/github_exporter/compare/v6.0.6...v6.0.7) (2025-09-15)


### Bugfixes

* **deps:** update module github.com/chaisql/chai to v0.17.0 ([c45ad72](https://github.com/promhippie/github_exporter/commit/c45ad7200e60fe5b47f400168c32b42413f4adbe))
* upgrade go to 1.25 to support latest version of chai ([404dc5d](https://github.com/promhippie/github_exporter/commit/404dc5ded18cb5e111adbe4d60d7a97ab77ffdce))


### Miscellaneous

* **flake:** updated lockfile [skip ci] ([8654ae5](https://github.com/promhippie/github_exporter/commit/8654ae5b67c9c54f5a17eaa9b3c4fc3e8b6e8b2f))
* move from baltorepo to cloudsmith ([4882040](https://github.com/promhippie/github_exporter/commit/4882040dae24f281204c13a015e71a7246fec712))

## [6.0.6](https://github.com/promhippie/github_exporter/compare/v6.0.5...v6.0.6) (2025-09-08)


### Bugfixes

* **deps:** update golang docker tag to v1.25.1 ([80a04d2](https://github.com/promhippie/github_exporter/commit/80a04d262b2fafcab16f7d1f3ded885aa3dab69e))
* **deps:** update golang:1.25.1-alpine3.21 docker digest to 331bde4 ([c6aeda8](https://github.com/promhippie/github_exporter/commit/c6aeda87c91ce6a9d6c0c9087806bb7b4887fc41))
* **deps:** update golang:1.25.1-alpine3.21 docker digest to a887c10 ([7451a0a](https://github.com/promhippie/github_exporter/commit/7451a0a9daa230ebde41c9f72273ee827ed968b6))
* **deps:** update module github.com/prometheus/client_golang to v1.23.1 ([a47e83c](https://github.com/promhippie/github_exporter/commit/a47e83cc1441aa67d762f7961ab03c008f3b5f4b))
* **deps:** update module github.com/prometheus/client_golang to v1.23.2 ([054dd53](https://github.com/promhippie/github_exporter/commit/054dd531921f5a4f0de933f227533f22a7d26e74))
* **deps:** update module github.com/prometheus/exporter-toolkit to v0.14.1 ([c93e2ed](https://github.com/promhippie/github_exporter/commit/c93e2ed4a35d2112f0c6e3b47eafa5792bec4ad8))
* **deps:** update module golang.org/x/oauth2 to v0.31.0 ([fe809d1](https://github.com/promhippie/github_exporter/commit/fe809d145c198a6b5a9d72c33862679c4e4a3e6c))


### Miscellaneous

* **flake:** updated lockfile [skip ci] ([1993224](https://github.com/promhippie/github_exporter/commit/19932249e8f5d11f6424392b77d7770e55c0dbb0))

## [6.0.5](https://github.com/promhippie/github_exporter/compare/v6.0.4...v6.0.5) (2025-09-01)


### Bugfixes

* **deps:** update module github.com/go-chi/chi/v5 to v5.2.3 ([50eed82](https://github.com/promhippie/github_exporter/commit/50eed82a9fbddbfe5611e453b6a10de7164911c5))
* **deps:** update module github.com/mgechev/revive to v1.12.0 ([72876fe](https://github.com/promhippie/github_exporter/commit/72876febe2d8179cffa3a5ae3000b96613371beb))
* **deps:** update module github.com/stretchr/testify to v1.11.1 ([97c55f8](https://github.com/promhippie/github_exporter/commit/97c55f856fa3ed2961e5ed01950c1e68774da7d1))


### Miscellaneous

* **flake:** updated lockfile [skip ci] ([7857d82](https://github.com/promhippie/github_exporter/commit/7857d821b8876fcc485418f415964613b01d52dc))

## [6.0.4](https://github.com/promhippie/github_exporter/compare/v6.0.3...v6.0.4) (2025-08-25)


### Bugfixes

* **deps:** update module github.com/stretchr/testify to v1.11.0 ([18fb560](https://github.com/promhippie/github_exporter/commit/18fb56000c98838362fe048f79d2f325b2703888))


### Miscellaneous

* **flake:** updated lockfile [skip ci] ([d2088f7](https://github.com/promhippie/github_exporter/commit/d2088f7b7b13ac9ec2cbad628731ce84eb0d0380))

## [6.0.3](https://github.com/promhippie/github_exporter/compare/v6.0.2...v6.0.3) (2025-08-18)


### Bugfixes

* correctly hand over goos/goarch to build task ([498ba62](https://github.com/promhippie/github_exporter/commit/498ba62afeede0aa5bd53e00151d5f366aad97cf))
* **deps:** update golang docker tag to v1.25.0 ([a136745](https://github.com/promhippie/github_exporter/commit/a136745765dff3b8926f7fc28761cf997c9250de))
* **deps:** update golang:1.25.0-alpine3.21 docker digest to 382d1a7 ([3d94d7c](https://github.com/promhippie/github_exporter/commit/3d94d7cc2cd2c42df9bd68a87b2c8a5478fe6755))
* **deps:** update golang:1.25.0-alpine3.21 docker digest to a92c1ab ([89834b4](https://github.com/promhippie/github_exporter/commit/89834b464c2ba9c2ff00c00cd1f827840bd31b92))
* **deps:** update golang:1.25.0-alpine3.21 docker digest to c8e1680 ([3d3f0a6](https://github.com/promhippie/github_exporter/commit/3d3f0a6c4b8d4da8c2764d34f4cd41dc7b0bd900))
* **deps:** update module github.com/chaisql/chai to v0.16.1 ([6cef7d4](https://github.com/promhippie/github_exporter/commit/6cef7d4f428bb421a527fc51e2ccb5f90bd07e7c))
* **deps:** update module github.com/golangci/golangci-lint/v2 to v2.4.0 ([11fb135](https://github.com/promhippie/github_exporter/commit/11fb135d72a46a2a9a5dc9559fda9aa3fb10b556))
* **deps:** update module github.com/urfave/cli/v3 to v3.3.9 ([b9bf54d](https://github.com/promhippie/github_exporter/commit/b9bf54d565f66084157eac33620745244135c4cf))
* **deps:** update module github.com/urfave/cli/v3 to v3.4.0 ([05e9685](https://github.com/promhippie/github_exporter/commit/05e968562ebf20dfb732fd5f059c184043918ca5))
* **deps:** update module github.com/urfave/cli/v3 to v3.4.1 ([ee3b9d3](https://github.com/promhippie/github_exporter/commit/ee3b9d36f3606d54f45ea69b433ba8867b3dd65a))


### Miscellaneous

* **flake:** updated lockfile [skip ci] ([cebc723](https://github.com/promhippie/github_exporter/commit/cebc7235eaefec3b7184244ea8d888bd56f16e30))

## [6.0.2](https://github.com/promhippie/github_exporter/compare/v6.0.1...v6.0.2) (2025-08-11)


### Bugfixes

* **deps:** update golang docker tag to v1.24.6 ([60015f4](https://github.com/promhippie/github_exporter/commit/60015f493a761ace813e1361844366cbdc1d1591))


### Miscellaneous

* **flake:** updated lockfile [skip ci] ([6ee9061](https://github.com/promhippie/github_exporter/commit/6ee9061120a8c984124fe896fbe928374d360de7))

## [6.0.1](https://github.com/promhippie/github_exporter/compare/v6.0.0...v6.0.1) (2025-08-04)


### Bugfixes

* **deps:** update module github.com/golangci/golangci-lint/v2 to v2.3.1 ([dda0731](https://github.com/promhippie/github_exporter/commit/dda073113ea6ed0423921fc3416dfb321a2227d7))
* **deps:** update module github.com/prometheus/client_golang to v1.23.0 ([f77de10](https://github.com/promhippie/github_exporter/commit/f77de10b51eee1141ffa748231a161ebf1f81144))
* **deps:** update module modernc.org/sqlite to v1.38.2 ([c3e747e](https://github.com/promhippie/github_exporter/commit/c3e747ea782030d9ceec17b1e40c9cac4cb95e99))


### Miscellaneous

* **flake:** updated lockfile [skip ci] ([80d3077](https://github.com/promhippie/github_exporter/commit/80d30776b53e214b77fb4460e463194277af587f))

## [6.0.0](https://github.com/promhippie/github_exporter/compare/v5.1.1...v6.0.0) (2025-07-28)


### Features

* **deps:** update module github.com/golangci/golangci-lint/v2 to v2.3.0 ([a0749e0](https://github.com/promhippie/github_exporter/commit/a0749e0878db7e28f3bf58cd77fbabb51a410be8))
* **deps:** update module github.com/google/go-github/v73 to v74 ([7bdf9f1](https://github.com/promhippie/github_exporter/commit/7bdf9f1d66e7e17bfe78443e67e474bdaccb7bd5))


### Bugfixes

* **deps:** update module github.com/cenkalti/backoff/v5 to v5.0.3 ([1154516](https://github.com/promhippie/github_exporter/commit/11545162dd9b7c67266af9990cc324df777d44c4))
* **deps:** update module modernc.org/sqlite to v1.38.1 ([6e27c16](https://github.com/promhippie/github_exporter/commit/6e27c163133307358fe457a8145a5f51b36590ec))


### Miscellaneous

* **deps:** update golang:1.24.5-alpine3.21 docker digest to 6edc205 ([73789af](https://github.com/promhippie/github_exporter/commit/73789af46ab60cd1e0e08151332f3b8ba05d8a7a))
* **flake:** updated lockfile [skip ci] ([5e1549f](https://github.com/promhippie/github_exporter/commit/5e1549f2fb87492973b046e4ad40fa2b567a2eed))
* **flake:** updated lockfile [skip ci] ([fe4b507](https://github.com/promhippie/github_exporter/commit/fe4b50758f323e04943b8c6922968d2144c3e1d3))

## [5.1.1](https://github.com/promhippie/github_exporter/compare/v5.1.0...v5.1.1) (2025-07-17)


### Bugfixes

* use correct build tags within build task for docker ([af6ff26](https://github.com/promhippie/github_exporter/commit/af6ff26e7ea4624eca98c449e136676e51b341b9))

## [5.1.0](https://github.com/promhippie/github_exporter/compare/v5.0.0...v5.1.0) (2025-07-17)


### Features

* reenable binaries for mips and mips64 ([16a025e](https://github.com/promhippie/github_exporter/commit/16a025eb7373f68097391496681dfaf7a945c192))


### Bugfixes

* use build tags for sqlite and chai ([a92651c](https://github.com/promhippie/github_exporter/commit/a92651c14edcc7b1380252d30febf2f468edcac4))

## [5.0.0](https://github.com/promhippie/github_exporter/compare/v4.1.1...v5.0.0) (2025-07-16)


### ⚠ BREAKING CHANGES

* update billing github endpoints
* restructure build and release process

### Features

* **deps:** update minor versions ([#492](https://github.com/promhippie/github_exporter/issues/492)) ([dcabfe3](https://github.com/promhippie/github_exporter/commit/dcabfe378f183edd4de9c5f4c1fc34cc6b7b0480))
* **deps:** update module github.com/google/go-github/v72 to v73 ([#502](https://github.com/promhippie/github_exporter/issues/502)) ([2370470](https://github.com/promhippie/github_exporter/commit/237047096bd87eac49b7e95cfee84936d48aae93))
* **deps:** update module github.com/mgechev/revive to v1.11.0 ([e471926](https://github.com/promhippie/github_exporter/commit/e471926b11501328ae6c195189c4338c38cb4a3c))
* **deps:** update module github.com/oklog/run to v1.2.0 ([#503](https://github.com/promhippie/github_exporter/issues/503)) ([e773469](https://github.com/promhippie/github_exporter/commit/e773469ab49277f66286befd6ae4726ba15de194))
* **deps:** update module modernc.org/sqlite to v1.38.0 ([#494](https://github.com/promhippie/github_exporter/issues/494)) ([fccc16e](https://github.com/promhippie/github_exporter/commit/fccc16e17ee9db9828a32e70e1202f1e4f24be39))
* restructure build and release process ([56a256f](https://github.com/promhippie/github_exporter/commit/56a256f5394ee27094469efd1d381689cfcda112))


### Bugfixes

* **deps:** update golang docker tag to v1.24.5 ([7f54b52](https://github.com/promhippie/github_exporter/commit/7f54b52b20343d66cc50da15cb42485deb198cb3))
* **deps:** update module github.com/golangci/golangci-lint/v2 to v2.2.2 ([ada2988](https://github.com/promhippie/github_exporter/commit/ada2988c1c261d3d7a642f609aaffe23ef44e476))
* **deps:** update module modernc.org/sqlite to v1.37.1 ([#491](https://github.com/promhippie/github_exporter/issues/491)) ([9ef5a7c](https://github.com/promhippie/github_exporter/commit/9ef5a7cfa0cc2347e62f271517bfdfe0bda9f217))
* **deps:** update patch versions ([#495](https://github.com/promhippie/github_exporter/issues/495)) ([0bdb35a](https://github.com/promhippie/github_exporter/commit/0bdb35a5f3ff6967f603b731645586530447a01e))
* update billing github endpoints ([cb3d1c3](https://github.com/promhippie/github_exporter/commit/cb3d1c39fc3d568e608f4ba185446a59dd7cbe83))


### Miscellaneous

* **deps:** bump github.com/go-chi/chi/v5 from 5.2.1 to 5.2.2 ([ca9ac03](https://github.com/promhippie/github_exporter/commit/ca9ac03fde33e46d96e3bd2c72e44c79422054b9))
* **deps:** pin dependencies ([933da70](https://github.com/promhippie/github_exporter/commit/933da70980fae4012eb29c3da119011fa40e1a2b))
* **deps:** update docker digests ([ab87bb9](https://github.com/promhippie/github_exporter/commit/ab87bb924bcf5a8d0223b7fa036c7e340003f292))
* **flake:** updated lockfile [skip ci] ([d371274](https://github.com/promhippie/github_exporter/commit/d37127403ac74b660e150d0449854d41246337f2))
* **flake:** updated lockfile [skip ci] ([6c6ae51](https://github.com/promhippie/github_exporter/commit/6c6ae51170f5f5f180336c597453061ba0d52fd9))
* **flake:** updated lockfile [skip ci] ([da7e1b3](https://github.com/promhippie/github_exporter/commit/da7e1b303ddb79af932db7e9924ca34c04102d58))
* **flake:** updated lockfile [skip ci] ([68525ac](https://github.com/promhippie/github_exporter/commit/68525ac197a41585f9c06c2b1273ede26d912a5d))
* **flake:** updated lockfile [skip ci] ([e48bc34](https://github.com/promhippie/github_exporter/commit/e48bc345212e026c3c44d3d45519e8a6ca33025b))
* **flake:** updated lockfile [skip ci] ([89cac2d](https://github.com/promhippie/github_exporter/commit/89cac2dc20c59616152e824944c8b44dac2cfff9))
* **flake:** updated lockfile [skip ci] ([388cd3a](https://github.com/promhippie/github_exporter/commit/388cd3ae4f1dda2c4b698210228133e59a579d7a))
* **flake:** updated lockfile [skip ci] ([de25547](https://github.com/promhippie/github_exporter/commit/de255470035e4f8aedbc880bdd2b1aa33cd19cc4))
* update bingo deps and go version ([31b2e2f](https://github.com/promhippie/github_exporter/commit/31b2e2f5db9d353b900c61cbd0aea39a89a21d9d))

## 4.1.1

The following sections list the changes for 4.1.1.

## Summary

 * Fix #485: Missing field updates for workflow jobs

## Details

 * Bugfix #485: Missing field updates for workflow jobs

   With the previous behavior the runner specific labels for worklow job metrics
   have always been empty. They we always set after the job started but have never
   been part of the database table update process.

   https://github.com/promhippie/github_exporter/issues/485


## 4.1.0

The following sections list the changes for 4.1.0.

## Summary

 * Enh #443: Extra config option to change the database purge window
 * Enh #469: Optional conclusion label for workflow jobs

## Details

 * Enhancement #443: Extra config option to change the database purge window

   We added a new option to optionally specify a different purge window for the
   database content if you are directly using a database source to read the metrics
   details.

   https://github.com/promhippie/github_exporter/pull/443

 * Enhancement #469: Optional conclusion label for workflow jobs

   We added another optional label which includes the `conclusion` value as an
   extra label as this could be different than the `status` value. This label got
   to be enabled by the `--collector.workflow_jobs.labels` flag or the
   `GITHUB_EXPORTER_WORKFLOW_JOBS_LABELS` environment variable.

   https://github.com/promhippie/github_exporter/pull/469


## 4.0.1

The following sections list the changes for 4.0.1.

## Summary

 * Fix #413: Show errors for database ping
 * Fix #414: Fix PostgreSQL identifiers to be bigint
 * Fix #417: Runner ID was being set to run ID for workflow_job
 * Fix #418: Include identifier in labels for workflow jobs
 * Fix #418: Update conclusion and completed_at columns

## Details

 * Bugfix #413: Show errors for database ping

   To get more details why a ping to the database fails while starting the exporter
   we have added an error output to the logging.

   https://github.com/promhippie/github_exporter/pull/413

 * Bugfix #414: Fix PostgreSQL identifiers to be bigint

   Since Github submit 64bit integers for the identifier of workflow jobs we had to
   fix the type to `BIGINT` for the database schema to avoid errors related to
   store events.

   https://github.com/promhippie/github_exporter/pull/414

 * Bugfix #417: Runner ID was being set to run ID for workflow_job

   While implementing the workflow job collector we simply attached the wrong
   identifier to the runner id which was base on the run ID. Future webhooks will
   store the right ID now.

   https://github.com/promhippie/github_exporter/pull/417

 * Bugfix #418: Include identifier in labels for workflow jobs

   To avoid errors related to already scraped metrics we have added the identifier
   to the default labels for the workflow job collector.

   https://github.com/promhippie/github_exporter/pull/418

 * Bugfix #418: Update conclusion and completed_at columns

   For the new workflow job collector we had been missing the `conclusion` and
   `completed_at` values, they will be stored by future webhook events.

   https://github.com/promhippie/github_exporter/pull/418


## 4.0.0

The following sections list the changes for 4.0.0.

## Summary

 * Chg #393: Switch to official logging library
 * Chg #405: New metrics and configs for workflow job collector
 * Chg #412: Change config and metric names for workflows
 * Enh #368: Add `actor.login` label to workflow collector

## Details

 * Change #393: Switch to official logging library

   Since there have been a structured logger part of the Go standard library we
   thought it's time to replace the library with that. Be aware that log messages
   should change a little bit.

   https://github.com/promhippie/github_exporter/issues/393

 * Change #405: New metrics and configs for workflow job collector

   We have added a new metric for the duration of the time since the workflow job
   was created, defined in minutes. Beside that we have added two additional
   configurations to query the workflows for a specific status and you are able to
   define a different timeframe than 12 hours now.

   https://github.com/promhippie/github_exporter/pull/405

 * Change #412: Change config and metric names for workflows

   We introduced a BREAKING CHANGE by renaming the config variables and metrics
   related to the workflows. Previously you had to set `--collector.workflows` or
   `GITHUB_EXPORTER_COLLECTOR_WORKFLOWS` to enable the collector, for being
   consistent with the new workflow job collector we have renamed them to
   `--collector.workflow_runs` and `GITHUB_EXPORTER_COLLECTOR_WORKFLOW_JOBS`, so be
   aware about that. Additionally we have also renamed the metrics a tiny bit
   matching the same suffix. We renamed them as an example from
   `github_workflow_status` to `github_workflow_run_status`.

   https://github.com/promhippie/github_exporter/pull/412

 * Enhancement #368: Add `actor.login` label to workflow collector

   Export an `actor.login` label for workflow collector which could be added to the
   labels optionally, please keep the label cardinality in mind while enabling this
   label.

   https://github.com/promhippie/github_exporter/issues/368


## 3.1.2

The following sections list the changes for 3.1.2.

## Summary

 * Fix #296: Drop out of order event if same timestamp as existing completed event

## Details

 * Bugfix #296: Drop out of order event if same timestamp as existing completed event

   We've fixed the behavior of out of order workflow events with the same
   timestamp, by preferring an already recorded `completed` event

   https://github.com/promhippie/github_exporter/issues/296
   https://github.com/promhippie/github_exporter/pull/298
   https://github.com/promhippie/github_exporter/pull/312


## 3.1.1

The following sections list the changes for 3.1.1.

## Summary

 * Fix #296: Drop out of order workflow webhook events
 * Fix #300: Rename package followin upstream genji package

## Details

 * Bugfix #296: Drop out of order workflow webhook events

   We've fixed the behavior of out of order workflow events by dropping them, since
   the events order is not guaranteed by GitHub

   https://github.com/promhippie/github_exporter/issues/296
   https://github.com/promhippie/github_exporter/pull/298

 * Bugfix #300: Rename package followin upstream genji package

   The upstream project of the genji database implementation have been renamed, to
   stay being able to upgrade the library we are force to rename it within this
   project as well. We keep the driver name compatible to existing installations.

   https://github.com/promhippie/github_exporter/issues/300


## 3.1.0

The following sections list the changes for 3.1.0.

## Summary

 * Fix #278: Create SQLite directory if it doesn't exist
 * Enh #277: Configurable labels for runner metrics
 * Enh #281: Add metrics for workflow timestamps

## Details

 * Bugfix #278: Create SQLite directory if it doesn't exist

   We have integrated a fix to always try to create the directory for the SQLite
   database if it doesn't exist. The exporter will fail to start if the directory
   does not exist and if it fails to create the directory for the database file.

   https://github.com/promhippie/github_exporter/issues/278

 * Enhancement #277: Configurable labels for runner metrics

   Initially we had a static list of available labels for the runner metrics, with
   this change we are getting more labels like the GitHub runner labels as
   Prometheus labels while they are configurable to avoid a high cardinality of
   Prometheus labels. Now you are able to get labels for `owner`, `id`, `name`,
   `os`, `status` and optionally `labels`.

   https://github.com/promhippie/github_exporter/issues/277

 * Enhancement #281: Add metrics for workflow timestamps

   We added new metrics to show multiple timestamps for the workflows like when the
   workflow have been created, updated and started. Please look at the
   documentation for the exact naming of these new metrics.

   https://github.com/promhippie/github_exporter/issues/281


## 3.0.1

The following sections list the changes for 3.0.1.

## Summary

 * Fix #270: Correctly store and retrieve records
 * Fix #272: Add SQLite and Genji if supported

## Details

 * Bugfix #270: Correctly store and retrieve records

   We had introduced a bug while switching between golang's sqlx and sql packages,
   with this fix all workflows should be stored and retrieved correctly.

   You got to make sure to delete the database which have been created with the
   3.0.0 release as the migration setup have been changed.

   https://github.com/promhippie/github_exporter/issues/270

 * Bugfix #272: Add SQLite and Genji if supported

   We haven't been able to build all supported binaries as some have been lacking
   support for the use libraries for SQLite and Genji. We have added build tags
   which enables or disables the database drivers if needed.

   https://github.com/promhippie/github_exporter/pull/272


## 3.0.0

The following sections list the changes for 3.0.0.

## Summary

 * Fix #267: Use right date for workflow durations
 * Chg #245: Read secrets form files
 * Enh #261: Rebuild workflow collector based on webhooks

## Details

 * Bugfix #267: Use right date for workflow durations

   We had used the creation date to detect the workflow duration, this have been
   replaced by the run started date to show the right duration time for the
   workflow.

   https://github.com/promhippie/github_exporter/issues/267

 * Change #245: Read secrets form files

   We have added proper support to load secrets like the token or the private key
   for app authentication from files or from base64-encoded strings. Just provide
   the flags or environment variables for token or private key with a DSN formatted
   string like `file://path/to/file` or `base64://Zm9vYmFy`.

   Since the private key for GitHub App authentication had been provided in
   base64-encoded format this is a breaking change as this won't work anymore until
   you prefix the value with `base64://`.

   https://github.com/promhippie/github_exporter/pull/245

 * Enhancement #261: Rebuild workflow collector based on webhooks

   We have rebuilt the workflow collector based on GitHub webhooks to get a more
   stable behavior and to avoid running into many rate limits. Receiving changes
   directly from gitHub instead of requesting it should improve the behavior a lot.
   Please read the docs to see how you can setup the required webhooks within
   GitHub, opening up the exporter for GitHub should be the most simple part.

   https://github.com/promhippie/github_exporter/issues/261


## 2.4.0

The following sections list the changes for 2.4.0.

## Summary

 * Enh #247: Add metrics for organization seats

## Details

 * Enhancement #247: Add metrics for organization seats

   We had been missing metrics about available and remaining seats within
   organizations. This change adds the two metrics `github_org_filled_seats` and
   `github_org_seats` related to that.

   https://github.com/promhippie/github_exporter/pull/247


## 2.3.0

The following sections list the changes for 2.3.0.

## Summary

 * Fix #230: Properly handle workflow status results
 * Enh #228: Enable app support for GitHub Enterprise

## Details

 * Bugfix #230: Properly handle workflow status results

   While a workflow is running the conclusion property provides an empty string, in
   order to get a proper value in this case we have changed the metric value to the
   status property which offers a useable fallback.

   https://github.com/promhippie/github_exporter/issues/230

 * Enhancement #228: Enable app support for GitHub Enterprise

   Previously we had support for GitHub applications for the SaaS version only,
   with this change you are also able to use application registration for GitHub
   Enterprise.

   https://github.com/promhippie/github_exporter/issues/228


## 2.2.1

The following sections list the changes for 2.2.1.

## Summary

 * Fix #216: Resolve nil pointer issues with responses

## Details

 * Bugfix #216: Resolve nil pointer issues with responses

   We have introduced previously a feature where we made sure to close all response
   bodies, but we forgot to properly check if these responses are really valid
   which lead to nil pointer dereference issues.

   https://github.com/promhippie/github_exporter/issues/216


## 2.2.0

The following sections list the changes for 2.2.0.

## Summary

 * Fix #190: Prevent concurrent scrapes
 * Enh #193: Integrate option pprof profiling
 * Enh #200: New metrics and configs for workflow collector

## Details

 * Bugfix #190: Prevent concurrent scrapes

   If the exporter got some kind of duplicated repository names configured it lead
   to errors because the label combination had been scraped already. We have added
   some simple checks to prevent duplicated exports an all currently available
   collectors.

   https://github.com/promhippie/github_exporter/issues/190

 * Enhancement #193: Integrate option pprof profiling

   We have added an option to enable a pprof endpoint for proper profiling support
   with the help of tools like Parca. The endpoint `/debug/pprof` can now
   optionally be enabled to get the profiling details for catching potential memory
   leaks.

   https://github.com/promhippie/github_exporter/pull/193

 * Enhancement #200: New metrics and configs for workflow collector

   We have added a new metric for the duration of the time since the workflow run
   was created, defined in minutes. Beside that we have added two additional
   configurations to query the workflows for a specific status and you are able to
   define a different timeframe than 12 hours now. Finally we have also added the
   run ID to the labels.

   https://github.com/promhippie/github_exporter/pull/200
   https://github.com/promhippie/github_exporter/pull/214


## 2.1.0

The following sections list the changes for 2.1.0.

## Summary

 * Enh #187: Integrate a flage to define pagination size

## Details

 * Enhancement #187: Integrate a flage to define pagination size

   There had been no way to set a specific page size before, we have added an
   option/flag that you are able to define the pagination size on your own to avoid
   running into rate limits.

   https://github.com/promhippie/github_exporter/issues/187


## 2.0.1

The following sections list the changes for 2.0.1.

## Summary

 * Fix #185: Improve parsing of private key for GitHub app

## Details

 * Bugfix #185: Improve parsing of private key for GitHub app

   Previously we always checked if a file with the value exists if a private key
   for GitHub app authentication have been provided, now I have switched it to try
   to base64 decode the string first, and try to load the file afterwards which
   works more reliable and avoids leaking the private key into the log output.

   https://github.com/promhippie/github_exporter/issues/185


## 2.0.0

The following sections list the changes for 2.0.0.

## Summary

 * Fix #184: Set right name/owner labels for runner metrics
 * Enh #123: Add metrics for GitHub runners
 * Enh #123: Add metrics for GitHub workflows
 * Enh #174: Merge all billing related metrics
 * Enh #174: Update all releated dependencies
 * Enh #183: Integrate admin stats for GitHub enterprise
 * Enh #184: Use getter functions to get values

## Details

 * Bugfix #184: Set right name/owner labels for runner metrics

   We introduced metrics for GitHub self-hosted runners but we missed some
   important labels as remaining todos. With this change this gets corrected to
   properly show the repo/org/enterprise where the runner have been attached to.

   https://github.com/promhippie/github_exporter/pull/184

 * Enhancement #123: Add metrics for GitHub runners

   We've added new metrics for selfhosted runners used per repo, org or enterprise
   to give the ability to check if the runners are online and busy.

   https://github.com/promhippie/github_exporter/issues/123

 * Enhancement #123: Add metrics for GitHub workflows

   We've added new metrics for the observability of GitHub workflows/actions, they
   are disabled by default because it could result in a high cardinality of the
   labels.

   https://github.com/promhippie/github_exporter/issues/123

 * Enhancement #174: Merge all billing related metrics

   We've merged the three available collectors only related to billing into a
   single billing collector to reduce the required options and simply because they
   related to each other.

   https://github.com/promhippie/github_exporter/pull/174

 * Enhancement #174: Update all releated dependencies

   We've updated all dependencies to the latest available versions, including the
   build tools provided by Bingo.

   https://github.com/promhippie/github_exporter/pull/174

 * Enhancement #183: Integrate admin stats for GitHub enterprise

   We've integrated another collector within this exporter to provide admin stats
   as metrics to get a general overview about the amount of repos, issues, pull
   requests and so on. Special thanks for the great initial work by @mafrosis, your
   effort is highly appreciated.

   https://github.com/promhippie/github_exporter/issues/183
   https://github.com/promhippie/github_exporter/pull/23

 * Enhancement #184: Use getter functions to get values

   To reduce the used boilerplate code and to better use the GitHub library we have
   updated most of the available collectors to simply use the provided getter
   functions instead of checking for nil values everywhere on our own.

   https://github.com/promhippie/github_exporter/pull/184


## 1.2.0

The following sections list the changes for 1.2.0.

## Summary

 * Enh #145: Add support for GitHub app

## Details

 * Enhancement #145: Add support for GitHub app

   We've added an integration with GitHub Apps. Organizations which are not able to
   use tokens for the API access are able to register a GitHub app for the API
   requests of this exporter now.

   https://github.com/promhippie/github_exporter/pull/145


## 1.1.1

The following sections list the changes for 1.1.1.

## Summary

 * Fix #75: Fixed wildcard matching for private repos

## Details

 * Bugfix #75: Fixed wildcard matching for private repos

   We have fixed the ability to match by globbing/wildcard for private
   repositories. So far the private repositories have been missing with the latest
   globbing/wildcard matching.

   https://github.com/promhippie/github_exporter/issues/75


## 1.1.0

The following sections list the changes for 1.1.0.

## Summary

 * Fix #67: Fixed typecasts within billing API
 * Chg #42: Drop darwin/386 release builds
 * Chg #45: Change docker image name
 * Chg #46: Generate metrics documentation
 * Chg #68: Add support for wildcard repo match
 * Chg #71: Integrate standard web config

## Details

 * Bugfix #67: Fixed typecasts within billing API

   In some cases it happened that the GitHub billing API responded with floats, but
   we only accepted integers. With this fix any number should be casted to floats
   all the time.

   https://github.com/promhippie/github_exporter/issues/67

 * Change #42: Drop darwin/386 release builds

   We dropped the build of 386 builds on Darwin as this architecture is not
   supported by current Go versions anymore.

   https://github.com/promhippie/github_exporter/issues/42

 * Change #45: Change docker image name

   We should use the same docker image name as all the other exporters within this
   organization. So we renamed the image from `promhippie/github_exporter` to
   `promhippie/github-exporter` to have the same naming convention as for the other
   exporters.

   https://github.com/promhippie/github_exporter/issues/45

 * Change #46: Generate metrics documentation

   We have added a script to automatically generate the available metrics within
   the documentation to prevent any documentation gaps. Within the `hack/` folder
   we got a small Go script which parses the available collectors and updates the
   documentation partial based on that.

   https://github.com/promhippie/github_exporter/issues/46

 * Change #68: Add support for wildcard repo match

   We integrated the functionality to add a wildcard matching for repository names
   to export metrics from. Now you don't need to add every single repo you want to
   match, you can add a whole organization.

   https://github.com/promhippie/github_exporter/issues/68

 * Change #71: Integrate standard web config

   We integrated the new web config from the Prometheus toolkit which provides a
   configuration for TLS support and also some basic builtin authentication. For
   the detailed configuration you check out the documentation.

   https://github.com/promhippie/github_exporter/issues/71


## 1.0.1

The following sections list the changes for 1.0.1.

## Summary

 * Fix #49: Fixed pointer references within exporters

## Details

 * Bugfix #49: Fixed pointer references within exporters

   So far we directly accessed common attributes on repos within the collectors,
   but as there could be corner cases where some attribute could be missing we add
   conditions to make sure only set values are getting called.

   https://github.com/promhippie/github_exporter/issues/49


## 1.0.0

The following sections list the changes for 1.0.0.

## Summary

 * Fix #18: Handle private repos counts not available to non-organization member
 * Chg #12: Refactor structure and integrate more metrics
 * Enh #19: Allow insecure TLS via CLI flag
 * Enh #20: Add flag to set /metrics endpoint request timeout

## Details

 * Bugfix #18: Handle private repos counts not available to non-organization member

   Fix the case where the account used to query GitHub API is not a member of a
   given organisation, it resulted in a segfault.

   https://github.com/promhippie/github_exporter/pull/18

 * Change #12: Refactor structure and integrate more metrics

   The structure of the repository should get overhauled and beside that we should
   gather more metrics per organization and per repository. Additionally we should
   also add support for GitHub Enterprise as requested within
   [#10](https://github.com/promhippie/github_exporter/issues/10).

   https://github.com/promhippie/github_exporter/issues/12

 * Enhancement #19: Allow insecure TLS via CLI flag

   In some cases it can be desirable to ignore certificate errors from the GitHub
   API - such as in the case of connecting to a private instance of GitHub
   Enterprise which uses a self-signed cert. This is exposed via the environment
   variable `GITHUB_EXPORTER_TLS_INSECURE` and the flag `--github.insecure`.

   https://github.com/promhippie/github_exporter/pull/19

 * Enhancement #20: Add flag to set /metrics endpoint request timeout

   When pulling a lot of data from the GitHub API, in some cases the default 10s
   timeout on the `/metrics` endpoint can be insufficient. This option allows the
   timeout to be configured via `GITHUB_EXPORTER_WEB_TIMEOUT` or `--web.timeout`

   https://github.com/promhippie/github_exporter/pull/20


## 0.1.0

The following sections list the changes for 0.1.0.

## Summary

 * Chg #11: Initial release of basic version

## Details

 * Change #11: Initial release of basic version

   Just prepared an initial basic version which could be released to the public.

   https://github.com/promhippie/github_exporter/issues/11


## 0.2.0

The following sections list the changes for 0.2.0.

## Summary

 * Chg #2: Renamed valid_response metric to up metric
 * Chg #4: Enforce a repo or an org flag

## Details

 * Change #2: Renamed valid_response metric to up metric

   The previous metric `github_valid_response` doesn't match the Prometheus
   conventions, so it have been renamed to `github_up` which properly signals if
   the exporter can gather metrics or not.

   https://github.com/promhippie/github_exporter/issues/2

 * Change #4: Enforce a repo or an org flag

   The exporter requires at least one organization or repository to work properly,
   integrated a check that something have been set when launching the exporter.

   https://github.com/promhippie/github_exporter/issues/4
