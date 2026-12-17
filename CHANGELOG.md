# Changelog

## [0.15.0](https://github.com/Lightfld/lightfield-go/compare/v0.14.0...v0.15.0) (2026-12-17)


### Features

* **api:** add private filesystem API for knowledge and skills (LFD-32648) ([9d31bb4](https://github.com/Lightfld/lightfield-go/commit/9d31bb460832612815302cd904d53c63a9fee57c))
* **api:** expose filesystem publicly, enable MCP access, and rename scope label (LFD-32956) ([f8c5ac0](https://github.com/Lightfld/lightfield-go/commit/f8c5ac0ba54453aaa4fd277f7589ee09251e55d9))
* **api:** expose read-only custom record email and meeting links (LFD-32244) ([cf6c52d](https://github.com/Lightfld/lightfield-go/commit/cf6c52d8082f1084cc80defd3cb755e3f9955445))
* **api:** trigger automations when emails or meetings are linked to or unlinked from custom records (LFD-32244) ([e3e14f9](https://github.com/Lightfld/lightfield-go/commit/e3e14f947045f042545cbf5112b6f7d96bc04b6e))
* **objects:** list trashed custom object records with status=trashed ([99c8995](https://github.com/Lightfld/lightfield-go/commit/99c89957c216fbff9bf1572ad0b40ef7683a0b22))


### Bug Fixes

* **emails:** hide account and opportunity links from callers without full access ([28ec956](https://github.com/Lightfld/lightfield-go/commit/28ec95615d9141d1cc7af4f3fab1c8e962b19531))
* **workspace-policies:** use a setting's own role limit instead of every limit above it ([b61ad20](https://github.com/Lightfld/lightfield-go/commit/b61ad205dd4b225cf14ee1f83cf27b333ab41b0f))
* **workspace-policy:** refuse connected account setting values the app can't offer ([ca07ba2](https://github.com/Lightfld/lightfield-go/commit/ca07ba21af0180b59b0fe5c9c4225448c5ee04f3))


### Documentation

* **api:** fix workspace policy descriptions and add examples ([3c70f03](https://github.com/Lightfld/lightfield-go/commit/3c70f03a2550d9d982c6e625e3a494cfedcae0cc))

## [0.14.0](https://github.com/Lightfld/lightfield-go/compare/v0.13.0...v0.14.0) (2026-11-24)


### Features

* **api:** and/or filters, field selection and sort on list endpoints ([04742aa](https://github.com/Lightfld/lightfield-go/commit/04742aa10b9ff1359d4a28cc620b0a6ef48a0a26))
* **api:** import files from Google Drive, OneDrive and SharePoint ([1155977](https://github.com/Lightfld/lightfield-go/commit/115597726773b3f600fedbc3b546f3d2a1a9bac9))
* **sequences:** enroll multichannel contacts that have only one channel ([3ca6e7e](https://github.com/Lightfld/lightfield-go/commit/3ca6e7edba21fc26b392b3176060b440fd3dae39))
* **sequences:** let an email step start a new thread instead of replying ([5c85407](https://github.com/Lightfld/lightfield-go/commit/5c8540795f2e8af77bcc986968abf0f681f136be))


### Bug Fixes

* **api:** LFD-30841 refuse autoCreateRecords when the caller may not create the accounts and contacts ([55c022f](https://github.com/Lightfld/lightfield-go/commit/55c022f0e5aec9658fa4012384c0a02c6a9e4c4b))
* **api:** LFD-30991 log the email or meeting and warn instead of refusing when auto-creation is restricted ([8cbc89d](https://github.com/Lightfld/lightfield-go/commit/8cbc89d30dd9f35eb8cbfc402667074972fe7889))
* **meetings:** reveal no attendee identity of a private meeting below full access (LFD-30931) ([9d7a66c](https://github.com/Lightfld/lightfield-go/commit/9d7a66cef9c6b1abdb6f8439ce3abcb311eab1eb))
* stop calling Gmail for attachments it keeps failing on (Close LFD-31245) ([5171961](https://github.com/Lightfld/lightfield-go/commit/51719615c3b83bfbc99edc9295c41fe9f4098038))


### Documentation

* say which contact and account fields take lists or objects ([fcb4cf1](https://github.com/Lightfld/lightfield-go/commit/fcb4cf1c3082d3c043b8efa74204ebc5adc468e9))

## [0.13.0](https://github.com/Lightfld/lightfield-go/compare/v0.12.0...v0.13.0) (2026-11-10)


### ⚠ BREAKING CHANGES

* **api:** retrieve can return a restricted stub for records the caller may only name (LFD-28834)

### Features

* **api:** accept and expose includeInCrm on channels ([9dab770](https://github.com/Lightfld/lightfield-go/commit/9dab77052abf7f47649e15597869f68edede67c3))
* **api:** read meeting recordings and upload them with audio or video ([140e2bc](https://github.com/Lightfld/lightfield-go/commit/140e2bcadf24f74c9105f4048c41416e30c7d3e3))
* **api:** retrieve can return a restricted stub for records the caller may only name (LFD-28834) ([23210da](https://github.com/Lightfld/lightfield-go/commit/23210dae9061d5980132e61ec2cce2bee7323d54))


### Bug Fixes

* **api:** LFD-30462 refuse sequence tests and their messages for records the member can't read in full ([4d63b05](https://github.com/Lightfld/lightfield-go/commit/4d63b05104058a3706cd92c2ecd831be00a29c9f))
* **api:** refuse a REST merge when the caller may see either record by name only (LFD-29658) ([67e2950](https://github.com/Lightfld/lightfield-go/commit/67e295043e5369e2cf8922d8ebff31bafb0cfaa3))
* **api:** REST and MCP lists return only the records the reader may read (LFD-29130) ([5c525f8](https://github.com/Lightfld/lightfield-go/commit/5c525f8d58d00c100f3faf0c7d5d3577d9553d6f))
* **files:** stop provider 502s from paging and tell clients when to stop retrying ([9d84b9b](https://github.com/Lightfld/lightfield-go/commit/9d84b9b2d88539916c1aa22cd630b75aef219ad0))


### Chores

* release 0.13.0 ([a8454c8](https://github.com/Lightfld/lightfield-go/commit/a8454c8596674ef4c12d1c21819436b65c89c8d8))


### Documentation

* **api:** align published contracts with current behavior ([d19ccfa](https://github.com/Lightfld/lightfield-go/commit/d19ccfac9ab0ab9819f06fe85e7ebacb91a0eb1e))
* **api:** regenerate the contact photo description in openapi.json ([2de73b0](https://github.com/Lightfld/lightfield-go/commit/2de73b0a4c9073474597b629812d4a7cdca12e60))

## [0.12.0](https://github.com/Lightfld/lightfield-go/compare/v0.11.0...v0.12.0) (2026-10-16)


### Features

* **sequences:** cap and rate-limit sequence test starts per workspace over REST (Close LFD-29075) ([8cbab95](https://github.com/Lightfld/lightfield-go/commit/8cbab95adfa56f12f2693aa8d98fbcfc7c9af6d4))
* **sequences:** list the variables a sequence template may use ([a084235](https://github.com/Lightfld/lightfield-go/commit/a08423544dfcbb2477cb51ea3cd8c540d7f5cece))
* **sequences:** read a sequence test run's result over REST ([ef6befd](https://github.com/Lightfld/lightfield-go/commit/ef6befd4ce7fe28dcfe432a6bb0fa3349a4891fc))
* **sequences:** start a sequence test run over REST ([c075357](https://github.com/Lightfld/lightfield-go/commit/c07535797f6c4a6304a229918f9292285d563c40))


### Bug Fixes

* **sequences:** document that a listed template variable ref needs a coalesce fallback ([4f38862](https://github.com/Lightfld/lightfield-go/commit/4f3886224fe1f44ac8785074feceaf9c7bd8255f))

## [0.11.0](https://github.com/Lightfld/lightfield-go/compare/v0.10.0...v0.11.0) (2026-09-17)


### Features

* **api:** add field value history ([93f88d1](https://github.com/Lightfld/lightfield-go/commit/93f88d106dd04d36cc9c78a1cc2583b5250a94e6))


### Bug Fixes

* **api:** surface pipeline write rules in API references ([4956026](https://github.com/Lightfld/lightfield-go/commit/4956026d61d4b559000ec2824e68ad0b6d4300ba))

## 0.10.0 (2026-07-28)

Full Changelog: [v0.9.0...v0.10.0](https://github.com/Lightfld/lightfield-go/compare/v0.9.0...v0.10.0)

### Features

* **api:** add delete endpoint ([166e105](https://github.com/Lightfld/lightfield-go/commit/166e105f8af05fc24e5dcbd8c0c8a4436c034afd))
* **api:** Channel & Message API ([f61254e](https://github.com/Lightfld/lightfield-go/commit/f61254eda36adfd7bf415be8ce8239c37a18954f))
* **api:** manual updates ([de2785c](https://github.com/Lightfld/lightfield-go/commit/de2785c02c91d5ef82b04e192305b238f4caf409))
* **api:** manual updates ([1cab0ee](https://github.com/Lightfld/lightfield-go/commit/1cab0ee8286becb85c9c1ea09a4a2fe8b5bbb8b0))
* **api:** Merge and delete records via the API and Python SDK ([9c83b44](https://github.com/Lightfld/lightfield-go/commit/9c83b448c5679a51bd3455218821813e7e16db43))
* **stlc:** configurable CI runner and private-production-repo support in workflow templates ([4d96b59](https://github.com/Lightfld/lightfield-go/commit/4d96b5997e20bcf9662ad8ba52a1f5c56edd24aa))

## 0.9.0 (2026-05-22)

Full Changelog: [v0.8.0...v0.9.0](https://github.com/Lightfld/lightfield-go/compare/v0.8.0...v0.9.0)

### Features

* **api:** Email API release ([3d34334](https://github.com/Lightfld/lightfield-go/commit/3d343343cf8adc90859bae794f0c2ea8e88b08e8))
* **api:** fix email request body to messageBody ([d612194](https://github.com/Lightfld/lightfield-go/commit/d612194a87052e85ed8c87933c3b3446c5fc02bf))

## 0.8.0 (2026-05-21)

Full Changelog: [v0.7.0-alpha...v0.8.0](https://github.com/Lightfld/lightfield-go/compare/v0.7.0-alpha...v0.8.0)

### Features

* **api:** allow email get + send API ([3329130](https://github.com/Lightfld/lightfield-go/commit/332913017fbcf983a3f6f11f985c1e875cd9b6a1))

## 0.7.0-alpha (2026-05-21)

Full Changelog: [v0.6.0-alpha...v0.7.0-alpha](https://github.com/Lightfld/lightfield-go/compare/v0.6.0-alpha...v0.7.0-alpha)

### Features

* **api:** add field/relationship param descriptions ([5ba8e7d](https://github.com/Lightfld/lightfield-go/commit/5ba8e7d9e6c3b12a8f1298def4b19cb7440c216a))
* **api:** add Go SDK and CLI targets to Stainless config ([891280c](https://github.com/Lightfld/lightfield-go/commit/891280c5773e89eaf407ef656af84dc610ccd359))
* **api:** manual updates ([0f6c7b9](https://github.com/Lightfld/lightfield-go/commit/0f6c7b9758907363cf5bd0de1721ad43bc485c59))
* **api:** manual updates ([e10ee46](https://github.com/Lightfld/lightfield-go/commit/e10ee4610017f096b1ece73bc026ab84d3b24c06))
* **api:** manual updates to test custom objects ([677ed2d](https://github.com/Lightfld/lightfield-go/commit/677ed2d21fa3bb28e83c3970de1c78f2463cd216))
* **api:** member and workflow run ([088de79](https://github.com/Lightfld/lightfield-go/commit/088de79fcd696f449732cba4903a5f416a9ae47a))
* **api:** release email API ([77d98e5](https://github.com/Lightfld/lightfield-go/commit/77d98e5db504a18e78ac09b34fb9d5c2eb764fb1))
* **api:** shorten system attribute prefixes, add attribute definition endpoint ([f96eca1](https://github.com/Lightfld/lightfield-go/commit/f96eca1f0b0fdcc0a935fd03723dda6d9a1cc0da))
* **api:** update field descriptions, plural to singular keys, change READONLY_MARKDOWN type to MARKDOWN ([efb8037](https://github.com/Lightfld/lightfield-go/commit/efb8037fc297fa90dbb55df237bf1d64d4461ebe))
* **api:** validate endpoint ([53abf6a](https://github.com/Lightfld/lightfield-go/commit/53abf6a02e78ebeb61502733353c1eda89a63454))
* **client:** optimize json encoder for internal types ([2877940](https://github.com/Lightfld/lightfield-go/commit/2877940a94c20bed5d29221ab3902c1f6068e659))
* **go:** add default http client with timeout ([ef55ea1](https://github.com/Lightfld/lightfield-go/commit/ef55ea1c5031e2f697f726a4173b8af80a6b6e5a))
* **internal:** support comma format in multipart form encoding ([6c1ac2b](https://github.com/Lightfld/lightfield-go/commit/6c1ac2b645da5624342ffd6aa13bf2698cb89792))
* support setting headers via env ([ea053af](https://github.com/Lightfld/lightfield-go/commit/ea053af182d19f57ec179fbe167f1da68b230b58))


### Bug Fixes

* **api:** resolve system and custom attribute collision error ([62a0eb5](https://github.com/Lightfld/lightfield-go/commit/62a0eb5a500426dc578f975eb005d21221d6fcea))
* **api:** tighten object API schemas and remove recursive JsonValue from OpenAPI ([50eb8ac](https://github.com/Lightfld/lightfield-go/commit/50eb8ac0546d7c2c51ca7b4cf57b5ba3bd27c9e2))
* **go:** avoid panic when http.DefaultTransport is wrapped ([35c90d4](https://github.com/Lightfld/lightfield-go/commit/35c90d4c749f121f845ddfe4a8ca2bf1fd93371c))
* prevent duplicate ? in query params ([fee8c86](https://github.com/Lightfld/lightfield-go/commit/fee8c862dee85bd5eca1da91e2b21aceaa9f9f36))


### Chores

* **api:** add response model refs ([1e3a1ac](https://github.com/Lightfld/lightfield-go/commit/1e3a1acf910aa3e2fb2c46b5ba5ab7b2f9c1ce23))
* avoid embedding reflect.Type for dead code elimination ([b58aaa7](https://github.com/Lightfld/lightfield-go/commit/b58aaa7730ba8e38412cf321506d20ec8a677f94))
* **ci:** skip lint on metadata-only changes ([7fa9b66](https://github.com/Lightfld/lightfield-go/commit/7fa9b669a8092772f68ac76f16f80c392356db41))
* **ci:** support opting out of skipping builds on metadata-only commits ([b04ed47](https://github.com/Lightfld/lightfield-go/commit/b04ed47c747aabf5bd42621263902b157bc730e7))
* **client:** fix multipart serialisation of Default() fields ([bc57e6b](https://github.com/Lightfld/lightfield-go/commit/bc57e6b350de76af5b88c200ca420bf67c01c262))
* configure new SDK language ([c9184c1](https://github.com/Lightfld/lightfield-go/commit/c9184c137ffa4c21ca94cfd75cb72277a9296fe3))
* configure new SDK language ([f3c1917](https://github.com/Lightfld/lightfield-go/commit/f3c1917ef35719f42b9cea95565bdcf77924e622))
* configure new SDK language ([c7a2815](https://github.com/Lightfld/lightfield-go/commit/c7a2815d3859ab44d07778d7afd45fce99929d85))
* **internal:** codegen related update ([21b4113](https://github.com/Lightfld/lightfield-go/commit/21b411308e7fd831a33b437479e04b60a7991fa8))
* **internal:** more robust bootstrap script ([3850c36](https://github.com/Lightfld/lightfield-go/commit/3850c3616a701bdb95089a9651efc2f838fa0bff))
* **internal:** support default value struct tag ([7815165](https://github.com/Lightfld/lightfield-go/commit/7815165c6a32d54c7eee5824a800210619c3d0ca))
* **internal:** tweak CI branches ([15774cc](https://github.com/Lightfld/lightfield-go/commit/15774cc3ea3327e98676e6a95e0228c4fa28b872))
* **internal:** update gitignore ([0652d9f](https://github.com/Lightfld/lightfield-go/commit/0652d9f5502e92e34bbc0b9d2e015d78a6e61362))
* redact api-key headers in debug logs ([af4d12b](https://github.com/Lightfld/lightfield-go/commit/af4d12b2b1e0e349b561579caa8e80060f4782ef))
* remove unnecessary error check for url parsing ([6d7b968](https://github.com/Lightfld/lightfield-go/commit/6d7b9682aa567df9348a014ea17aebaa0d9a9741))
* **tests:** bump steady to v0.19.4 ([49d9f32](https://github.com/Lightfld/lightfield-go/commit/49d9f3258f142d2af9161ea3606dbd4e4e2ce25b))
* **tests:** bump steady to v0.19.5 ([19a61c4](https://github.com/Lightfld/lightfield-go/commit/19a61c41f15de858dadce3eb14966ea0630efe02))
* **tests:** bump steady to v0.19.6 ([316f8f7](https://github.com/Lightfld/lightfield-go/commit/316f8f783b16e1dd489120a5c8febc04c6e91479))
* **tests:** bump steady to v0.19.7 ([50e6868](https://github.com/Lightfld/lightfield-go/commit/50e6868bea14dfb128c819c03ce370f7b97635df))
* **tests:** bump steady to v0.20.1 ([4a81542](https://github.com/Lightfld/lightfield-go/commit/4a815429f090e538643fded4635a2db1a2b360c4))
* **tests:** bump steady to v0.20.2 ([8d20577](https://github.com/Lightfld/lightfield-go/commit/8d2057778c157efa0d48febbf0523e658856c802))
* **tests:** bump steady to v0.22.1 ([9347560](https://github.com/Lightfld/lightfield-go/commit/93475602bd81e5a5dbee761129101cb04e13edeb))
* update docs for api:"required" ([d3b127d](https://github.com/Lightfld/lightfield-go/commit/d3b127d488f28c4c5107267e9955c26c29d5a148))
* update SDK settings ([b7c7d2c](https://github.com/Lightfld/lightfield-go/commit/b7c7d2c5110b08db3d0f0595dc4c895e9ebeb800))


### Refactors

* **tests:** switch from prism to steady ([ac726e9](https://github.com/Lightfld/lightfield-go/commit/ac726e9f4ef2b1b3d728808eca159fe6c851fffe))

## 0.6.0-alpha (2026-04-18)

Full Changelog: [v0.5.0-alpha...v0.6.0-alpha](https://github.com/Lightfld/lightfield-go/compare/v0.5.0-alpha...v0.6.0-alpha)

### Features

* **api:** add field/relationship param descriptions ([5ba8e7d](https://github.com/Lightfld/lightfield-go/commit/5ba8e7d9e6c3b12a8f1298def4b19cb7440c216a))
* **api:** add Go SDK and CLI targets to Stainless config ([891280c](https://github.com/Lightfld/lightfield-go/commit/891280c5773e89eaf407ef656af84dc610ccd359))
* **api:** manual updates ([0f6c7b9](https://github.com/Lightfld/lightfield-go/commit/0f6c7b9758907363cf5bd0de1721ad43bc485c59))
* **api:** manual updates ([e10ee46](https://github.com/Lightfld/lightfield-go/commit/e10ee4610017f096b1ece73bc026ab84d3b24c06))
* **api:** member and workflow run ([088de79](https://github.com/Lightfld/lightfield-go/commit/088de79fcd696f449732cba4903a5f416a9ae47a))
* **api:** shorten system attribute prefixes, add attribute definition endpoint ([f96eca1](https://github.com/Lightfld/lightfield-go/commit/f96eca1f0b0fdcc0a935fd03723dda6d9a1cc0da))
* **api:** update field descriptions, plural to singular keys, change READONLY_MARKDOWN type to MARKDOWN ([efb8037](https://github.com/Lightfld/lightfield-go/commit/efb8037fc297fa90dbb55df237bf1d64d4461ebe))
* **internal:** support comma format in multipart form encoding ([6c1ac2b](https://github.com/Lightfld/lightfield-go/commit/6c1ac2b645da5624342ffd6aa13bf2698cb89792))


### Bug Fixes

* **api:** resolve system and custom attribute collision error ([62a0eb5](https://github.com/Lightfld/lightfield-go/commit/62a0eb5a500426dc578f975eb005d21221d6fcea))
* **api:** tighten object API schemas and remove recursive JsonValue from OpenAPI ([50eb8ac](https://github.com/Lightfld/lightfield-go/commit/50eb8ac0546d7c2c51ca7b4cf57b5ba3bd27c9e2))
* prevent duplicate ? in query params ([fee8c86](https://github.com/Lightfld/lightfield-go/commit/fee8c862dee85bd5eca1da91e2b21aceaa9f9f36))


### Chores

* **api:** add response model refs ([1e3a1ac](https://github.com/Lightfld/lightfield-go/commit/1e3a1acf910aa3e2fb2c46b5ba5ab7b2f9c1ce23))
* **ci:** skip lint on metadata-only changes ([7fa9b66](https://github.com/Lightfld/lightfield-go/commit/7fa9b669a8092772f68ac76f16f80c392356db41))
* **ci:** support opting out of skipping builds on metadata-only commits ([b04ed47](https://github.com/Lightfld/lightfield-go/commit/b04ed47c747aabf5bd42621263902b157bc730e7))
* **client:** fix multipart serialisation of Default() fields ([bc57e6b](https://github.com/Lightfld/lightfield-go/commit/bc57e6b350de76af5b88c200ca420bf67c01c262))
* configure new SDK language ([c9184c1](https://github.com/Lightfld/lightfield-go/commit/c9184c137ffa4c21ca94cfd75cb72277a9296fe3))
* configure new SDK language ([f3c1917](https://github.com/Lightfld/lightfield-go/commit/f3c1917ef35719f42b9cea95565bdcf77924e622))
* configure new SDK language ([c7a2815](https://github.com/Lightfld/lightfield-go/commit/c7a2815d3859ab44d07778d7afd45fce99929d85))
* **internal:** codegen related update ([21b4113](https://github.com/Lightfld/lightfield-go/commit/21b411308e7fd831a33b437479e04b60a7991fa8))
* **internal:** support default value struct tag ([7815165](https://github.com/Lightfld/lightfield-go/commit/7815165c6a32d54c7eee5824a800210619c3d0ca))
* **internal:** tweak CI branches ([15774cc](https://github.com/Lightfld/lightfield-go/commit/15774cc3ea3327e98676e6a95e0228c4fa28b872))
* **internal:** update gitignore ([0652d9f](https://github.com/Lightfld/lightfield-go/commit/0652d9f5502e92e34bbc0b9d2e015d78a6e61362))
* remove unnecessary error check for url parsing ([6d7b968](https://github.com/Lightfld/lightfield-go/commit/6d7b9682aa567df9348a014ea17aebaa0d9a9741))
* **tests:** bump steady to v0.19.4 ([49d9f32](https://github.com/Lightfld/lightfield-go/commit/49d9f3258f142d2af9161ea3606dbd4e4e2ce25b))
* **tests:** bump steady to v0.19.5 ([19a61c4](https://github.com/Lightfld/lightfield-go/commit/19a61c41f15de858dadce3eb14966ea0630efe02))
* **tests:** bump steady to v0.19.6 ([316f8f7](https://github.com/Lightfld/lightfield-go/commit/316f8f783b16e1dd489120a5c8febc04c6e91479))
* **tests:** bump steady to v0.19.7 ([50e6868](https://github.com/Lightfld/lightfield-go/commit/50e6868bea14dfb128c819c03ce370f7b97635df))
* **tests:** bump steady to v0.20.1 ([4a81542](https://github.com/Lightfld/lightfield-go/commit/4a815429f090e538643fded4635a2db1a2b360c4))
* **tests:** bump steady to v0.20.2 ([8d20577](https://github.com/Lightfld/lightfield-go/commit/8d2057778c157efa0d48febbf0523e658856c802))
* update docs for api:"required" ([d3b127d](https://github.com/Lightfld/lightfield-go/commit/d3b127d488f28c4c5107267e9955c26c29d5a148))
* update SDK settings ([b7c7d2c](https://github.com/Lightfld/lightfield-go/commit/b7c7d2c5110b08db3d0f0595dc4c895e9ebeb800))


### Refactors

* **tests:** switch from prism to steady ([ac726e9](https://github.com/Lightfld/lightfield-go/commit/ac726e9f4ef2b1b3d728808eca159fe6c851fffe))

## 0.5.0-alpha (2026-04-17)

Full Changelog: [v0.4.1-alpha...v0.5.0-alpha](https://github.com/Lightfld/lightfield-go/compare/v0.4.1-alpha...v0.5.0-alpha)

### Features

* **api:** add field/relationship param descriptions ([5ba8e7d](https://github.com/Lightfld/lightfield-go/commit/5ba8e7d9e6c3b12a8f1298def4b19cb7440c216a))
* **api:** add Go SDK and CLI targets to Stainless config ([891280c](https://github.com/Lightfld/lightfield-go/commit/891280c5773e89eaf407ef656af84dc610ccd359))
* **api:** manual updates ([0f6c7b9](https://github.com/Lightfld/lightfield-go/commit/0f6c7b9758907363cf5bd0de1721ad43bc485c59))
* **api:** manual updates ([e10ee46](https://github.com/Lightfld/lightfield-go/commit/e10ee4610017f096b1ece73bc026ab84d3b24c06))
* **api:** member and workflow run ([088de79](https://github.com/Lightfld/lightfield-go/commit/088de79fcd696f449732cba4903a5f416a9ae47a))
* **api:** shorten system attribute prefixes, add attribute definition endpoint ([f96eca1](https://github.com/Lightfld/lightfield-go/commit/f96eca1f0b0fdcc0a935fd03723dda6d9a1cc0da))
* **api:** update field descriptions, plural to singular keys, change READONLY_MARKDOWN type to MARKDOWN ([efb8037](https://github.com/Lightfld/lightfield-go/commit/efb8037fc297fa90dbb55df237bf1d64d4461ebe))
* **internal:** support comma format in multipart form encoding ([6c1ac2b](https://github.com/Lightfld/lightfield-go/commit/6c1ac2b645da5624342ffd6aa13bf2698cb89792))


### Bug Fixes

* **api:** resolve system and custom attribute collision error ([62a0eb5](https://github.com/Lightfld/lightfield-go/commit/62a0eb5a500426dc578f975eb005d21221d6fcea))
* **api:** tighten object API schemas and remove recursive JsonValue from OpenAPI ([50eb8ac](https://github.com/Lightfld/lightfield-go/commit/50eb8ac0546d7c2c51ca7b4cf57b5ba3bd27c9e2))
* prevent duplicate ? in query params ([fee8c86](https://github.com/Lightfld/lightfield-go/commit/fee8c862dee85bd5eca1da91e2b21aceaa9f9f36))


### Chores

* **api:** add response model refs ([1e3a1ac](https://github.com/Lightfld/lightfield-go/commit/1e3a1acf910aa3e2fb2c46b5ba5ab7b2f9c1ce23))
* **ci:** skip lint on metadata-only changes ([7fa9b66](https://github.com/Lightfld/lightfield-go/commit/7fa9b669a8092772f68ac76f16f80c392356db41))
* **ci:** support opting out of skipping builds on metadata-only commits ([b04ed47](https://github.com/Lightfld/lightfield-go/commit/b04ed47c747aabf5bd42621263902b157bc730e7))
* **client:** fix multipart serialisation of Default() fields ([bc57e6b](https://github.com/Lightfld/lightfield-go/commit/bc57e6b350de76af5b88c200ca420bf67c01c262))
* configure new SDK language ([c9184c1](https://github.com/Lightfld/lightfield-go/commit/c9184c137ffa4c21ca94cfd75cb72277a9296fe3))
* configure new SDK language ([f3c1917](https://github.com/Lightfld/lightfield-go/commit/f3c1917ef35719f42b9cea95565bdcf77924e622))
* configure new SDK language ([c7a2815](https://github.com/Lightfld/lightfield-go/commit/c7a2815d3859ab44d07778d7afd45fce99929d85))
* **internal:** codegen related update ([21b4113](https://github.com/Lightfld/lightfield-go/commit/21b411308e7fd831a33b437479e04b60a7991fa8))
* **internal:** support default value struct tag ([7815165](https://github.com/Lightfld/lightfield-go/commit/7815165c6a32d54c7eee5824a800210619c3d0ca))
* **internal:** tweak CI branches ([15774cc](https://github.com/Lightfld/lightfield-go/commit/15774cc3ea3327e98676e6a95e0228c4fa28b872))
* **internal:** update gitignore ([0652d9f](https://github.com/Lightfld/lightfield-go/commit/0652d9f5502e92e34bbc0b9d2e015d78a6e61362))
* remove unnecessary error check for url parsing ([6d7b968](https://github.com/Lightfld/lightfield-go/commit/6d7b9682aa567df9348a014ea17aebaa0d9a9741))
* **tests:** bump steady to v0.19.4 ([49d9f32](https://github.com/Lightfld/lightfield-go/commit/49d9f3258f142d2af9161ea3606dbd4e4e2ce25b))
* **tests:** bump steady to v0.19.5 ([19a61c4](https://github.com/Lightfld/lightfield-go/commit/19a61c41f15de858dadce3eb14966ea0630efe02))
* **tests:** bump steady to v0.19.6 ([316f8f7](https://github.com/Lightfld/lightfield-go/commit/316f8f783b16e1dd489120a5c8febc04c6e91479))
* **tests:** bump steady to v0.19.7 ([50e6868](https://github.com/Lightfld/lightfield-go/commit/50e6868bea14dfb128c819c03ce370f7b97635df))
* **tests:** bump steady to v0.20.1 ([4a81542](https://github.com/Lightfld/lightfield-go/commit/4a815429f090e538643fded4635a2db1a2b360c4))
* **tests:** bump steady to v0.20.2 ([8d20577](https://github.com/Lightfld/lightfield-go/commit/8d2057778c157efa0d48febbf0523e658856c802))
* update docs for api:"required" ([d3b127d](https://github.com/Lightfld/lightfield-go/commit/d3b127d488f28c4c5107267e9955c26c29d5a148))
* update SDK settings ([b7c7d2c](https://github.com/Lightfld/lightfield-go/commit/b7c7d2c5110b08db3d0f0595dc4c895e9ebeb800))


### Refactors

* **tests:** switch from prism to steady ([ac726e9](https://github.com/Lightfld/lightfield-go/commit/ac726e9f4ef2b1b3d728808eca159fe6c851fffe))

## 0.4.1-alpha (2026-04-17)

Full Changelog: [v0.4.0-alpha...v0.4.1-alpha](https://github.com/Lightfld/lightfield-go/compare/v0.4.0-alpha...v0.4.1-alpha)

### Bug Fixes

* **api:** tighten object API schemas and remove recursive JsonValue from OpenAPI ([50eb8ac](https://github.com/Lightfld/lightfield-go/commit/50eb8ac0546d7c2c51ca7b4cf57b5ba3bd27c9e2))

## 0.4.0-alpha (2026-04-01)

Full Changelog: [v0.3.2-alpha...v0.4.0-alpha](https://github.com/Lightfld/lightfield-go/compare/v0.3.2-alpha...v0.4.0-alpha)

### Features

* **internal:** support comma format in multipart form encoding ([6c1ac2b](https://github.com/Lightfld/lightfield-go/commit/6c1ac2b645da5624342ffd6aa13bf2698cb89792))


### Bug Fixes

* prevent duplicate ? in query params ([fee8c86](https://github.com/Lightfld/lightfield-go/commit/fee8c862dee85bd5eca1da91e2b21aceaa9f9f36))


### Chores

* **ci:** skip lint on metadata-only changes ([7fa9b66](https://github.com/Lightfld/lightfield-go/commit/7fa9b669a8092772f68ac76f16f80c392356db41))
* **ci:** support opting out of skipping builds on metadata-only commits ([b04ed47](https://github.com/Lightfld/lightfield-go/commit/b04ed47c747aabf5bd42621263902b157bc730e7))
* **client:** fix multipart serialisation of Default() fields ([bc57e6b](https://github.com/Lightfld/lightfield-go/commit/bc57e6b350de76af5b88c200ca420bf67c01c262))
* **internal:** support default value struct tag ([7815165](https://github.com/Lightfld/lightfield-go/commit/7815165c6a32d54c7eee5824a800210619c3d0ca))
* **internal:** update gitignore ([0652d9f](https://github.com/Lightfld/lightfield-go/commit/0652d9f5502e92e34bbc0b9d2e015d78a6e61362))
* remove unnecessary error check for url parsing ([6d7b968](https://github.com/Lightfld/lightfield-go/commit/6d7b9682aa567df9348a014ea17aebaa0d9a9741))
* **tests:** bump steady to v0.19.4 ([49d9f32](https://github.com/Lightfld/lightfield-go/commit/49d9f3258f142d2af9161ea3606dbd4e4e2ce25b))
* **tests:** bump steady to v0.19.5 ([19a61c4](https://github.com/Lightfld/lightfield-go/commit/19a61c41f15de858dadce3eb14966ea0630efe02))
* **tests:** bump steady to v0.19.6 ([316f8f7](https://github.com/Lightfld/lightfield-go/commit/316f8f783b16e1dd489120a5c8febc04c6e91479))
* **tests:** bump steady to v0.19.7 ([50e6868](https://github.com/Lightfld/lightfield-go/commit/50e6868bea14dfb128c819c03ce370f7b97635df))
* **tests:** bump steady to v0.20.1 ([4a81542](https://github.com/Lightfld/lightfield-go/commit/4a815429f090e538643fded4635a2db1a2b360c4))
* **tests:** bump steady to v0.20.2 ([8d20577](https://github.com/Lightfld/lightfield-go/commit/8d2057778c157efa0d48febbf0523e658856c802))
* update docs for api:"required" ([d3b127d](https://github.com/Lightfld/lightfield-go/commit/d3b127d488f28c4c5107267e9955c26c29d5a148))

## 0.3.2-alpha (2026-03-20)

Full Changelog: [v0.3.1-alpha...v0.3.2-alpha](https://github.com/Lightfld/lightfield-go/compare/v0.3.1-alpha...v0.3.2-alpha)

### Bug Fixes

* **api:** resolve system and custom attribute collision error ([62a0eb5](https://github.com/Lightfld/lightfield-go/commit/62a0eb5a500426dc578f975eb005d21221d6fcea))

## 0.3.1-alpha (2026-03-20)

Full Changelog: [v0.3.0-alpha...v0.3.1-alpha](https://github.com/Lightfld/lightfield-go/compare/v0.3.0-alpha...v0.3.1-alpha)

### Chores

* **api:** add response model refs ([1e3a1ac](https://github.com/Lightfld/lightfield-go/commit/1e3a1acf910aa3e2fb2c46b5ba5ab7b2f9c1ce23))

## 0.3.0-alpha (2026-03-20)

Full Changelog: [v0.2.0...v0.3.0-alpha](https://github.com/Lightfld/lightfield-go/compare/v0.2.0...v0.3.0-alpha)

### Features

* **api:** add field/relationship param descriptions ([5ba8e7d](https://github.com/Lightfld/lightfield-go/commit/5ba8e7d9e6c3b12a8f1298def4b19cb7440c216a))
* **api:** manual updates ([0f6c7b9](https://github.com/Lightfld/lightfield-go/commit/0f6c7b9758907363cf5bd0de1721ad43bc485c59))
* **api:** manual updates ([e10ee46](https://github.com/Lightfld/lightfield-go/commit/e10ee4610017f096b1ece73bc026ab84d3b24c06))
* **api:** member and workflow run ([088de79](https://github.com/Lightfld/lightfield-go/commit/088de79fcd696f449732cba4903a5f416a9ae47a))
* **api:** update field descriptions, plural to singular keys, change READONLY_MARKDOWN type to MARKDOWN ([efb8037](https://github.com/Lightfld/lightfield-go/commit/efb8037fc297fa90dbb55df237bf1d64d4461ebe))


### Chores

* configure new SDK language ([c9184c1](https://github.com/Lightfld/lightfield-go/commit/c9184c137ffa4c21ca94cfd75cb72277a9296fe3))
* **internal:** codegen related update ([21b4113](https://github.com/Lightfld/lightfield-go/commit/21b411308e7fd831a33b437479e04b60a7991fa8))
* **internal:** tweak CI branches ([15774cc](https://github.com/Lightfld/lightfield-go/commit/15774cc3ea3327e98676e6a95e0228c4fa28b872))


### Refactors

* **tests:** switch from prism to steady ([ac726e9](https://github.com/Lightfld/lightfield-go/commit/ac726e9f4ef2b1b3d728808eca159fe6c851fffe))

## 0.2.0 (2026-03-17)

Full Changelog: [v0.1.0...v0.2.0](https://github.com/Lightfld/lightfield-go/compare/v0.1.0...v0.2.0)

### Features

* **api:** shorten system attribute prefixes, add attribute definition endpoint ([f96eca1](https://github.com/Lightfld/lightfield-go/commit/f96eca1f0b0fdcc0a935fd03723dda6d9a1cc0da))

## 0.1.0 (2026-03-17)

Full Changelog: [v0.0.2...v0.1.0](https://github.com/Lightfld/lightfield-go/compare/v0.0.2...v0.1.0)

### Features

* **api:** add Go SDK and CLI targets to Stainless config ([891280c](https://github.com/Lightfld/lightfield-go/commit/891280c5773e89eaf407ef656af84dc610ccd359))

## 0.0.2 (2026-03-17)

Full Changelog: [v0.0.1...v0.0.2](https://github.com/Lightfld/lightfield-go/compare/v0.0.1...v0.0.2)

### Chores

* configure new SDK language ([f3c1917](https://github.com/Lightfld/lightfield-go/commit/f3c1917ef35719f42b9cea95565bdcf77924e622))
* configure new SDK language ([c7a2815](https://github.com/Lightfld/lightfield-go/commit/c7a2815d3859ab44d07778d7afd45fce99929d85))
* update SDK settings ([b7c7d2c](https://github.com/Lightfld/lightfield-go/commit/b7c7d2c5110b08db3d0f0595dc4c895e9ebeb800))
