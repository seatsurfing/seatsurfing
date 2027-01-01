# Changelog

## [1.152.1](https://github.com/seatsurfing/seatsurfing/compare/v1.152.0...v1.152.1) (2027-01-01)


### 🐛 Bug Fixes

* **deps:** bump chart.js from 4.6.3 to 4.6.4 in /ui in the production-dependencies group across 1 directory ([#3127](https://github.com/seatsurfing/seatsurfing/issues/3127)) ([5c431f1](https://github.com/seatsurfing/seatsurfing/commit/5c431f1ec7a0b0fe89fea8b603a27a4ad83e72c8))
* **deps:** bump github.com/emersion/go-webdav from 0.8.1 to 0.8.2 in /server in the minor-and-patch group ([#3128](https://github.com/seatsurfing/seatsurfing/issues/3128)) ([65b4d82](https://github.com/seatsurfing/seatsurfing/commit/65b4d82d08b734d4be4b7a81f9af2b7fde39bf73))
* **deps:** bump react-tooltip from 6.0.14 to 6.0.15 in /ui in the production-dependencies group across 1 directory ([#3125](https://github.com/seatsurfing/seatsurfing/issues/3125)) ([6adcd95](https://github.com/seatsurfing/seatsurfing/commit/6adcd95573ed22469dbd01b091b52daa00dcdd1b))
* **server:** protect service account password auth ([#3129](https://github.com/seatsurfing/seatsurfing/issues/3129)) ([099c4d0](https://github.com/seatsurfing/seatsurfing/commit/099c4d0d723d391ae9de44df849f4509c3ebf14b))

## [1.152.0](https://github.com/seatsurfing/seatsurfing/compare/v1.151.3...v1.152.0) (2026-12-30)


### ✨ Features

* **main:** add approval notification mail for recurring bookings ([#3123](https://github.com/seatsurfing/seatsurfing/issues/3123)) ([bae5bb3](https://github.com/seatsurfing/seatsurfing/commit/bae5bb3dee49867aa134a3cfd690ee2be6279522))


### 🐛 Bug Fixes

* **main:** add approver admins to booking approval notification and remove disabled users ([#3122](https://github.com/seatsurfing/seatsurfing/issues/3122)) ([d7b3b03](https://github.com/seatsurfing/seatsurfing/commit/d7b3b0323e5a6c38865cc61c94475c01db67d62d))
* **main:** drop stored CalDAV password when CalDAV URL changes ([#3120](https://github.com/seatsurfing/seatsurfing/issues/3120)) ([7cb14fb](https://github.com/seatsurfing/seatsurfing/commit/7cb14fb3a9a397367850e9546c6ce509f50590a3))
* **main:** mark feature flag BLOCK_PRIVATE_OUTBOUND as deprecated and introduce ALLOW_PRIVATE_OUTBOUND ([#3124](https://github.com/seatsurfing/seatsurfing/issues/3124)) ([f3d4434](https://github.com/seatsurfing/seatsurfing/commit/f3d44340e1ff0c235f8627283bddf3d104ebaab1))

## [1.151.3](https://github.com/seatsurfing/seatsurfing/compare/v1.151.2...v1.151.3) (2026-12-28)


### 🐛 Bug Fixes

* **booking-ui:** hide security tab in user preferences in embedded mode ([#3118](https://github.com/seatsurfing/seatsurfing/issues/3118)) ([5214532](https://github.com/seatsurfing/seatsurfing/commit/52145325a14336386518ca2ef049abeab14bfdef))
* **main:** require current password when changing own password ([#3119](https://github.com/seatsurfing/seatsurfing/issues/3119)) ([bc80150](https://github.com/seatsurfing/seatsurfing/commit/bc80150e249f8d4bb98443a26bd70937dc8b776d))
* **server:** align user credential cleanup ([#3111](https://github.com/seatsurfing/seatsurfing/issues/3111)) ([a354827](https://github.com/seatsurfing/seatsurfing/commit/a354827cac98f3bd72f5dfcf4f6aa9889fc0ba59))
* **server:** bind org deletion confirmations to the requesting user ([#3114](https://github.com/seatsurfing/seatsurfing/issues/3114)) ([259b82f](https://github.com/seatsurfing/seatsurfing/commit/259b82fc72e7ee085573a2899a94c4a6d948ae92))
* **server:** bound daily-basis duration check by configured limit ([#3115](https://github.com/seatsurfing/seatsurfing/issues/3115)) ([aeff124](https://github.com/seatsurfing/seatsurfing/commit/aeff124ffd09aa9656041a47e18757d6957324a6))
* **server:** bound JSON request parsing ([#3110](https://github.com/seatsurfing/seatsurfing/issues/3110)) ([591c3e3](https://github.com/seatsurfing/seatsurfing/commit/591c3e3b1b26be5b9efb3f661600c622723084db))
* **server:** limit outbound response body size ([#3113](https://github.com/seatsurfing/seatsurfing/issues/3113)) ([61f9bd0](https://github.com/seatsurfing/seatsurfing/commit/61f9bd0fbda715a815acdc56a220a5c2084f6ad8))
* **server:** reject session creation when e-mail changed during login ([#3109](https://github.com/seatsurfing/seatsurfing/issues/3109)) ([4da6e57](https://github.com/seatsurfing/seatsurfing/commit/4da6e5729392d40a99082b305308430edcebe43e))
* **server:** validate date range of space availability queries ([#3112](https://github.com/seatsurfing/seatsurfing/issues/3112)) ([3e074c0](https://github.com/seatsurfing/seatsurfing/commit/3e074c049164dafea906a9ed92f8d04517586adf))


### 📚 Documentation

* **main:** add security contributors ([#3116](https://github.com/seatsurfing/seatsurfing/issues/3116)) ([ec82073](https://github.com/seatsurfing/seatsurfing/commit/ec820730b40a50e5612154520f593d7ea8425415))

## [1.151.2](https://github.com/seatsurfing/seatsurfing/compare/v1.151.1...v1.151.2) (2026-12-27)


### 🐛 Bug Fixes

* **admin-ui:** allow public booking without explicite approver group ([#3100](https://github.com/seatsurfing/seatsurfing/issues/3100)) ([207f036](https://github.com/seatsurfing/seatsurfing/commit/207f036e634ebe320b6f8218aaad9c58d6e5c1ef))
* **booking-ui:** highlight active bookings ([#3094](https://github.com/seatsurfing/seatsurfing/issues/3094)) ([a950745](https://github.com/seatsurfing/seatsurfing/commit/a950745d921250cc5a2b73bd82747ee20d00c89d))
* **booking-ui:** show only approved bookings for buddies ([#3095](https://github.com/seatsurfing/seatsurfing/issues/3095)) ([018e01d](https://github.com/seatsurfing/seatsurfing/commit/018e01db23c5845f14d5013442440c27e3b95b92))
* **deps:** bump react-flatpickr from 4.0.11 to 4.1.0 in /ui in the production-dependencies group across 1 directory ([#3097](https://github.com/seatsurfing/seatsurfing/issues/3097)) ([b559c71](https://github.com/seatsurfing/seatsurfing/commit/b559c7189b0d4bf0baced598f0f1ca2281aaa91d))
* **deps:** bump the minor-and-patch group in /server with 2 updates ([#3091](https://github.com/seatsurfing/seatsurfing/issues/3091)) ([0b6d69f](https://github.com/seatsurfing/seatsurfing/commit/0b6d69ff46da82b06014d0d40976743a87d27eb6))
* **deps:** bump the production-dependencies group across 1 directory with 2 updates ([#3090](https://github.com/seatsurfing/seatsurfing/issues/3090)) ([e6e9ad2](https://github.com/seatsurfing/seatsurfing/commit/e6e9ad264906d4fe4c0d2ddf83a8a5aa2034f1ad))
* **server:** keep account status when an administrator edits a user ([#3106](https://github.com/seatsurfing/seatsurfing/issues/3106)) ([286b97d](https://github.com/seatsurfing/seatsurfing/commit/286b97db73bed84822666e88cbf74786ce367c1c))
* **server:** prevent bypassing booking deletion rules via update and series delete ([#3105](https://github.com/seatsurfing/seatsurfing/issues/3105)) ([bcb9232](https://github.com/seatsurfing/seatsurfing/commit/bcb92326aed3ba7efafff67b7b69d2d4f96b073d))
* **server:** revoke sessions when a user's e-mail address changes ([#3104](https://github.com/seatsurfing/seatsurfing/issues/3104)) ([297216f](https://github.com/seatsurfing/seatsurfing/commit/297216f15bc9aef704609f2bf3357238088a6abd))


### 📚 Documentation

* **main:** add security contributors ([#3089](https://github.com/seatsurfing/seatsurfing/issues/3089)) ([e19daa1](https://github.com/seatsurfing/seatsurfing/commit/e19daa12369c6ad863c004dcb982fe3f52a0e1fb))

## [1.151.1](https://github.com/seatsurfing/seatsurfing/compare/v1.151.0...v1.151.1) (2026-12-23)


### 🐛 Bug Fixes

* **booking-ui:** update translation for mailLanguageFollowUI ([#3085](https://github.com/seatsurfing/seatsurfing/issues/3085)) ([b2e8284](https://github.com/seatsurfing/seatsurfing/commit/b2e8284ace3ed0434059d8cd40cd9b917d39ad64))
* **deps:** bump next from 16.5.1 to 16.5.2 in /ui in the production-dependencies group across 1 directory ([#3086](https://github.com/seatsurfing/seatsurfing/issues/3086)) ([06a6d6e](https://github.com/seatsurfing/seatsurfing/commit/06a6d6e088bd081cb94019991d943f45415a96a7))
* **server:** harden login against parallel and concurrent requests ([#3083](https://github.com/seatsurfing/seatsurfing/issues/3083)) ([8322241](https://github.com/seatsurfing/seatsurfing/commit/8322241d4b174da7ac6fd6bf22ad5fea4f60b0b4))
* **server:** link SSO accounts to the identity provider subject ([#3081](https://github.com/seatsurfing/seatsurfing/issues/3081)) ([820547b](https://github.com/seatsurfing/seatsurfing/commit/820547b8109f164e581b45734982396b2bd87feb))
* **server:** replace roles, permissions and mappings atomically ([#3082](https://github.com/seatsurfing/seatsurfing/issues/3082)) ([a1abc47](https://github.com/seatsurfing/seatsurfing/commit/a1abc4729c599607ce670bb3b1f1e12c0ad3897e))
* **server:** respect hidden locations in buddy feature ([#3074](https://github.com/seatsurfing/seatsurfing/issues/3074)) ([d164a32](https://github.com/seatsurfing/seatsurfing/commit/d164a32d1f36bb2b819a72f3a1c35ae93cdd0ff3))

## [1.151.0](https://github.com/seatsurfing/seatsurfing/compare/v1.150.1...v1.151.0) (2026-12-22)


### ✨ Features

* **admin-ui:** add preview to markdown text fields ([#3067](https://github.com/seatsurfing/seatsurfing/issues/3067)) ([1c3eabc](https://github.com/seatsurfing/seatsurfing/commit/1c3eabc3d6615f7b15dc75fdc63129bc104754b1))
* **booking-ui:** highlight buddy seat ([#3078](https://github.com/seatsurfing/seatsurfing/issues/3078)) ([68c01f0](https://github.com/seatsurfing/seatsurfing/commit/68c01f005215eb06736b49feafec59b6028f8dca))
* **main:** update translations ([#3076](https://github.com/seatsurfing/seatsurfing/issues/3076)) ([cff4a20](https://github.com/seatsurfing/seatsurfing/commit/cff4a20515f3f035a8f0277456bb6368220c0034))
* **server:** add translations for emails ([#3077](https://github.com/seatsurfing/seatsurfing/issues/3077)) ([4b2bfbe](https://github.com/seatsurfing/seatsurfing/commit/4b2bfbe538d82ee180fe6739d0da7f7d8b89df93))


### 🐛 Bug Fixes

* **booking-ui:** update space style on public booking page ([#3068](https://github.com/seatsurfing/seatsurfing/issues/3068)) ([3b8ce62](https://github.com/seatsurfing/seatsurfing/commit/3b8ce62284320c16723a198e41fe6971667bfd53))
* **deps:** bump golang.org/x/crypto from 0.61.0 to 0.62.0 in /server in the minor-and-patch group ([#3080](https://github.com/seatsurfing/seatsurfing/issues/3080)) ([b8f7f67](https://github.com/seatsurfing/seatsurfing/commit/b8f7f672a93d5ea254ee88d39f4ccecf5442185e))
* **server:** bind password-reset links to e-mail address and revoke on credential change ([#3070](https://github.com/seatsurfing/seatsurfing/issues/3070)) ([91a3bea](https://github.com/seatsurfing/seatsurfing/commit/91a3beaf5bcf199b7f52bfb9080593d60f7a775e))
* **server:** revoke stale org contact e-mail confirmations and check state type ([#3073](https://github.com/seatsurfing/seatsurfing/issues/3073)) ([29aaa47](https://github.com/seatsurfing/seatsurfing/commit/29aaa474288fb8b50eb34916109b15c5c2923370))


### 📚 Documentation

* **main:** add security contributors ([#3075](https://github.com/seatsurfing/seatsurfing/issues/3075)) ([5b30483](https://github.com/seatsurfing/seatsurfing/commit/5b30483a3caff4b7cc9747ba60a72ffed345a996))
* **main:** fix outdated Go version and translation paths in CONTRIBUTING ([#3069](https://github.com/seatsurfing/seatsurfing/issues/3069)) ([f7bc730](https://github.com/seatsurfing/seatsurfing/commit/f7bc730c541acc81f0e0cafee4ddb3b77faeb549))

## [1.150.1](https://github.com/seatsurfing/seatsurfing/compare/v1.150.0...v1.150.1) (2026-12-19)


### 🐛 Bug Fixes

* **booking-ui:** optimize save button in user preferences modal and make CalDav password write-only ([#3061](https://github.com/seatsurfing/seatsurfing/issues/3061)) ([0030dd0](https://github.com/seatsurfing/seatsurfing/commit/0030dd08ed30fc49b1df10d9b71e732b98a89f3d))
* **server:** revoke stale user invitation links on e-mail change and re-send ([#3064](https://github.com/seatsurfing/seatsurfing/issues/3064)) ([9390dae](https://github.com/seatsurfing/seatsurfing/commit/9390dae283fdae96ebbe05abe2ca83ebbe683cbe))

## [1.150.0](https://github.com/seatsurfing/seatsurfing/compare/v1.149.2...v1.150.0) (2026-12-19)


### ✨ Features

* **admin-ui:** improve filtering on user admin UI ([#3049](https://github.com/seatsurfing/seatsurfing/issues/3049)) ([61d8ffb](https://github.com/seatsurfing/seatsurfing/commit/61d8ffb0a1d3495f413004426f67ced7e07ab939))
* **booking-ui:** show buddy names and add "book nearby" button ([#3053](https://github.com/seatsurfing/seatsurfing/issues/3053)) ([71b7e3a](https://github.com/seatsurfing/seatsurfing/commit/71b7e3a56d4a5fa6803a0bf5b930620da5c8f484))


### 🐛 Bug Fixes

* **admin-ui:** improve data filtering on admin report page ([#3050](https://github.com/seatsurfing/seatsurfing/issues/3050)) ([3e7308f](https://github.com/seatsurfing/seatsurfing/commit/3e7308f8949cbab2fdef69a1a17647addc4de855))
* **booking-ui:** add "discard changes" question to user preference dialog ([#3051](https://github.com/seatsurfing/seatsurfing/issues/3051)) ([90ceb88](https://github.com/seatsurfing/seatsurfing/commit/90ceb88ee1fd9731144ca70268d470648b18d5e9))
* **booking-ui:** add back button to remove buddy and booking dialogs ([#3052](https://github.com/seatsurfing/seatsurfing/issues/3052)) ([7ab0720](https://github.com/seatsurfing/seatsurfing/commit/7ab0720a3c807fc1c8855fbc56cbb9b3ddc50606))
* **booking-ui:** add booking link on empty booking list ([#3055](https://github.com/seatsurfing/seatsurfing/issues/3055)) ([d26805f](https://github.com/seatsurfing/seatsurfing/commit/d26805f9ccdefb56d1197a25edea3f3f54c3cc6e))
* **booking-ui:** fix calendar tooltip ([#3054](https://github.com/seatsurfing/seatsurfing/issues/3054)) ([719670f](https://github.com/seatsurfing/seatsurfing/commit/719670fd5935173833a93b0b7cc9a0ec97264538))
* **deps:** bump google.golang.org/grpc from 1.85.1 to 1.86.0 in /server in the minor-and-patch group ([#3056](https://github.com/seatsurfing/seatsurfing/issues/3056)) ([9dbed3b](https://github.com/seatsurfing/seatsurfing/commit/9dbed3b18c50d5d4460315bde7fd5e2aebeb43c2))
* **server:** enforce password-login policy on passkey endpoints and IdP-bound accounts ([#3060](https://github.com/seatsurfing/seatsurfing/issues/3060)) ([6fb7bde](https://github.com/seatsurfing/seatsurfing/commit/6fb7bdefbd951bd55d693d8af8aec80d66ff9699))


### 📚 Documentation

* **main:** mention security reporters ([#3059](https://github.com/seatsurfing/seatsurfing/issues/3059)) ([a62d9cc](https://github.com/seatsurfing/seatsurfing/commit/a62d9ccfd7905bdbc591621dc8fc4c40679f8e60))

## [1.149.2](https://github.com/seatsurfing/seatsurfing/compare/v1.149.1...v1.149.2) (2026-12-17)


### 🐛 Bug Fixes

* **deps:** bump github.com/emersion/go-webdav from 0.8.0 to 0.8.1 in /server in the minor-and-patch group ([#3045](https://github.com/seatsurfing/seatsurfing/issues/3045)) ([15931aa](https://github.com/seatsurfing/seatsurfing/commit/15931aab3c21d13f85d69e25a73e1426a85be2e2))
* **main:** complete French translations and add Canadian French ([#3036](https://github.com/seatsurfing/seatsurfing/issues/3036)) ([fe34a1d](https://github.com/seatsurfing/seatsurfing/commit/fe34a1d8e46ab3dc7d79a08ebbb439c5daf4ebe6))
* **main:** guard OAuth logout URL without primary domain and abort lo… ([#3043](https://github.com/seatsurfing/seatsurfing/issues/3043)) ([15ee6ce](https://github.com/seatsurfing/seatsurfing/commit/15ee6ceb7ae477ebc8d0d4d18039a04219aca52a))
* **main:** reject unknown location in user preferences router instead of panicking ([#3044](https://github.com/seatsurfing/seatsurfing/issues/3044)) ([06bd7c3](https://github.com/seatsurfing/seatsurfing/commit/06bd7c34762cd3880cf0431ceae2283b77cbab23))
* **main:** remove orphaned translation keys ([#3042](https://github.com/seatsurfing/seatsurfing/issues/3042)) ([de42532](https://github.com/seatsurfing/seatsurfing/commit/de42532930432ed4e39e66a7e727a688884a0f2c))
* **main:** remove unused endpoint /user/byEmail/ ([#3031](https://github.com/seatsurfing/seatsurfing/issues/3031)) ([c8b9470](https://github.com/seatsurfing/seatsurfing/commit/c8b9470714a4a1e3a9210d064997da021c92407f))

## [1.149.1](https://github.com/seatsurfing/seatsurfing/compare/v1.149.0...v1.149.1) (2026-12-16)


### 🐛 Bug Fixes

* **deps:** bump excellentexport from 3.9.16 to 3.9.17 in /ui in the production-dependencies group across 1 directory ([#3040](https://github.com/seatsurfing/seatsurfing/issues/3040)) ([f7dd79a](https://github.com/seatsurfing/seatsurfing/commit/f7dd79a6923e689d204915865088024a09a969e3))
* **deps:** bump golang.org/x/crypto from 0.59.0 to 0.60.0 in /server in the minor-and-patch group ([#3034](https://github.com/seatsurfing/seatsurfing/issues/3034)) ([2808a12](https://github.com/seatsurfing/seatsurfing/commit/2808a12deb3dd376c994944587e38eb3e10ef958))
* **deps:** bump the minor-and-patch group in /server with 2 updates ([#3039](https://github.com/seatsurfing/seatsurfing/issues/3039)) ([64e9b49](https://github.com/seatsurfing/seatsurfing/commit/64e9b4965a381cb7c9e09f4ac9a3c5bbef275e06))
* **deps:** bump the production-dependencies group across 1 directory with 2 updates ([#3032](https://github.com/seatsurfing/seatsurfing/issues/3032)) ([062ca4c](https://github.com/seatsurfing/seatsurfing/commit/062ca4c909b31a2d871e6f63e89b59367f6239ff))
* **deps:** bump vite from 8.3.5 to 8.4.4 in /ui ([#3041](https://github.com/seatsurfing/seatsurfing/issues/3041)) ([71d7401](https://github.com/seatsurfing/seatsurfing/commit/71d74015cd86c3201773c77fb8974e07ec30f9a1))
* **main:** return reduced user object in /group/{id}/member endpoint ([#3038](https://github.com/seatsurfing/seatsurfing/issues/3038)) ([4cb42b7](https://github.com/seatsurfing/seatsurfing/commit/4cb42b7c2d6175554178401419c08faa1baff09c))

## [1.149.0](https://github.com/seatsurfing/seatsurfing/compare/v1.148.0...v1.149.0) (2026-12-14)


### ✨ Features

* **admin-ui:** add "Users by bookings per week" and "Bookings by duration" stats ([#3027](https://github.com/seatsurfing/seatsurfing/issues/3027)) ([08a234b](https://github.com/seatsurfing/seatsurfing/commit/08a234b339e3cb59a6d56257e7d2b6e52805b9e5))


### 🐛 Bug Fixes

* **admin-ui:** optimize kiosk link generation ([#3016](https://github.com/seatsurfing/seatsurfing/issues/3016)) ([a3f5f4a](https://github.com/seatsurfing/seatsurfing/commit/a3f5f4a6fd9fde381e39bae9e7ea0741fa55df00))
* **main:** add "created at" information for user ([#3024](https://github.com/seatsurfing/seatsurfing/issues/3024)) ([43b11a2](https://github.com/seatsurfing/seatsurfing/commit/43b11a2fcba24a35d2ec4673e4614632b7d6f6db))
* **main:** add global status code 429 error modal ([#3026](https://github.com/seatsurfing/seatsurfing/issues/3026)) ([fabee75](https://github.com/seatsurfing/seatsurfing/commit/fabee7586231ff7f9ac3900622857e00246041b1))
* **main:** show global error modals during app initialization ([#3028](https://github.com/seatsurfing/seatsurfing/issues/3028)) ([dec594c](https://github.com/seatsurfing/seatsurfing/commit/dec594c97a236b1ad4b46d1a8d77806a909d8f08))
* **main:** support backspace and input change when entering MFA code ([#3023](https://github.com/seatsurfing/seatsurfing/issues/3023)) ([49a420a](https://github.com/seatsurfing/seatsurfing/commit/49a420a00b7ef0ebe43cf9f301783c5d5510596c))
* **main:** use user's format preferences for e-mails ([#3025](https://github.com/seatsurfing/seatsurfing/issues/3025)) ([98d959b](https://github.com/seatsurfing/seatsurfing/commit/98d959bf55c7b10ee8c87a47bd71c17a75b4f7e9))
* **server:** return reduced user view from GET /user/byEmail for non-admins ([#3030](https://github.com/seatsurfing/seatsurfing/issues/3030)) ([cda8fb3](https://github.com/seatsurfing/seatsurfing/commit/cda8fb3b0cb186dcf9f18ed49e236f701771af42))

## [1.148.0](https://github.com/seatsurfing/seatsurfing/compare/v1.147.2...v1.148.0) (2026-12-12)


### ✨ Features

* **booking-ui:** show user's past bookings ([#3019](https://github.com/seatsurfing/seatsurfing/issues/3019)) ([ff235d2](https://github.com/seatsurfing/seatsurfing/commit/ff235d2c62ee571d7e187a4722a5012a8f4710f0))
* **main:** add org setting default date format ([#3007](https://github.com/seatsurfing/seatsurfing/issues/3007)) ([582a4c9](https://github.com/seatsurfing/seatsurfing/commit/582a4c9477198e534ea174cdbd54014fbc5d7b55))


### 🐛 Bug Fixes

* **admin-ui:** add "client secret required" hint if token URL was changed ([#3008](https://github.com/seatsurfing/seatsurfing/issues/3008)) ([a39ad4f](https://github.com/seatsurfing/seatsurfing/commit/a39ad4f19266c07bf881746558a041347dc9c653))
* **admin-ui:** prevent leading or trailing blanks in username and remove first and lastname for sa user ([#2998](https://github.com/seatsurfing/seatsurfing/issues/2998)) ([ab147ed](https://github.com/seatsurfing/seatsurfing/commit/ab147ed0da4249d25da1d375ae62f2c0fa039075))
* **admin-ui:** redesign for auth provider administration ([#3017](https://github.com/seatsurfing/seatsurfing/issues/3017)) ([d544187](https://github.com/seatsurfing/seatsurfing/commit/d5441879bb96178b152db3235fea61eb54787e53))
* **admin-ui:** redesign for org details administration ([#3012](https://github.com/seatsurfing/seatsurfing/issues/3012)) ([e1a16b8](https://github.com/seatsurfing/seatsurfing/commit/e1a16b83775830fddefe8209811eaeb2043774c1))
* **admin-ui:** redesign for user booking calendar ([#3018](https://github.com/seatsurfing/seatsurfing/issues/3018)) ([d31a0f5](https://github.com/seatsurfing/seatsurfing/commit/d31a0f5d49fd73e5e9eef0afeddca4804a7dad6e))
* **booking-ui:** hide "multi day" and "all day" buttons if max. booking duration is &lt;= 24h ([#3020](https://github.com/seatsurfing/seatsurfing/issues/3020)) ([2fc4bb5](https://github.com/seatsurfing/seatsurfing/commit/2fc4bb5cfc68ea8bbea4d6d21a476277f1b8acf1))
* **booking-ui:** improve time selection for public bookings ([#3010](https://github.com/seatsurfing/seatsurfing/issues/3010)) ([44dd280](https://github.com/seatsurfing/seatsurfing/commit/44dd280702f4bd1223115dc1e0a9f925e99b03f3))
* **booking-ui:** redesign for buddies page ([#3013](https://github.com/seatsurfing/seatsurfing/issues/3013)) ([441720f](https://github.com/seatsurfing/seatsurfing/commit/441720fe0a138ca0f4831d4c81b2ca7f045db425))
* **booking-ui:** redesign for kiosk page ([#3014](https://github.com/seatsurfing/seatsurfing/issues/3014)) ([bb003b8](https://github.com/seatsurfing/seatsurfing/commit/bb003b87f15245c6d0cc9d4d1c04cd2445050b96))
* **booking-ui:** redesign for public booking details page ([#3015](https://github.com/seatsurfing/seatsurfing/issues/3015)) ([d5821e3](https://github.com/seatsurfing/seatsurfing/commit/d5821e31fec6021328a3258e6a446e995f52d435))
* **booking-ui:** redesign for public booking UI ([#3009](https://github.com/seatsurfing/seatsurfing/issues/3009)) ([56f0b28](https://github.com/seatsurfing/seatsurfing/commit/56f0b28431300c12550d56e37971f9a2c29d19b4))
* **main:** redesign for login and other public pages ([#3011](https://github.com/seatsurfing/seatsurfing/issues/3011)) ([fa48ac1](https://github.com/seatsurfing/seatsurfing/commit/fa48ac1666425a182f40d139a8f4ac7067f42dc1))
* **main:** redesign mail template ([#3006](https://github.com/seatsurfing/seatsurfing/issues/3006)) ([3a338ac](https://github.com/seatsurfing/seatsurfing/commit/3a338ac4393db68d324eacfa3900cbc662edf671))

## [1.147.2](https://github.com/seatsurfing/seatsurfing/compare/v1.147.1...v1.147.2) (2026-12-11)


### 🐛 Bug Fixes

* **admin-ui:** add client-side validation for attribute label ([#2994](https://github.com/seatsurfing/seatsurfing/issues/2994)) ([d0024d8](https://github.com/seatsurfing/seatsurfing/commit/d0024d8502a28b82640f71b16b7a08ebeaecbfd4))
* **admin-ui:** redesign for editing location ([#2997](https://github.com/seatsurfing/seatsurfing/issues/2997)) ([00ad8a4](https://github.com/seatsurfing/seatsurfing/commit/00ad8a41455d2c608515bd286bd3447737206385))
* **deps:** bump distroless/base-debian13 from `c2a088e` to `923cd61` ([#3001](https://github.com/seatsurfing/seatsurfing/issues/3001)) ([16cecff](https://github.com/seatsurfing/seatsurfing/commit/16cecff555c02b489ea7823c32470bfbc6f2942b))
* **main:** require client secret when auth provider token url changes ([#3004](https://github.com/seatsurfing/seatsurfing/issues/3004)) ([86e27d2](https://github.com/seatsurfing/seatsurfing/commit/86e27d282f22ef6e30b0722ae389d3f64bb3d778))
* **main:** restrict permission org settings and auth provider role assignment to role org admin ([#2996](https://github.com/seatsurfing/seatsurfing/issues/2996)) ([105d228](https://github.com/seatsurfing/seatsurfing/commit/105d228e0fe5a5671f8c4180b6f398104eb79f73))

## [1.147.1](https://github.com/seatsurfing/seatsurfing/compare/v1.147.0...v1.147.1) (2026-12-09)


### 🐛 Bug Fixes

* **admin-ui:** redesign for attribute administration ([#2990](https://github.com/seatsurfing/seatsurfing/issues/2990)) ([8a7ba5d](https://github.com/seatsurfing/seatsurfing/commit/8a7ba5dca1bc559a644ccb89f8720309558dfd2f))
* **deps:** bump next from 16.4.6 to 16.5.0 in /ui in the production-dependencies group across 1 directory ([#2991](https://github.com/seatsurfing/seatsurfing/issues/2991)) ([23c95b5](https://github.com/seatsurfing/seatsurfing/commit/23c95b5d8f29cc0f89d104f415300e057e9c3c54))
* **main:** disable switch account type human to sa and vice versa ([#2989](https://github.com/seatsurfing/seatsurfing/issues/2989)) ([c1f21d2](https://github.com/seatsurfing/seatsurfing/commit/c1f21d21719568b0a49413a7815375439f66a99d))
* **main:** make sure attribute label is unique ([#2988](https://github.com/seatsurfing/seatsurfing/issues/2988)) ([417ee17](https://github.com/seatsurfing/seatsurfing/commit/417ee1720655f41c41a7d0ed0dd0c4edb8cc38a9))

## [1.147.0](https://github.com/seatsurfing/seatsurfing/compare/v1.146.3...v1.147.0) (2026-12-08)


### ✨ Features

* **server:** let plugins veto bookings on create, approve and move ([#2984](https://github.com/seatsurfing/seatsurfing/issues/2984)) ([1f6bb00](https://github.com/seatsurfing/seatsurfing/commit/1f6bb00c60ac59891622b35f7373bf1c86d8353c))


### 🐛 Bug Fixes

* **deps:** bump distroless/base-debian13 from `1eb7e76` to `c2a088e` ([#2985](https://github.com/seatsurfing/seatsurfing/issues/2985)) ([a493cf9](https://github.com/seatsurfing/seatsurfing/commit/a493cf9a4a76cd63b76dccafbf3cc2705870388a))
* **deps:** bump github.com/golang-jwt/jwt/v5 from 5.3.1 to 5.4.0 in /server in the minor-and-patch group ([#2986](https://github.com/seatsurfing/seatsurfing/issues/2986)) ([019c46f](https://github.com/seatsurfing/seatsurfing/commit/019c46fc0172e7d32583ae18737cef664703618c))

## [1.146.3](https://github.com/seatsurfing/seatsurfing/compare/v1.146.2...v1.146.3) (2026-12-06)


### 🐛 Bug Fixes

* **admin-ui:** redesign for admin approvals page ([#2976](https://github.com/seatsurfing/seatsurfing/issues/2976)) ([6ac093f](https://github.com/seatsurfing/seatsurfing/commit/6ac093fb2f7a8f41897df4d13dfc464ada34bee9))
* **admin-ui:** redesign for admin groups page ([#2980](https://github.com/seatsurfing/seatsurfing/issues/2980)) ([1f38558](https://github.com/seatsurfing/seatsurfing/commit/1f38558f1e17c1d5112b11c1a37e1e7da22b11a2))
* **admin-ui:** redesign for admin roles page ([#2981](https://github.com/seatsurfing/seatsurfing/issues/2981)) ([c183a86](https://github.com/seatsurfing/seatsurfing/commit/c183a867ee17db937440f518a6714a87c6455d1f))
* **admin-ui:** redesign for admin users page ([#2974](https://github.com/seatsurfing/seatsurfing/issues/2974)) ([2332c82](https://github.com/seatsurfing/seatsurfing/commit/2332c82cdee0da9663469ef03a24f49d0e7b2029))
* **main:** only accept HTTPS URLs for auth provider settings and CalDav server ([#2982](https://github.com/seatsurfing/seatsurfing/issues/2982)) ([9677764](https://github.com/seatsurfing/seatsurfing/commit/9677764adf1a61126da5d8b5f6a760dff596cb7a))

## [1.146.2](https://github.com/seatsurfing/seatsurfing/compare/v1.146.1...v1.146.2) (2026-12-03)


### 🐛 Bug Fixes

* **admin-ui:** optimize bookings links for yesterday and "this week" ([#2971](https://github.com/seatsurfing/seatsurfing/issues/2971)) ([df7d44d](https://github.com/seatsurfing/seatsurfing/commit/df7d44d89addf6c05c1ee657c259376038f3d37d))

## [1.146.1](https://github.com/seatsurfing/seatsurfing/compare/v1.146.0...v1.146.1) (2026-12-03)


### 🐛 Bug Fixes

* **admin-ui:** avoid line breaks in side bar ([#2962](https://github.com/seatsurfing/seatsurfing/issues/2962)) ([4046211](https://github.com/seatsurfing/seatsurfing/commit/40462119227172eecd41364887b351b0b6b95a9e))
* **admin-ui:** disable allowRecurringBookings checkbox if feature is disabled ([#2966](https://github.com/seatsurfing/seatsurfing/issues/2966)) ([39da8d3](https://github.com/seatsurfing/seatsurfing/commit/39da8d38a1fb9fe5769dd5d56027074e16c02ef2))
* **admin-ui:** redesign for admin dashboard ([#2959](https://github.com/seatsurfing/seatsurfing/issues/2959)) ([89bfaa5](https://github.com/seatsurfing/seatsurfing/commit/89bfaa505419bed00f9c30844ad0e2824c62bc35))
* **admin-ui:** remove second PremiumFeatureIcon in domain settings ([#2967](https://github.com/seatsurfing/seatsurfing/issues/2967)) ([e891e4d](https://github.com/seatsurfing/seatsurfing/commit/e891e4d1bb3449631ba5a475daae2383ce8cdae4))
* **booking-ui:** redesign for admin bookings UI ([#2968](https://github.com/seatsurfing/seatsurfing/issues/2968)) ([e2f75e6](https://github.com/seatsurfing/seatsurfing/commit/e2f75e6154032dcefa7f70f2b0fb608c458cc79a))
* **deps:** bump chart.js from 4.6.1 to 4.6.2 in /ui in the production-dependencies group across 1 directory ([#2963](https://github.com/seatsurfing/seatsurfing/issues/2963)) ([0d639e0](https://github.com/seatsurfing/seatsurfing/commit/0d639e0953d9f2422014a0ed4936c5e3ab8c3596))
* **main:** update go-webdav to v0.8.0 ([#2969](https://github.com/seatsurfing/seatsurfing/issues/2969)) ([20e1528](https://github.com/seatsurfing/seatsurfing/commit/20e15286c994c3d5a8ac7449015009f7c373e00a))

## [1.146.0](https://github.com/seatsurfing/seatsurfing/compare/v1.145.0...v1.146.0) (2026-11-30)


### ✨ Features

* **main:** add "do not invert floorplan" flag and support dark mode floorplan for public bookings ([#2944](https://github.com/seatsurfing/seatsurfing/issues/2944)) ([aee687d](https://github.com/seatsurfing/seatsurfing/commit/aee687df2951d043156abc2e9d589a1081aeee48))


### 🐛 Bug Fixes

* **admin-ui:** fix highlighting "Analysis" in admin sidebar ([#2951](https://github.com/seatsurfing/seatsurfing/issues/2951)) ([94f8265](https://github.com/seatsurfing/seatsurfing/commit/94f8265a23a4d829a60df7914e43089563821a11))
* **admin-ui:** fix location name validation ([#2956](https://github.com/seatsurfing/seatsurfing/issues/2956)) ([75e554d](https://github.com/seatsurfing/seatsurfing/commit/75e554dcdbe0cd1d6a48f4e0ea9514e128e68789))
* **admin-ui:** redesign admin report page ([#2952](https://github.com/seatsurfing/seatsurfing/issues/2952)) ([f99a95f](https://github.com/seatsurfing/seatsurfing/commit/f99a95f887ea39995cb07e92b8a920a0e55cb29f))
* **admin-ui:** redesign for admin audit page ([#2957](https://github.com/seatsurfing/seatsurfing/issues/2957)) ([66e6776](https://github.com/seatsurfing/seatsurfing/commit/66e6776b4971e0e2da20ebb664700375749129c0))
* **admin-ui:** redesign for admin search result page ([#2955](https://github.com/seatsurfing/seatsurfing/issues/2955)) ([800fb52](https://github.com/seatsurfing/seatsurfing/commit/800fb523065bb15cd7c9dff053a5a85e87b6339c))
* **admin-ui:** redesign for location list ([#2953](https://github.com/seatsurfing/seatsurfing/issues/2953)) ([31d9215](https://github.com/seatsurfing/seatsurfing/commit/31d9215ca5970f787622f71f1eed280a5222ccf9))
* **admin-ui:** redesign for org settings ([#2946](https://github.com/seatsurfing/seatsurfing/issues/2946)) ([a19386b](https://github.com/seatsurfing/seatsurfing/commit/a19386b6359c0cfe85b101e66498faceddc9053c))
* **admin-ui:** remove role "auth_providers" ([#2947](https://github.com/seatsurfing/seatsurfing/issues/2947)) ([23d640b](https://github.com/seatsurfing/seatsurfing/commit/23d640b521b182efb76e4ed6e5e9e00796aa4d49))
* **booking-ui:** enable filtering spaces by legend ([#2954](https://github.com/seatsurfing/seatsurfing/issues/2954)) ([a41b966](https://github.com/seatsurfing/seatsurfing/commit/a41b9662230b8d8e1a6314962d195dd1fe41c624))
* **booking-ui:** optimize space for German texts in booking UI navigation ([#2950](https://github.com/seatsurfing/seatsurfing/issues/2950)) ([eba8ec3](https://github.com/seatsurfing/seatsurfing/commit/eba8ec327ea53259d435f9fbcaaf2f0619880754))
* **booking-ui:** redesign for booking modals ([#2932](https://github.com/seatsurfing/seatsurfing/issues/2932)) ([3a1c5ab](https://github.com/seatsurfing/seatsurfing/commit/3a1c5abfa755147dbd97c25a2c6a69934cee1d50))
* **booking-ui:** redesign for user preference UI ([#2933](https://github.com/seatsurfing/seatsurfing/issues/2933)) ([a2a6c70](https://github.com/seatsurfing/seatsurfing/commit/a2a6c70795c0940a4dc02a4349c6f2d0741aa2f7))
* **main:** remove 1 sec leave time hack ([#2809](https://github.com/seatsurfing/seatsurfing/issues/2809)) ([e52bb38](https://github.com/seatsurfing/seatsurfing/commit/e52bb385bff596a0f1a45420f6c2db3a3343c2ae))

## [1.145.0](https://github.com/seatsurfing/seatsurfing/compare/v1.144.2...v1.145.0) (2026-11-28)


### ✨ Features

* **admin-ui:** add default location for organization ([#2924](https://github.com/seatsurfing/seatsurfing/issues/2924)) ([a1d451e](https://github.com/seatsurfing/seatsurfing/commit/a1d451e637ffba475b84fb3be4db6dff37578370))
* **main:** add block period for spaces ([#2911](https://github.com/seatsurfing/seatsurfing/issues/2911)) ([c0ca95c](https://github.com/seatsurfing/seatsurfing/commit/c0ca95c45d1ded4a37c3d467c650e794d204856d))


### 🐛 Bug Fixes

* **admin-ui:** add sys role badge in user list ([#2941](https://github.com/seatsurfing/seatsurfing/issues/2941)) ([b990f84](https://github.com/seatsurfing/seatsurfing/commit/b990f84fa8d5e28f419026a27aa08ca8fba21ea9))
* **admin-ui:** disable "open in new tab" button if custom logo URl is empty ([#2943](https://github.com/seatsurfing/seatsurfing/issues/2943)) ([b8acefe](https://github.com/seatsurfing/seatsurfing/commit/b8acefe7cdb20508aeaf22b79327fa9719fb132a))
* **admin-ui:** use badge to mark built-in roles ([#2942](https://github.com/seatsurfing/seatsurfing/issues/2942)) ([d488670](https://github.com/seatsurfing/seatsurfing/commit/d4886700efd3d0fdb2825ad2563d5912f1a76c40))
* **booking-ui:** colorize space icons on booking UI ([#2945](https://github.com/seatsurfing/seatsurfing/issues/2945)) ([051cb91](https://github.com/seatsurfing/seatsurfing/commit/051cb915efa6e8d28e582c5e247cb5f98a8e0d74))
* **booking-ui:** redesign for my bookings page ([#2930](https://github.com/seatsurfing/seatsurfing/issues/2930)) ([e03cb60](https://github.com/seatsurfing/seatsurfing/commit/e03cb60cae9b4f4116903f8fd287dab0f338f561))
* **main:** add logout icon in navi ([#2931](https://github.com/seatsurfing/seatsurfing/issues/2931)) ([96444a4](https://github.com/seatsurfing/seatsurfing/commit/96444a4ed47706d3b783d4a5098a474972c7f532))
* **main:** redesign for calendar views ([#2929](https://github.com/seatsurfing/seatsurfing/issues/2929)) ([d786065](https://github.com/seatsurfing/seatsurfing/commit/d7860655371528922272c15474376eb1f6969ad4))

## [1.144.2](https://github.com/seatsurfing/seatsurfing/compare/v1.144.1...v1.144.2) (2026-11-27)


### 🐛 Bug Fixes

* **admin-ui:** add photo flag in space list ([#2926](https://github.com/seatsurfing/seatsurfing/issues/2926)) ([424638b](https://github.com/seatsurfing/seatsurfing/commit/424638b00ef1cae041598c2bf98d624690eaafb9))
* **admin-ui:** add pie chart option for weekday stats ([#2927](https://github.com/seatsurfing/seatsurfing/issues/2927)) ([ab0fcac](https://github.com/seatsurfing/seatsurfing/commit/ab0fcacf17c81d56f6a0fedbc233631f44fbe4ec))
* **admin-ui:** add preview for custom logo and only accept HTTPS URLs ([#2923](https://github.com/seatsurfing/seatsurfing/issues/2923)) ([0895bec](https://github.com/seatsurfing/seatsurfing/commit/0895becfb508adebd1c333d5855daaba50da4bb6))
* **booking-ui:** add icon for spaces with photo ([#2925](https://github.com/seatsurfing/seatsurfing/issues/2925)) ([a4abd1d](https://github.com/seatsurfing/seatsurfing/commit/a4abd1d0083a1daa678d37d71299cbdc746a0d3f))

## [1.144.1](https://github.com/seatsurfing/seatsurfing/compare/v1.144.0...v1.144.1) (2026-11-26)


### 🐛 Bug Fixes

* **booking-ui:** fix border for trapezoid spaces ([#2934](https://github.com/seatsurfing/seatsurfing/issues/2934)) ([c3b23b6](https://github.com/seatsurfing/seatsurfing/commit/c3b23b6b2c3a7fe643cad825580059b89ea6cd6b))
* **deps:** bump distroless/base-debian13 from `8bf71f4` to `1eb7e76` ([#2936](https://github.com/seatsurfing/seatsurfing/issues/2936)) ([0e4b02a](https://github.com/seatsurfing/seatsurfing/commit/0e4b02a4a59901d834a763c7e769adc031b882c0))
* **deps:** bump react-zoom-pan-pinch from 4.2.0 to 4.4.0 in /ui in the production-dependencies group across 1 directory ([#2937](https://github.com/seatsurfing/seatsurfing/issues/2937)) ([2021818](https://github.com/seatsurfing/seatsurfing/commit/20218180d12d0687e17ae02b86a4c7db746c2930))

## [1.144.0](https://github.com/seatsurfing/seatsurfing/compare/v1.143.2...v1.144.0) (2026-11-25)


### ✨ Features

* **main:** general theme update and new legend for booking UI ([#2921](https://github.com/seatsurfing/seatsurfing/issues/2921)) ([3726cb0](https://github.com/seatsurfing/seatsurfing/commit/3726cb0bc3d8b32602790fe7c3bbc74247ec31ab))


### 🐛 Bug Fixes

* **booking-ui:** add no space available info ([#2922](https://github.com/seatsurfing/seatsurfing/issues/2922)) ([7e271e4](https://github.com/seatsurfing/seatsurfing/commit/7e271e4b2d08f2b2ab32a8fa87cfec7b8a84b2eb))
* **deps:** bump react-tooltip from 6.0.12 to 6.0.13 in /ui in the production-dependencies group across 1 directory ([#2919](https://github.com/seatsurfing/seatsurfing/issues/2919)) ([607c9c7](https://github.com/seatsurfing/seatsurfing/commit/607c9c7dd91ed288723c83d3dfeaadb0b515d179))

## [1.143.2](https://github.com/seatsurfing/seatsurfing/compare/v1.143.1...v1.143.2) (2026-11-24)


### 🐛 Bug Fixes

* **deps:** bump distroless/base-debian13 from `0e48b9b` to `8bf71f4` ([#2915](https://github.com/seatsurfing/seatsurfing/issues/2915)) ([df29de5](https://github.com/seatsurfing/seatsurfing/commit/df29de525f3dea827ac2c3835fdf63ce843539bc))
* **deps:** bump github.com/valkey-io/valkey-go from 1.0.79 to 1.0.80 in /server in the minor-and-patch group ([#2917](https://github.com/seatsurfing/seatsurfing/issues/2917)) ([da104c3](https://github.com/seatsurfing/seatsurfing/commit/da104c3a2049bb9ce669d26c617c0dac9400adb2))

## [1.143.1](https://github.com/seatsurfing/seatsurfing/compare/v1.143.0...v1.143.1) (2026-11-22)


### 🐛 Bug Fixes

* **booking-ui:** validate and encode ids from URLs before using them in request paths ([#2913](https://github.com/seatsurfing/seatsurfing/issues/2913)) ([455f2e5](https://github.com/seatsurfing/seatsurfing/commit/455f2e598fbaf1ceae47f57e19c181b718f13f2b))
* **server:** require explicit auth provider binding for OAuth login ([#2912](https://github.com/seatsurfing/seatsurfing/issues/2912)) ([740c1f0](https://github.com/seatsurfing/seatsurfing/commit/740c1f0cf16a10ce8f6facb814758b5aa1d581f9))

## [1.143.0](https://github.com/seatsurfing/seatsurfing/compare/v1.142.1...v1.143.0) (2026-11-21)


### ✨ Features

* **server:** support AD FS and other IdPs with claims only in ID token ([#2849](https://github.com/seatsurfing/seatsurfing/issues/2849)) ([5f82de6](https://github.com/seatsurfing/seatsurfing/commit/5f82de655eda96048d35f73c7a47610197f8f4b9))


### 🐛 Bug Fixes

* **admin-ui:** add download floorplan button ([#2903](https://github.com/seatsurfing/seatsurfing/issues/2903)) ([9d31400](https://github.com/seatsurfing/seatsurfing/commit/9d314000bf429e7f34f19aba3bbeb6c8fe184ea5))
* **admin-ui:** restore location floorplan image when switching back ([#2904](https://github.com/seatsurfing/seatsurfing/issues/2904)) ([2776386](https://github.com/seatsurfing/seatsurfing/commit/2776386605e6ff43294463177a6c8467fbe65362))
* **admin-ui:** set empty floorplan when switching location's map type ([#2899](https://github.com/seatsurfing/seatsurfing/issues/2899)) ([587116e](https://github.com/seatsurfing/seatsurfing/commit/587116e7a90aa01efb024ca915607d1496b725b8))
* **booking-ui:** validate and encode public booking confirmation ID ([#2909](https://github.com/seatsurfing/seatsurfing/issues/2909)) ([5f19ab9](https://github.com/seatsurfing/seatsurfing/commit/5f19ab9b5ddf2eb46a92a5fa7b7a87ad62063dd8))
* **deps:** bump bootstrap from 5.3.8 to 5.3.9 in /ui in the production-dependencies group across 1 directory ([#2905](https://github.com/seatsurfing/seatsurfing/issues/2905)) ([b4bc2e9](https://github.com/seatsurfing/seatsurfing/commit/b4bc2e926f2d07843de32b13ed9250c2df894227))
* **deps:** bump golang.org/x/crypto from 0.58.0 to 0.59.0 in /server in the minor-and-patch group ([#2901](https://github.com/seatsurfing/seatsurfing/issues/2901)) ([1cf76ad](https://github.com/seatsurfing/seatsurfing/commit/1cf76ad39cd2538ccd48657d82010013902fb4d0))
* **deps:** bump react-tooltip from 6.0.11 to 6.0.12 in /ui in the production-dependencies group across 1 directory ([#2907](https://github.com/seatsurfing/seatsurfing/issues/2907)) ([d831eb4](https://github.com/seatsurfing/seatsurfing/commit/d831eb44730c9b45c50452cbab22b16870906c38))
* **server:** enforce disabled-space and required-subject rules on booking update ([#2910](https://github.com/seatsurfing/seatsurfing/issues/2910)) ([cd65809](https://github.com/seatsurfing/seatsurfing/commit/cd65809cf97823cf195a080466403f8d0c5832ae))
* **server:** keep roles when ID token carrying groups is rejected ([#2898](https://github.com/seatsurfing/seatsurfing/issues/2898)) ([e2b6510](https://github.com/seatsurfing/seatsurfing/commit/e2b65104a5defd417616c0db3aa32dd7d9e1fd33))

## [1.142.1](https://github.com/seatsurfing/seatsurfing/compare/v1.142.0...v1.142.1) (2026-11-17)


### 🐛 Bug Fixes

* **admin-ui:** add bookings filter yesterday and tomorrow ([#2889](https://github.com/seatsurfing/seatsurfing/issues/2889)) ([665d670](https://github.com/seatsurfing/seatsurfing/commit/665d6706551f50c14c6b1d256e4046d34fb294d0))
* **deps:** bump golang.org/x/oauth2 from 0.37.0 to 0.38.0 in /server in the minor-and-patch group ([#2891](https://github.com/seatsurfing/seatsurfing/issues/2891)) ([095d1ff](https://github.com/seatsurfing/seatsurfing/commit/095d1ffb7db8fffbcb88998f3b8d27398851383d))
* **deps:** bump next from 16.4.5 to 16.4.6 in /ui in the production-dependencies group across 1 directory ([#2895](https://github.com/seatsurfing/seatsurfing/issues/2895)) ([c4d4830](https://github.com/seatsurfing/seatsurfing/commit/c4d48308b024f2c7526842737b47c86841816ad8))
* **deps:** bump react-tooltip from 6.0.10 to 6.0.11 in /ui in the production-dependencies group across 1 directory ([#2890](https://github.com/seatsurfing/seatsurfing/issues/2890)) ([c3ea810](https://github.com/seatsurfing/seatsurfing/commit/c3ea8109bc40985a3e05976ba8ce57656b5cc5e6))
* **main:** fix BulkUpdateResponse to include created space if applyApprovers() failed ([#2893](https://github.com/seatsurfing/seatsurfing/issues/2893)) ([a03d684](https://github.com/seatsurfing/seatsurfing/commit/a03d6846bd5d931622b528468d3f16a27eb2a01a))
* **main:** stabilize Playwright CI (pin runner, relax search URL match) ([#2897](https://github.com/seatsurfing/seatsurfing/issues/2897)) ([b715473](https://github.com/seatsurfing/seatsurfing/commit/b71547384cbabc0b36f8d06f93b5cdf3c799f82d))
* **server:** validate allowed booker groups belong to the organization ([#2894](https://github.com/seatsurfing/seatsurfing/issues/2894)) ([5bd5cec](https://github.com/seatsurfing/seatsurfing/commit/5bd5ceced4f9f1292f40831e4cab7f8f8284542a))

## [1.142.0](https://github.com/seatsurfing/seatsurfing/compare/v1.141.0...v1.142.0) (2026-11-15)


### ✨ Features

* **main:** add space photos ([#2853](https://github.com/seatsurfing/seatsurfing/issues/2853)) ([f10466e](https://github.com/seatsurfing/seatsurfing/commit/f10466e37464007cfde4578afb7590f0f897e85a))
* **server:** support S256 PKCE for OAuth logins ([#2867](https://github.com/seatsurfing/seatsurfing/issues/2867)) ([cf8e7f8](https://github.com/seatsurfing/seatsurfing/commit/cf8e7f8d0b9d2b4a7940b242f51a53b7747ee447))


### 🐛 Bug Fixes

* **deps:** bump distroless/base-debian13 from `ca90dc2` to `0e48b9b` ([#2883](https://github.com/seatsurfing/seatsurfing/issues/2883)) ([f1f7717](https://github.com/seatsurfing/seatsurfing/commit/f1f7717ba69899e737acbbd7d94ea870ffeaeae8))
* **deps:** bump react-tooltip from 6.0.9 to 6.0.10 in /ui in the production-dependencies group across 1 directory ([#2877](https://github.com/seatsurfing/seatsurfing/issues/2877)) ([c88e2f2](https://github.com/seatsurfing/seatsurfing/commit/c88e2f2331bbc1b999485fdd0333cbde9d3958d9))
* **server:** prevent editing users with higher privileges ([#2888](https://github.com/seatsurfing/seatsurfing/issues/2888)) ([9b381db](https://github.com/seatsurfing/seatsurfing/commit/9b381dbb63ec5f1960598f023d6d341d84d50289))
* **server:** update approval state when changing booking time or space ([#2876](https://github.com/seatsurfing/seatsurfing/issues/2876)) ([31d8d43](https://github.com/seatsurfing/seatsurfing/commit/31d8d43e7e910d69d3fe48fed941ff6d3227755e))

## [1.141.0](https://github.com/seatsurfing/seatsurfing/compare/v1.140.1...v1.141.0) (2026-11-11)


### ✨ Features

* **main:** add org setting "default booking view" ([#2850](https://github.com/seatsurfing/seatsurfing/issues/2850)) ([6143dd6](https://github.com/seatsurfing/seatsurfing/commit/6143dd6e09e371ea9f751f31e4d86f10bec2d869))


### 🐛 Bug Fixes

* **deps:** bump distroless/base-debian13 from `075a33d` to `ca90dc2` ([#2869](https://github.com/seatsurfing/seatsurfing/issues/2869)) ([a8eb28d](https://github.com/seatsurfing/seatsurfing/commit/a8eb28d22dcce6940c39e62ff5e5e6ff2c4bfbcf))
* **deps:** bump moment-timezone from 0.6.5 to 0.6.6 in /ui in the production-dependencies group across 1 directory ([#2864](https://github.com/seatsurfing/seatsurfing/issues/2864)) ([9704628](https://github.com/seatsurfing/seatsurfing/commit/970462843922d930bd7c26ecf21c0499c0f1c432))
* **deps:** bump next from 16.4.3 to 16.4.4 in /ui in the production-dependencies group across 1 directory ([#2870](https://github.com/seatsurfing/seatsurfing/issues/2870)) ([517e50a](https://github.com/seatsurfing/seatsurfing/commit/517e50af7bf594d00eb86fd3370e605489a0685d))
* **deps:** bump next from 16.4.4 to 16.4.5 in /ui in the production-dependencies group across 1 directory ([#2873](https://github.com/seatsurfing/seatsurfing/issues/2873)) ([5e6960d](https://github.com/seatsurfing/seatsurfing/commit/5e6960de25d32370bf0d9ca7673f74b16073fd8d))
* **deps:** bump react-bootstrap-typeahead from 6.4.1 to 6.4.2 in /ui in the production-dependencies group across 1 directory ([#2875](https://github.com/seatsurfing/seatsurfing/issues/2875)) ([7a00f9f](https://github.com/seatsurfing/seatsurfing/commit/7a00f9f79f2e4e684808340051e69b6522414260))
* **main:** fix "roles" translation in DE and add month name translation in calendar view ([#2862](https://github.com/seatsurfing/seatsurfing/issues/2862)) ([53937fc](https://github.com/seatsurfing/seatsurfing/commit/53937fca89b1570e78d619ab76d4186cf181dacc))

## [1.140.1](https://github.com/seatsurfing/seatsurfing/compare/v1.140.0...v1.140.1) (2026-11-03)


### 🐛 Bug Fixes

* **booking-ui:** add booking UI integration items before admin item in navigation ([#2851](https://github.com/seatsurfing/seatsurfing/issues/2851)) ([7741de9](https://github.com/seatsurfing/seatsurfing/commit/7741de9311e46ce2b703b8ebddc1ffefb665dd31))
* **booking-ui:** add missing translation for "disallowed" key ([#2858](https://github.com/seatsurfing/seatsurfing/issues/2858)) ([f9ecafd](https://github.com/seatsurfing/seatsurfing/commit/f9ecafddfc88f8a9ff33ac784bc86593c8ab0d06))
* **deps:** bump distroless/base-debian13 from `f5e9519` to `075a33d` ([#2855](https://github.com/seatsurfing/seatsurfing/issues/2855)) ([0c9aad1](https://github.com/seatsurfing/seatsurfing/commit/0c9aad1944115b9d9cfab021a008d29e448c7ea7))
* **deps:** bump google.golang.org/grpc from 1.84.0 to 1.85.0 in /server in the minor-and-patch group ([#2860](https://github.com/seatsurfing/seatsurfing/issues/2860)) ([2996a85](https://github.com/seatsurfing/seatsurfing/commit/2996a856fc491b2f7bb7e0c1c046dc09103cf444))
* **main:** add missing weekday translations ([#2859](https://github.com/seatsurfing/seatsurfing/issues/2859)) ([7fe7c5f](https://github.com/seatsurfing/seatsurfing/commit/7fe7c5fa9582b44c0dbf04322a16de941fccc157))
* **main:** add more validation rules to floorplan upload ([#2854](https://github.com/seatsurfing/seatsurfing/issues/2854)) ([3f00937](https://github.com/seatsurfing/seatsurfing/commit/3f0093707090b34427cb6df3e420073afbbdc133))

## [1.140.0](https://github.com/seatsurfing/seatsurfing/compare/v1.139.0...v1.140.0) (2026-10-31)


### ✨ Features

* **main:** add 24h format calendar view ([#2839](https://github.com/seatsurfing/seatsurfing/issues/2839)) ([4e61c9b](https://github.com/seatsurfing/seatsurfing/commit/4e61c9b5ad6ede668ae110560909f4cfd15b7f5f))
* **main:** add org setting "default time format" ([#2838](https://github.com/seatsurfing/seatsurfing/issues/2838)) ([5c5d795](https://github.com/seatsurfing/seatsurfing/commit/5c5d7953fda03368e1896b0ef64b3d5545b9273d))


### 🐛 Bug Fixes

* **booking-ui:** disable back button in calendar view if back navigation is not possible ([#2844](https://github.com/seatsurfing/seatsurfing/issues/2844)) ([afbe375](https://github.com/seatsurfing/seatsurfing/commit/afbe375fee844d0559a3d999c5cb5d2f6894f4f9))
* **booking-ui:** fix recurring icon position in calendar month view ([#2845](https://github.com/seatsurfing/seatsurfing/issues/2845)) ([141754b](https://github.com/seatsurfing/seatsurfing/commit/141754bb132ad485f01b918303db90cac4b411df))
* **deps:** bump next from 16.4.2 to 16.4.3 in /ui in the production-dependencies group across 1 directory ([#2840](https://github.com/seatsurfing/seatsurfing/issues/2840)) ([ca93ab8](https://github.com/seatsurfing/seatsurfing/commit/ca93ab8e9f043b39c6a2d73908b43e369088d89e))
* **main:** ensure 32 characters for kiosk mode secret ([#2837](https://github.com/seatsurfing/seatsurfing/issues/2837)) ([67ed3a6](https://github.com/seatsurfing/seatsurfing/commit/67ed3a633889f72f4c35d468a4cee995506394e4))
* **main:** fix event height in calendar month view on small viewports ([#2846](https://github.com/seatsurfing/seatsurfing/issues/2846)) ([fe1de60](https://github.com/seatsurfing/seatsurfing/commit/fe1de60cf890b9bcd6ea38010019b635a09bc278))

## [1.139.0](https://github.com/seatsurfing/seatsurfing/compare/v1.138.2...v1.139.0) (2026-10-30)


### ✨ Features

* **main:** add announcement option for locations ([#2826](https://github.com/seatsurfing/seatsurfing/issues/2826)) ([9fb3c22](https://github.com/seatsurfing/seatsurfing/commit/9fb3c22d76af15a0090d558a7a52cf6cbdb7cf94))


### 🐛 Bug Fixes

* **deps:** bump chart.js from 4.5.1 to 4.6.1 in /ui in the production-dependencies group across 1 directory ([#2834](https://github.com/seatsurfing/seatsurfing/issues/2834)) ([1b17ac1](https://github.com/seatsurfing/seatsurfing/commit/1b17ac15d8c13770eb47ceec391b8e550116a447))
* **server:** revoke IdP-granted roles and groups when a provider has no mappings ([#2836](https://github.com/seatsurfing/seatsurfing/issues/2836)) ([89f3cad](https://github.com/seatsurfing/seatsurfing/commit/89f3cad06bcc955e5dae4b854db32a537f20b16a))
* **server:** rotate refresh tokens atomically and detect token reuse ([#2835](https://github.com/seatsurfing/seatsurfing/issues/2835)) ([694fd3f](https://github.com/seatsurfing/seatsurfing/commit/694fd3ff00456409c85a67a3312b0fc7d0b94365))

## [1.138.2](https://github.com/seatsurfing/seatsurfing/compare/v1.138.1...v1.138.2) (2026-10-28)


### 🐛 Bug Fixes

* **admin-ui:** add booking link on location detail page ([#2825](https://github.com/seatsurfing/seatsurfing/issues/2825)) ([d6ae6d1](https://github.com/seatsurfing/seatsurfing/commit/d6ae6d1c3162e4d6ecfb274f2e135f9fc2c4f516))
* **admin-ui:** add org announcement ([#2830](https://github.com/seatsurfing/seatsurfing/issues/2830)) ([fc8c8f0](https://github.com/seatsurfing/seatsurfing/commit/fc8c8f0a1891af15f554451676e652d62ab4c8ee))
* **admin-ui:** define min space size ([#2824](https://github.com/seatsurfing/seatsurfing/issues/2824)) ([2002a3d](https://github.com/seatsurfing/seatsurfing/commit/2002a3d54462f02f89d832a0b0deb11f85debd73))
* **admin-ui:** improve booker names and buddy option settings ([#2828](https://github.com/seatsurfing/seatsurfing/issues/2828)) ([5853372](https://github.com/seatsurfing/seatsurfing/commit/5853372bb141fa4fc3d1e69e30c934d7a80df2a5))
* **main:** fix calender height for current/non-current date ([#2823](https://github.com/seatsurfing/seatsurfing/issues/2823)) ([083857b](https://github.com/seatsurfing/seatsurfing/commit/083857b109912a5a1b20091fa8c9d1113da9495a))
* **main:** improve parsing of runtime settings ([#2829](https://github.com/seatsurfing/seatsurfing/issues/2829)) ([b25a0a0](https://github.com/seatsurfing/seatsurfing/commit/b25a0a0a2ad0eed7c4aa71df3870155ede34063d))

## [1.138.1](https://github.com/seatsurfing/seatsurfing/compare/v1.138.0...v1.138.1) (2026-10-26)


### 🐛 Bug Fixes

* **admin-ui:** add booking filter option next 7 days ([#2820](https://github.com/seatsurfing/seatsurfing/issues/2820)) ([d0642e7](https://github.com/seatsurfing/seatsurfing/commit/d0642e76f9ea85a05a379a8d66f499d58246702d))
* **admin-ui:** add subject filter for booking list ([#2822](https://github.com/seatsurfing/seatsurfing/issues/2822)) ([977a45d](https://github.com/seatsurfing/seatsurfing/commit/977a45d5cfed702bb9dd779d23118407e7ba47d7))
* **deps:** bump distroless/base-debian13 from `44a80dc` to `f5e9519` ([#2827](https://github.com/seatsurfing/seatsurfing/issues/2827)) ([3964e74](https://github.com/seatsurfing/seatsurfing/commit/3964e74a4c2468bb5d9af9698d3fb20aee65dd59))
* **main:** add dark mode support for date time picker ([#2819](https://github.com/seatsurfing/seatsurfing/issues/2819)) ([4a777a3](https://github.com/seatsurfing/seatsurfing/commit/4a777a3b2fd72e20f967dc2053f67d7d42f5250b))

## [1.138.0](https://github.com/seatsurfing/seatsurfing/compare/v1.137.0...v1.138.0) (2026-10-25)


### ✨ Features

* **admin-ui:** add dark mode support in admin UI ([#2816](https://github.com/seatsurfing/seatsurfing/issues/2816)) ([b66b21d](https://github.com/seatsurfing/seatsurfing/commit/b66b21d170da2018e93d20f782d8d3e686bd9a0d))
* **main:** add block period for locations ([#2799](https://github.com/seatsurfing/seatsurfing/issues/2799)) ([95c79b0](https://github.com/seatsurfing/seatsurfing/commit/95c79b03c1a86ecb5c0bdba516b5c30367321e5e))


### 🐛 Bug Fixes

* **admin-ui:** add Cloud feature hint for public bookings ([5df74d8](https://github.com/seatsurfing/seatsurfing/commit/5df74d85f505779189bd5d3e2e6f3788e788b632))
* **admin-ui:** disable public booking URL fields if feature is disabled ([#2811](https://github.com/seatsurfing/seatsurfing/issues/2811)) ([994d266](https://github.com/seatsurfing/seatsurfing/commit/994d2667b3449beeba0e051766fec3b1303a502f))
* **admin-ui:** fix emoji in German Cloud hint text ([#2812](https://github.com/seatsurfing/seatsurfing/issues/2812)) ([9143ef3](https://github.com/seatsurfing/seatsurfing/commit/9143ef3e28f243799b7e3d2b2ca40b5351e54aa0))
* **admin-ui:** mark public spaces on location map ([#2808](https://github.com/seatsurfing/seatsurfing/issues/2808)) ([c848c04](https://github.com/seatsurfing/seatsurfing/commit/c848c0498339c467123043f5cb9cad0c806ed354))
* **admin-ui:** use button to edit org details ([#2815](https://github.com/seatsurfing/seatsurfing/issues/2815)) ([9da470c](https://github.com/seatsurfing/seatsurfing/commit/9da470c477f722bff06ff7da0c8800182038c4de))
* **booking-ui:** update pending approval status in booking modal ([#2807](https://github.com/seatsurfing/seatsurfing/issues/2807)) ([98ab444](https://github.com/seatsurfing/seatsurfing/commit/98ab444abce88df0cc27e78b7051035c88d1d5ca))
* **main:** fix boolean defaults in RuntimeConfig ([#2813](https://github.com/seatsurfing/seatsurfing/issues/2813)) ([c8479d7](https://github.com/seatsurfing/seatsurfing/commit/c8479d7032b5c093d0b540f11556a306ec83a928))
* **main:** return false for missing feature flags ([#2810](https://github.com/seatsurfing/seatsurfing/issues/2810)) ([dd62853](https://github.com/seatsurfing/seatsurfing/commit/dd62853e1239e531c6c19d813c43df13d823a2f6))

## [1.137.0](https://github.com/seatsurfing/seatsurfing/compare/v1.136.4...v1.137.0) (2026-10-24)


### ✨ Features

* **main:** add (public) booking attributes ([#2767](https://github.com/seatsurfing/seatsurfing/issues/2767)) ([91d6e4c](https://github.com/seatsurfing/seatsurfing/commit/91d6e4c1e3ce985e117a8d86835765704173c74e))

## [1.136.4](https://github.com/seatsurfing/seatsurfing/compare/v1.136.3...v1.136.4) (2026-10-23)


### 🐛 Bug Fixes

* **booking-ui:** add timezone information to room calendar ([#2800](https://github.com/seatsurfing/seatsurfing/issues/2800)) ([f118604](https://github.com/seatsurfing/seatsurfing/commit/f11860415f0c15ab3e1d7b0679c6b444304a8cc2))
* **booking-ui:** show unapproved bookings transparent in list and on map ([#2801](https://github.com/seatsurfing/seatsurfing/issues/2801)) ([3398463](https://github.com/seatsurfing/seatsurfing/commit/3398463ce19af5d5a46102d4d25ed1bd486e11e7))
* **deps:** bump next from 16.4.1 to 16.4.2 in /ui in the production-dependencies group across 1 directory ([#2803](https://github.com/seatsurfing/seatsurfing/issues/2803)) ([deb0594](https://github.com/seatsurfing/seatsurfing/commit/deb05941d24a14cf5c0f01f98a57e97d4658d2db))
* **main:** improve Seatsurfing logo in auto mails ([#2802](https://github.com/seatsurfing/seatsurfing/issues/2802)) ([f56b555](https://github.com/seatsurfing/seatsurfing/commit/f56b555f2f460ff42d21c448adba048514089439))

## [1.136.3](https://github.com/seatsurfing/seatsurfing/compare/v1.136.2...v1.136.3) (2026-10-22)


### 🐛 Bug Fixes

* **deps:** bump distroless/base-debian13 from `65be09d` to `44a80dc` ([#2790](https://github.com/seatsurfing/seatsurfing/issues/2790)) ([2a29279](https://github.com/seatsurfing/seatsurfing/commit/2a292798f2fe1afdb42f934be6e4e99ea6772b7a))
* **deps:** bump github.com/valkey-io/valkey-go from 1.0.78 to 1.0.79 in /server in the minor-and-patch group ([#2796](https://github.com/seatsurfing/seatsurfing/issues/2796)) ([d2cb057](https://github.com/seatsurfing/seatsurfing/commit/d2cb0570b0c03f9a7004170f41998ff2b86d19a7))
* **deps:** bump react-tooltip from 6.0.8 to 6.0.9 in /ui in the production-dependencies group across 1 directory ([#2797](https://github.com/seatsurfing/seatsurfing/issues/2797)) ([269d957](https://github.com/seatsurfing/seatsurfing/commit/269d957d9f504a71e7d70a7df1998957b132a711))
* **deps:** bump the production-dependencies group across 1 directory with 3 updates ([#2791](https://github.com/seatsurfing/seatsurfing/issues/2791)) ([2e2ed94](https://github.com/seatsurfing/seatsurfing/commit/2e2ed94c5deaf7bfa73816de10006dc5112c0e99))
* **deps:** bump vite from 8.0.16 to 8.3.5 in /ui ([#2794](https://github.com/seatsurfing/seatsurfing/issues/2794)) ([e90b981](https://github.com/seatsurfing/seatsurfing/commit/e90b981bfe5a96fe17a4fef36b7b05d00b5fb940))
* **main:** invalidate sessions after password reset ([#2795](https://github.com/seatsurfing/seatsurfing/issues/2795)) ([78dcf3d](https://github.com/seatsurfing/seatsurfing/commit/78dcf3d234c2667e989cadf866377602a6f71487))
* **main:** update Spanish translation ([#2789](https://github.com/seatsurfing/seatsurfing/issues/2789)) ([de87b46](https://github.com/seatsurfing/seatsurfing/commit/de87b466cd7ccba858ec3ec4792cc7e049529c6c))

## [1.136.2](https://github.com/seatsurfing/seatsurfing/compare/v1.136.1...v1.136.2) (2026-10-20)


### 🐛 Bug Fixes

* **deps:** bump distroless/base-debian13 from `389cad2` to `65be09d` ([#2788](https://github.com/seatsurfing/seatsurfing/issues/2788)) ([c36ec1a](https://github.com/seatsurfing/seatsurfing/commit/c36ec1a3ab667ec62791da569641dd037220ce5c))
* **deps:** bump golang.org/x/crypto from 0.57.0 to 0.58.0 in /server in the minor-and-patch group ([#2780](https://github.com/seatsurfing/seatsurfing/issues/2780)) ([6e031d4](https://github.com/seatsurfing/seatsurfing/commit/6e031d404c14b42b7ae27e2be9b7302d18ba8c5e))
* **main:** count failed login attempts when updating pw ([#2786](https://github.com/seatsurfing/seatsurfing/issues/2786)) ([3c354ad](https://github.com/seatsurfing/seatsurfing/commit/3c354adc1134925965108ddbe60f8b419e93eb06))
* **main:** require login again after pw change if TOTP is configured ([#2787](https://github.com/seatsurfing/seatsurfing/issues/2787)) ([e1bf428](https://github.com/seatsurfing/seatsurfing/commit/e1bf428521a647c1dbf94c741514591f433911f2))
* **main:** validate new password when updating password ([#2785](https://github.com/seatsurfing/seatsurfing/issues/2785)) ([2c7d542](https://github.com/seatsurfing/seatsurfing/commit/2c7d542abb2892c8515e8aefaadcd5d30739af4c))

## [1.136.1](https://github.com/seatsurfing/seatsurfing/compare/v1.136.0...v1.136.1) (2026-10-14)


### 🐛 Bug Fixes

* **deps:** bump next from 16.3.8 to 16.4.0 in /ui in the production-dependencies group across 1 directory ([#2774](https://github.com/seatsurfing/seatsurfing/issues/2774)) ([ca89ab2](https://github.com/seatsurfing/seatsurfing/commit/ca89ab24d5e9db1ebb5d48b68ee6d875ec58233c))
* **main:** updated Finnish localization ([#2772](https://github.com/seatsurfing/seatsurfing/issues/2772)) ([02bcf28](https://github.com/seatsurfing/seatsurfing/commit/02bcf280c016bb62ce0b51dbb7052259273093d5))
* **server:** apply BLOCK_PRIVATE_OUTBOUND to domain accessibility check ([#2777](https://github.com/seatsurfing/seatsurfing/issues/2777)) ([560040d](https://github.com/seatsurfing/seatsurfing/commit/560040d7676aab8384f93dfcab2b08d6930c2cf8))

## [1.136.0](https://github.com/seatsurfing/seatsurfing/compare/v1.135.0...v1.136.0) (2026-10-13)


### ✨ Features

* **booking-ui:** support space lists, enter=now and time adjustment in direct links ([#2766](https://github.com/seatsurfing/seatsurfing/issues/2766)) ([c606c2e](https://github.com/seatsurfing/seatsurfing/commit/c606c2ea0700f33efebbbb82aa0d6c2e340ee22f))


### 🐛 Bug Fixes

* **main:** add feature flag BLOCK_PRIVATE_OUTBOUND ([#2769](https://github.com/seatsurfing/seatsurfing/issues/2769)) ([0a3b1f0](https://github.com/seatsurfing/seatsurfing/commit/0a3b1f06b3f9db4754e800d897f262dea4a1cefb))
* **main:** improve setting global instance ID ([#2771](https://github.com/seatsurfing/seatsurfing/issues/2771)) ([9da34ab](https://github.com/seatsurfing/seatsurfing/commit/9da34ab68b52b20901e243f0a809a38064ff7762))

## [1.135.0](https://github.com/seatsurfing/seatsurfing/compare/v1.134.0...v1.135.0) (2026-10-12)


### ✨ Features

* **admin-ui:** allow filter booking list by multiple users ([#2765](https://github.com/seatsurfing/seatsurfing/issues/2765)) ([24054de](https://github.com/seatsurfing/seatsurfing/commit/24054debf949af5e5c547855a46bcebf27963419))
* **main:** add deeplink option to public booking page ([#2764](https://github.com/seatsurfing/seatsurfing/issues/2764)) ([e671d44](https://github.com/seatsurfing/seatsurfing/commit/e671d44fa7bebda4823077dfa718a1b1e5c2ec6c))
* **main:** add duration limit for public bookings ([#2760](https://github.com/seatsurfing/seatsurfing/issues/2760)) ([57cd8d8](https://github.com/seatsurfing/seatsurfing/commit/57cd8d89f7809eead52a80b6d339caf9bae9e902))


### 🐛 Bug Fixes

* **deps:** bump moment-timezone from 0.6.4 to 0.6.5 in /ui in the production-dependencies group across 1 directory ([#2761](https://github.com/seatsurfing/seatsurfing/issues/2761)) ([f1d54d5](https://github.com/seatsurfing/seatsurfing/commit/f1d54d59d1e225f3f1b24b51961cb1e908b26226))

## [1.134.0](https://github.com/seatsurfing/seatsurfing/compare/v1.133.2...v1.134.0) (2026-10-08)


### ✨ Features

* **main:** add availability option for public bookings ([#2749](https://github.com/seatsurfing/seatsurfing/issues/2749)) ([afb4bcb](https://github.com/seatsurfing/seatsurfing/commit/afb4bcb3b30c32e87cdc47db9dce94f4e57cad31))


### 🐛 Bug Fixes

* **admin-ui:** add hint for "Booking approvals" permission ([#2739](https://github.com/seatsurfing/seatsurfing/issues/2739)) ([9763520](https://github.com/seatsurfing/seatsurfing/commit/976352099508628477d7c4e0264eb1eef9aaba6a))
* **admin-ui:** improve public URL input width ([#2748](https://github.com/seatsurfing/seatsurfing/issues/2748)) ([033204a](https://github.com/seatsurfing/seatsurfing/commit/033204a1150c4b3b5cd90683583d2eb2ce7507e7))
* **deps:** bump next from 16.3.6 to 16.3.7 in /ui in the production-dependencies group across 1 directory ([#2750](https://github.com/seatsurfing/seatsurfing/issues/2750)) ([4b897a6](https://github.com/seatsurfing/seatsurfing/commit/4b897a682116fa5b623911c4601fa424c0d0a914))
* **deps:** bump next from 16.3.7 to 16.3.8 in /ui in the production-dependencies group across 1 directory ([#2756](https://github.com/seatsurfing/seatsurfing/issues/2756)) ([dd23b63](https://github.com/seatsurfing/seatsurfing/commit/dd23b637f0453629d843889f6aa1e39f29f4ea98))
* **deps:** bump sharp from 0.35.4 to 0.35.5 in /ui ([#2755](https://github.com/seatsurfing/seatsurfing/issues/2755)) ([b547f61](https://github.com/seatsurfing/seatsurfing/commit/b547f61d13fbedf03ee0ca0823e2b6db41110a49))
* **deps:** bump source-map-js from 1.2.1 to 1.2.2 in /ui ([#2754](https://github.com/seatsurfing/seatsurfing/issues/2754)) ([d66ee85](https://github.com/seatsurfing/seatsurfing/commit/d66ee85417e8cc5f731ee089a74bebd78da3bcd7))


### 🔧 Refactoring

* **server:** improve logging ([#2758](https://github.com/seatsurfing/seatsurfing/issues/2758)) ([79e122a](https://github.com/seatsurfing/seatsurfing/commit/79e122a70477d052f3b4b384ce5fa504ea2571ef))


### 📚 Documentation

* **main:** add pull request description rule to AGENTS.md ([#2759](https://github.com/seatsurfing/seatsurfing/issues/2759)) ([5226e43](https://github.com/seatsurfing/seatsurfing/commit/5226e4352e68eb7f156a62e42eb944e65e0ef1e1))

## [1.133.2](https://github.com/seatsurfing/seatsurfing/compare/v1.133.1...v1.133.2) (2026-10-06)


### 🐛 Bug Fixes

* **server:** fix permission check for adding attribute to location ([#2746](https://github.com/seatsurfing/seatsurfing/issues/2746)) ([2c108f8](https://github.com/seatsurfing/seatsurfing/commit/2c108f8925c4ff4d204417cd55046d7fe1814930))
* **server:** fix permission check for getting recurring booking ical ([#2745](https://github.com/seatsurfing/seatsurfing/issues/2745)) ([1093cb1](https://github.com/seatsurfing/seatsurfing/commit/1093cb1ef291ad5d38a8ba973e47bc4a287fd708))

## [1.133.1](https://github.com/seatsurfing/seatsurfing/compare/v1.133.0...v1.133.1) (2026-10-04)


### 🐛 Bug Fixes

* **admin-ui:** add error message when deleting auth provider with existing users ([#2741](https://github.com/seatsurfing/seatsurfing/issues/2741)) ([00b4502](https://github.com/seatsurfing/seatsurfing/commit/00b450269a20ecd9b70b084a68ec7baf67ff1afa))
* **admin-ui:** fix user edit form if DISABLE_PASSWORD_LOGIN is set ([#2740](https://github.com/seatsurfing/seatsurfing/issues/2740)) ([cf53e0e](https://github.com/seatsurfing/seatsurfing/commit/cf53e0e915782c29b4c99b76fb4d4dead510b772))
* **main:** filter service accounts from user searches ([#2742](https://github.com/seatsurfing/seatsurfing/issues/2742)) ([7ef162f](https://github.com/seatsurfing/seatsurfing/commit/7ef162f21f254f34c394a609afad7e4d6d9f4d78))

## [1.133.0](https://github.com/seatsurfing/seatsurfing/compare/v1.132.1...v1.133.0) (2026-10-03)


### ✨ Features

* **admin-ui:** add approval permission for org ([#2734](https://github.com/seatsurfing/seatsurfing/issues/2734)) ([4e52113](https://github.com/seatsurfing/seatsurfing/commit/4e5211310d49bfc76311c06d2dd2a40c07d1b804))
* **admin-ui:** add user tab to bookings UI ([#2733](https://github.com/seatsurfing/seatsurfing/issues/2733)) ([90ac24e](https://github.com/seatsurfing/seatsurfing/commit/90ac24ed797d8b047c735f4e06be5b243ecb7d5f))
* **server:** add booking UI integrations to the plugin API ([#2714](https://github.com/seatsurfing/seatsurfing/issues/2714)) ([e3041be](https://github.com/seatsurfing/seatsurfing/commit/e3041beee098cdba87923c1b057f9d0dc39fcba9))


### 🐛 Bug Fixes

* **admin-ui:** add tooltips for roles ([#2732](https://github.com/seatsurfing/seatsurfing/issues/2732)) ([48dbfe5](https://github.com/seatsurfing/seatsurfing/commit/48dbfe530347fcb3cd1dde38e3833ed51538e508))
* **admin-ui:** fix labels for permission radio buttons ([#2735](https://github.com/seatsurfing/seatsurfing/issues/2735)) ([f2595b9](https://github.com/seatsurfing/seatsurfing/commit/f2595b921c9cadda47891d66fdc2e14ba97663b6))
* **booking-ui:** order weekdays for recurring bookings and uncheck by default ([#2736](https://github.com/seatsurfing/seatsurfing/issues/2736)) ([5877bf7](https://github.com/seatsurfing/seatsurfing/commit/5877bf783bd951bcad0d677a63f8704766c34dc2))

## [1.132.1](https://github.com/seatsurfing/seatsurfing/compare/v1.132.0...v1.132.1) (2026-10-01)


### 🐛 Bug Fixes

* **deps:** bump distroless/base-debian13 from `0ebad35` to `389cad2` ([#2729](https://github.com/seatsurfing/seatsurfing/issues/2729)) ([60cb9ff](https://github.com/seatsurfing/seatsurfing/commit/60cb9fff4ece48ae1261dc6f72af90c318bae61f))
* **server:** remove space approver/booker assignments when a group is deleted ([#2727](https://github.com/seatsurfing/seatsurfing/issues/2727)) ([828f2f5](https://github.com/seatsurfing/seatsurfing/commit/828f2f564185700ade3fa3820e63eab198ee25f4))

## [1.132.0](https://github.com/seatsurfing/seatsurfing/compare/v1.131.1...v1.132.0) (2026-09-30)


### ✨ Features

* **admin-ui:** add calendar view for user bookings ([#2684](https://github.com/seatsurfing/seatsurfing/issues/2684)) ([1dc9d0d](https://github.com/seatsurfing/seatsurfing/commit/1dc9d0dcc997367018c3631c1bffe32e99bea428))
* **server:** add buddy schedule lookup and seat-proximity search ([#2720](https://github.com/seatsurfing/seatsurfing/issues/2720)) ([93c7131](https://github.com/seatsurfing/seatsurfing/commit/93c7131f36b4af4ecd3044b24494aa0b23b7e7d4))


### 🐛 Bug Fixes

* **deps:** bump brace-expansion in /ui ([#2726](https://github.com/seatsurfing/seatsurfing/issues/2726)) ([a4bc4df](https://github.com/seatsurfing/seatsurfing/commit/a4bc4df077fc86335d8c4678e9a9c1a73cef9470))
* **deps:** bump github.com/go-webauthn/webauthn from 0.18.1 to 0.18.2 in /server in the minor-and-patch group ([#2722](https://github.com/seatsurfing/seatsurfing/issues/2722)) ([0559dfd](https://github.com/seatsurfing/seatsurfing/commit/0559dfdbf126dcef9fe91a56cd8435e555e6a8b4))
* **deps:** bump moment from 2.30.1 to 2.31.0 in /ui ([#2725](https://github.com/seatsurfing/seatsurfing/issues/2725)) ([a6a9631](https://github.com/seatsurfing/seatsurfing/commit/a6a96313ef88232ff75a63c9b29ececbf162cd74))
* **deps:** bump next from 16.3.5 to 16.3.6 in /ui in the production-dependencies group across 1 directory ([#2723](https://github.com/seatsurfing/seatsurfing/issues/2723)) ([e075885](https://github.com/seatsurfing/seatsurfing/commit/e075885516c9b7dc9bd5e91792f2e97bc442ca8f))

## [1.131.1](https://github.com/seatsurfing/seatsurfing/compare/v1.131.0...v1.131.1) (2026-09-27)


### 🐛 Bug Fixes

* **main:** add protection against clickjacking attacks for base path and admin area ([#2717](https://github.com/seatsurfing/seatsurfing/issues/2717)) ([476a539](https://github.com/seatsurfing/seatsurfing/commit/476a5399d6d2bf043fa18d604ff650341c5b2561))

## [1.131.0](https://github.com/seatsurfing/seatsurfing/compare/v1.130.0...v1.131.0) (2026-09-27)


### ✨ Features

* **booking-ui:** add map option for public bookings ([#2711](https://github.com/seatsurfing/seatsurfing/issues/2711)) ([a78e426](https://github.com/seatsurfing/seatsurfing/commit/a78e4261dbfa93cd3be582c0e18a11b316f5ca1c))


### 🐛 Bug Fixes

* **main:** add protection against clickjacking attacks ([#2715](https://github.com/seatsurfing/seatsurfing/issues/2715)) ([c423eb7](https://github.com/seatsurfing/seatsurfing/commit/c423eb7c7992cc68a0c6789c2c7d3da80463c3fe))

## [1.130.0](https://github.com/seatsurfing/seatsurfing/compare/v1.129.0...v1.130.0) (2026-09-27)


### ✨ Features

* **admin-ui:** add option to hide locations from not allowed users ([#2708](https://github.com/seatsurfing/seatsurfing/issues/2708)) ([927b4e8](https://github.com/seatsurfing/seatsurfing/commit/927b4e86dc83057e5f7cb8aecc90d37eb9cad71e))
* **server:** expose user-scoped booking operations to plugins via host API ([#2703](https://github.com/seatsurfing/seatsurfing/issues/2703)) ([4427d9e](https://github.com/seatsurfing/seatsurfing/commit/4427d9ef1bcc57b4aaf5b6f69e62b8aaf2082d18))


### 🐛 Bug Fixes

* **booking-ui:** add language and theme switch to public booking page ([#2707](https://github.com/seatsurfing/seatsurfing/issues/2707)) ([85700ea](https://github.com/seatsurfing/seatsurfing/commit/85700ea53890d7223833b334dcec2a00c6c82706))
* **server:** allow back-to-back bookings of the same space ([#2710](https://github.com/seatsurfing/seatsurfing/issues/2710)) ([1806fd9](https://github.com/seatsurfing/seatsurfing/commit/1806fd94dcdc8e1c804f674f1c4c0ed62e12b6a6))

## [1.129.0](https://github.com/seatsurfing/seatsurfing/compare/v1.128.3...v1.129.0) (2026-09-26)


### ✨ Features

* **server:** remove obsolete Confluence feature ([#2698](https://github.com/seatsurfing/seatsurfing/issues/2698)) ([29c01d5](https://github.com/seatsurfing/seatsurfing/commit/29c01d51a0ad3f971c0d3ed3ade73839e88aae72))


### 🐛 Bug Fixes

* **booking-ui:** respect locations bookable days for public bookings ([#2700](https://github.com/seatsurfing/seatsurfing/issues/2700)) ([6e5faf2](https://github.com/seatsurfing/seatsurfing/commit/6e5faf24ff681b19674087cb1173c97912bb763a))
* **booking-ui:** show "new booking" button when confirm link is invalid ([#2699](https://github.com/seatsurfing/seatsurfing/issues/2699)) ([7b8db0a](https://github.com/seatsurfing/seatsurfing/commit/7b8db0a60a777136fd9f3a9fcc0af62f8e7faa55))
* **deps:** bump google.golang.org/grpc from 1.83.2 to 1.84.0 in /server in the minor-and-patch group ([#2701](https://github.com/seatsurfing/seatsurfing/issues/2701)) ([0424651](https://github.com/seatsurfing/seatsurfing/commit/0424651f521a41165a82ddd60000b3b049e4ea91))
* **main:** add month view to calendar ([#2696](https://github.com/seatsurfing/seatsurfing/issues/2696)) ([b1c2d97](https://github.com/seatsurfing/seatsurfing/commit/b1c2d9746119834ef1d21607719febb1903bcc28))
* **server:** update email validation ([#2697](https://github.com/seatsurfing/seatsurfing/issues/2697)) ([c252e44](https://github.com/seatsurfing/seatsurfing/commit/c252e44d02092d030f7cfcb7affd6dddc23fe4a6))

## [1.128.3](https://github.com/seatsurfing/seatsurfing/compare/v1.128.2...v1.128.3) (2026-09-24)


### 🐛 Bug Fixes

* **admin-ui:** new booking filters "this week" and "next week" ([#2681](https://github.com/seatsurfing/seatsurfing/issues/2681)) ([f8f7858](https://github.com/seatsurfing/seatsurfing/commit/f8f78588a51bd3ae540896cb4f82d532baf2af94))
* **booking-ui:** add lang query parameter for public booking mail links and update mail validation ([#2688](https://github.com/seatsurfing/seatsurfing/issues/2688)) ([80067a7](https://github.com/seatsurfing/seatsurfing/commit/80067a737796e447fd9a98085e50d611d3fd4d3c))
* **main:** update texts on signup confirmation page ([#2687](https://github.com/seatsurfing/seatsurfing/issues/2687)) ([569e65c](https://github.com/seatsurfing/seatsurfing/commit/569e65ccf778bebe6779eac565a916faca44d998))

## [1.128.2](https://github.com/seatsurfing/seatsurfing/compare/v1.128.1...v1.128.2) (2026-09-24)


### 🐛 Bug Fixes

* **server:** fix DB upgrade to schema version 59 ([#2691](https://github.com/seatsurfing/seatsurfing/issues/2691)) ([4d3c5dd](https://github.com/seatsurfing/seatsurfing/commit/4d3c5dde0179a636043456bd4d6ba2d727656b1f))

## [1.128.1](https://github.com/seatsurfing/seatsurfing/compare/v1.128.0...v1.128.1) (2026-09-24)


### 🐛 Bug Fixes

* **server:** fix DB upgrade to schema version 58 ([#2689](https://github.com/seatsurfing/seatsurfing/issues/2689)) ([b0c0857](https://github.com/seatsurfing/seatsurfing/commit/b0c0857011e984455f97753bb05727b3256b8317))

## [1.128.0](https://github.com/seatsurfing/seatsurfing/compare/v1.127.10...v1.128.0) (2026-09-24)


### ✨ Features

* **main:** add public booking option ([#2629](https://github.com/seatsurfing/seatsurfing/issues/2629)) ([409b1fa](https://github.com/seatsurfing/seatsurfing/commit/409b1fa5775d0793487b95f378113ff040f40855))


### 🐛 Bug Fixes

* **admin-ui:** show date tooltips on load chart ([#2682](https://github.com/seatsurfing/seatsurfing/issues/2682)) ([8cce740](https://github.com/seatsurfing/seatsurfing/commit/8cce740a87db6ceee9cbc19d1dce50ffbf9b3e70))

## [1.127.10](https://github.com/seatsurfing/seatsurfing/compare/v1.127.9...v1.127.10) (2026-09-23)


### 🐛 Bug Fixes

* **admin-ui:** find overlapping bookings ([#2683](https://github.com/seatsurfing/seatsurfing/issues/2683)) ([bb3eff0](https://github.com/seatsurfing/seatsurfing/commit/bb3eff0a61392b251dc6a20c96302370fd8b2ee3))
* **deps:** bump github.com/valkey-io/valkey-go from 1.0.77 to 1.0.78 in /server in the minor-and-patch group ([#2677](https://github.com/seatsurfing/seatsurfing/issues/2677)) ([8a17e62](https://github.com/seatsurfing/seatsurfing/commit/8a17e62908deca9150785b47e2422a4989f10792))
* **deps:** bump moment-timezone from 0.6.3 to 0.6.4 in /ui in the production-dependencies group across 1 directory ([#2678](https://github.com/seatsurfing/seatsurfing/issues/2678)) ([e8b32b8](https://github.com/seatsurfing/seatsurfing/commit/e8b32b8e9962028d13176265d020efc5a8cc54d4))
* **main:** add more info when org signup failed ([#2676](https://github.com/seatsurfing/seatsurfing/issues/2676)) ([39a56f8](https://github.com/seatsurfing/seatsurfing/commit/39a56f878ddffb3c6b29eca9eb656059eb43273d))
* **server:** add GetCountHuman() to user repository and host api ([#2680](https://github.com/seatsurfing/seatsurfing/issues/2680)) ([a8a1332](https://github.com/seatsurfing/seatsurfing/commit/a8a133247a6aeda0f8b2bc8080da455653d5d653))
* **server:** respect reminder preferences before batching ([#2674](https://github.com/seatsurfing/seatsurfing/issues/2674)) ([c79f334](https://github.com/seatsurfing/seatsurfing/commit/c79f334c01fbea99d0910daf7281d9fe62594c22))

## [1.127.9](https://github.com/seatsurfing/seatsurfing/compare/v1.127.8...v1.127.9) (2026-09-19)


### 🐛 Bug Fixes

* **deps:** bump next from 16.3.4 to 16.3.5 in /ui in the production-dependencies group across 1 directory ([#2666](https://github.com/seatsurfing/seatsurfing/issues/2666)) ([589f624](https://github.com/seatsurfing/seatsurfing/commit/589f6245d504867e9a663f32d7106191ab3dab54))
* **server:** delete all (recurring) bookings when deleting space or location ([#2671](https://github.com/seatsurfing/seatsurfing/issues/2671)) ([84d3b95](https://github.com/seatsurfing/seatsurfing/commit/84d3b95552eb3bf2bd8cde2bb4ef4475b48015c1))
* **server:** denormalize booking org/location for faster time-range queries ([#2670](https://github.com/seatsurfing/seatsurfing/issues/2670)) ([3643754](https://github.com/seatsurfing/seatsurfing/commit/3643754f3003f884b66bf2635172f7114b6e5760))
* **server:** resolve user roles in one query and repair perf test seeding ([#2668](https://github.com/seatsurfing/seatsurfing/issues/2668)) ([b5d292e](https://github.com/seatsurfing/seatsurfing/commit/b5d292ef827c2c15262cea6b94a872ab20de0001))

## [1.127.8](https://github.com/seatsurfing/seatsurfing/compare/v1.127.7...v1.127.8) (2026-09-18)


### 🐛 Bug Fixes

* **admin-ui:** hide "kiosk mode" column if kiosk mode is not enabled ([#2659](https://github.com/seatsurfing/seatsurfing/issues/2659)) ([70b2417](https://github.com/seatsurfing/seatsurfing/commit/70b24170c640e934a96a7b97bcc9e66fb749fe4b))
* **admin-ui:** move delete confirm page to settings path ([#2656](https://github.com/seatsurfing/seatsurfing/issues/2656)) ([cc10f61](https://github.com/seatsurfing/seatsurfing/commit/cc10f61927c130a7da1cf4df17d71080cf2ca304))
* **deps:** bump @types/react-dom from 19.2.7 to 19.3.0 in /ui in the production-dependencies group across 1 directory ([#2660](https://github.com/seatsurfing/seatsurfing/issues/2660)) ([9cc8410](https://github.com/seatsurfing/seatsurfing/commit/9cc8410e3277d432aec26be00ae6a014bcee0a93))
* **deps:** bump github.com/go-webauthn/webauthn from 0.18.0 to 0.18.1 in /server in the minor-and-patch group ([#2661](https://github.com/seatsurfing/seatsurfing/issues/2661)) ([5a0398c](https://github.com/seatsurfing/seatsurfing/commit/5a0398c361be8eead541d9fc9df266f74a85acfb))
* **deps:** bump the production-dependencies group across 1 directory with 2 updates ([#2652](https://github.com/seatsurfing/seatsurfing/issues/2652)) ([4f0c3f0](https://github.com/seatsurfing/seatsurfing/commit/4f0c3f0ca0c2bc6f8b2ee2b754d49ca5fd344c8c))
* **server:** add OrganizationRepository.GetDomains() to Plugin API ([#2657](https://github.com/seatsurfing/seatsurfing/issues/2657)) ([029c726](https://github.com/seatsurfing/seatsurfing/commit/029c7264bf94b1d9cbe9ec2bc37387a45eece640))


### 📚 Documentation

* **admin-ui:** clarify that max days in advance applies to booking start ([#2663](https://github.com/seatsurfing/seatsurfing/issues/2663)) ([f6b11fa](https://github.com/seatsurfing/seatsurfing/commit/f6b11fa4cdfb2f6852380c283726675f77118b29))

## [1.127.7](https://github.com/seatsurfing/seatsurfing/compare/v1.127.6...v1.127.7) (2026-09-16)


### 🐛 Bug Fixes

* **admin-ui:** restore missing org-deletion confirmation page ([#2653](https://github.com/seatsurfing/seatsurfing/issues/2653)) ([877583b](https://github.com/seatsurfing/seatsurfing/commit/877583b959b744a872b693c64fb0a4f61886c24f))
* **deps:** bump golang.org/x/crypto from 0.56.0 to 0.57.0 in /server in the minor-and-patch group ([#2651](https://github.com/seatsurfing/seatsurfing/issues/2651)) ([3bb2a10](https://github.com/seatsurfing/seatsurfing/commit/3bb2a1041c4de0426f97fe397bfa5a6f39647b2a))
* **server:** remove deprecated env vars ADMIN_UI_BACKEND, BOOKING_UI_BACKEND and DISABLE_UI_PROXY ([#2650](https://github.com/seatsurfing/seatsurfing/issues/2650)) ([f125e3b](https://github.com/seatsurfing/seatsurfing/commit/f125e3bf79f303782c0aa72020f5945d7d608258))


### 📚 Documentation

* **main:** add link to releases page ([#2643](https://github.com/seatsurfing/seatsurfing/issues/2643)) ([e69e7e7](https://github.com/seatsurfing/seatsurfing/commit/e69e7e7d0f1e335ec14916d887a559a788948e86))

## [1.127.6](https://github.com/seatsurfing/seatsurfing/compare/v1.127.5...v1.127.6) (2026-09-16)


### 🐛 Bug Fixes

* **admin-ui:** show user's name in approval table ([#2647](https://github.com/seatsurfing/seatsurfing/issues/2647)) ([722f133](https://github.com/seatsurfing/seatsurfing/commit/722f1334792e8f5942de04fd09566e34750b1020))
* **server:** enforce target-organization authorization across cross-tenant endpoints ([#2646](https://github.com/seatsurfing/seatsurfing/issues/2646)) ([9d761f5](https://github.com/seatsurfing/seatsurfing/commit/9d761f58e6df063323c52ccc744f779197e28f7f))

## [1.127.5](https://github.com/seatsurfing/seatsurfing/compare/v1.127.4...v1.127.5) (2026-09-16)


### 🐛 Bug Fixes

* **server:** enforce target-organization authorization on organization deletion ([#2644](https://github.com/seatsurfing/seatsurfing/issues/2644)) ([d0c00ca](https://github.com/seatsurfing/seatsurfing/commit/d0c00cafc5e877a3f6fb21898cfcc97a21121a58))

## [1.127.4](https://github.com/seatsurfing/seatsurfing/compare/v1.127.3...v1.127.4) (2026-09-15)


### 🐛 Bug Fixes

* **admin-ui:** fix error when adding no user to group ([#2640](https://github.com/seatsurfing/seatsurfing/issues/2640)) ([72d2013](https://github.com/seatsurfing/seatsurfing/commit/72d2013788d05fc81b120ea37fbc9e9bd8eb43c1))


### 📚 Documentation

* **main:** expand SECURITY.md with vulnerability reporting guidelines and bug bounty program ([#2642](https://github.com/seatsurfing/seatsurfing/issues/2642)) ([ca7de53](https://github.com/seatsurfing/seatsurfing/commit/ca7de5300afdfcb239b1515df17908b2637c2556))

## [1.127.3](https://github.com/seatsurfing/seatsurfing/compare/v1.127.2...v1.127.3) (2026-09-15)


### 🐛 Bug Fixes

* **deps:** bump distroless/base-debian13 from `9ef50bc` to `0ebad35` ([#2635](https://github.com/seatsurfing/seatsurfing/issues/2635)) ([3811ab0](https://github.com/seatsurfing/seatsurfing/commit/3811ab0080ebc50736cbf0bd61439e71df01d002))
* **server:** close race condition in per-user/per-location booking limits ([#2632](https://github.com/seatsurfing/seatsurfing/issues/2632)) ([88da639](https://github.com/seatsurfing/seatsurfing/commit/88da6398f924ecd47fcb0c7864762c9622c43b5e))


### 📚 Documentation

* **main:** refresh AGENTS.md with patterns from recent security fixes ([#2633](https://github.com/seatsurfing/seatsurfing/issues/2633)) ([2cbe7f6](https://github.com/seatsurfing/seatsurfing/commit/2cbe7f62939a48e9531f6d8ed1333533a37d25b3))

## [1.127.2](https://github.com/seatsurfing/seatsurfing/compare/v1.127.1...v1.127.2) (2026-09-13)


### 🐛 Bug Fixes

* **server:** close race condition in failed-login account lockout ([#2630](https://github.com/seatsurfing/seatsurfing/issues/2630)) ([0a6540a](https://github.com/seatsurfing/seatsurfing/commit/0a6540ab5f560d51c2f596711a3de1416efde231))

## [1.127.1](https://github.com/seatsurfing/seatsurfing/compare/v1.127.0...v1.127.1) (2026-09-13)


### 🐛 Bug Fixes

* **deps:** bump nanoid from 3.3.17 to 3.3.19 in /ui ([#2627](https://github.com/seatsurfing/seatsurfing/issues/2627)) ([9422ab0](https://github.com/seatsurfing/seatsurfing/commit/9422ab00a1d6559a1e6173ab72235b09e16c20df))
* **server:** filter active domains in database ([#2623](https://github.com/seatsurfing/seatsurfing/issues/2623)) ([f891509](https://github.com/seatsurfing/seatsurfing/commit/f891509687d0b72ae3c0c2ec3bba1a2820d645c7))

## [1.127.0](https://github.com/seatsurfing/seatsurfing/compare/v1.126.9...v1.127.0) (2026-09-12)


### ✨ Features

* **server:** add feature flags ALLOW_ORG_DELETE and DOMAIN_VERIFICATION ([#2621](https://github.com/seatsurfing/seatsurfing/issues/2621)) ([ab80bb7](https://github.com/seatsurfing/seatsurfing/commit/ab80bb70194003831fe874ea86bb0ca551287671))


### 🐛 Bug Fixes

* **admin-ui:** improve domain verification and accessibility status info ([#2620](https://github.com/seatsurfing/seatsurfing/issues/2620)) ([847af82](https://github.com/seatsurfing/seatsurfing/commit/847af8226e3c201965785b43ffe7aba990900c32))

## [1.126.9](https://github.com/seatsurfing/seatsurfing/compare/v1.126.8...v1.126.9) (2026-09-12)


### 🐛 Bug Fixes

* **admin-ui:** prevent adding already existing domain ([#2616](https://github.com/seatsurfing/seatsurfing/issues/2616)) ([6046d97](https://github.com/seatsurfing/seatsurfing/commit/6046d97ee47efcdb9ee23377ee8e286e70099fa6))
* **main:** add global popup for HTTP status code 409 ([#2617](https://github.com/seatsurfing/seatsurfing/issues/2617)) ([f3da088](https://github.com/seatsurfing/seatsurfing/commit/f3da0884a24be224185ac31f11507689b79db33b))

## [1.126.8](https://github.com/seatsurfing/seatsurfing/compare/v1.126.7...v1.126.8) (2026-09-11)


### 🐛 Bug Fixes

* **deps:** bump the production-dependencies group across 1 directory with 2 updates ([#2614](https://github.com/seatsurfing/seatsurfing/issues/2614)) ([6a11720](https://github.com/seatsurfing/seatsurfing/commit/6a11720fe83374f5931dd5fe23dcf47bc86b8f83))
* **main:** do not accept IP addresses as valid domains ([#2611](https://github.com/seatsurfing/seatsurfing/issues/2611)) ([b287585](https://github.com/seatsurfing/seatsurfing/commit/b28758517ce44f9336189da5e70c2695082abd3d))
* **server:** ensure auth states are active ([#2608](https://github.com/seatsurfing/seatsurfing/issues/2608)) ([adc92c1](https://github.com/seatsurfing/seatsurfing/commit/adc92c16f1e54caad397fedd96d8d8ee0d755548))
* **server:** harden service account auth check ([#2609](https://github.com/seatsurfing/seatsurfing/issues/2609)) ([532c13e](https://github.com/seatsurfing/seatsurfing/commit/532c13e644bc2f23c95cc4f247e017ca99a97b58))
* **server:** only test accessibility gainst active/verified domains ([671cbfb](https://github.com/seatsurfing/seatsurfing/commit/671cbfb48c5275cc8266ac24af8c98704a79fe6f))

## [1.126.7](https://github.com/seatsurfing/seatsurfing/compare/v1.126.6...v1.126.7) (2026-09-10)


### 🐛 Bug Fixes

* **server:** prevent update booking endpoint to move booking to another organization ([#2605](https://github.com/seatsurfing/seatsurfing/issues/2605)) ([954e81c](https://github.com/seatsurfing/seatsurfing/commit/954e81c5dd0142185433aa9102cb3e1f7795c736))
* **server:** test service account admin permission when creating service accounts ([#2606](https://github.com/seatsurfing/seatsurfing/issues/2606)) ([3eb49a8](https://github.com/seatsurfing/seatsurfing/commit/3eb49a81c5c7a3d6910e4a87655794a82eb6d072))

## [1.126.6](https://github.com/seatsurfing/seatsurfing/compare/v1.126.5...v1.126.6) (2026-09-09)


### 🐛 Bug Fixes

* **admin-ui:** improve domain name testing ([#2600](https://github.com/seatsurfing/seatsurfing/issues/2600)) ([6bc7fb5](https://github.com/seatsurfing/seatsurfing/commit/6bc7fb574a33c912038b009828a84c392c85ba98))
* **deps:** bump react-zoom-pan-pinch from 4.0.4 to 4.1.1 in /ui in the production-dependencies group across 1 directory ([#2601](https://github.com/seatsurfing/seatsurfing/issues/2601)) ([eb8a68d](https://github.com/seatsurfing/seatsurfing/commit/eb8a68db3bbec97dcf5c8d2b05fd3b4c74fd1c1b))
* **deps:** bump the minor-and-patch group across 1 directory with 2 updates ([#2603](https://github.com/seatsurfing/seatsurfing/issues/2603)) ([91f33d2](https://github.com/seatsurfing/seatsurfing/commit/91f33d21339910f459af56bbfb4f846b9d4888d1))

## [1.126.5](https://github.com/seatsurfing/seatsurfing/compare/v1.126.4...v1.126.5) (2026-09-09)


### 🐛 Bug Fixes

* **deps:** bump next from 16.3.3 to 16.3.4 in /ui in the production-dependencies group across 1 directory ([#2595](https://github.com/seatsurfing/seatsurfing/issues/2595)) ([4445ef5](https://github.com/seatsurfing/seatsurfing/commit/4445ef52c3a0d6161f4f598ea792aac8c5e8e4b4))
* **server:** use user firstname and lastname in approval request notification ([#2594](https://github.com/seatsurfing/seatsurfing/issues/2594)) ([8900b82](https://github.com/seatsurfing/seatsurfing/commit/8900b826e87c73808c633b8be07d995e02bb4a2d))

## [1.126.4](https://github.com/seatsurfing/seatsurfing/compare/v1.126.3...v1.126.4) (2026-09-07)


### 🐛 Bug Fixes

* **admin-ui:** prevent leading and trailing spaces in firstname and lastname ([#2592](https://github.com/seatsurfing/seatsurfing/issues/2592)) ([bc250a4](https://github.com/seatsurfing/seatsurfing/commit/bc250a41ade81ec4350d000ef3b3364011e18284))

## [1.126.3](https://github.com/seatsurfing/seatsurfing/compare/v1.126.2...v1.126.3) (2026-09-07)


### 🐛 Bug Fixes

* **admin-ui:** prevent changing own account type, email address, roles and authentication method ([#2589](https://github.com/seatsurfing/seatsurfing/issues/2589)) ([77500a6](https://github.com/seatsurfing/seatsurfing/commit/77500a619a075288dbdca108ae5fa9fa8fdfaf5f))
* **admin-ui:** prevent leading and trailing spaces in role names ([#2591](https://github.com/seatsurfing/seatsurfing/issues/2591)) ([5d5b0de](https://github.com/seatsurfing/seatsurfing/commit/5d5b0de739fb88a9933d68d3cc5b92ac063be41f))
* **admin-ui:** show system role on user edit page ([#2586](https://github.com/seatsurfing/seatsurfing/issues/2586)) ([5731a56](https://github.com/seatsurfing/seatsurfing/commit/5731a567c0c05e624c4a30eeacb45cfb02f42890))
* **admin-ui:** update message errorRoleEscalationNotAllowed ([#2588](https://github.com/seatsurfing/seatsurfing/issues/2588)) ([5a8e84f](https://github.com/seatsurfing/seatsurfing/commit/5a8e84f284ebd7691a93740936f555fbe816ddb6))
* **deps:** bump excellentexport from 3.9.15 to 3.9.16 in /ui in the production-dependencies group across 1 directory ([#2583](https://github.com/seatsurfing/seatsurfing/issues/2583)) ([d1ef387](https://github.com/seatsurfing/seatsurfing/commit/d1ef38735e3d58236792884b72c2b0549bba8970))
* **main:** make sure org has at least one admin ([#2590](https://github.com/seatsurfing/seatsurfing/issues/2590)) ([74b67f9](https://github.com/seatsurfing/seatsurfing/commit/74b67f9bf172143ebaba3710e851635db28f6f4a))

## [1.126.2](https://github.com/seatsurfing/seatsurfing/compare/v1.126.1...v1.126.2) (2026-09-03)


### 🐛 Bug Fixes

* **admin-ui:** add column "account type" in user administration ([#2578](https://github.com/seatsurfing/seatsurfing/issues/2578)) ([d1302ab](https://github.com/seatsurfing/seatsurfing/commit/d1302abe57e88cfd580ee663b01216f401352a48))
* **admin-ui:** add role name validation ([#2579](https://github.com/seatsurfing/seatsurfing/issues/2579)) ([8dae9e8](https://github.com/seatsurfing/seatsurfing/commit/8dae9e859c7560709d0d367806e1fc3a6fed4483))
* **deps:** bump github.com/go-webauthn/webauthn from 0.17.4 to 0.18.0 in /server in the minor-and-patch group ([#2580](https://github.com/seatsurfing/seatsurfing/issues/2580)) ([ce61c80](https://github.com/seatsurfing/seatsurfing/commit/ce61c80de7efa0e5643b72678fd99666ea1d0098))

## [1.126.1](https://github.com/seatsurfing/seatsurfing/compare/v1.126.0...v1.126.1) (2026-09-02)


### 🐛 Bug Fixes

* **admin-ui:** fix user form if invalid password field is hidden ([#2573](https://github.com/seatsurfing/seatsurfing/issues/2573)) ([3b24a65](https://github.com/seatsurfing/seatsurfing/commit/3b24a65fddfb4ed0a13c3a70ed8d0daf4050db8d))
* **admin-ui:** new self-hosted hint ([#2568](https://github.com/seatsurfing/seatsurfing/issues/2568)) ([08f9789](https://github.com/seatsurfing/seatsurfing/commit/08f978927009ce94868a4c2f36061486daba8506))
* **deps:** bump google.golang.org/grpc from 1.83.1 to 1.83.2 in /server in the minor-and-patch group ([#2576](https://github.com/seatsurfing/seatsurfing/issues/2576)) ([31a9bf6](https://github.com/seatsurfing/seatsurfing/commit/31a9bf694152666ae7322a5747e9193bdba46c64))
* **deps:** bump the production-dependencies group across 1 directory with 2 updates ([#2574](https://github.com/seatsurfing/seatsurfing/issues/2574)) ([78d1fcb](https://github.com/seatsurfing/seatsurfing/commit/78d1fcbcaa9987b6fb003a452f6d4311413d0752))
* **main:** add global error handler for status code 403 ([#2572](https://github.com/seatsurfing/seatsurfing/issues/2572)) ([ec005ad](https://github.com/seatsurfing/seatsurfing/commit/ec005ad8ab6955fd7c45c33377ea68fdf8bf2023))

## [1.126.0](https://github.com/seatsurfing/seatsurfing/compare/v1.125.1...v1.126.0) (2026-08-31)


### ✨ Features

* **main:** new permission model ([#2549](https://github.com/seatsurfing/seatsurfing/issues/2549)) ([a756979](https://github.com/seatsurfing/seatsurfing/commit/a7569797ebd064d891bc2b5506de15ca1360a202))


### 🐛 Bug Fixes

* **deps:** bump distroless/base-debian13 from `20dc7ed` to `9ef50bc` ([#2558](https://github.com/seatsurfing/seatsurfing/issues/2558)) ([2fb4e38](https://github.com/seatsurfing/seatsurfing/commit/2fb4e38e85c93344a387ae12ec7c3c938b142549))
* **deps:** bump library/golang from 1.26-bookworm to 1.27-bookworm ([#2562](https://github.com/seatsurfing/seatsurfing/issues/2562)) ([17f05c9](https://github.com/seatsurfing/seatsurfing/commit/17f05c909a0afcc1cffee4c590b73984fbe4d1ec))
* **deps:** bump next from 16.3.1 to 16.3.2 in /ui in the production-dependencies group across 1 directory ([#2563](https://github.com/seatsurfing/seatsurfing/issues/2563)) ([fb88747](https://github.com/seatsurfing/seatsurfing/commit/fb88747e5a836ba30f2b659741a8c8040c6fd359))


### 🔧 Refactoring

* **booking-ui:** fix typo in filename ([#2569](https://github.com/seatsurfing/seatsurfing/issues/2569)) ([e954e22](https://github.com/seatsurfing/seatsurfing/commit/e954e2284e1fba8ae271413fea1eda6f20c3ab6e))

## [1.125.1](https://github.com/seatsurfing/seatsurfing/compare/v1.125.0...v1.125.1) (2026-08-27)


### 🐛 Bug Fixes

* **booking-ui:** allow todays booking with enter in past ([#2556](https://github.com/seatsurfing/seatsurfing/issues/2556)) ([7d90edf](https://github.com/seatsurfing/seatsurfing/commit/7d90edf0a88d03bffc841572c3094b43b8952c58))
* **deps:** bump distroless/base-debian13 from `f4a335c` to `20dc7ed` ([#2550](https://github.com/seatsurfing/seatsurfing/issues/2550)) ([79f1f75](https://github.com/seatsurfing/seatsurfing/commit/79f1f75df0e040efbe630499bf319a6144cab52e))
* **deps:** bump google.golang.org/grpc from 1.83.0 to 1.83.1 in /server in the minor-and-patch group ([#2555](https://github.com/seatsurfing/seatsurfing/issues/2555)) ([78c87c2](https://github.com/seatsurfing/seatsurfing/commit/78c87c2a9d2f098fe4ea4729efdd02c9006e9df9))

## [1.125.0](https://github.com/seatsurfing/seatsurfing/compare/v1.124.0...v1.125.0) (2026-08-22)


### ✨ Features

* **booking-ui:** use autocompleter when adding buddies ([#2543](https://github.com/seatsurfing/seatsurfing/issues/2543)) ([5e6add3](https://github.com/seatsurfing/seatsurfing/commit/5e6add3d0e90e2a7282c497b1a5475f1b8b86c80))


### 🐛 Bug Fixes

* **admin-ui:** order domains and auth providers ([#2542](https://github.com/seatsurfing/seatsurfing/issues/2542)) ([acbf68f](https://github.com/seatsurfing/seatsurfing/commit/acbf68ff9bf7475acc095f380fb7978d4a7119d4))
* **deps:** bump github.com/valkey-io/valkey-go from 1.0.76 to 1.0.77 in /server in the minor-and-patch group ([#2545](https://github.com/seatsurfing/seatsurfing/issues/2545)) ([0753467](https://github.com/seatsurfing/seatsurfing/commit/0753467120a4a37d20562e82bc2cb9d27c17c63c))
* **deps:** bump next from 16.3.0 to 16.3.1 in /ui in the production-dependencies group across 1 directory ([#2544](https://github.com/seatsurfing/seatsurfing/issues/2544)) ([6bda553](https://github.com/seatsurfing/seatsurfing/commit/6bda55346d0bd1a27271c10d0dd3d9003c7c4de5))
* **server:** add quotes when logging database name ([#2541](https://github.com/seatsurfing/seatsurfing/issues/2541)) ([36ec6be](https://github.com/seatsurfing/seatsurfing/commit/36ec6be2a041b46e64629bd34af6b281eef393ad))

## [1.124.0](https://github.com/seatsurfing/seatsurfing/compare/v1.123.0...v1.124.0) (2026-08-21)


### ✨ Features

* **admin-ui:** improve domain admin interface ([#2538](https://github.com/seatsurfing/seatsurfing/issues/2538)) ([f8948f1](https://github.com/seatsurfing/seatsurfing/commit/f8948f18aacb47e23fad548fba30c83fbe5e65f3))


### 🐛 Bug Fixes

* **deps:** bump brace-expansion in /ui ([#2540](https://github.com/seatsurfing/seatsurfing/issues/2540)) ([353c1b6](https://github.com/seatsurfing/seatsurfing/commit/353c1b67085b046b547d602a8703c1b5c0690a21))

## [1.123.0](https://github.com/seatsurfing/seatsurfing/compare/v1.122.2...v1.123.0) (2026-08-19)


### ✨ Features

* **booking-ui:** add theme support ([#2530](https://github.com/seatsurfing/seatsurfing/issues/2530)) ([56b64ee](https://github.com/seatsurfing/seatsurfing/commit/56b64ee14a424ca59fd2e576770ec892b15c4efa))


### 🐛 Bug Fixes

* **deps:** bump golang.org/x/crypto from 0.54.0 to 0.55.0 in /server in the minor-and-patch group ([#2536](https://github.com/seatsurfing/seatsurfing/issues/2536)) ([e652825](https://github.com/seatsurfing/seatsurfing/commit/e65282543d8becc7cbeae09374d520e053718070))
* **deps:** bump google.golang.org/protobuf from 1.36.11 to 1.36.12 in /server in the minor-and-patch group ([#2534](https://github.com/seatsurfing/seatsurfing/issues/2534)) ([d2dd004](https://github.com/seatsurfing/seatsurfing/commit/d2dd00498afdefb1876e8a5f9c1a721ea49d1ffe))
* **server:** remove IsPrimaryDomain property from generic user DTO ([#2532](https://github.com/seatsurfing/seatsurfing/issues/2532)) ([e392523](https://github.com/seatsurfing/seatsurfing/commit/e3925231760bc094174c6cefe738b4f04bbddc8c))

## [1.122.2](https://github.com/seatsurfing/seatsurfing/compare/v1.122.1...v1.122.2) (2026-08-16)


### 🐛 Bug Fixes

* **server:** rest api performance improvements ([#2526](https://github.com/seatsurfing/seatsurfing/issues/2526)) ([ec6b5bd](https://github.com/seatsurfing/seatsurfing/commit/ec6b5bd0853d27334884031e562d0fd8ad26c037))

## [1.122.1](https://github.com/seatsurfing/seatsurfing/compare/v1.122.0...v1.122.1) (2026-08-13)


### 🐛 Bug Fixes

* **server:** do not log login attempts if asking for 2nd factor ([#2521](https://github.com/seatsurfing/seatsurfing/issues/2521)) ([2b6a085](https://github.com/seatsurfing/seatsurfing/commit/2b6a08531b6ba8d9523a8076ca1b385fb750db57))

## [1.122.0](https://github.com/seatsurfing/seatsurfing/compare/v1.121.1...v1.122.0) (2026-08-12)


### ✨ Features

* **admin-ui:** audit log for authentication attempts ([#2511](https://github.com/seatsurfing/seatsurfing/issues/2511)) ([57dff18](https://github.com/seatsurfing/seatsurfing/commit/57dff187c06a5a934c192b4d5ccfe83748d056bb))


### 🐛 Bug Fixes

* **booking-ui:** fix email address overflow in buddy list ([#2516](https://github.com/seatsurfing/seatsurfing/issues/2516)) ([5cde9de](https://github.com/seatsurfing/seatsurfing/commit/5cde9de1f54a6c9cafd6a7ccf97927b97a223693))
* **main:** show error details on failed login page ([#2518](https://github.com/seatsurfing/seatsurfing/issues/2518)) ([e31dd28](https://github.com/seatsurfing/seatsurfing/commit/e31dd28744eff187ae4de06d7b92a5099bf8037b))
* **main:** update Estonian translations ([#2515](https://github.com/seatsurfing/seatsurfing/issues/2515)) ([1b02215](https://github.com/seatsurfing/seatsurfing/commit/1b022152122317bb50675493bc171e0e64af81c5))
* **server:** add warning if SMTP_INSECURE_SKIP_VERIFY is enabled ([#2519](https://github.com/seatsurfing/seatsurfing/issues/2519)) ([6c532da](https://github.com/seatsurfing/seatsurfing/commit/6c532da85895176730c3acc91484fce8f6c688e9))


### 🔧 Refactoring

* **server:** minor refactoring in auth router ([#2517](https://github.com/seatsurfing/seatsurfing/issues/2517)) ([a628545](https://github.com/seatsurfing/seatsurfing/commit/a62854578f6606e09a2a62f6674f322ef19501ea))

## [1.121.1](https://github.com/seatsurfing/seatsurfing/compare/v1.121.0...v1.121.1) (2026-08-12)


### 🐛 Bug Fixes

* **deps:** bump @types/react-dom from 19.2.3 to 19.2.4 in /ui in the production-dependencies group across 1 directory ([#2505](https://github.com/seatsurfing/seatsurfing/issues/2505)) ([ee57bd9](https://github.com/seatsurfing/seatsurfing/commit/ee57bd93e9ad9f6b8311b7cb8a5b42aff0e8beac))
* **deps:** bump google.golang.org/grpc from 1.82.1 to 1.83.0 in /server in the minor-and-patch group ([#2504](https://github.com/seatsurfing/seatsurfing/issues/2504)) ([f80c16d](https://github.com/seatsurfing/seatsurfing/commit/f80c16ddc370c83173e67c31cfa777deb16b32a5))
* **deps:** bump react-zoom-pan-pinch from 4.0.3 to 4.0.4 in /ui in the production-dependencies group across 1 directory ([#2512](https://github.com/seatsurfing/seatsurfing/issues/2512)) ([f45669c](https://github.com/seatsurfing/seatsurfing/commit/f45669ca0048ddd4d7e02db347d86d1c7040a2b8))
* **server:** race condition when logging in via OAuth ([#2514](https://github.com/seatsurfing/seatsurfing/issues/2514)) ([4bc4fb2](https://github.com/seatsurfing/seatsurfing/commit/4bc4fb20696fb49d310f68af5e51b3d540159d74))
* **server:** respect SMTP_START_TLS setting ([#2510](https://github.com/seatsurfing/seatsurfing/issues/2510)) ([686aabf](https://github.com/seatsurfing/seatsurfing/commit/686aabf2c48bf13c9f70f1f13e79183dbec40fff))

## [1.121.0](https://github.com/seatsurfing/seatsurfing/compare/v1.120.0...v1.121.0) (2026-08-07)


### ✨ Features

* **admin-ui:** show user role for group members ([dc45613](https://github.com/seatsurfing/seatsurfing/commit/dc45613ab3a20203744220b84e59a31e0c1a56fe))


### 🐛 Bug Fixes

* **server:** improve error logging ([#2501](https://github.com/seatsurfing/seatsurfing/issues/2501)) ([b028666](https://github.com/seatsurfing/seatsurfing/commit/b028666808101d135ffc02d7b91424ed9cbae3cb))
* **server:** improve performance of user router ([a469175](https://github.com/seatsurfing/seatsurfing/commit/a469175abca53d12c6373c4c1dfe7bc6dbf96979))

## [1.120.0](https://github.com/seatsurfing/seatsurfing/compare/v1.119.3...v1.120.0) (2026-08-05)


### ✨ Features

* **booking-ui:** use custom confirm dialogs ([#2496](https://github.com/seatsurfing/seatsurfing/issues/2496)) ([0562bcf](https://github.com/seatsurfing/seatsurfing/commit/0562bcfe64ec11be97c51876526469d84ae95b47))
* **main:** use custom alert dialogs ([#2495](https://github.com/seatsurfing/seatsurfing/issues/2495)) ([1b24980](https://github.com/seatsurfing/seatsurfing/commit/1b24980a0e36f7c4307fc2dc45277e9c9cceb28f))


### 📚 Documentation

* **main:** update integrations in README ([#2497](https://github.com/seatsurfing/seatsurfing/issues/2497)) ([c66cf7a](https://github.com/seatsurfing/seatsurfing/commit/c66cf7aa2089e9c70175b3520d89995dbb123a2c))

## [1.119.3](https://github.com/seatsurfing/seatsurfing/compare/v1.119.2...v1.119.3) (2026-08-04)


### 🐛 Bug Fixes

* **admin-ui:** wire welcome screen navigation ([#2487](https://github.com/seatsurfing/seatsurfing/issues/2487)) ([9dfed33](https://github.com/seatsurfing/seatsurfing/commit/9dfed3395e237e5bb50d19c7028e4a4070fe4178))
* **deps:** bump postcss and next in /ui ([#2493](https://github.com/seatsurfing/seatsurfing/issues/2493)) ([0845b5a](https://github.com/seatsurfing/seatsurfing/commit/0845b5aa64bb4b51816deffd93841b77df1366a4))

## [1.119.2](https://github.com/seatsurfing/seatsurfing/compare/v1.119.1...v1.119.2) (2026-08-04)


### 🐛 Bug Fixes

* **admin-ui:** use custom confirm dialogs in admin interface ([#2481](https://github.com/seatsurfing/seatsurfing/issues/2481)) ([152ad70](https://github.com/seatsurfing/seatsurfing/commit/152ad708b7985833175b9397b4f831f3c2f7bc07))
* **deps:** bump next from 16.2.11 to 16.2.12 in /ui in the production-dependencies group across 1 directory ([#2489](https://github.com/seatsurfing/seatsurfing/issues/2489)) ([d40f157](https://github.com/seatsurfing/seatsurfing/commit/d40f157924360b31bddae7b5243ded02e9eecab2))
* **deps:** bump undici from 7.28.0 to 7.29.0 in /ui ([#2492](https://github.com/seatsurfing/seatsurfing/issues/2492)) ([70ad84b](https://github.com/seatsurfing/seatsurfing/commit/70ad84be7188b5802fbee75a1fd88c0b4b3074e4))


### 📚 Documentation

* **main:** add plus plugin hint to readme ([#2475](https://github.com/seatsurfing/seatsurfing/issues/2475)) ([3016bb1](https://github.com/seatsurfing/seatsurfing/commit/3016bb1496d2aa8eec606de312efa36377183e7f))

## [1.119.1](https://github.com/seatsurfing/seatsurfing/compare/v1.119.0...v1.119.1) (2026-07-31)


### 🐛 Bug Fixes

* **booking-ui:** hide unused calendar all day row ([#2479](https://github.com/seatsurfing/seatsurfing/issues/2479)) ([f366566](https://github.com/seatsurfing/seatsurfing/commit/f366566e061f4971cd741a4b083bf25cef00e552))
* **booking-ui:** improve marking today in calendar ([#2476](https://github.com/seatsurfing/seatsurfing/issues/2476)) ([dfe18f1](https://github.com/seatsurfing/seatsurfing/commit/dfe18f1242ddb79236b718b137234cdf31d086e4))
* **booking-ui:** mark disabled days in room calendar ([#2480](https://github.com/seatsurfing/seatsurfing/issues/2480)) ([e49d0c8](https://github.com/seatsurfing/seatsurfing/commit/e49d0c8995d43173cab23b12e329426427421986))
* **booking-ui:** use custom confirm modal when canceling booking ([#2478](https://github.com/seatsurfing/seatsurfing/issues/2478)) ([8d9f89a](https://github.com/seatsurfing/seatsurfing/commit/8d9f89a7e1ae03911b1c23d86414030b4998b845))

## [1.119.0](https://github.com/seatsurfing/seatsurfing/compare/v1.118.2...v1.119.0) (2026-07-29)


### ✨ Features

* **booking-ui:** add previous and next booking buttons to booking calendar ([#2466](https://github.com/seatsurfing/seatsurfing/issues/2466)) ([69f1c4d](https://github.com/seatsurfing/seatsurfing/commit/69f1c4d9ef95b38773569c7da464a5d2412cf50a))


### 🐛 Bug Fixes

* **admin-ui:** incorrect menu item highlighting ([#2464](https://github.com/seatsurfing/seatsurfing/issues/2464)) ([9f48979](https://github.com/seatsurfing/seatsurfing/commit/9f48979f2080ff95d6a6a7e7948256b831757b53))
* **admin-ui:** show and allow copying of install id instead of org id in self-hosted instances ([#2468](https://github.com/seatsurfing/seatsurfing/issues/2468)) ([68efc33](https://github.com/seatsurfing/seatsurfing/commit/68efc339456695ad85efb7bd229b564e6565a1d6))
* **deps:** bump moment-timezone from 0.6.2 to 0.6.3 in /ui in the production-dependencies group across 1 directory ([#2467](https://github.com/seatsurfing/seatsurfing/issues/2467)) ([e862169](https://github.com/seatsurfing/seatsurfing/commit/e862169114cfcbd0cd885ec6018294e5826063f0))
* **deps:** bump the production-dependencies group across 1 directory with 2 updates ([#2472](https://github.com/seatsurfing/seatsurfing/issues/2472)) ([22e6f35](https://github.com/seatsurfing/seatsurfing/commit/22e6f356519e5e979a80d76c58951e255384bed4))
* **server:** add env to disable install id exposure ([#2474](https://github.com/seatsurfing/seatsurfing/issues/2474)) ([e1d74be](https://github.com/seatsurfing/seatsurfing/commit/e1d74be0ba5b70271a06512e4054793dc37299ec))
* **server:** add gRPC keepalive enforcement policy ([#2463](https://github.com/seatsurfing/seatsurfing/issues/2463)) ([b55c105](https://github.com/seatsurfing/seatsurfing/commit/b55c1059213d1d3f7764e4703c6f70814bb2333e))
* **server:** improve gRPC startup resilience ([#2469](https://github.com/seatsurfing/seatsurfing/issues/2469)) ([bff3603](https://github.com/seatsurfing/seatsurfing/commit/bff3603ce6bf499624baba36e78d4b216211a075))

## [1.118.2](https://github.com/seatsurfing/seatsurfing/compare/v1.118.1...v1.118.2) (2026-07-26)


### 🐛 Bug Fixes

* **main:** make update from 1.113.3 more robust ([#2461](https://github.com/seatsurfing/seatsurfing/issues/2461)) ([5ccc762](https://github.com/seatsurfing/seatsurfing/commit/5ccc762c3b15d3810f7f7dbec5854022b3505516))

## [1.118.1](https://github.com/seatsurfing/seatsurfing/compare/v1.118.0...v1.118.1) (2026-07-24)


### 🐛 Bug Fixes

* **admin-ui:** fix language selector dropup position ([#2451](https://github.com/seatsurfing/seatsurfing/issues/2451)) ([0036e7d](https://github.com/seatsurfing/seatsurfing/commit/0036e7d767047fafe0c3b45cfa5e4848f8461450))
* **booking-ui:** respect location's bookable days when calculation next bookable date ([#2457](https://github.com/seatsurfing/seatsurfing/issues/2457)) ([04c368d](https://github.com/seatsurfing/seatsurfing/commit/04c368d2751f91a240df97e4013846023d3b7431))
* **booking-ui:** show disallowed tooltip if space is not allowed ([#2452](https://github.com/seatsurfing/seatsurfing/issues/2452)) ([9cff1d7](https://github.com/seatsurfing/seatsurfing/commit/9cff1d7de626b920712d25a59c195416ae0f3c71))
* **deps:** bump google.golang.org/grpc from 1.82.0 to 1.82.1 in /server in the minor-and-patch group ([#2454](https://github.com/seatsurfing/seatsurfing/issues/2454)) ([8cd70cc](https://github.com/seatsurfing/seatsurfing/commit/8cd70cc60ed1772b9b3980aa3a5435f05baa445c))
* **deps:** bump next from 16.2.10 to 16.2.11 in /ui ([#2456](https://github.com/seatsurfing/seatsurfing/issues/2456)) ([199f851](https://github.com/seatsurfing/seatsurfing/commit/199f851bceafa952470ff48dfc99274980165f0c))
* **main:** show languages names instead of codes ([#2450](https://github.com/seatsurfing/seatsurfing/issues/2450)) ([dd00e66](https://github.com/seatsurfing/seatsurfing/commit/dd00e66fca8b929a981ccf59b545a5fc8ff97e5d))

## [1.118.0](https://github.com/seatsurfing/seatsurfing/compare/v1.117.0...v1.118.0) (2026-07-23)


### ✨ Features

* **admin-ui:** add language selector in admin UI ([#2447](https://github.com/seatsurfing/seatsurfing/issues/2447)) ([a423871](https://github.com/seatsurfing/seatsurfing/commit/a4238713774df30e24420773e3a594fe96626694))
* **booking-ui:** deeplinking for date state ([#2444](https://github.com/seatsurfing/seatsurfing/issues/2444)) ([9be6855](https://github.com/seatsurfing/seatsurfing/commit/9be68559f6d8819302c19456ee19d75739b55feb))


### 🐛 Bug Fixes

* **booking-ui:** disable buttons if no location is selected ([#2443](https://github.com/seatsurfing/seatsurfing/issues/2443)) ([d5b1ffe](https://github.com/seatsurfing/seatsurfing/commit/d5b1ffeea3762f1976825f8a0174130235cf9ca2))
* **booking-ui:** improve  language selector dropdown position in navbar ([#2448](https://github.com/seatsurfing/seatsurfing/issues/2448)) ([b363856](https://github.com/seatsurfing/seatsurfing/commit/b3638566ea2c05b29bbb1b810f32bb7f110833a7))
* **booking-ui:** unify button styles in search config container ([#2446](https://github.com/seatsurfing/seatsurfing/issues/2446)) ([f9b08f6](https://github.com/seatsurfing/seatsurfing/commit/f9b08f6295202fafde60f0ff0c87899b40c787bf))

## [1.117.0](https://github.com/seatsurfing/seatsurfing/compare/v1.116.2...v1.117.0) (2026-07-20)


### ✨ Features

* **admin-ui:** add option to enforce MFA for admins ([#2437](https://github.com/seatsurfing/seatsurfing/issues/2437)) ([1ff3b4e](https://github.com/seatsurfing/seatsurfing/commit/1ff3b4e14f9b20016f209e533e46d3fe79ed56e0))


### 🐛 Bug Fixes

* **admin-ui:** add missing required flags on settings page ([#2434](https://github.com/seatsurfing/seatsurfing/issues/2434)) ([751cdd9](https://github.com/seatsurfing/seatsurfing/commit/751cdd9dd3f3cf6857e0e878d381bac38c003665))
* **admin-ui:** add validation for org name and improve headline style ([#2436](https://github.com/seatsurfing/seatsurfing/issues/2436)) ([16481a1](https://github.com/seatsurfing/seatsurfing/commit/16481a1c5a6df3c7b1a9842749409e7c0c7e70eb))
* **booking-ui:** fix flickering of search hint ([#2435](https://github.com/seatsurfing/seatsurfing/issues/2435)) ([888475e](https://github.com/seatsurfing/seatsurfing/commit/888475efdef5e06f3abf812e2e38d53185d26812))
* **booking-ui:** fix searching by num spaces, free seats and buddy on site ([#2441](https://github.com/seatsurfing/seatsurfing/issues/2441)) ([e5560ec](https://github.com/seatsurfing/seatsurfing/commit/e5560ec80499272e9681142fb8074459ae4d2a07))
* **booking-ui:** optimize minimized config container on search page ([#2433](https://github.com/seatsurfing/seatsurfing/issues/2433)) ([532ed9b](https://github.com/seatsurfing/seatsurfing/commit/532ed9b3f254a30b4adf30cc3193492217743ab2))
* **booking-ui:** show multiple search hints ([#2439](https://github.com/seatsurfing/seatsurfing/issues/2439)) ([35d4828](https://github.com/seatsurfing/seatsurfing/commit/35d4828cef2c565969fd7dc9118c14bf12a4764d))

## [1.116.2](https://github.com/seatsurfing/seatsurfing/compare/v1.116.1...v1.116.2) (2026-07-20)


### 🐛 Bug Fixes

* **booking-ui:** fix config container layout on bookings page ([#2431](https://github.com/seatsurfing/seatsurfing/issues/2431)) ([08ade90](https://github.com/seatsurfing/seatsurfing/commit/08ade90a93cba34090c94a96e8a0441b9aa2cd1c))

## [1.116.1](https://github.com/seatsurfing/seatsurfing/compare/v1.116.0...v1.116.1) (2026-07-19)


### 🐛 Bug Fixes

* **booking-ui:** improve search hint and fix "is admin" check ([#2429](https://github.com/seatsurfing/seatsurfing/issues/2429)) ([ba071ae](https://github.com/seatsurfing/seatsurfing/commit/ba071ae52461ecb01b30ff7103aaf3b9226c3d96))

## [1.116.0](https://github.com/seatsurfing/seatsurfing/compare/v1.115.0...v1.116.0) (2026-07-18)


### ✨ Features

* **admin-ui:** add user count column in group table ([#2408](https://github.com/seatsurfing/seatsurfing/issues/2408)) ([f4bf3c3](https://github.com/seatsurfing/seatsurfing/commit/f4bf3c3ac70ffc2b151662f1b8496eb6c3ffebde))
* **admin-ui:** show user's last activity timestamp ([#2425](https://github.com/seatsurfing/seatsurfing/issues/2425)) ([f5b109b](https://github.com/seatsurfing/seatsurfing/commit/f5b109b6b5a3f3a1fe94d3c505d0e65b078e449f))


### 🐛 Bug Fixes

* **admin-ui:** consider user's week start day in weekday chart ([#2411](https://github.com/seatsurfing/seatsurfing/issues/2411)) ([67594b0](https://github.com/seatsurfing/seatsurfing/commit/67594b0192e8db1ef322e2ef95911c73e0c405af))
* **admin-ui:** fix error handling when domain verification failed ([#2418](https://github.com/seatsurfing/seatsurfing/issues/2418)) ([70a2aad](https://github.com/seatsurfing/seatsurfing/commit/70a2aad6f1060a500bf9c40ea80b5a74542fd085))
* **admin-ui:** improve date format on analysis page ([#2409](https://github.com/seatsurfing/seatsurfing/issues/2409)) ([33417e4](https://github.com/seatsurfing/seatsurfing/commit/33417e4235c9d3179d0d57cbb28831007639bfdf))
* **admin-ui:** prevent removing last domain ([#2419](https://github.com/seatsurfing/seatsurfing/issues/2419)) ([a2b1410](https://github.com/seatsurfing/seatsurfing/commit/a2b1410ee28efb22811d684af4815222976b6d8d))
* **admin-ui:** show inactive spaces transparent ([#2405](https://github.com/seatsurfing/seatsurfing/issues/2405)) ([17e3254](https://github.com/seatsurfing/seatsurfing/commit/17e3254f79740348f60c3b9cec60f75279a9ecb2))
* **admin-ui:** show num records for attributes table ([#2427](https://github.com/seatsurfing/seatsurfing/issues/2427)) ([afa0c45](https://github.com/seatsurfing/seatsurfing/commit/afa0c456cdf4d5e77fd4caa20da8bb11a1152781))
* **admin-ui:** show num records for group table ([#2407](https://github.com/seatsurfing/seatsurfing/issues/2407)) ([31359aa](https://github.com/seatsurfing/seatsurfing/commit/31359aab6c3c7b1694d147f3b838143c2d39ac33))
* **admin-ui:** show num records for location table ([#2410](https://github.com/seatsurfing/seatsurfing/issues/2410)) ([f1fd2e1](https://github.com/seatsurfing/seatsurfing/commit/f1fd2e18a1824b831f13c19b061434a6a15e9269))
* **admin-ui:** show unlimited checkbox for "Max. concurrent bookings per user" ([#2420](https://github.com/seatsurfing/seatsurfing/issues/2420)) ([7d4505a](https://github.com/seatsurfing/seatsurfing/commit/7d4505a4b86cf8485cb3307c61608e946e319831))
* **booking-ui:** fix auto date calculation ([#2424](https://github.com/seatsurfing/seatsurfing/issues/2424)) ([9720586](https://github.com/seatsurfing/seatsurfing/commit/9720586b65a2e3e99111d987f62854214e69ba0a))
* **booking-ui:** race condition in search dialog ([#2422](https://github.com/seatsurfing/seatsurfing/issues/2422)) ([ba70903](https://github.com/seatsurfing/seatsurfing/commit/ba709033cc2d956b0cf0394faa148e4a7eb51f49))
* **booking-ui:** show disallowed information in tooltip ([#2421](https://github.com/seatsurfing/seatsurfing/issues/2421)) ([5593bf9](https://github.com/seatsurfing/seatsurfing/commit/5593bf90e77c6d679ca42df314da59313640a962))
* **booking-ui:** use switch style for email and time format preference ([#2412](https://github.com/seatsurfing/seatsurfing/issues/2412)) ([84fde58](https://github.com/seatsurfing/seatsurfing/commit/84fde5815a5d2a0e178a2456f7fa537fec3897cc))
* **deps:** bump golang.org/x/crypto from 0.53.0 to 0.54.0 in /server in the minor-and-patch group ([#2413](https://github.com/seatsurfing/seatsurfing/issues/2413)) ([eca8042](https://github.com/seatsurfing/seatsurfing/commit/eca8042de9a1d3fc477000b89f53895df7630688))
* **deps:** use go 1.26 instead of 1.27-rc in dockerfile ([#2423](https://github.com/seatsurfing/seatsurfing/issues/2423)) ([e16b5e6](https://github.com/seatsurfing/seatsurfing/commit/e16b5e6fce7070a98a658f19c018075a041b71f3))


### 🔧 Refactoring

* **main:** do not change passed date in setTimeFromMinutes() and setTimeFromTimeString() ([#2415](https://github.com/seatsurfing/seatsurfing/issues/2415)) ([e7c72d5](https://github.com/seatsurfing/seatsurfing/commit/e7c72d525279f6e79d5818b57be5850259f6b73e))
* **main:** extract isValidDomain() ([#2417](https://github.com/seatsurfing/seatsurfing/issues/2417)) ([9bc0c6e](https://github.com/seatsurfing/seatsurfing/commit/9bc0c6eb83af8d4843ffb67702495600e679d0cf))

## [1.115.0](https://github.com/seatsurfing/seatsurfing/compare/v1.114.1...v1.115.0) (2026-07-15)


### ✨ Features

* **main:** render plugins as web components ([#2400](https://github.com/seatsurfing/seatsurfing/issues/2400)) ([1e82e3f](https://github.com/seatsurfing/seatsurfing/commit/1e82e3fbed6e0a9d6486f2c32ba789ae33ffcb45))


### 🐛 Bug Fixes

* **deps:** bump distroless/base-debian13 from `7c4468d` to `f4a335c` ([#2401](https://github.com/seatsurfing/seatsurfing/issues/2401)) ([93c8571](https://github.com/seatsurfing/seatsurfing/commit/93c8571bac099a1a29a03030afec02a50c1ac7aa))

## [1.114.1](https://github.com/seatsurfing/seatsurfing/compare/v1.114.0...v1.114.1) (2026-07-11)


### 🐛 Bug Fixes

* **deps:** bump google.golang.org/grpc from 1.81.1 to 1.82.0 in /server in the minor-and-patch group ([#2390](https://github.com/seatsurfing/seatsurfing/issues/2390)) ([b31b669](https://github.com/seatsurfing/seatsurfing/commit/b31b669a4f6c8b11b929ccedad29f6ad26489815))
* **server:** add env var DEV_UI_PROXY_TARGET ([#2392](https://github.com/seatsurfing/seatsurfing/issues/2392)) ([88850a9](https://github.com/seatsurfing/seatsurfing/commit/88850a99ab0ade65148142c8a0fcefb371d24a70))
* **server:** add plugin base path ([#2394](https://github.com/seatsurfing/seatsurfing/issues/2394)) ([f8f86aa](https://github.com/seatsurfing/seatsurfing/commit/f8f86aa1b6d00357c3e5e84ebcfcf025e4d8dcb4))


### 🔧 Refactoring

* **main:** refactor org settings ([#2391](https://github.com/seatsurfing/seatsurfing/issues/2391)) ([3884f87](https://github.com/seatsurfing/seatsurfing/commit/3884f87856d6faff1ef1c8a887bd90a09d57cc23))

## [1.114.0](https://github.com/seatsurfing/seatsurfing/compare/v1.113.5...v1.114.0) (2026-07-10)


### ✨ Features

* **admin-ui:** define bookable weekdays per location ([#2354](https://github.com/seatsurfing/seatsurfing/issues/2354)) ([9ae8a7e](https://github.com/seatsurfing/seatsurfing/commit/9ae8a7e89df7e754d9c95ee8a16c46d727020bfa))
* **server:** use gRPC for plugin communication ([#2388](https://github.com/seatsurfing/seatsurfing/issues/2388)) ([5689414](https://github.com/seatsurfing/seatsurfing/commit/5689414747f7e37d59bdf957b3720f6881676805))


### 🐛 Bug Fixes

* **deps:** bump distroless/base-debian13 from `57c1e4c` to `7c4468d` ([#2384](https://github.com/seatsurfing/seatsurfing/issues/2384)) ([0111a5d](https://github.com/seatsurfing/seatsurfing/commit/0111a5d960b63254d1ffacba03daaaca5a2fd939))
* **deps:** bump next from 16.2.9 to 16.2.10 in /ui in the production-dependencies group across 1 directory ([#2386](https://github.com/seatsurfing/seatsurfing/issues/2386)) ([a8181ce](https://github.com/seatsurfing/seatsurfing/commit/a8181ce48d86bf9ab8adcd1372168bded5dca540))

## [1.113.5](https://github.com/seatsurfing/seatsurfing/compare/v1.113.4...v1.113.5) (2026-07-09)


### 🐛 Bug Fixes

* **deps:** bump library/golang from 1.26.4-bookworm to 1.27rc2-bookworm ([#2382](https://github.com/seatsurfing/seatsurfing/issues/2382)) ([12b1861](https://github.com/seatsurfing/seatsurfing/commit/12b186166e4b16e6f7752b80212ff955b6cb180e))
* **deps:** bump react-icons from 5.6.0 to 5.7.0 in /ui in the production-dependencies group across 1 directory ([#2377](https://github.com/seatsurfing/seatsurfing/issues/2377)) ([d3fb6be](https://github.com/seatsurfing/seatsurfing/commit/d3fb6bef7a08b48761b384d1788576a688b0f92e))


### 🔧 Refactoring

* **admin-ui:** some minor refactoring for user management ([#2380](https://github.com/seatsurfing/seatsurfing/issues/2380)) ([b2489c5](https://github.com/seatsurfing/seatsurfing/commit/b2489c56a3e1c35fa9144165eb585b6a533c1cf5))

## [1.113.4](https://github.com/seatsurfing/seatsurfing/compare/v1.113.3...v1.113.4) (2026-07-06)


### 🐛 Bug Fixes

* **booking-ui:** support minutes for preferred working hours ([#2364](https://github.com/seatsurfing/seatsurfing/issues/2364)) ([144970c](https://github.com/seatsurfing/seatsurfing/commit/144970cc8718cdbb0d688f18237d426fd736d96a))
* **server:** test weekdays list does not contain duplicates ([#2374](https://github.com/seatsurfing/seatsurfing/issues/2374)) ([597d164](https://github.com/seatsurfing/seatsurfing/commit/597d16499bf96ab7e3407629e3a7e755f2db0c03))

## [1.113.3](https://github.com/seatsurfing/seatsurfing/compare/v1.113.2...v1.113.3) (2026-07-05)


### 🐛 Bug Fixes

* **admin-ui:** add booking section on org settings page and bind buddies checkbox to show booker names ([#2362](https://github.com/seatsurfing/seatsurfing/issues/2362)) ([892d7ad](https://github.com/seatsurfing/seatsurfing/commit/892d7ad1dd865d22658894da4ab74b2a5d8783ef))
* **booking-ui:** format dates with user's preferred date format ([#2366](https://github.com/seatsurfing/seatsurfing/issues/2366)) ([346da1a](https://github.com/seatsurfing/seatsurfing/commit/346da1abed52b20397565b2fe026b3c7c6c19c83))
* **booking-ui:** make sure at least one workday is selected ([#2363](https://github.com/seatsurfing/seatsurfing/issues/2363)) ([dc4debd](https://github.com/seatsurfing/seatsurfing/commit/dc4debdcca8ae9a3f1bc7428d137118a1f11b9b2))
* **booking-ui:** show reload modal after saving user preferences ([#2367](https://github.com/seatsurfing/seatsurfing/issues/2367)) ([3cb3f3a](https://github.com/seatsurfing/seatsurfing/commit/3cb3f3a9f66872b6de5e10cb65d328e3dbaafb02))
* **booking-ui:** show user's firstname and lastname in navbar ([#2368](https://github.com/seatsurfing/seatsurfing/issues/2368)) ([bfc5ff1](https://github.com/seatsurfing/seatsurfing/commit/bfc5ff119d98d9469efdf646291ff47d4878d531))

## [1.113.2](https://github.com/seatsurfing/seatsurfing/compare/v1.113.1...v1.113.2) (2026-07-03)


### 🐛 Bug Fixes

* **booking-ui:** fix error if buddies are disabled ([#2359](https://github.com/seatsurfing/seatsurfing/issues/2359)) ([fe35aa6](https://github.com/seatsurfing/seatsurfing/commit/fe35aa6660ee731ce013d189a48c45439460c3ce))

## [1.113.1](https://github.com/seatsurfing/seatsurfing/compare/v1.113.0...v1.113.1) (2026-07-03)


### 🐛 Bug Fixes

* **server:** test feature flags in buddy router ([#2357](https://github.com/seatsurfing/seatsurfing/issues/2357)) ([925da88](https://github.com/seatsurfing/seatsurfing/commit/925da884b759385f31a1bd9db86a63a98914b1a4))

## [1.113.0](https://github.com/seatsurfing/seatsurfing/compare/v1.112.0...v1.113.0) (2026-07-02)


### ✨ Features

* **booking-ui:** improve workday selection ([#2352](https://github.com/seatsurfing/seatsurfing/issues/2352)) ([7543593](https://github.com/seatsurfing/seatsurfing/commit/7543593fb859fe420734fe0a5c468bc249a38b7f))
* **booking-ui:** show weekday in enter time picker ([18eff93](https://github.com/seatsurfing/seatsurfing/commit/18eff93df7a35a4b6926384eb293d1c8eb359f34))


### 🐛 Bug Fixes

* **admin-ui:** add Markdown syntax hint ([#2351](https://github.com/seatsurfing/seatsurfing/issues/2351)) ([b49800a](https://github.com/seatsurfing/seatsurfing/commit/b49800a21478447b6e3512499df0c3af394bbeb9))
* **server:** require font-size and shape in space API ([#2350](https://github.com/seatsurfing/seatsurfing/issues/2350)) ([d5fae4f](https://github.com/seatsurfing/seatsurfing/commit/d5fae4f0018219771295722e7cc5318893e1689b))

## [1.112.0](https://github.com/seatsurfing/seatsurfing/compare/v1.111.1...v1.112.0) (2026-07-01)


### ✨ Features

* **booking-ui:** add font sizes for spaces ([#2346](https://github.com/seatsurfing/seatsurfing/issues/2346)) ([935718e](https://github.com/seatsurfing/seatsurfing/commit/935718e024188465ee1f7cd0fd25df5af642ca2c))
* **booking-ui:** add shortcuts for arrow keys ([#2347](https://github.com/seatsurfing/seatsurfing/issues/2347)) ([ff9571b](https://github.com/seatsurfing/seatsurfing/commit/ff9571b46bfcf4759b052b6f688dce3594fcb8f6))

## [1.111.1](https://github.com/seatsurfing/seatsurfing/compare/v1.111.0...v1.111.1) (2026-06-30)


### 🐛 Bug Fixes

* **main:** show organization name in title ([#2342](https://github.com/seatsurfing/seatsurfing/issues/2342)) ([2f3068c](https://github.com/seatsurfing/seatsurfing/commit/2f3068c2ad779514e3f28a86d041299d3470876b))
* **server:** performance improvement for API settings ([#2343](https://github.com/seatsurfing/seatsurfing/issues/2343)) ([197007e](https://github.com/seatsurfing/seatsurfing/commit/197007e997e7a034cb01c0dac2cdb8441b10acc1))

## [1.111.0](https://github.com/seatsurfing/seatsurfing/compare/v1.110.1...v1.111.0) (2026-06-29)


### ✨ Features

* **booking-ui:** mark workdays in booking calendar ([#2336](https://github.com/seatsurfing/seatsurfing/issues/2336)) ([7a39708](https://github.com/seatsurfing/seatsurfing/commit/7a39708e60d6e05447f62257fc52593dd652c18b))


### 🐛 Bug Fixes

* **deps:** bump github.com/valkey-io/valkey-go from 1.0.75 to 1.0.76 in /server in the minor-and-patch group ([#2338](https://github.com/seatsurfing/seatsurfing/issues/2338)) ([ecfccff](https://github.com/seatsurfing/seatsurfing/commit/ecfccfff70d6af98051e3873cf20b973cb47e057))

## [1.110.1](https://github.com/seatsurfing/seatsurfing/compare/v1.110.0...v1.110.1) (2026-06-29)


### 🐛 Bug Fixes

* **admin-ui:** improve user's name in table ([#2328](https://github.com/seatsurfing/seatsurfing/issues/2328)) ([318fa2a](https://github.com/seatsurfing/seatsurfing/commit/318fa2a50b34a987da345f083207cd347fad438f))
* **admin-ui:** show user names in booking overview ([#2329](https://github.com/seatsurfing/seatsurfing/issues/2329)) ([40a9e9b](https://github.com/seatsurfing/seatsurfing/commit/40a9e9b7364fe7abf091ba67b1a20b3e2bdde536))
* **admin-ui:** show user names on analysis page ([#2331](https://github.com/seatsurfing/seatsurfing/issues/2331)) ([3d201d7](https://github.com/seatsurfing/seatsurfing/commit/3d201d76283097ecca247561d5ec325dac842983))
* **booking-ui:** add icons to navbar ([#2332](https://github.com/seatsurfing/seatsurfing/issues/2332)) ([3b05f34](https://github.com/seatsurfing/seatsurfing/commit/3b05f34f615750f72966baba698a39cbea8a8ae5))
* **booking-ui:** align navbar height to admin UI ([#2330](https://github.com/seatsurfing/seatsurfing/issues/2330)) ([b9c30da](https://github.com/seatsurfing/seatsurfing/commit/b9c30daffbf877ade44c1881e253fd42f6637c3f))

## [1.110.0](https://github.com/seatsurfing/seatsurfing/compare/v1.109.1...v1.110.0) (2026-06-27)


### ✨ Features

* **admin-ui:** add period filter to weekday stats ([#2322](https://github.com/seatsurfing/seatsurfing/issues/2322)) ([a9dda0b](https://github.com/seatsurfing/seatsurfing/commit/a9dda0b0fd7c4e28f722d968461908e9527806ae))
* **server:** add DISABLE_VERSION_CHECK option ([#2320](https://github.com/seatsurfing/seatsurfing/issues/2320)) ([d09b5ca](https://github.com/seatsurfing/seatsurfing/commit/d09b5caf0589d90c4533197125e20dfb31a4ce29))

## [1.109.1](https://github.com/seatsurfing/seatsurfing/compare/v1.109.0...v1.109.1) (2026-06-26)


### 🐛 Bug Fixes

* **main:** add regex to test language parameter ([#2323](https://github.com/seatsurfing/seatsurfing/issues/2323)) ([64f55f5](https://github.com/seatsurfing/seatsurfing/commit/64f55f58fe2cd1eb4579f130697d123a610fd99b))
* **main:** fix open redirect after verifying access token ([#2324](https://github.com/seatsurfing/seatsurfing/issues/2324)) ([db078c7](https://github.com/seatsurfing/seatsurfing/commit/db078c7293e945451253ccf87b8d4dcea98e6f12))

## [1.109.0](https://github.com/seatsurfing/seatsurfing/compare/v1.108.0...v1.109.0) (2026-06-25)


### ✨ Features

* **admin-ui:** add area dropdown to weekday stats ([#2319](https://github.com/seatsurfing/seatsurfing/issues/2319)) ([f834994](https://github.com/seatsurfing/seatsurfing/commit/f834994a31b607cb770669f18ab229f21ca6faea))
* **main:** add home button to "server error" and "not found" modal ([#2318](https://github.com/seatsurfing/seatsurfing/issues/2318)) ([e288f25](https://github.com/seatsurfing/seatsurfing/commit/e288f25828bee5479e8dd76ec778baf948274950))

## [1.108.0](https://github.com/seatsurfing/seatsurfing/compare/v1.107.4...v1.108.0) (2026-06-23)


### ✨ Features

* **booking-ui:** add reminder emails ([#2294](https://github.com/seatsurfing/seatsurfing/issues/2294)) ([230264e](https://github.com/seatsurfing/seatsurfing/commit/230264ebfa2c0838c3660003e83b7317db570d1b))


### 🐛 Bug Fixes

* **main:** support timestamps with milliseconds in stripTimezoneDetails() ([#2292](https://github.com/seatsurfing/seatsurfing/issues/2292)) ([aa95ac0](https://github.com/seatsurfing/seatsurfing/commit/aa95ac0b71eba6505b0595ed4fcfd5a09687c84b))

## [1.107.4](https://github.com/seatsurfing/seatsurfing/compare/v1.107.3...v1.107.4) (2026-06-23)


### 🐛 Bug Fixes

* **server:** fix creating AuthState via plugin API ([#2315](https://github.com/seatsurfing/seatsurfing/issues/2315)) ([1758f9f](https://github.com/seatsurfing/seatsurfing/commit/1758f9f5f56334fd2d413ee4b08d6b8f89461bd0))

## [1.107.3](https://github.com/seatsurfing/seatsurfing/compare/v1.107.2...v1.107.3) (2026-06-23)


### 🐛 Bug Fixes

* **deps:** bump react-tooltip from 6.0.7 to 6.0.8 in /ui in the production-dependencies group across 1 directory ([#2306](https://github.com/seatsurfing/seatsurfing/issues/2306)) ([e993296](https://github.com/seatsurfing/seatsurfing/commit/e993296f1c63f49251dcc12da53f1c9fdf79652c))
* **server:** fix potential bugs when communicating with the plugin ([#2313](https://github.com/seatsurfing/seatsurfing/issues/2313)) ([e06feff](https://github.com/seatsurfing/seatsurfing/commit/e06feffbdb246ec1deebb99a2b77fcd42e05a855))

## [1.107.2](https://github.com/seatsurfing/seatsurfing/compare/v1.107.1...v1.107.2) (2026-06-22)


### 🐛 Bug Fixes

* **server:** fix faulty plugin callbacks ([#2311](https://github.com/seatsurfing/seatsurfing/issues/2311)) ([4f9598b](https://github.com/seatsurfing/seatsurfing/commit/4f9598b5fd97b702f9d4b0407cd4470520a6981b))

## [1.107.1](https://github.com/seatsurfing/seatsurfing/compare/v1.107.0...v1.107.1) (2026-06-22)


### 🐛 Bug Fixes

* **server:** fix plugin route handling ([#2308](https://github.com/seatsurfing/seatsurfing/issues/2308)) ([d549fdc](https://github.com/seatsurfing/seatsurfing/commit/d549fdc403eef05879f4591bf325d21c2a3eff7e))

## [1.107.0](https://github.com/seatsurfing/seatsurfing/compare/v1.106.1...v1.107.0) (2026-06-21)


### ✨ Features

* **server:** new plugin api ([#2298](https://github.com/seatsurfing/seatsurfing/issues/2298)) ([952d556](https://github.com/seatsurfing/seatsurfing/commit/952d556867a424bd88a8c2a6ca3b124d3951e3e4))

## [1.106.1](https://github.com/seatsurfing/seatsurfing/compare/v1.106.0...v1.106.1) (2026-06-21)


### 🐛 Bug Fixes

* **admin-ui:** fix button CSS definitions ([#2293](https://github.com/seatsurfing/seatsurfing/issues/2293)) ([f8006d5](https://github.com/seatsurfing/seatsurfing/commit/f8006d596b5c1e24bc679ac5836974233deeb16c))
* **deps:** bump undici from 7.25.0 to 7.28.0 in /ui ([#2300](https://github.com/seatsurfing/seatsurfing/issues/2300)) ([7b3b154](https://github.com/seatsurfing/seatsurfing/commit/7b3b15460359ae78d1dd75161068bb8b0605ad40))
* **main:** updated Finnish localization ([#2295](https://github.com/seatsurfing/seatsurfing/issues/2295)) ([1f348d9](https://github.com/seatsurfing/seatsurfing/commit/1f348d937ea7c2140eecd7d97407bd1655ad698a))
* **server:** improve dev run script compatibility with macos container ([#2303](https://github.com/seatsurfing/seatsurfing/issues/2303)) ([268e861](https://github.com/seatsurfing/seatsurfing/commit/268e861deed11b88ec52744758b771573bdc4b93))


### 📚 Documentation

* **main:** add hints to docker compose example ([#2304](https://github.com/seatsurfing/seatsurfing/issues/2304)) ([73dce74](https://github.com/seatsurfing/seatsurfing/commit/73dce7476bb6e759d29eb4b9efd61a2d98c02709))

## [1.106.0](https://github.com/seatsurfing/seatsurfing/compare/v1.105.0...v1.106.0) (2026-06-17)


### ✨ Features

* **booking-ui:** add user preference mail language ([#2285](https://github.com/seatsurfing/seatsurfing/issues/2285)) ([d419e28](https://github.com/seatsurfing/seatsurfing/commit/d419e288078e54b50c58447a56b7f7228e705959))
* **main:** add last booking info sent information ([#2287](https://github.com/seatsurfing/seatsurfing/issues/2287)) ([c579bbf](https://github.com/seatsurfing/seatsurfing/commit/c579bbf8221d9e400ef2de8b9a7ae989865fd3a3))


### 🐛 Bug Fixes

* **deps:** bump the production-dependencies group across 1 directory with 2 updates ([#2289](https://github.com/seatsurfing/seatsurfing/issues/2289)) ([d8b2c66](https://github.com/seatsurfing/seatsurfing/commit/d8b2c66e82f1115f6a32e726d83728b164ab5e11))
* **main:** add German translation for change mail address email template ([#2288](https://github.com/seatsurfing/seatsurfing/issues/2288)) ([3070cc8](https://github.com/seatsurfing/seatsurfing/commit/3070cc8992e95b2f1ad04b5eba001e7d817dd39b))
* **main:** make IsValidLanguageCode() case sensitive ([#2286](https://github.com/seatsurfing/seatsurfing/issues/2286)) ([3eeca4b](https://github.com/seatsurfing/seatsurfing/commit/3eeca4b6f2e283bdbaef709888e4376d12e4df82))

## [1.105.0](https://github.com/seatsurfing/seatsurfing/compare/v1.104.1...v1.105.0) (2026-06-17)


### ✨ Features

* **booking-ui:** add link to preferences page in booking info mails ([#2280](https://github.com/seatsurfing/seatsurfing/issues/2280)) ([8743aec](https://github.com/seatsurfing/seatsurfing/commit/8743aecdeb7ea8814d96e24f94ce5242e2876cac))


### 🐛 Bug Fixes

* **admin-ui:** add translation for language selection ([#2284](https://github.com/seatsurfing/seatsurfing/issues/2284)) ([3fd10eb](https://github.com/seatsurfing/seatsurfing/commit/3fd10eb9b5ba63d502bea5fa3aed6609a8a70a15))
* **deps:** bump golang.org/x/crypto from 0.52.0 to 0.53.0 in /server in the minor-and-patch group ([#2278](https://github.com/seatsurfing/seatsurfing/issues/2278)) ([5abd300](https://github.com/seatsurfing/seatsurfing/commit/5abd30068ce1932156500f0aef87adc07e21cd58))
* **deps:** bump vite from 8.0.13 to 8.0.16 in /ui ([#2282](https://github.com/seatsurfing/seatsurfing/issues/2282)) ([264c8e3](https://github.com/seatsurfing/seatsurfing/commit/264c8e3a306c2faf56ef53597fa933c9559838c2))

## [1.104.1](https://github.com/seatsurfing/seatsurfing/compare/v1.104.0...v1.104.1) (2026-06-12)


### 🐛 Bug Fixes

* **admin-ui:** add frontend validation for user's firstname and lastname ([#2265](https://github.com/seatsurfing/seatsurfing/issues/2265)) ([96287ae](https://github.com/seatsurfing/seatsurfing/commit/96287aef4041196f065a4f518cede99c647df0fb))
* **admin-ui:** improve validation and labels in org edit form ([#2272](https://github.com/seatsurfing/seatsurfing/issues/2272)) ([39056e7](https://github.com/seatsurfing/seatsurfing/commit/39056e7c9209f282551eec7a2da2689e84496c6c))
* **booking-ui:** move logout button to the right ([#2273](https://github.com/seatsurfing/seatsurfing/issues/2273)) ([b9e28c0](https://github.com/seatsurfing/seatsurfing/commit/b9e28c07796a4bda627b38d3c414febf5b895289))
* **booking-ui:** show user's name in space booked modal if available ([#2266](https://github.com/seatsurfing/seatsurfing/issues/2266)) ([3a0a63f](https://github.com/seatsurfing/seatsurfing/commit/3a0a63fbf15aaa6a488f2df080e0cdb77f711002))
* **deps:** bump distroless/base-debian13 from `f2df870` to `57c1e4c` ([#2274](https://github.com/seatsurfing/seatsurfing/issues/2274)) ([8a93fb5](https://github.com/seatsurfing/seatsurfing/commit/8a93fb520276afc7c3cdaa16f15bd80e341da707))
* **deps:** bump react-tooltip from 6.0.6 to 6.0.7 in /ui in the production-dependencies group across 1 directory ([#2275](https://github.com/seatsurfing/seatsurfing/issues/2275)) ([d5186b6](https://github.com/seatsurfing/seatsurfing/commit/d5186b694830e3dc8bb83f0b197f67fc729c88ab))
* **main:** add "Bad request" AJAX error modal ([#2267](https://github.com/seatsurfing/seatsurfing/issues/2267)) ([a2586c0](https://github.com/seatsurfing/seatsurfing/commit/a2586c0bc5dffae22ee991fb3576536b3557af0a))
* **main:** capitalize yes/no checkbox labels and fix label click ([#2271](https://github.com/seatsurfing/seatsurfing/issues/2271)) ([086e1a2](https://github.com/seatsurfing/seatsurfing/commit/086e1a26ae2677febecc7fff1a654abd848080f2))


### 🔧 Refactoring

* **booking-ui:** replace strings by constants ([#2270](https://github.com/seatsurfing/seatsurfing/issues/2270)) ([a77b387](https://github.com/seatsurfing/seatsurfing/commit/a77b38705af3bc68a5b62b7bdf7ac84f5d92c9e6))

## [1.104.0](https://github.com/seatsurfing/seatsurfing/compare/v1.103.1...v1.104.0) (2026-06-10)


### ✨ Features

* **admin-ui:** add outline view to floorplan editor ([#2256](https://github.com/seatsurfing/seatsurfing/issues/2256)) ([248d897](https://github.com/seatsurfing/seatsurfing/commit/248d8978a9823427dc556b01efd2355c003527ea))
* **main:** allow Markdown for attribute values and location description ([#2259](https://github.com/seatsurfing/seatsurfing/issues/2259)) ([a90da98](https://github.com/seatsurfing/seatsurfing/commit/a90da9806067fc6d84a8e884fb0575e0c8415612))


### 🐛 Bug Fixes

* **admin-ui:** show move cursor on floorplan editor ([#2257](https://github.com/seatsurfing/seatsurfing/issues/2257)) ([93d08a6](https://github.com/seatsurfing/seatsurfing/commit/93d08a64a12fcedb9c3ce089898c5ac4672f7468))
* **booking-ui:** incorrect timezone for ICS events ([#2264](https://github.com/seatsurfing/seatsurfing/issues/2264)) ([5b6b932](https://github.com/seatsurfing/seatsurfing/commit/5b6b93295f72f8641b9117e519b8913bcc2b7b34))
* **deps:** bump the production-dependencies group across 1 directory with 2 updates ([#2261](https://github.com/seatsurfing/seatsurfing/issues/2261)) ([a5c3cca](https://github.com/seatsurfing/seatsurfing/commit/a5c3cca17aabeff1f2ea53a1ca5cdfd2d0274a31))
* **main:** optimize space label orientation ([#2260](https://github.com/seatsurfing/seatsurfing/issues/2260)) ([fe2ec4d](https://github.com/seatsurfing/seatsurfing/commit/fe2ec4dfd01d7fd491666c60187429c864991f62))
* **server:** add server-side validation for attribute type ([#2258](https://github.com/seatsurfing/seatsurfing/issues/2258)) ([309bc94](https://github.com/seatsurfing/seatsurfing/commit/309bc94a12d0119fb8c25436f6b2e270b7ba5a3f))

## [1.103.1](https://github.com/seatsurfing/seatsurfing/compare/v1.103.0...v1.103.1) (2026-06-09)


### 🐛 Bug Fixes

* **deps:** bump react-tooltip from 6.0.4 to 6.0.5 in /ui in the production-dependencies group across 1 directory ([#2249](https://github.com/seatsurfing/seatsurfing/issues/2249)) ([003aba8](https://github.com/seatsurfing/seatsurfing/commit/003aba8dd1faef3dacec344802bcee629bee3a6c))
* **deps:** bump the production-dependencies group across 1 directory with 3 updates ([#2254](https://github.com/seatsurfing/seatsurfing/issues/2254)) ([23c810d](https://github.com/seatsurfing/seatsurfing/commit/23c810dda026551abd673f033b04bcc4b1b5cb93))
* **main:** use Validation.isRelativeUrl() when testing redirectURL aufter login ([#2253](https://github.com/seatsurfing/seatsurfing/issues/2253)) ([3628446](https://github.com/seatsurfing/seatsurfing/commit/36284464a5f019d44bd5439e63de1a72afd25f51))

## [1.103.0](https://github.com/seatsurfing/seatsurfing/compare/v1.102.1...v1.103.0) (2026-06-03)


### ✨ Features

* **booking-ui:** add user preference "week start day" ([#2244](https://github.com/seatsurfing/seatsurfing/issues/2244)) ([4ffdf38](https://github.com/seatsurfing/seatsurfing/commit/4ffdf387c2d4ad433927192a20f0643e0ce2e2e8))


### 🐛 Bug Fixes

* **booking-ui:** fix saving disallowed color ([#2245](https://github.com/seatsurfing/seatsurfing/issues/2245)) ([edb8d1e](https://github.com/seatsurfing/seatsurfing/commit/edb8d1e3fab8fb4cd1f3448166972fc2c6f31550))
* **deps:** bump library/golang from 1.26.3-bookworm to 1.26.4-bookworm ([#2247](https://github.com/seatsurfing/seatsurfing/issues/2247)) ([9c8cba9](https://github.com/seatsurfing/seatsurfing/commit/9c8cba9fa167949f9d3b3209f600de92653fda2e))

## [1.102.1](https://github.com/seatsurfing/seatsurfing/compare/v1.102.0...v1.102.1) (2026-05-30)


### 🐛 Bug Fixes

* **booking-ui:** make Monday always first day of week ([#2237](https://github.com/seatsurfing/seatsurfing/issues/2237)) ([ab17ed4](https://github.com/seatsurfing/seatsurfing/commit/ab17ed4e1cb212a53de66f0d410a448d99b41f03))
* **booking-ui:** show bookers name in calendar ([#2235](https://github.com/seatsurfing/seatsurfing/issues/2235)) ([11dd310](https://github.com/seatsurfing/seatsurfing/commit/11dd31058cd52cd97a2f57e1b0e588974ff3ce85))
* **deps:** bump the minor-and-patch group in /server with 2 updates ([#2239](https://github.com/seatsurfing/seatsurfing/issues/2239)) ([a8bf1ad](https://github.com/seatsurfing/seatsurfing/commit/a8bf1ad10c627c45840fa79875a1b1c5afccf748))
* **main:** improve ui error handling ([#2238](https://github.com/seatsurfing/seatsurfing/issues/2238)) ([b1e96e2](https://github.com/seatsurfing/seatsurfing/commit/b1e96e27483b286e7b7c4908bc608f4d7c577a0c))

## [1.102.0](https://github.com/seatsurfing/seatsurfing/compare/v1.101.0...v1.102.0) (2026-05-29)


### ✨ Features

* **booking-ui:** add "names" toggle on booking map ([#2223](https://github.com/seatsurfing/seatsurfing/issues/2223)) ([959e1bf](https://github.com/seatsurfing/seatsurfing/commit/959e1bfb426377f01be9e06fe830116262919550))


### 🐛 Bug Fixes

* **admin-ui:** add min. and max. length check for user name fields ([#2230](https://github.com/seatsurfing/seatsurfing/issues/2230)) ([a70b1e8](https://github.com/seatsurfing/seatsurfing/commit/a70b1e8dd7dc44e5220abb3db7ed904540082170))
* **admin-ui:** make sure error hint is shown ([#2229](https://github.com/seatsurfing/seatsurfing/issues/2229)) ([8fdb274](https://github.com/seatsurfing/seatsurfing/commit/8fdb27464f2a59cefeef1ceebf8f2ca07c4a3d31))
* **booking-ui:** centering map when switching back from list view ([#2226](https://github.com/seatsurfing/seatsurfing/issues/2226)) ([1a92546](https://github.com/seatsurfing/seatsurfing/commit/1a925467c9b110bf73a402b3f8eb750b8b2f9007))
* **booking-ui:** fix building API paths ([#2234](https://github.com/seatsurfing/seatsurfing/issues/2234)) ([2f4ef02](https://github.com/seatsurfing/seatsurfing/commit/2f4ef02a5771cd90a90a269061c27dd36b236383))
* **main:** do not expose min. password length on public login page ([#2231](https://github.com/seatsurfing/seatsurfing/issues/2231)) ([744d960](https://github.com/seatsurfing/seatsurfing/commit/744d96037688f392934ddf8fae26cd0054b11673))
* **main:** fix window check in BrowserUtil ([#2227](https://github.com/seatsurfing/seatsurfing/issues/2227)) ([af557ed](https://github.com/seatsurfing/seatsurfing/commit/af557ed99a422795fca7cb3cf5bb14b9fc0d2929))
* **main:** return status code 400 for invalid login attempts ([#2232](https://github.com/seatsurfing/seatsurfing/issues/2232)) ([a4b4aa8](https://github.com/seatsurfing/seatsurfing/commit/a4b4aa8823b5ef3b8ebb7e37249031300a1787b2))

## [1.101.0](https://github.com/seatsurfing/seatsurfing/compare/v1.100.0...v1.101.0) (2026-05-28)


### ✨ Features

* **server:** add booker's first and last name to availability response ([#2221](https://github.com/seatsurfing/seatsurfing/issues/2221)) ([14d0338](https://github.com/seatsurfing/seatsurfing/commit/14d0338d7d59068c2aad308396cd12df94c2596b))


### 🐛 Bug Fixes

* **server:** preserve user's security fields when updating user ([#2224](https://github.com/seatsurfing/seatsurfing/issues/2224)) ([1ac3958](https://github.com/seatsurfing/seatsurfing/commit/1ac39583452f1a481590b42234b63b368d36def9))
* **server:** prevent @@@ in user's first or lastname ([#2222](https://github.com/seatsurfing/seatsurfing/issues/2222)) ([9349272](https://github.com/seatsurfing/seatsurfing/commit/9349272b30a84d85def02b89f3839d6948c83f07))

## [1.100.0](https://github.com/seatsurfing/seatsurfing/compare/v1.99.2...v1.100.0) (2026-05-28)


### ✨ Features

* **admin-ui:** add grid option in floorplan editor ([#2217](https://github.com/seatsurfing/seatsurfing/issues/2217)) ([c3f0d95](https://github.com/seatsurfing/seatsurfing/commit/c3f0d95d8eac1339b90be81a08fdff43035d85b1))
* **admin-ui:** add trapezoid shape for spaces ([#2214](https://github.com/seatsurfing/seatsurfing/issues/2214)) ([ca2d1c9](https://github.com/seatsurfing/seatsurfing/commit/ca2d1c9cb5375da74ac96162939b1bcdb94dca07))
* **admin-ui:** snap space rotation when strg or shift is pressed ([#2216](https://github.com/seatsurfing/seatsurfing/issues/2216)) ([8562b47](https://github.com/seatsurfing/seatsurfing/commit/8562b479a5c3c46b79bb73e6aacc6389c7e86d21))


### 🐛 Bug Fixes

* **admin-ui:** filter current bookings should consider timezone ([#2206](https://github.com/seatsurfing/seatsurfing/issues/2206)) ([5fb3301](https://github.com/seatsurfing/seatsurfing/commit/5fb3301f980f2e5ef3a225629d3721b13f75f607))
* **booking-ui:** auto rotate space name and icon ([#2215](https://github.com/seatsurfing/seatsurfing/issues/2215)) ([222790d](https://github.com/seatsurfing/seatsurfing/commit/222790db1a0d80b72e635c4594761d6edbbcecf5))

## [1.99.2](https://github.com/seatsurfing/seatsurfing/compare/v1.99.1...v1.99.2) (2026-05-27)


### 🐛 Bug Fixes

* **admin-ui:** fix keeping query parameter when searching for current bookings ([#2205](https://github.com/seatsurfing/seatsurfing/issues/2205)) ([791b633](https://github.com/seatsurfing/seatsurfing/commit/791b633c859a00e09366aba5ace3b1991a9418e5))
* **admin-ui:** optimize Seatsurfing SaaS hint ([#2202](https://github.com/seatsurfing/seatsurfing/issues/2202)) ([99e65fc](https://github.com/seatsurfing/seatsurfing/commit/99e65fc2c7dc454a4d9757210268ce29169b279e))
* **deps:** bump react-tooltip from 6.0.3 to 6.0.4 in /ui in the production-dependencies group across 1 directory ([#2209](https://github.com/seatsurfing/seatsurfing/issues/2209)) ([2c33d97](https://github.com/seatsurfing/seatsurfing/commit/2c33d973b79cccc67d846e590489703272677f8c))


### 🔧 Refactoring

* refactor Settings.ts ([#2203](https://github.com/seatsurfing/seatsurfing/issues/2203)) ([53c9c26](https://github.com/seatsurfing/seatsurfing/commit/53c9c26e5a8f83bd8868eff3996a5ac3ebdcaafb))

## [1.99.1](https://github.com/seatsurfing/seatsurfing/compare/v1.99.0...v1.99.1) (2026-05-26)


### 🐛 Bug Fixes

* **admin-ui:** clamp spaces to map ([#2196](https://github.com/seatsurfing/seatsurfing/issues/2196)) ([d8fe9c0](https://github.com/seatsurfing/seatsurfing/commit/d8fe9c0a2ef4b55e5c34a08f4dcaec8897ca9441))
* **admin-ui:** fix button group layout for shape button ([#2198](https://github.com/seatsurfing/seatsurfing/issues/2198)) ([a65a460](https://github.com/seatsurfing/seatsurfing/commit/a65a460aa3b836465000beb881f2954a43e9cd1a))
* **admin-ui:** improve new space names when duplicating spaces ([#2199](https://github.com/seatsurfing/seatsurfing/issues/2199)) ([37d0ff2](https://github.com/seatsurfing/seatsurfing/commit/37d0ff2ab1fe1dba96a874160a4b090eec6b324e))
* **admin-ui:** move selected space to foreground ([#2200](https://github.com/seatsurfing/seatsurfing/issues/2200)) ([4f5145e](https://github.com/seatsurfing/seatsurfing/commit/4f5145eed8786010fe89bb2b3cc71aa068f17ea6))
* **booking-ui:** optimize wheel zoom in booking UI ([#2195](https://github.com/seatsurfing/seatsurfing/issues/2195)) ([84d733a](https://github.com/seatsurfing/seatsurfing/commit/84d733a57431aafbaecee663aa3eaeae00f41b64))

## [1.99.0](https://github.com/seatsurfing/seatsurfing/compare/v1.98.0...v1.99.0) (2026-05-24)


### ✨ Features

* **admin-ui:** add space shape ([#2191](https://github.com/seatsurfing/seatsurfing/issues/2191)) ([3ec414e](https://github.com/seatsurfing/seatsurfing/commit/3ec414e8d3b878b65484d16b72042ef71972f49f))
* **admin-ui:** floor plan designer ([#2192](https://github.com/seatsurfing/seatsurfing/issues/2192)) ([aaf0a99](https://github.com/seatsurfing/seatsurfing/commit/aaf0a9958083728e887ec60575f59fc2791ec495))


### 🐛 Bug Fixes

* **admin-ui:** add sponsor link ([#2189](https://github.com/seatsurfing/seatsurfing/issues/2189)) ([a2bde84](https://github.com/seatsurfing/seatsurfing/commit/a2bde84252adf2bc141508e95e46e4d3c23b2978))

## [1.98.0](https://github.com/seatsurfing/seatsurfing/compare/v1.97.0...v1.98.0) (2026-05-24)


### ✨ Features

* **admin-ui:** add modal to reload page after saving org settings ([#2182](https://github.com/seatsurfing/seatsurfing/issues/2182)) ([4445f4e](https://github.com/seatsurfing/seatsurfing/commit/4445f4e3d75675e5a064664fd107a6bd2ec4f3c3))


### 🐛 Bug Fixes

* **admin-ui:** display cloud solution hint ([#2188](https://github.com/seatsurfing/seatsurfing/issues/2188)) ([6e7999c](https://github.com/seatsurfing/seatsurfing/commit/6e7999cd7f8c5c4c396795f25366b4c0b558ceaa))
* **admin-ui:** typo fix in dashboard headline ([#2179](https://github.com/seatsurfing/seatsurfing/issues/2179)) ([1da0c69](https://github.com/seatsurfing/seatsurfing/commit/1da0c69425dea6e92f2b972fc93164aadcb8843b))
* **booking-ui:** center map when resizing browser ([#2180](https://github.com/seatsurfing/seatsurfing/issues/2180)) ([b037763](https://github.com/seatsurfing/seatsurfing/commit/b037763e4951ab6bd79ab7651db7389ba62593ae))


### 🔧 Refactoring

* refactor update hint in org settings ([#2183](https://github.com/seatsurfing/seatsurfing/issues/2183)) ([c4be8ff](https://github.com/seatsurfing/seatsurfing/commit/c4be8ff583e253521ceb9efed3326a90dea844cb))

## [1.97.0](https://github.com/seatsurfing/seatsurfing/compare/v1.96.0...v1.97.0) (2026-05-23)


### ✨ Features

* **booking-ui:** show space calendar day view on small viewport and optimize modal height ([#2174](https://github.com/seatsurfing/seatsurfing/issues/2174)) ([5c120e6](https://github.com/seatsurfing/seatsurfing/commit/5c120e6157dbcf9f5f7692bbcde2dea63065bfbc))


### 🐛 Bug Fixes

* **deps:** bump the production-dependencies group across 1 directory with 3 updates ([#2171](https://github.com/seatsurfing/seatsurfing/issues/2171)) ([6c104b6](https://github.com/seatsurfing/seatsurfing/commit/6c104b69d925ffd4c072054946853127ca5c34b2))
* **server:** use system dns instead of config nameserver when performing accessibility checks ([#2178](https://github.com/seatsurfing/seatsurfing/issues/2178)) ([9fb3af6](https://github.com/seatsurfing/seatsurfing/commit/9fb3af6ce3706eb42353e105505dd67435c5ecd0))

## [1.96.0](https://github.com/seatsurfing/seatsurfing/compare/v1.95.0...v1.96.0) (2026-05-22)


### ✨ Features

* **booking-ui:** optimize room calendar on small viewports ([#2168](https://github.com/seatsurfing/seatsurfing/issues/2168)) ([ff3eee0](https://github.com/seatsurfing/seatsurfing/commit/ff3eee066ca8b3b0334384d66411325fa15178ab))

## [1.95.0](https://github.com/seatsurfing/seatsurfing/compare/v1.94.0...v1.95.0) (2026-05-21)


### ✨ Features

* **server:** add booking approved info in availability response ([#2165](https://github.com/seatsurfing/seatsurfing/issues/2165)) ([80a6409](https://github.com/seatsurfing/seatsurfing/commit/80a64094d9ca65fe0b2d6f80e8d3a3e00402c6d2))


### 🐛 Bug Fixes

* **booking-ui:** remove HTML title attribute from space ([#2164](https://github.com/seatsurfing/seatsurfing/issues/2164)) ([9b6c4b2](https://github.com/seatsurfing/seatsurfing/commit/9b6c4b26d37c2e4d4ac60391b09ca6a91ad95c74))
* **deps:** bump library/golang from 1.26.1-bookworm to 1.26.3-bookworm ([#2160](https://github.com/seatsurfing/seatsurfing/issues/2160)) ([161cedf](https://github.com/seatsurfing/seatsurfing/commit/161cedf81e7e69ff0956d58dd4767fafecabc34b))
* **main:** update to TypeScript 6 ([#2163](https://github.com/seatsurfing/seatsurfing/issues/2163)) ([1e02efd](https://github.com/seatsurfing/seatsurfing/commit/1e02efd254916f24b24e6ccc5cb4dbccfe21c1d5))
* **server:** add additional JSON validation ([#2167](https://github.com/seatsurfing/seatsurfing/issues/2167)) ([8ae4468](https://github.com/seatsurfing/seatsurfing/commit/8ae44689140b38944e06105e0bbe4c898c184487))
* **server:** do not allow @@@ in booking subject ([#2166](https://github.com/seatsurfing/seatsurfing/issues/2166)) ([55b0612](https://github.com/seatsurfing/seatsurfing/commit/55b0612d0aa855f04f3e7d9f04e27dbe6eb4521a))


### 🔧 Refactoring

* extract method UpdateChecker.check() ([#2162](https://github.com/seatsurfing/seatsurfing/issues/2162)) ([8b6cf7e](https://github.com/seatsurfing/seatsurfing/commit/8b6cf7e7fe1a88d609c2c2ec5d998384af918bc3))

## [1.94.0](https://github.com/seatsurfing/seatsurfing/compare/v1.93.1...v1.94.0) (2026-05-20)


### ✨ Features

* **admin-ui:** add option to rotate spaces ([#2154](https://github.com/seatsurfing/seatsurfing/issues/2154)) ([00e580a](https://github.com/seatsurfing/seatsurfing/commit/00e580accb88a756ded1ead030e3148027eaf166))
* **booking-ui:** add global error handling for HTTP status codes 401, 404 and 500 ([#2157](https://github.com/seatsurfing/seatsurfing/issues/2157)) ([73a3534](https://github.com/seatsurfing/seatsurfing/commit/73a3534a09daa25a8a732aefdacf21ac935322fd))
* **booking-ui:** reflect selected preferences tab in URL ([#2156](https://github.com/seatsurfing/seatsurfing/issues/2156)) ([5364797](https://github.com/seatsurfing/seatsurfing/commit/5364797b0f9f9c1d99fa9e0a68e6453bd0a17cc7))


### 🐛 Bug Fixes

* **admin-ui:** add suffix to new space names ([#2153](https://github.com/seatsurfing/seatsurfing/issues/2153)) ([37d71cc](https://github.com/seatsurfing/seatsurfing/commit/37d71ccac79a58844130a74d09856d6c09c57b2d))
* **booking-ui:** auto update enter time on enter date change ([#2117](https://github.com/seatsurfing/seatsurfing/issues/2117)) ([ba15576](https://github.com/seatsurfing/seatsurfing/commit/ba155765979de8d1672e24feb791be3dd4c888b4))
* **booking-ui:** improve error handling in Kiosk mode ([#2152](https://github.com/seatsurfing/seatsurfing/issues/2152)) ([7ea37aa](https://github.com/seatsurfing/seatsurfing/commit/7ea37aa5292eedfae6bfee02061211f9a9bfe912))
* **deps:** bump github.com/valkey-io/valkey-go from 1.0.74 to 1.0.75 in /server in the minor-and-patch group ([#2158](https://github.com/seatsurfing/seatsurfing/issues/2158)) ([c93fb25](https://github.com/seatsurfing/seatsurfing/commit/c93fb25dfc647c1bb9059882a162eccdf28220b0))

## [1.93.1](https://github.com/seatsurfing/seatsurfing/compare/v1.93.0...v1.93.1) (2026-05-19)


### 🐛 Bug Fixes

* **deps:** bump distroless/base-debian13 from `c83f022` to `f2df870` ([#2149](https://github.com/seatsurfing/seatsurfing/issues/2149)) ([65b8a45](https://github.com/seatsurfing/seatsurfing/commit/65b8a45875d05336faf5c53f6d74c2ce10a0c0b1))
* **deps:** bump the minor-and-patch group in /server with 2 updates ([#2150](https://github.com/seatsurfing/seatsurfing/issues/2150)) ([54195f6](https://github.com/seatsurfing/seatsurfing/commit/54195f638714c2717fd7ab58cd1153d61c3c9ec9))
* **server:** add static time transparency property information to CalDav events ([#2147](https://github.com/seatsurfing/seatsurfing/issues/2147)) ([87f088f](https://github.com/seatsurfing/seatsurfing/commit/87f088fb0b95a2c5a5d15f6bae80170d0ae4f198))

## [1.93.0](https://github.com/seatsurfing/seatsurfing/compare/v1.92.0...v1.93.0) (2026-05-17)


### ✨ Features

* **admin-ui:** add "booking per day" chart ([#2145](https://github.com/seatsurfing/seatsurfing/issues/2145)) ([22fdfdf](https://github.com/seatsurfing/seatsurfing/commit/22fdfdff2506c3d71ca9b516a5a974bcb4e0dde9))


### 🐛 Bug Fixes

* **booking-ui:** footer on login page overlaps with language selector ([#2140](https://github.com/seatsurfing/seatsurfing/issues/2140)) ([15f6eb7](https://github.com/seatsurfing/seatsurfing/commit/15f6eb70078e03673c7b638087ce346613bdd7a8))
* **server:** add info if development mode is active ([#2142](https://github.com/seatsurfing/seatsurfing/issues/2142)) ([064ecf4](https://github.com/seatsurfing/seatsurfing/commit/064ecf4009e276ea1b8031f2d1078532f40aed13))

## [1.92.0](https://github.com/seatsurfing/seatsurfing/compare/v1.91.2...v1.92.0) (2026-05-16)


### ✨ Features

* **server:** support api tokens for service accounts ([#2135](https://github.com/seatsurfing/seatsurfing/issues/2135)) ([3edc3a3](https://github.com/seatsurfing/seatsurfing/commit/3edc3a3032e5c109eae344439f852e9789b030ad))


### 🐛 Bug Fixes

* **admin-ui:** do not allow approval for bookings older than 24h ([#2132](https://github.com/seatsurfing/seatsurfing/issues/2132)) ([ac77e57](https://github.com/seatsurfing/seatsurfing/commit/ac77e5752ef490d41d0f0ce79a38acc6b3a4229d))
* **admin-ui:** target utilization respects dailyBasisBooking option ([#2130](https://github.com/seatsurfing/seatsurfing/issues/2130)) ([52f0435](https://github.com/seatsurfing/seatsurfing/commit/52f0435ef7ef831e0f234b8c15a02b84f4e07a7f))
* **server:** remove DebugTimeIssues functionality ([#2134](https://github.com/seatsurfing/seatsurfing/issues/2134)) ([72aaffd](https://github.com/seatsurfing/seatsurfing/commit/72aaffd59f84d1a6c01db2a41f9aca2abeb40742))

## [1.91.2](https://github.com/seatsurfing/seatsurfing/compare/v1.91.1...v1.91.2) (2026-05-16)


### 🐛 Bug Fixes

* **admin-ui:** improve handling of duration for daily based booking option ([#2124](https://github.com/seatsurfing/seatsurfing/issues/2124)) ([a9f6d2e](https://github.com/seatsurfing/seatsurfing/commit/a9f6d2efdd58dcb4b2546ffee9a06ebbfb32d66a))
* **admin-ui:** only allow setting verified domains as primary ([#2119](https://github.com/seatsurfing/seatsurfing/issues/2119)) ([6cb785f](https://github.com/seatsurfing/seatsurfing/commit/6cb785fb86ffc4dab51ce8dbe903fdec1318c61a))
* **booking-ui:** add hints for workday hours ([#2123](https://github.com/seatsurfing/seatsurfing/issues/2123)) ([f47a4e3](https://github.com/seatsurfing/seatsurfing/commit/f47a4e36a803a01b019d97b9c69bd08d809cb11e))
* **server:** domain verification incorrectly uses port 80 instead of 443 ([#2118](https://github.com/seatsurfing/seatsurfing/issues/2118)) ([0ef82e2](https://github.com/seatsurfing/seatsurfing/commit/0ef82e208799a243668069c98e7e883201579e1c))


### 🔧 Refactoring

* extract method getNextPreferredEnterAndLeaveTime() ([#2116](https://github.com/seatsurfing/seatsurfing/issues/2116)) ([34aabe5](https://github.com/seatsurfing/seatsurfing/commit/34aabe5f6b5a3bf404075f56924820d65594289e))

## [1.91.1](https://github.com/seatsurfing/seatsurfing/compare/v1.91.0...v1.91.1) (2026-05-13)


### Bug Fixes

* fix loading text ([#2113](https://github.com/seatsurfing/seatsurfing/issues/2113)) ([80efe5d](https://github.com/seatsurfing/seatsurfing/commit/80efe5d07bebb7e079fb57d3d21575040ba72abd))
* improve validation for URL input fields ([#2110](https://github.com/seatsurfing/seatsurfing/issues/2110)) ([bc39328](https://github.com/seatsurfing/seatsurfing/commit/bc39328cf18ab0f54143ebe12e0de5dc9ed3d59d))
* prevent entering empty space name ([#2112](https://github.com/seatsurfing/seatsurfing/issues/2112)) ([a7fb24f](https://github.com/seatsurfing/seatsurfing/commit/a7fb24f34639ea3f9d111394408193164c926087))
* update react-tooltip to 6.0.0 ([#2111](https://github.com/seatsurfing/seatsurfing/issues/2111)) ([0ae4749](https://github.com/seatsurfing/seatsurfing/commit/0ae4749e314df8c6cd2a3afa8a027c52c63db6d0))

## [1.91.0](https://github.com/seatsurfing/seatsurfing/compare/v1.90.0...v1.91.0) (2026-05-12)


### Features

* add translation for zh-TW ([#2100](https://github.com/seatsurfing/seatsurfing/issues/2100)) ([61a9b90](https://github.com/seatsurfing/seatsurfing/commit/61a9b909de4b0c82e5c77f5eb79cedf44b3548ee))


### Bug Fixes

* **deps:** bump github.com/go-webauthn/webauthn from 0.17.0 to 0.17.2 in /server in the minor-and-patch group ([#2106](https://github.com/seatsurfing/seatsurfing/issues/2106)) ([d576d39](https://github.com/seatsurfing/seatsurfing/commit/d576d399c974d53e773e518656ae1d0eebf1ed9a))
* **deps:** bump next from 16.2.4 to 16.2.6 in /ui ([#2105](https://github.com/seatsurfing/seatsurfing/issues/2105)) ([9f24882](https://github.com/seatsurfing/seatsurfing/commit/9f2488248ff2ff747edb0d3021c07024ede1cc28))

## [1.90.0](https://github.com/seatsurfing/seatsurfing/compare/v1.89.0...v1.90.0) (2026-05-10)


### Features

* add booking crud api hooks ([#2064](https://github.com/seatsurfing/seatsurfing/issues/2064)) ([08e9cfa](https://github.com/seatsurfing/seatsurfing/commit/08e9cfa474d604f7890109b0cde8218d58cbc1b6))
* add confirmation dialog when canceling booking ([#2091](https://github.com/seatsurfing/seatsurfing/issues/2091)) ([21cf0a3](https://github.com/seatsurfing/seatsurfing/commit/21cf0a3a3debbfb975e14f965e971282ecc88f98))


### Bug Fixes

* anonymous usage stats ([#2104](https://github.com/seatsurfing/seatsurfing/issues/2104)) ([fd38cb1](https://github.com/seatsurfing/seatsurfing/commit/fd38cb14e0e92a75adb316f5d50faae037ff9d22))
* do not reset zoom when creating or deleting booking ([#2098](https://github.com/seatsurfing/seatsurfing/issues/2098)) ([12cfeb9](https://github.com/seatsurfing/seatsurfing/commit/12cfeb99bae69dc30de6ba20fe75daac4cba8e19))
* fix react error "&lt;div&gt; cannot be a descendant of &lt;p&gt;" ([#2101](https://github.com/seatsurfing/seatsurfing/issues/2101)) ([ef63ea1](https://github.com/seatsurfing/seatsurfing/commit/ef63ea19c9c5f6c26895c12b6ba03c2096fc6ceb))
* minor typo fix for loading text ([#2092](https://github.com/seatsurfing/seatsurfing/issues/2092)) ([9dca950](https://github.com/seatsurfing/seatsurfing/commit/9dca950917e6067e6afb6011bb9fec2da76022dd))
* optimize centering map ([#2099](https://github.com/seatsurfing/seatsurfing/issues/2099)) ([49d0649](https://github.com/seatsurfing/seatsurfing/commit/49d0649c31147ccaaa773e2e2c57a8aa9fe6be00))

## [1.89.0](https://github.com/seatsurfing/seatsurfing/compare/v1.88.1...v1.89.0) (2026-05-06)


### Features

* add space calendar view ([#2063](https://github.com/seatsurfing/seatsurfing/issues/2063)) ([1b1f9d2](https://github.com/seatsurfing/seatsurfing/commit/1b1f9d23e3582c39d99fc8e6b0fa9b901e06202d))


### Bug Fixes

* **deps:** bump moment-timezone from 0.6.1 to 0.6.2 in /ui in the production-dependencies group across 1 directory ([#2081](https://github.com/seatsurfing/seatsurfing/issues/2081)) ([ec37a23](https://github.com/seatsurfing/seatsurfing/commit/ec37a2337c62d12ec3543b478399f91d6940666b))
* improve startup warnings ([#2086](https://github.com/seatsurfing/seatsurfing/issues/2086)) ([5af0c70](https://github.com/seatsurfing/seatsurfing/commit/5af0c7055f61882c7308cc898365650824cfccd8))

## [1.88.1](https://github.com/seatsurfing/seatsurfing/compare/v1.88.0...v1.88.1) (2026-04-30)


### Bug Fixes

* fix infinite redirect when stats dashboard disabled ([#2074](https://github.com/seatsurfing/seatsurfing/issues/2074)) ([16cfaae](https://github.com/seatsurfing/seatsurfing/commit/16cfaaee393864ab345b8030007ed367db5714e5))

## [1.88.0](https://github.com/seatsurfing/seatsurfing/compare/v1.87.1...v1.88.0) (2026-04-29)


### Features

* add admin "disable user-related reports" option ([#2024](https://github.com/seatsurfing/seatsurfing/issues/2024)) ([05066dd](https://github.com/seatsurfing/seatsurfing/commit/05066dd020a0c421df26922c6d31d8aa3cd62214))
* add admin "disable utilization statistics" option ([#2072](https://github.com/seatsurfing/seatsurfing/issues/2072)) ([eb71de3](https://github.com/seatsurfing/seatsurfing/commit/eb71de3eb69c3ab948b67f2d49abe6c3ba0d5f04))


### Bug Fixes

* **deps:** bump github.com/go-webauthn/webauthn from 0.16.4 to 0.16.5 in /server in the minor-and-patch group ([#2066](https://github.com/seatsurfing/seatsurfing/issues/2066)) ([fd03d40](https://github.com/seatsurfing/seatsurfing/commit/fd03d409ddbafffc39db175055ad42970fed56fe))
* **deps:** bump github.com/go-webauthn/webauthn from 0.16.5 to 0.17.0 in /server in the minor-and-patch group ([#2070](https://github.com/seatsurfing/seatsurfing/issues/2070)) ([95e31b4](https://github.com/seatsurfing/seatsurfing/commit/95e31b4ee44d1598f11945d2a429fbf0fb273487))
* improve hide reports feature ([#2071](https://github.com/seatsurfing/seatsurfing/issues/2071)) ([11d7d20](https://github.com/seatsurfing/seatsurfing/commit/11d7d204581247bc382e2896d0a7499cd4bd7b16))
* translate "Event" and change close button label ([#2056](https://github.com/seatsurfing/seatsurfing/issues/2056)) ([335c9f8](https://github.com/seatsurfing/seatsurfing/commit/335c9f8a6e9091bfd4c0afb7d2a708975d7d704a))

## [1.87.1](https://github.com/seatsurfing/seatsurfing/compare/v1.87.0...v1.87.1) (2026-04-25)


### Bug Fixes

* fix space tooltip is behind space box ([#2057](https://github.com/seatsurfing/seatsurfing/issues/2057)) ([6fb0da3](https://github.com/seatsurfing/seatsurfing/commit/6fb0da3a1625d1b15288a3026fd313f711e0c15c))

## [1.87.0](https://github.com/seatsurfing/seatsurfing/compare/v1.86.2...v1.87.0) (2026-04-25)


### Features

* add "free from" to booking space tooltip ([#2050](https://github.com/seatsurfing/seatsurfing/issues/2050)) ([064ef84](https://github.com/seatsurfing/seatsurfing/commit/064ef849b67811ea37c3e91054bc6035202f3dd5))


### Bug Fixes

* **deps:** bump next from 16.2.3 to 16.2.4 in /ui in the production-dependencies group across 1 directory ([#2046](https://github.com/seatsurfing/seatsurfing/issues/2046)) ([4411bdf](https://github.com/seatsurfing/seatsurfing/commit/4411bdf0d947cd0b6160493382140d5565046c4f))
* fix dash in my bookings calender ([#2055](https://github.com/seatsurfing/seatsurfing/issues/2055)) ([ff8cb27](https://github.com/seatsurfing/seatsurfing/commit/ff8cb277eb811be1bfaa4fcaf11140fd09aa7dec))
* fix space tooltip on search map ([#2054](https://github.com/seatsurfing/seatsurfing/issues/2054)) ([acbe0b9](https://github.com/seatsurfing/seatsurfing/commit/acbe0b90fe9ec4c95da80d75671acce75f680810))
* ignore "sql: no rows in result set" error if mail footer is not in DB ([#2053](https://github.com/seatsurfing/seatsurfing/issues/2053)) ([360087a](https://github.com/seatsurfing/seatsurfing/commit/360087a83e8592d694816afd8e7787858a643d67))
* remove unnecessary spaces when logging database name ([#2042](https://github.com/seatsurfing/seatsurfing/issues/2042)) ([cd3c89d](https://github.com/seatsurfing/seatsurfing/commit/cd3c89da4966cd6dcb465d97aeed8cbdc2d791e4))

## [1.86.2](https://github.com/seatsurfing/seatsurfing/compare/v1.86.1...v1.86.2) (2026-04-21)


### Bug Fixes

* add location name to title in kiosk mode ([#2039](https://github.com/seatsurfing/seatsurfing/issues/2039)) ([d424848](https://github.com/seatsurfing/seatsurfing/commit/d4248483f9c155456384ea7196e4b2a44a2b3b4d))
* **deps:** bump github.com/valkey-io/valkey-go from 1.0.73 to 1.0.74 in /server in the minor-and-patch group ([#2034](https://github.com/seatsurfing/seatsurfing/issues/2034)) ([8fa8524](https://github.com/seatsurfing/seatsurfing/commit/8fa8524f67c080f6ca30b1e8766a565d5726012e))
* do not use secret from local storage if secret placeholder is present in URL ([#2040](https://github.com/seatsurfing/seatsurfing/issues/2040)) ([3306418](https://github.com/seatsurfing/seatsurfing/commit/330641809fb382ec40340d4502f4aa5efc3309be))
* minor text fixes ([#2038](https://github.com/seatsurfing/seatsurfing/issues/2038)) ([96a0cfe](https://github.com/seatsurfing/seatsurfing/commit/96a0cfef4488d541ad161ce7a020c10e9a87c4a2))

## [1.86.1](https://github.com/seatsurfing/seatsurfing/compare/v1.86.0...v1.86.1) (2026-04-20)


### Bug Fixes

* fix encrypting auth provider client secrets ([#2032](https://github.com/seatsurfing/seatsurfing/issues/2032)) ([6a78008](https://github.com/seatsurfing/seatsurfing/commit/6a780084faffcac10a51d609a2a1eb2db3bb9c35))

## [1.86.0](https://github.com/seatsurfing/seatsurfing/compare/v1.85.1...v1.86.0) (2026-04-20)


### Features

* add global setting for email footer ([#2029](https://github.com/seatsurfing/seatsurfing/issues/2029)) ([be1197b](https://github.com/seatsurfing/seatsurfing/commit/be1197b0f352ecbb99b130c0d928f2383703130f))


### Bug Fixes

* do not remove secret placeholder from URL in kiosk mode ([#2027](https://github.com/seatsurfing/seatsurfing/issues/2027)) ([7dddfe7](https://github.com/seatsurfing/seatsurfing/commit/7dddfe759a6582e4ebeab855a1a1ceeb0067568f))
* do not send changed client secret for auth provider multiple times ([#2025](https://github.com/seatsurfing/seatsurfing/issues/2025)) ([8ecd363](https://github.com/seatsurfing/seatsurfing/commit/8ecd3635ed53923aaf0a4d364c536c4cbc4b5cb4))
* show date offset for next booking in kiosk mode ([#2028](https://github.com/seatsurfing/seatsurfing/issues/2028)) ([47e0fd4](https://github.com/seatsurfing/seatsurfing/commit/47e0fd48ba1d81bdbd492848b4cd716e94f29cd8))
* store auth provider client secret encrypted ([#2019](https://github.com/seatsurfing/seatsurfing/issues/2019)) ([dd7b199](https://github.com/seatsurfing/seatsurfing/commit/dd7b19973e8f574420877f093fc3498445215cc4))
* update warning if CRYPT_KEY is missing or invalid ([#2026](https://github.com/seatsurfing/seatsurfing/issues/2026)) ([6894fde](https://github.com/seatsurfing/seatsurfing/commit/6894fde909a5813d5a50d90f08330cc1326b1a39))
* use ****** as secret placeholder for kiosk mode secret ([#2030](https://github.com/seatsurfing/seatsurfing/issues/2030)) ([b5453d3](https://github.com/seatsurfing/seatsurfing/commit/b5453d3b6a411c3b4a9d1841a8c90a4a569ec357))

## [1.85.1](https://github.com/seatsurfing/seatsurfing/compare/v1.85.0...v1.85.1) (2026-04-19)


### Bug Fixes

* do not show existing client secret when editing auth provider ([#2021](https://github.com/seatsurfing/seatsurfing/issues/2021)) ([0136788](https://github.com/seatsurfing/seatsurfing/commit/0136788a9370caf6a353151b222bcfa9c7919eb9))
* fix unique name check when updating existing auth provider ([#2020](https://github.com/seatsurfing/seatsurfing/issues/2020)) ([77084e5](https://github.com/seatsurfing/seatsurfing/commit/77084e5eb0e3efa7a0d46baaa0247941422eccb2))

## [1.85.0](https://github.com/seatsurfing/seatsurfing/compare/v1.84.1...v1.85.0) (2026-04-19)


### Features

* kiosk mode ([#2012](https://github.com/seatsurfing/seatsurfing/issues/2012)) ([0ba8cbf](https://github.com/seatsurfing/seatsurfing/commit/0ba8cbf9a89f8a259a7d68b2dce19ebed1177d60))


### Bug Fixes

* make sure auth provider name is unique per organization ([#2016](https://github.com/seatsurfing/seatsurfing/issues/2016)) ([d9c7baf](https://github.com/seatsurfing/seatsurfing/commit/d9c7bafa15dd762a6cadb5bd1e27c48a4e718abd))
* move template buttons for auth providers to top ([#2018](https://github.com/seatsurfing/seatsurfing/issues/2018)) ([6d17df3](https://github.com/seatsurfing/seatsurfing/commit/6d17df3c8cafc38ced484f4c442734c62f9230e4))

## [1.84.1](https://github.com/seatsurfing/seatsurfing/compare/v1.84.0...v1.84.1) (2026-04-17)


### Bug Fixes

* add addition server-side validation for auth-provider router ([#1996](https://github.com/seatsurfing/seatsurfing/issues/1996)) ([5d61606](https://github.com/seatsurfing/seatsurfing/commit/5d61606727288cad660c626829b9c76202d9f005))
* add addition validation in user-preferences-router ([#2000](https://github.com/seatsurfing/seatsurfing/issues/2000)) ([c4adef4](https://github.com/seatsurfing/seatsurfing/commit/c4adef4be4ec47d31b80dc4b401e13d28e86fd68))
* add additional validation in space-router ([#1999](https://github.com/seatsurfing/seatsurfing/issues/1999)) ([4f1fd1e](https://github.com/seatsurfing/seatsurfing/commit/4f1fd1e9808d7241e393d1579d257da403d0f5b3))
* add additional validation to confluence-router ([#2006](https://github.com/seatsurfing/seatsurfing/issues/2006)) ([f470084](https://github.com/seatsurfing/seatsurfing/commit/f4700840e91f22f9a4d5e0e8f9d4cf057c753f03))
* add additional validation to group router ([#2005](https://github.com/seatsurfing/seatsurfing/issues/2005)) ([a6b6247](https://github.com/seatsurfing/seatsurfing/commit/a6b62474f76761b34a3c4af4e7fa8f899bd6065b))
* add additional validations for organization-router ([#1998](https://github.com/seatsurfing/seatsurfing/issues/1998)) ([aa8c454](https://github.com/seatsurfing/seatsurfing/commit/aa8c454416a07856ce4abe9bfc36c692763e769c))
* add limit for max bookings for recurring bookings ([#2004](https://github.com/seatsurfing/seatsurfing/issues/2004)) ([7cd1295](https://github.com/seatsurfing/seatsurfing/commit/7cd1295fa0db3470a107602f9a0a3b9d6aab3be2))
* **deps:** bump github.com/go-webauthn/webauthn from 0.16.3 to 0.16.4 in /server in the minor-and-patch group ([#2003](https://github.com/seatsurfing/seatsurfing/issues/2003)) ([67e631c](https://github.com/seatsurfing/seatsurfing/commit/67e631ccba4733c5499e02a3fbdba6d3c448738e))
* **deps:** bump golang.org/x/crypto from 0.49.0 to 0.50.0 in /server in the minor-and-patch group ([#1992](https://github.com/seatsurfing/seatsurfing/issues/1992)) ([ec491c2](https://github.com/seatsurfing/seatsurfing/commit/ec491c21a8ebdcfb3e1e8528e305437119196f42))
* **deps:** bump react-tooltip from 5.30.0 to 5.30.1 in /ui in the production-dependencies group across 1 directory ([#2001](https://github.com/seatsurfing/seatsurfing/issues/2001)) ([fdfef4f](https://github.com/seatsurfing/seatsurfing/commit/fdfef4f2603ac4e1f0acac0b6265caf5a2ecb4b1))
* **deps:** bump react-zoom-pan-pinch from 3.7.0 to 4.0.3 in /ui ([#1988](https://github.com/seatsurfing/seatsurfing/issues/1988)) ([7399d73](https://github.com/seatsurfing/seatsurfing/commit/7399d735ac4b2e24b5ecd91d849da2c41ca8cb70))
* **deps:** bump the production-dependencies group across 1 directory with 2 updates ([#1991](https://github.com/seatsurfing/seatsurfing/issues/1991)) ([cd33e41](https://github.com/seatsurfing/seatsurfing/commit/cd33e4151335c22fc8d26841c5b96f277ac76720))
* **deps:** bump vite from 7.3.1 to 8.0.6 in /ui ([#1960](https://github.com/seatsurfing/seatsurfing/issues/1960)) ([d27d9fa](https://github.com/seatsurfing/seatsurfing/commit/d27d9fa4850db8061691fa49d593e8bb20b97d3b))
* fix panic auth-router when extracting user info ([#2008](https://github.com/seatsurfing/seatsurfing/issues/2008)) ([f15a7be](https://github.com/seatsurfing/seatsurfing/commit/f15a7be1cfe48b4c11b949c23d59faadd7d0cbc2))
* limit search keyword length to 64 characters ([#1995](https://github.com/seatsurfing/seatsurfing/issues/1995)) ([8bfc123](https://github.com/seatsurfing/seatsurfing/commit/8bfc1234b860309371f0b9aa1ae2e0d115143443))
* only allow relative URLs for plugins ([#2009](https://github.com/seatsurfing/seatsurfing/issues/2009)) ([81de633](https://github.com/seatsurfing/seatsurfing/commit/81de633a396bafd19b9c39e05017b90ac7ef49df))
* remove "he" from org language settings ([#1997](https://github.com/seatsurfing/seatsurfing/issues/1997)) ([a056c7d](https://github.com/seatsurfing/seatsurfing/commit/a056c7d2601107446d49402c949f420d074fd852))
* remove invalid CSPs ([#2011](https://github.com/seatsurfing/seatsurfing/issues/2011)) ([9d11fa6](https://github.com/seatsurfing/seatsurfing/commit/9d11fa625f4f627971a1152fa35de10c279f2825))
* use sandbox attributes for IDP profile page ([#2010](https://github.com/seatsurfing/seatsurfing/issues/2010)) ([f0e7419](https://github.com/seatsurfing/seatsurfing/commit/f0e7419365bcdd6cbafac5dc4bdce5c392a893b6))

## [1.84.0](https://github.com/seatsurfing/seatsurfing/compare/v1.83.0...v1.84.0) (2026-04-14)


### Features

* trigger pending approval count update after approving or declining booking ([#1986](https://github.com/seatsurfing/seatsurfing/issues/1986)) ([dac57a6](https://github.com/seatsurfing/seatsurfing/commit/dac57a616183caee78fdeb3ae4d843e9151669e5))


### Bug Fixes

* **deps:** bump github.com/go-webauthn/webauthn from 0.16.2 to 0.16.3 in /server in the minor-and-patch group ([#1983](https://github.com/seatsurfing/seatsurfing/issues/1983)) ([8056f5e](https://github.com/seatsurfing/seatsurfing/commit/8056f5e842a8d744f46595a8a6006b70aba75dbd))
* fix typo in org delete confirmation ([#1980](https://github.com/seatsurfing/seatsurfing/issues/1980)) ([be7b519](https://github.com/seatsurfing/seatsurfing/commit/be7b519971bd1350c6c610841b18f06fc03e1f62))
* minor fix for startup message ([#1985](https://github.com/seatsurfing/seatsurfing/issues/1985)) ([1c2d246](https://github.com/seatsurfing/seatsurfing/commit/1c2d2462b6eebc72a8fa2ebaae1d5084490e980b))

## [1.83.0](https://github.com/seatsurfing/seatsurfing/compare/v1.82.1...v1.83.0) (2026-04-12)


### Features

* add buttons to booking mails ([#1977](https://github.com/seatsurfing/seatsurfing/issues/1977)) ([24562a1](https://github.com/seatsurfing/seatsurfing/commit/24562a136a686b9346574f1ba100395fa51624ff))
* confirm dialog when declining approval ([#1978](https://github.com/seatsurfing/seatsurfing/issues/1978)) ([ed8650b](https://github.com/seatsurfing/seatsurfing/commit/ed8650b75c129f4f9fe7bcf12d1fb888eef5f372))

## [1.82.1](https://github.com/seatsurfing/seatsurfing/compare/v1.82.0...v1.82.1) (2026-04-11)


### Bug Fixes

* allow space admins to search for users ([#1976](https://github.com/seatsurfing/seatsurfing/issues/1976)) ([c28efd0](https://github.com/seatsurfing/seatsurfing/commit/c28efd07cc2127d3c009b468da05613dc429f53f))
* **deps:** bump distroless/base-debian13 from `b051042` to `c83f022` ([#1970](https://github.com/seatsurfing/seatsurfing/issues/1970)) ([ba6d5a7](https://github.com/seatsurfing/seatsurfing/commit/ba6d5a744c8671a630f834bd499cc1c78cdd1ade))
* **deps:** bump github.com/lib/pq from 1.12.2 to 1.12.3 in /server in the minor-and-patch group ([#1972](https://github.com/seatsurfing/seatsurfing/issues/1972)) ([801f68e](https://github.com/seatsurfing/seatsurfing/commit/801f68ee7f87f4df2da60d6491885671f43ada05))
* **deps:** bump next from 16.2.2 to 16.2.3 in /ui ([#1973](https://github.com/seatsurfing/seatsurfing/issues/1973)) ([21bd9dd](https://github.com/seatsurfing/seatsurfing/commit/21bd9dd8689050fc630c89d00cc07edf550d9f68))
* do not set clickable class if card has no link ([#1975](https://github.com/seatsurfing/seatsurfing/issues/1975)) ([9fcb968](https://github.com/seatsurfing/seatsurfing/commit/9fcb968b097b15daa753aa4a3f043e187b24853c))

## [1.82.0](https://github.com/seatsurfing/seatsurfing/compare/v1.81.1...v1.82.0) (2026-04-10)


### Features

* show info tooltip for target utilization hours per week ([#1967](https://github.com/seatsurfing/seatsurfing/issues/1967)) ([c16b910](https://github.com/seatsurfing/seatsurfing/commit/c16b9107e7671c71af98b36950ca5272c2ade975))


### Bug Fixes

* allow passkey login if passkey is not available in the browser itself ([#1969](https://github.com/seatsurfing/seatsurfing/issues/1969)) ([ee7d4fc](https://github.com/seatsurfing/seatsurfing/commit/ee7d4fc3c720e63fe083b5aee5652b2607436276))
* **deps:** bump github.com/go-webauthn/webauthn from 0.16.1 to 0.16.2 in /server in the minor-and-patch group ([#1961](https://github.com/seatsurfing/seatsurfing/issues/1961)) ([5d305f2](https://github.com/seatsurfing/seatsurfing/commit/5d305f234ced23d80d847e63d004197fc83cf752))
* **deps:** bump github.com/lib/pq from 1.12.0 to 1.12.1 in /server in the minor-and-patch group ([#1956](https://github.com/seatsurfing/seatsurfing/issues/1956)) ([b3165c7](https://github.com/seatsurfing/seatsurfing/commit/b3165c758a9e0e25db5c75448ed174425dea7e56))
* **deps:** bump github.com/lib/pq from 1.12.1 to 1.12.2 in /server in the minor-and-patch group ([#1968](https://github.com/seatsurfing/seatsurfing/issues/1968)) ([5e89143](https://github.com/seatsurfing/seatsurfing/commit/5e89143138c5e805bf0a79a10c69f04fe4beb344))
* **deps:** bump next from 16.2.1 to 16.2.2 in /ui in the production-dependencies group across 1 directory ([#1963](https://github.com/seatsurfing/seatsurfing/issues/1963)) ([1e7bff6](https://github.com/seatsurfing/seatsurfing/commit/1e7bff608435104886b91a389c5ca3fbc485b52c))
* minor improvements for startup log ([#1965](https://github.com/seatsurfing/seatsurfing/issues/1965)) ([b657930](https://github.com/seatsurfing/seatsurfing/commit/b657930da9a9c3adca6afb699fd5386e23204892))

## [1.81.1](https://github.com/seatsurfing/seatsurfing/compare/v1.81.0...v1.81.1) (2026-04-06)


### Bug Fixes

* add additional request validation ([#1954](https://github.com/seatsurfing/seatsurfing/issues/1954)) ([ff8ce23](https://github.com/seatsurfing/seatsurfing/commit/ff8ce231d494305eccac862f329f748b369d00db))

## [1.81.0](https://github.com/seatsurfing/seatsurfing/compare/v1.80.0...v1.81.0) (2026-04-05)


### Features

* mark current page in booking UI ([#1948](https://github.com/seatsurfing/seatsurfing/issues/1948)) ([a93da47](https://github.com/seatsurfing/seatsurfing/commit/a93da47ae4e663170f3d10434cfcb3e42f040c0b))


### Bug Fixes

* add validation for color code values ([#1949](https://github.com/seatsurfing/seatsurfing/issues/1949)) ([186170b](https://github.com/seatsurfing/seatsurfing/commit/186170b6976dd09398f36495e2684271cff7b408))
* add validation for preferred location ([#1950](https://github.com/seatsurfing/seatsurfing/issues/1950)) ([e5b63ca](https://github.com/seatsurfing/seatsurfing/commit/e5b63ca73c9f0f2f65577601951cc546d1138fd7))
* fix title of prev and next day buttons ([#1947](https://github.com/seatsurfing/seatsurfing/issues/1947)) ([08dc48e](https://github.com/seatsurfing/seatsurfing/commit/08dc48e0832c0d2f7ea0880a6219cf4eb55708b2))
* limit booking subjects to max. 256 chars ([#1952](https://github.com/seatsurfing/seatsurfing/issues/1952)) ([dcf26bf](https://github.com/seatsurfing/seatsurfing/commit/dcf26bf6bd3934407807238ce63a9d5ceafded6c))
* rename column "Username" to "User" ([#1946](https://github.com/seatsurfing/seatsurfing/issues/1946)) ([cbc8f00](https://github.com/seatsurfing/seatsurfing/commit/cbc8f00d960d60feb9f9d1d3e86afe874f587426))
* set default check to max. length of 512 ([#1951](https://github.com/seatsurfing/seatsurfing/issues/1951)) ([a67d207](https://github.com/seatsurfing/seatsurfing/commit/a67d207dcd0f52d69e5c01842114b3888c111847))

## [1.80.0](https://github.com/seatsurfing/seatsurfing/compare/v1.79.2...v1.80.0) (2026-04-04)


### Features

* add button to log out all sessions but the current one ([#1939](https://github.com/seatsurfing/seatsurfing/issues/1939)) ([b771ec5](https://github.com/seatsurfing/seatsurfing/commit/b771ec5ed187f5b21ac3784c7de7ee4d15c4c3ba))
* update runtime to distroless Debian 13 ([#1942](https://github.com/seatsurfing/seatsurfing/issues/1942)) ([4da32ee](https://github.com/seatsurfing/seatsurfing/commit/4da32ee1d933c94ef1e2777f61aa38e0455d4828))
* user needs to change init password on login ([#1935](https://github.com/seatsurfing/seatsurfing/issues/1935)) ([719cf10](https://github.com/seatsurfing/seatsurfing/commit/719cf109613eb3560e75c2db4de4762987a26a09))


### Bug Fixes

* fix Hebrew translation ([#1940](https://github.com/seatsurfing/seatsurfing/issues/1940)) ([8e6a0b4](https://github.com/seatsurfing/seatsurfing/commit/8e6a0b40ba251209a5f460fcc8537a6dfe790efa))
* log error if password reset failed due to an error ([#1933](https://github.com/seatsurfing/seatsurfing/issues/1933)) ([5695f63](https://github.com/seatsurfing/seatsurfing/commit/5695f63cc827617fc83a86d80543c8149e45c6f1))
* test user's AuthProviderID when login or reset password ([#1934](https://github.com/seatsurfing/seatsurfing/issues/1934)) ([9a45703](https://github.com/seatsurfing/seatsurfing/commit/9a4570340c20faf56d49cff02eace2a62d7c7e74))

## [1.79.2](https://github.com/seatsurfing/seatsurfing/compare/v1.79.1...v1.79.2) (2026-04-03)


### Bug Fixes

* delete user sessions when admin changes auth information ([#1929](https://github.com/seatsurfing/seatsurfing/issues/1929)) ([af18f2d](https://github.com/seatsurfing/seatsurfing/commit/af18f2d92994a7c05e3786eec41b145c32c5b8fb))
* **deps:** bump lodash from 4.17.23 to 4.18.1 in /ui ([#1932](https://github.com/seatsurfing/seatsurfing/issues/1932)) ([ea45957](https://github.com/seatsurfing/seatsurfing/commit/ea45957d3c508cf4ba2881144224e52dd22b78eb))
* **deps:** bump lodash-es from 4.17.23 to 4.18.1 in /ui ([#1930](https://github.com/seatsurfing/seatsurfing/issues/1930)) ([ac3fa91](https://github.com/seatsurfing/seatsurfing/commit/ac3fa914d4589ed67f74b52a0d0b2b51264c4262))
* update email footer texts ([#1928](https://github.com/seatsurfing/seatsurfing/issues/1928)) ([d9fad2e](https://github.com/seatsurfing/seatsurfing/commit/d9fad2e966a8f8cea231fc6f9f18da4fcabd0832))

## [1.79.1](https://github.com/seatsurfing/seatsurfing/compare/v1.79.0...v1.79.1) (2026-03-31)


### Bug Fixes

* add primary domain for default org ([#1914](https://github.com/seatsurfing/seatsurfing/issues/1914)) ([01b9bcf](https://github.com/seatsurfing/seatsurfing/commit/01b9bcfcdf4e16803ff4922b5f44048e9f5b7d53))
* fix attaching timezone multiple times ([#1922](https://github.com/seatsurfing/seatsurfing/issues/1922)) ([daf6320](https://github.com/seatsurfing/seatsurfing/commit/daf63204c6ca61b568b79ff48c9803676f98f8c6))
* fix location filter in presence report ([#1923](https://github.com/seatsurfing/seatsurfing/issues/1923)) ([e229343](https://github.com/seatsurfing/seatsurfing/commit/e229343eeebc7527d84372afdd1cb2512f0d8dc5))
* fix sending multiple invitation mail when saving new user ([#1925](https://github.com/seatsurfing/seatsurfing/issues/1925)) ([728cd51](https://github.com/seatsurfing/seatsurfing/commit/728cd5134634b7d648ea24d1e414f2a52a5cfe1f))

## [1.79.0](https://github.com/seatsurfing/seatsurfing/compare/v1.78.0...v1.79.0) (2026-03-29)


### Features

* add "login info" after changing password ([#1911](https://github.com/seatsurfing/seatsurfing/issues/1911)) ([9faf05d](https://github.com/seatsurfing/seatsurfing/commit/9faf05d0f0bc4971cf22c416ebb80c6dd26788cd))


### Bug Fixes

* send success status when max. password reset requests exceeded ([#1916](https://github.com/seatsurfing/seatsurfing/issues/1916)) ([5caef4a](https://github.com/seatsurfing/seatsurfing/commit/5caef4afcc0fcf0bdf1f867837cb14b11be0d808))
* show back link on "reset password" result page ([#1915](https://github.com/seatsurfing/seatsurfing/issues/1915)) ([a9001e9](https://github.com/seatsurfing/seatsurfing/commit/a9001e9001b90d84e75b0aed5b13fab78e38999d))

## [1.78.0](https://github.com/seatsurfing/seatsurfing/compare/v1.77.0...v1.78.0) (2026-03-28)


### Features

* update password requirements ([#1909](https://github.com/seatsurfing/seatsurfing/issues/1909)) ([eec5af3](https://github.com/seatsurfing/seatsurfing/commit/eec5af342adaefbb75f2997f285d5e4278d80afd))

## [1.77.0](https://github.com/seatsurfing/seatsurfing/compare/v1.76.0...v1.77.0) (2026-03-26)


### Features

* show approval icon and rotate space names in admin location UI ([#1905](https://github.com/seatsurfing/seatsurfing/issues/1905)) ([e4ace69](https://github.com/seatsurfing/seatsurfing/commit/e4ace69c912fc7967d70376d3865164e171fa631))


### Bug Fixes

* use blue instead of red for selected space ([#1902](https://github.com/seatsurfing/seatsurfing/issues/1902)) ([72bd348](https://github.com/seatsurfing/seatsurfing/commit/72bd348a7d2cb096aba64ef58aea7c3786ed1f62))

## [1.76.0](https://github.com/seatsurfing/seatsurfing/compare/v1.75.0...v1.76.0) (2026-03-26)


### Features

* add icon on map for spaces which require approval ([#1901](https://github.com/seatsurfing/seatsurfing/issues/1901)) ([78f00db](https://github.com/seatsurfing/seatsurfing/commit/78f00db70933bac0ba6a96068baa238d0c67e1a8))
* scroll calender view to user's start working hour ([#1897](https://github.com/seatsurfing/seatsurfing/issues/1897)) ([290f99a](https://github.com/seatsurfing/seatsurfing/commit/290f99a82feece839c718e59b6f5a357ea68ea38))


### Bug Fixes

* **deps:** bump picomatch in /ui ([#1903](https://github.com/seatsurfing/seatsurfing/issues/1903)) ([22ce962](https://github.com/seatsurfing/seatsurfing/commit/22ce96286639ca45980ab2e20f924603fa66b3bd))
* improve approval count badge in admin sidebar ([#1900](https://github.com/seatsurfing/seatsurfing/issues/1900)) ([1faf9e7](https://github.com/seatsurfing/seatsurfing/commit/1faf9e757aec5d0877054d85bdb1cf7d9d063c74))

## [1.75.0](https://github.com/seatsurfing/seatsurfing/compare/v1.74.1...v1.75.0) (2026-03-24)


### Features

* open edit space dialog on table row click ([#1891](https://github.com/seatsurfing/seatsurfing/issues/1891)) ([71d2b45](https://github.com/seatsurfing/seatsurfing/commit/71d2b45bcb42e4b5516fd3cf273a6b9ea8d6309e))
* save view mode on my bookings page in local storage ([#1894](https://github.com/seatsurfing/seatsurfing/issues/1894)) ([81c6da5](https://github.com/seatsurfing/seatsurfing/commit/81c6da57fe6ecc32ecf32aa0540ece92ceb20e0a))
* show column "allow bookers" in areas table and use description as row title ([#1892](https://github.com/seatsurfing/seatsurfing/issues/1892)) ([932028b](https://github.com/seatsurfing/seatsurfing/commit/932028bbb7adcfb36d8daf4836ba92c8baa9f314))


### Bug Fixes

* various fixes for Excel downloads ([#1893](https://github.com/seatsurfing/seatsurfing/issues/1893)) ([59ba5d3](https://github.com/seatsurfing/seatsurfing/commit/59ba5d308d2aa186c244c604d7423e55e8c5576b))

## [1.74.1](https://github.com/seatsurfing/seatsurfing/compare/v1.74.0...v1.74.1) (2026-03-23)


### Bug Fixes

* **deps:** bump next from 16.2.0 to 16.2.1 in /ui in the production-dependencies group across 1 directory ([#1887](https://github.com/seatsurfing/seatsurfing/issues/1887)) ([1c2340f](https://github.com/seatsurfing/seatsurfing/commit/1c2340ff45037878f2aa1c656422c459cb1e47fd))
* shorten booking links and add "copy to clipboard" button ([#1886](https://github.com/seatsurfing/seatsurfing/issues/1886)) ([0ce4e08](https://github.com/seatsurfing/seatsurfing/commit/0ce4e08915720199cc4ef2b01bb2099f3ca0b785))

## [1.74.0](https://github.com/seatsurfing/seatsurfing/compare/v1.73.2...v1.74.0) (2026-03-22)


### Features

* add allowed booker groups on location level ([#1883](https://github.com/seatsurfing/seatsurfing/issues/1883)) ([9189be4](https://github.com/seatsurfing/seatsurfing/commit/9189be49d2bba3292f949efa119301ba10b23318))
* add columns "Approvers" and "Allowed bookers" to space list ([#1884](https://github.com/seatsurfing/seatsurfing/issues/1884)) ([f8eeb26](https://github.com/seatsurfing/seatsurfing/commit/f8eeb26edec8c1250e4583a231e7e5d251fe151d))

## [1.73.2](https://github.com/seatsurfing/seatsurfing/compare/v1.73.1...v1.73.2) (2026-03-21)


### Bug Fixes

* prev and next button should not disable multiday option ([#1881](https://github.com/seatsurfing/seatsurfing/issues/1881)) ([063b5d5](https://github.com/seatsurfing/seatsurfing/commit/063b5d59c79fcfabfe274a214c90329eeec16f37))

## [1.73.1](https://github.com/seatsurfing/seatsurfing/compare/v1.73.0...v1.73.1) (2026-03-20)


### Bug Fixes

* fix prev and next buttons in booking UI ([#1879](https://github.com/seatsurfing/seatsurfing/issues/1879)) ([54e4e52](https://github.com/seatsurfing/seatsurfing/commit/54e4e52dcc98b870c023067292ddef84cd0ca562))

## [1.73.0](https://github.com/seatsurfing/seatsurfing/compare/v1.72.0...v1.73.0) (2026-03-20)


### Features

* add prev and next day buttons ([#1875](https://github.com/seatsurfing/seatsurfing/issues/1875)) ([41b9dfd](https://github.com/seatsurfing/seatsurfing/commit/41b9dfd4f92a58e840e94cb565a92823591925ed))


### Bug Fixes

* add spinner to save button on preference dialogs ([#1874](https://github.com/seatsurfing/seatsurfing/issues/1874)) ([be00106](https://github.com/seatsurfing/seatsurfing/commit/be0010611ce622477a0f628fbceadbb0817d5a38))
* deleting location should also delete space approvers and allowed bookers ([#1876](https://github.com/seatsurfing/seatsurfing/issues/1876)) ([057663b](https://github.com/seatsurfing/seatsurfing/commit/057663b58e9559e9e6908a5099be936ad617745b))

## [1.72.0](https://github.com/seatsurfing/seatsurfing/compare/v1.71.1...v1.72.0) (2026-03-19)


### Features

* add finnish translation ([#1870](https://github.com/seatsurfing/seatsurfing/issues/1870)) ([17bcabd](https://github.com/seatsurfing/seatsurfing/commit/17bcabd535b87ee69ea2dbf2d71421967ccda77b))


### Bug Fixes

* add opacity to non-approved bookings ([#1869](https://github.com/seatsurfing/seatsurfing/issues/1869)) ([2a60b59](https://github.com/seatsurfing/seatsurfing/commit/2a60b594c7a9df37259361e2919c416218ea8990))
* **deps:** bump github.com/coocood/freecache from 1.2.5 to 1.2.7 in /server in the minor-and-patch group ([#1871](https://github.com/seatsurfing/seatsurfing/issues/1871)) ([10b55bd](https://github.com/seatsurfing/seatsurfing/commit/10b55bd1bee5dd223d8dfe9cf9481c7ec7cb69c5))
* link labels to form elements ([#1868](https://github.com/seatsurfing/seatsurfing/issues/1868)) ([6fea0ed](https://github.com/seatsurfing/seatsurfing/commit/6fea0edf4d86e4089bbb5ce5c5d23c4769b33399))

## [1.71.1](https://github.com/seatsurfing/seatsurfing/compare/v1.71.0...v1.71.1) (2026-03-19)


### Bug Fixes

* add validation for org settings ([#1867](https://github.com/seatsurfing/seatsurfing/issues/1867)) ([417ccb6](https://github.com/seatsurfing/seatsurfing/commit/417ccb67cde24aaf332175c1a2a45d2b6db31a6d))
* **deps:** bump github.com/lib/pq from 1.11.2 to 1.12.0 in /server in the minor-and-patch group ([#1865](https://github.com/seatsurfing/seatsurfing/issues/1865)) ([a7da098](https://github.com/seatsurfing/seatsurfing/commit/a7da0980f6c9c57b3398f888a0712b09735189bc))
* **deps:** bump the production-dependencies group across 1 directory with 2 updates ([#1863](https://github.com/seatsurfing/seatsurfing/issues/1863)) ([7e57b56](https://github.com/seatsurfing/seatsurfing/commit/7e57b56a0d43802508331eadf2955d0d65151a18))
* fix some english translations ([#1860](https://github.com/seatsurfing/seatsurfing/issues/1860)) ([3c8b041](https://github.com/seatsurfing/seatsurfing/commit/3c8b041a23d40761c92400b839442586c7f01aa5))
* remove unused translation key "mangageOrgHeadline" ([#1862](https://github.com/seatsurfing/seatsurfing/issues/1862)) ([38fba54](https://github.com/seatsurfing/seatsurfing/commit/38fba5491bd3a780e046394b5f10c78a3581631f))

## [1.71.0](https://github.com/seatsurfing/seatsurfing/compare/v1.70.0...v1.71.0) (2026-03-17)


### Features

* show utilization per week/month and add target utilization system setting ([#1857](https://github.com/seatsurfing/seatsurfing/issues/1857)) ([94248ef](https://github.com/seatsurfing/seatsurfing/commit/94248efa5d3aa7f71e9fc9843f4982cecb07340d))


### Bug Fixes

* bind labels to input elements on settings page ([#1858](https://github.com/seatsurfing/seatsurfing/issues/1858)) ([1ce598f](https://github.com/seatsurfing/seatsurfing/commit/1ce598f3fa9eee880d907bef76d8b9969a28f67e))
* **deps:** bump next from 16.1.6 to 16.1.7 in /ui in the production-dependencies group across 1 directory ([#1854](https://github.com/seatsurfing/seatsurfing/issues/1854)) ([b039e53](https://github.com/seatsurfing/seatsurfing/commit/b039e532fb5c43c4a8d6342e4da0e3913866971d))

## [1.70.0](https://github.com/seatsurfing/seatsurfing/compare/v1.69.0...v1.70.0) (2026-03-16)


### Features

* add location filter to utilization view on admin dashboard ([#1850](https://github.com/seatsurfing/seatsurfing/issues/1850)) ([7017df3](https://github.com/seatsurfing/seatsurfing/commit/7017df3c0ba3b8df61c37900ce9b4b8c0fdf4feb))


### Bug Fixes

* **deps:** bump github.com/valkey-io/valkey-go from 1.0.72 to 1.0.73 in /server in the minor-and-patch group ([#1852](https://github.com/seatsurfing/seatsurfing/issues/1852)) ([1b7d543](https://github.com/seatsurfing/seatsurfing/commit/1b7d5436e36ef62d3761c261636fbe1d41696d77))

## [1.69.0](https://github.com/seatsurfing/seatsurfing/compare/v1.68.4...v1.69.0) (2026-03-15)


### Features

* add custom 404 error page ([#1845](https://github.com/seatsurfing/seatsurfing/issues/1845)) ([c42d932](https://github.com/seatsurfing/seatsurfing/commit/c42d9322e6ddea9908893c5640317a79312cc431))
* add properties "enabled" and "require subject" to space list ([#1849](https://github.com/seatsurfing/seatsurfing/issues/1849)) ([2dee90b](https://github.com/seatsurfing/seatsurfing/commit/2dee90b9ff21632eb9d5cc8aa2f704bb9893aa59))


### Bug Fixes

* reset success and error message when changing preferences tabs ([#1847](https://github.com/seatsurfing/seatsurfing/issues/1847)) ([db5f3f2](https://github.com/seatsurfing/seatsurfing/commit/db5f3f22475be9345676791f704db508038df4fb))
* use unicode char for character location state ([#1848](https://github.com/seatsurfing/seatsurfing/issues/1848)) ([51237e9](https://github.com/seatsurfing/seatsurfing/commit/51237e9d252a8de609b51b46fcf4163b50864f10))

## [1.68.4](https://github.com/seatsurfing/seatsurfing/compare/v1.68.3...v1.68.4) (2026-03-14)


### Bug Fixes

* fix form-action CSP ([#1842](https://github.com/seatsurfing/seatsurfing/issues/1842)) ([acefb7b](https://github.com/seatsurfing/seatsurfing/commit/acefb7bef9af134986a71ae7aba035b9dbe22600))

## [1.68.3](https://github.com/seatsurfing/seatsurfing/compare/v1.68.2...v1.68.3) (2026-03-14)


### Bug Fixes

* add CSP header form-action ([#1840](https://github.com/seatsurfing/seatsurfing/issues/1840)) ([f8d1db9](https://github.com/seatsurfing/seatsurfing/commit/f8d1db91ef040e967f193b1eedb603f9a631f6ad))
* **deps:** bump undici from 7.22.0 to 7.24.1 in /ui ([#1838](https://github.com/seatsurfing/seatsurfing/issues/1838)) ([0401678](https://github.com/seatsurfing/seatsurfing/commit/0401678adaf17a60f61f1b53a9e9a974dc17b078))
* show admin username as default when creating new bookings ([#1841](https://github.com/seatsurfing/seatsurfing/issues/1841)) ([df27322](https://github.com/seatsurfing/seatsurfing/commit/df27322e5be375377e2464d05b6b05d1d1de9ef3))

## [1.68.2](https://github.com/seatsurfing/seatsurfing/compare/v1.68.1...v1.68.2) (2026-03-13)


### Bug Fixes

* prevent dir listing when accessing /ui/admin/ ([#1836](https://github.com/seatsurfing/seatsurfing/issues/1836)) ([b0da06a](https://github.com/seatsurfing/seatsurfing/commit/b0da06a88ffb5ce402bff6c17f1092de718aa924))

## [1.68.1](https://github.com/seatsurfing/seatsurfing/compare/v1.68.0...v1.68.1) (2026-03-12)


### Bug Fixes

* **deps:** bump the minor-and-patch group in /server with 2 updates ([#1833](https://github.com/seatsurfing/seatsurfing/issues/1833)) ([92fc21e](https://github.com/seatsurfing/seatsurfing/commit/92fc21e93db61c2eb16f3077b25b713c6da141e2))
* save map/list view state of in browser's localStorage ([#1835](https://github.com/seatsurfing/seatsurfing/issues/1835)) ([54c5144](https://github.com/seatsurfing/seatsurfing/commit/54c51448b7b016093e03bc427488f1741604e9a8))

## [1.68.0](https://github.com/seatsurfing/seatsurfing/compare/v1.67.2...v1.68.0) (2026-03-12)


### Features

* add space attribute "enabled" ([#1825](https://github.com/seatsurfing/seatsurfing/issues/1825)) ([c00b23c](https://github.com/seatsurfing/seatsurfing/commit/c00b23c93f13a7a27d57b54806dc5a92f8b454ee))
* mark preferred location in dropdown ([#1822](https://github.com/seatsurfing/seatsurfing/issues/1822)) ([7491a82](https://github.com/seatsurfing/seatsurfing/commit/7491a82b763cbe79907b028df63932665ecf010a))


### Bug Fixes

* align  admin sidebar logo on different viewports ([#1821](https://github.com/seatsurfing/seatsurfing/issues/1821)) ([591d83c](https://github.com/seatsurfing/seatsurfing/commit/591d83c602ece9a05b24b943790370f93beb9585))
* align booking color labels ([#1823](https://github.com/seatsurfing/seatsurfing/issues/1823)) ([c19876b](https://github.com/seatsurfing/seatsurfing/commit/c19876b6cf3a22b84e3f9eac32aa1b20bb48521e))
* fix some German translations ([#1824](https://github.com/seatsurfing/seatsurfing/issues/1824)) ([abbd580](https://github.com/seatsurfing/seatsurfing/commit/abbd580760c2bdb7121124224350b8c31c3686e9))
* prevent creating bookings in disabled location ([#1826](https://github.com/seatsurfing/seatsurfing/issues/1826)) ([917498e](https://github.com/seatsurfing/seatsurfing/commit/917498e1eb734047ed4dbbe244ebdcba972507e8))
* prevent creating recurring bookings in disabled location ([#1828](https://github.com/seatsurfing/seatsurfing/issues/1828)) ([2667aa9](https://github.com/seatsurfing/seatsurfing/commit/2667aa9d8b7143e4cf07decd72c96e77f9a3abb3))
* use more subtle color for disabled dropdown options ([#1830](https://github.com/seatsurfing/seatsurfing/issues/1830)) ([8c016ad](https://github.com/seatsurfing/seatsurfing/commit/8c016ad0a05e5f1ee11dd30378474499fcc87751))

## [1.67.2](https://github.com/seatsurfing/seatsurfing/compare/v1.67.1...v1.67.2) (2026-03-10)


### Bug Fixes

* **deps:** bump react-rnd from 10.5.2 to 10.5.3 in /ui in the production-dependencies group across 1 directory ([#1819](https://github.com/seatsurfing/seatsurfing/issues/1819)) ([8781ded](https://github.com/seatsurfing/seatsurfing/commit/8781dede7a58e84575316cf840f06a13ed4dc8ce))
* fix setting filter query parameter to "enter_leave" ([#1818](https://github.com/seatsurfing/seatsurfing/issues/1818)) ([313a456](https://github.com/seatsurfing/seatsurfing/commit/313a45614c4c1990150442cc1857766f9122c96e))
* use fixed width for admin sidebar and add tooltips on small viewports ([#1817](https://github.com/seatsurfing/seatsurfing/issues/1817)) ([ed7781b](https://github.com/seatsurfing/seatsurfing/commit/ed7781bbfc1ad95b4170fa945a29c76d201d402e))

## [1.67.1](https://github.com/seatsurfing/seatsurfing/compare/v1.67.0...v1.67.1) (2026-03-10)


### Bug Fixes

* fix this week link on admin dashboard ([#1815](https://github.com/seatsurfing/seatsurfing/issues/1815)) ([b28cff4](https://github.com/seatsurfing/seatsurfing/commit/b28cff4c414229e52c328727c4a0e7cfa045b8cf))

## [1.67.0](https://github.com/seatsurfing/seatsurfing/compare/v1.66.0...v1.67.0) (2026-03-10)


### Features

* add groups to search result and show user first and last name ([#1803](https://github.com/seatsurfing/seatsurfing/issues/1803)) ([ade0000](https://github.com/seatsurfing/seatsurfing/commit/ade0000584212e69effaa1b8c5d726b13b1fee5a))
* add location filter to bookings list in admin ui ([#1811](https://github.com/seatsurfing/seatsurfing/issues/1811)) ([67cbc4c](https://github.com/seatsurfing/seatsurfing/commit/67cbc4cd7deb652386b0fd93fd69a37a528616a4))
* prevent duplicate group names ([#1808](https://github.com/seatsurfing/seatsurfing/issues/1808)) ([1947161](https://github.com/seatsurfing/seatsurfing/commit/1947161a9f33b3eeb6dbe3b4ff51d6fe3a715219))
* show locations for space search results ([#1802](https://github.com/seatsurfing/seatsurfing/issues/1802)) ([9945136](https://github.com/seatsurfing/seatsurfing/commit/994513637a52fc743fc6d4ffba4e711f699e2034))
* show user first and last name for group members ([#1804](https://github.com/seatsurfing/seatsurfing/issues/1804)) ([e83c119](https://github.com/seatsurfing/seatsurfing/commit/e83c119b039cb58307a9b093220cf5cb724372ba))


### Bug Fixes

* **deps:** bump golang.org/x/oauth2 from 0.35.0 to 0.36.0 in /server in the minor-and-patch group ([#1814](https://github.com/seatsurfing/seatsurfing/issues/1814)) ([760f1c1](https://github.com/seatsurfing/seatsurfing/commit/760f1c17571f4efca37245e11b5576595e21d93a))
* fix special chars in search page headline ([#1801](https://github.com/seatsurfing/seatsurfing/issues/1801)) ([c55f125](https://github.com/seatsurfing/seatsurfing/commit/c55f125cf930c0677a8884910113c62ce1654a6a))
* optimize dashboard rendering on small viewports ([#1810](https://github.com/seatsurfing/seatsurfing/issues/1810)) ([4ce0fa1](https://github.com/seatsurfing/seatsurfing/commit/4ce0fa134cf9e1bb41740710d179536531898b2e))
* show username already exists error ([#1806](https://github.com/seatsurfing/seatsurfing/issues/1806)) ([b752a81](https://github.com/seatsurfing/seatsurfing/commit/b752a8194f5160dfba8d2bbab9724096748c5134))

## [1.66.0](https://github.com/seatsurfing/seatsurfing/compare/v1.65.0...v1.66.0) (2026-03-08)


### Features

* prevent recurring password reset requests ([#1799](https://github.com/seatsurfing/seatsurfing/issues/1799)) ([ad49f28](https://github.com/seatsurfing/seatsurfing/commit/ad49f28e370f1993466987185b3bb4fe8e44af2d))

## [1.65.0](https://github.com/seatsurfing/seatsurfing/compare/v1.64.2...v1.65.0) (2026-03-08)


### Features

* show number of search results ([#1797](https://github.com/seatsurfing/seatsurfing/issues/1797)) ([0edf403](https://github.com/seatsurfing/seatsurfing/commit/0edf40366592454bfb58f2f9b88658c906bc7334))


### Bug Fixes

* **deps:** bump library/golang from 1.26.0-bookworm to 1.26.1-bookworm ([#1789](https://github.com/seatsurfing/seatsurfing/issues/1789)) ([536883d](https://github.com/seatsurfing/seatsurfing/commit/536883dee0a6d764dc2a0f5cf6f5f7f4fc696cfa))
* minor typographic fixes ([#1798](https://github.com/seatsurfing/seatsurfing/issues/1798)) ([0c037a4](https://github.com/seatsurfing/seatsurfing/commit/0c037a44d9677c731c33778c454fe1c54accdeb8))
* optimize search query string ([#1796](https://github.com/seatsurfing/seatsurfing/issues/1796)) ([61f1f1e](https://github.com/seatsurfing/seatsurfing/commit/61f1f1e35c640aa18b921f2beb1d4ffc3cd1850f))
* some minor fixes for German e-mail templates ([#1788](https://github.com/seatsurfing/seatsurfing/issues/1788)) ([1c06feb](https://github.com/seatsurfing/seatsurfing/commit/1c06feb9279a3804cbab40c8b82ba564e9777005))

## [1.64.2](https://github.com/seatsurfing/seatsurfing/compare/v1.64.1...v1.64.2) (2026-03-06)


### Bug Fixes

* **deps:** bump react-icons from 5.5.0 to 5.6.0 in /ui in the production-dependencies group across 1 directory ([#1783](https://github.com/seatsurfing/seatsurfing/issues/1783)) ([3625ebc](https://github.com/seatsurfing/seatsurfing/commit/3625ebc238a3086e756713df0ee75a95fcf5623f))
* lines too long error when sending emails via SMTP ([#1786](https://github.com/seatsurfing/seatsurfing/issues/1786)) ([631f394](https://github.com/seatsurfing/seatsurfing/commit/631f3949855bfcde80988a18f81411ea6d804f76))

## [1.64.1](https://github.com/seatsurfing/seatsurfing/compare/v1.64.0...v1.64.1) (2026-03-03)


### Bug Fixes

* **deps:** bump github.com/go-webauthn/webauthn from 0.15.0 to 0.16.0 in /server in the minor-and-patch group ([#1781](https://github.com/seatsurfing/seatsurfing/issues/1781)) ([4a1202c](https://github.com/seatsurfing/seatsurfing/commit/4a1202cdabad95957758470f669d9d8289719bf7))
* error handling if no or own user is set in edit booking page ([#1777](https://github.com/seatsurfing/seatsurfing/issues/1777)) ([032eb73](https://github.com/seatsurfing/seatsurfing/commit/032eb73c968b033adf5f848eadaf3c1e3e5b7575))
* fix field logic errors in edit user page ([#1778](https://github.com/seatsurfing/seatsurfing/issues/1778)) ([fa92b72](https://github.com/seatsurfing/seatsurfing/commit/fa92b7249312ea79ce83eaad1bc208fb6a4f17eb))
* prevent admins from accidentally changing their own role ([#1779](https://github.com/seatsurfing/seatsurfing/issues/1779)) ([d7563df](https://github.com/seatsurfing/seatsurfing/commit/d7563dfbb8645b2d1b7ad4093484a507d6b40d48))
* use AsyncTypeahead user picker on admin booking page ([#1775](https://github.com/seatsurfing/seatsurfing/issues/1775)) ([de845ee](https://github.com/seatsurfing/seatsurfing/commit/de845ee4738f0379c5a081ba4d350868ea4e2c77))

## [1.64.0](https://github.com/seatsurfing/seatsurfing/compare/v1.63.1...v1.64.0) (2026-03-02)


### Features

* find user by firstname and lastname ([#1770](https://github.com/seatsurfing/seatsurfing/issues/1770)) ([d4231a5](https://github.com/seatsurfing/seatsurfing/commit/d4231a5680f3ace21d6d100cef9779defc80fd04))
* show user's firstname and lastname as tooltip in admin bookings UI ([#1773](https://github.com/seatsurfing/seatsurfing/issues/1773)) ([234a20f](https://github.com/seatsurfing/seatsurfing/commit/234a20f13c8ea557072bb53800fff255798c3e06))


### Bug Fixes

* set "current" as default filter in admin bookings ([#1772](https://github.com/seatsurfing/seatsurfing/issues/1772)) ([f2e041c](https://github.com/seatsurfing/seatsurfing/commit/f2e041c8dffb617b0b6082bcefc2caef62f51c90))
* show user's firstname and lastname in picker ([#1769](https://github.com/seatsurfing/seatsurfing/issues/1769)) ([9ca3976](https://github.com/seatsurfing/seatsurfing/commit/9ca3976acd63d3ff4a95b4d53514d7e72c73ab41))
* use proper "…"-sign ([#1774](https://github.com/seatsurfing/seatsurfing/issues/1774)) ([2e31ab7](https://github.com/seatsurfing/seatsurfing/commit/2e31ab73bb300cf54f926842aafd2b52c4ac82f4))

## [1.63.1](https://github.com/seatsurfing/seatsurfing/compare/v1.63.0...v1.63.1) (2026-03-01)


### Bug Fixes

* do not update inputs if dates remain unchanged ([#1766](https://github.com/seatsurfing/seatsurfing/issues/1766)) ([1bb60d6](https://github.com/seatsurfing/seatsurfing/commit/1bb60d6c20f6e83efbabdc4adc8b99cc8dd7ef1b))

## [1.63.0](https://github.com/seatsurfing/seatsurfing/compare/v1.62.2...v1.63.0) (2026-03-01)


### Features

* redesign time selection ([#1764](https://github.com/seatsurfing/seatsurfing/issues/1764)) ([92961a9](https://github.com/seatsurfing/seatsurfing/commit/92961a97788406d78bc6c044dad8a86281d5acbf))
* show max. concurrent bookings in location detail popup ([#1759](https://github.com/seatsurfing/seatsurfing/issues/1759)) ([188e6d5](https://github.com/seatsurfing/seatsurfing/commit/188e6d560e052498372e87d588b94b47bca7eb08))


### Bug Fixes

* do not toggle "show map" label in search ([#1761](https://github.com/seatsurfing/seatsurfing/issues/1761)) ([72770f3](https://github.com/seatsurfing/seatsurfing/commit/72770f3a7c4ba9eeca8066602b2e17ff305cc397))
* fix error "ReferenceError: window is not defined" when running in SSR ([#1760](https://github.com/seatsurfing/seatsurfing/issues/1760)) ([024d997](https://github.com/seatsurfing/seatsurfing/commit/024d997800e14f7749b2e0410c51d7ea37a57039))
* show times for multi day events ([#1765](https://github.com/seatsurfing/seatsurfing/issues/1765)) ([a309f91](https://github.com/seatsurfing/seatsurfing/commit/a309f91996c9aca79f6e622a50c32f646d332c00))

## [1.62.2](https://github.com/seatsurfing/seatsurfing/compare/v1.62.1...v1.62.2) (2026-02-28)


### Bug Fixes

* if an org has multiple domains, allow passkeys registration on primary domain only ([#1758](https://github.com/seatsurfing/seatsurfing/issues/1758)) ([00ec3c9](https://github.com/seatsurfing/seatsurfing/commit/00ec3c9d47a6ab74ab13267ec6c5eabe09ef1de0))
* improve Passkey registration ([#1756](https://github.com/seatsurfing/seatsurfing/issues/1756)) ([fba8569](https://github.com/seatsurfing/seatsurfing/commit/fba85693f91de8b9eb5a1f499eb39bae742ffc21))

## [1.62.1](https://github.com/seatsurfing/seatsurfing/compare/v1.62.0...v1.62.1) (2026-02-27)


### Bug Fixes

* fix copying username to clipboard ([#1751](https://github.com/seatsurfing/seatsurfing/issues/1751)) ([c2def02](https://github.com/seatsurfing/seatsurfing/commit/c2def02513530b58caf5d1e0589d8acf848a15f5))
* use proper dimension x ([#1752](https://github.com/seatsurfing/seatsurfing/issues/1752)) ([a862350](https://github.com/seatsurfing/seatsurfing/commit/a862350a120a4e02503237b0f7d2dc06eb76cf08))

## [1.62.0](https://github.com/seatsurfing/seatsurfing/compare/v1.61.0...v1.62.0) (2026-02-27)


### Features

* encourage users to set up a second factor ([#1747](https://github.com/seatsurfing/seatsurfing/issues/1747)) ([d48c997](https://github.com/seatsurfing/seatsurfing/commit/d48c997500c15fa67733ba1e9110d86b1364af5c))


### Bug Fixes

* **deps:** bump minimatch in /ui ([#1748](https://github.com/seatsurfing/seatsurfing/issues/1748)) ([884173d](https://github.com/seatsurfing/seatsurfing/commit/884173db12f2c75bb9d706e0b64c630b29bf8956))
* **deps:** bump rollup from 4.57.1 to 4.59.0 in /ui ([#1745](https://github.com/seatsurfing/seatsurfing/issues/1745)) ([908bc56](https://github.com/seatsurfing/seatsurfing/commit/908bc560af854f059a49c861d442ee98bce68fd2))
* update some German translations ([#1740](https://github.com/seatsurfing/seatsurfing/issues/1740)) ([9c8044f](https://github.com/seatsurfing/seatsurfing/commit/9c8044f24705471ed23d6cd733db34f6a08f0f5a))

## [1.61.0](https://github.com/seatsurfing/seatsurfing/compare/v1.60.0...v1.61.0) (2026-02-23)


### Features

* add admin-option to reset MFA for a user ([#1736](https://github.com/seatsurfing/seatsurfing/issues/1736)) ([76c91c5](https://github.com/seatsurfing/seatsurfing/commit/76c91c5cf93e62f7d0e97618db1894eff941cba0))


### Bug Fixes

* remove "TOTP" phrase from enforce MFA option as a passkey is als… ([#1734](https://github.com/seatsurfing/seatsurfing/issues/1734)) ([5173c50](https://github.com/seatsurfing/seatsurfing/commit/5173c508197015f61afe13e682d737dcd681f49d))

## [1.60.0](https://github.com/seatsurfing/seatsurfing/compare/v1.59.0...v1.60.0) (2026-02-21)


### Features

* add support for Passkeys / WebAuthn ([#1731](https://github.com/seatsurfing/seatsurfing/issues/1731)) ([34f0265](https://github.com/seatsurfing/seatsurfing/commit/34f0265d8fb88518cfa16b2257da95c7fc88162e))


### Bug Fixes

* encode UTF-8 characters in mail subjects ([#1733](https://github.com/seatsurfing/seatsurfing/issues/1733)) ([df1e613](https://github.com/seatsurfing/seatsurfing/commit/df1e613ff98c632c44920b1e899f4f62f276e9a2))
* improve TOTP options code readability ([#1729](https://github.com/seatsurfing/seatsurfing/issues/1729)) ([83d2a57](https://github.com/seatsurfing/seatsurfing/commit/83d2a57beeae34efefd5047435f2011d3acd20f5))

## [1.59.0](https://github.com/seatsurfing/seatsurfing/compare/v1.58.0...v1.59.0) (2026-02-18)


### Features

* add TOTP support ([#1717](https://github.com/seatsurfing/seatsurfing/issues/1717)) ([ed686a1](https://github.com/seatsurfing/seatsurfing/commit/ed686a1ca62959d1df27ffd004393d501bf1abbf))
* improved user onboarding ([#1718](https://github.com/seatsurfing/seatsurfing/issues/1718)) ([2368371](https://github.com/seatsurfing/seatsurfing/commit/2368371ff1c64fa2025dcad6a32ff2e43fe53dbc))


### Bug Fixes

* add browser console logging if localStorage access fails ([#1726](https://github.com/seatsurfing/seatsurfing/issues/1726)) ([c237587](https://github.com/seatsurfing/seatsurfing/commit/c237587d88cf5fcd362388b9d6a8baaaf8cbdb02))
* add rel="noopener noreferrer" to all target="_blank" links ([#1725](https://github.com/seatsurfing/seatsurfing/issues/1725)) ([476c45e](https://github.com/seatsurfing/seatsurfing/commit/476c45e72501c28647cd8e3501a9c299f09e1d8b))
* **deps:** bump github.com/valkey-io/valkey-go from 1.0.71 to 1.0.72 in /server in the minor-and-patch group ([#1723](https://github.com/seatsurfing/seatsurfing/issues/1723)) ([a43a66c](https://github.com/seatsurfing/seatsurfing/commit/a43a66c4b918200780c4f1c9e2639f24b34bdc58))
* optimize credentials handling in frontend ([#1724](https://github.com/seatsurfing/seatsurfing/issues/1724)) ([f8991f1](https://github.com/seatsurfing/seatsurfing/commit/f8991f1b6c7d540c1a28bae83c948c8a20ed4394))
* use expiry from access token ([#1727](https://github.com/seatsurfing/seatsurfing/issues/1727)) ([112472c](https://github.com/seatsurfing/seatsurfing/commit/112472c1447b3d739ca7ba6fd24a141bc7984083))

## [1.58.0](https://github.com/seatsurfing/seatsurfing/compare/v1.57.7...v1.58.0) (2026-02-11)


### Features

* introduce session id to improve security ([#1703](https://github.com/seatsurfing/seatsurfing/issues/1703)) ([02035bb](https://github.com/seatsurfing/seatsurfing/commit/02035bb4f53c80ad5bdff40d87d1c1b371d12747))

## [1.57.7](https://github.com/seatsurfing/seatsurfing/compare/v1.57.6...v1.57.7) (2026-02-11)


### Bug Fixes

* **deps:** bump golang.org/x/oauth2 from 0.34.0 to 0.35.0 in /server ([#1707](https://github.com/seatsurfing/seatsurfing/issues/1707)) ([0453fec](https://github.com/seatsurfing/seatsurfing/commit/0453fec85ed2a61d24cafe75d163913e3541aad0))
* **deps:** bump library/golang from 1.25.6-bookworm to 1.25.7-bookworm ([#1704](https://github.com/seatsurfing/seatsurfing/issues/1704)) ([3c7ca70](https://github.com/seatsurfing/seatsurfing/commit/3c7ca7064fd7f17b5efe18ab9d020fb2941b62fe))
* **deps:** bump library/golang from 1.25.7-bookworm to 1.26.0-bookworm ([#1714](https://github.com/seatsurfing/seatsurfing/issues/1714)) ([e23bcb3](https://github.com/seatsurfing/seatsurfing/commit/e23bcb3af6dfc31ef60970f1698de62f7acba273))
* **deps:** bump the minor-and-patch group in /server with 3 updates ([#1710](https://github.com/seatsurfing/seatsurfing/issues/1710)) ([3406453](https://github.com/seatsurfing/seatsurfing/commit/34064534ee3a03f438d20dd6642e552c4b872d39))
* trigger timer on server startup ([#1713](https://github.com/seatsurfing/seatsurfing/issues/1713)) ([e656d9c](https://github.com/seatsurfing/seatsurfing/commit/e656d9c93087c98334ca453321754d6ef2492a60))

## [1.57.6](https://github.com/seatsurfing/seatsurfing/compare/v1.57.5...v1.57.6) (2026-02-06)


### Bug Fixes

* add translation for confirm delete _your_ booking ([#1700](https://github.com/seatsurfing/seatsurfing/issues/1700)) ([7c82eb3](https://github.com/seatsurfing/seatsurfing/commit/7c82eb32f97b4d56d1a4853973c856445038027e))
* missing placeholder in delete booking confirm window ([#1698](https://github.com/seatsurfing/seatsurfing/issues/1698)) ([599002d](https://github.com/seatsurfing/seatsurfing/commit/599002dfdb32a63830a8040430939af02befbf6b))

## [1.57.5](https://github.com/seatsurfing/seatsurfing/compare/v1.57.4...v1.57.5) (2026-02-05)


### Bug Fixes

* current day now selectable in search box ([#1692](https://github.com/seatsurfing/seatsurfing/issues/1692)) ([73544b0](https://github.com/seatsurfing/seatsurfing/commit/73544b00fc28af9cdaa6262bfd9d84a85ceafb1a))

## [1.57.4](https://github.com/seatsurfing/seatsurfing/compare/v1.57.3...v1.57.4) (2026-02-04)


### Bug Fixes

* fix header "X-Content-Type-Options" ([#1689](https://github.com/seatsurfing/seatsurfing/issues/1689)) ([8fcf784](https://github.com/seatsurfing/seatsurfing/commit/8fcf784108bf9222f8a488a7bfe89f982d729915))

## [1.57.3](https://github.com/seatsurfing/seatsurfing/compare/v1.57.2...v1.57.3) (2026-02-04)


### Bug Fixes

* add some security related HTTP headers ([#1680](https://github.com/seatsurfing/seatsurfing/issues/1680)) ([2046d4a](https://github.com/seatsurfing/seatsurfing/commit/2046d4a08c6276fca9c543ce68ed0d685736fe79))
* fix timezone issues in calender view ([#1686](https://github.com/seatsurfing/seatsurfing/issues/1686)) ([77510c2](https://github.com/seatsurfing/seatsurfing/commit/77510c228f4874aa279dcb2995d3d58b672fde36))

## [1.57.2](https://github.com/seatsurfing/seatsurfing/compare/v1.57.1...v1.57.2) (2026-02-03)


### Bug Fixes

* do not redirect non-admin users to admin pages after login ([#1683](https://github.com/seatsurfing/seatsurfing/issues/1683)) ([0b037f5](https://github.com/seatsurfing/seatsurfing/commit/0b037f5ed650a0a85ff8cfa378e3eba0827a9a0d))
* prevent open redirect after login ([#1681](https://github.com/seatsurfing/seatsurfing/issues/1681)) ([0b88f2f](https://github.com/seatsurfing/seatsurfing/commit/0b88f2f9c78b29febeee09e3c53d83b1df2903d0))

## [1.57.1](https://github.com/seatsurfing/seatsurfing/compare/v1.57.0...v1.57.1) (2026-02-01)


### Bug Fixes

* add payload validations ([#1678](https://github.com/seatsurfing/seatsurfing/issues/1678)) ([665a3eb](https://github.com/seatsurfing/seatsurfing/commit/665a3ebcae421111c570a7916561480ba60e391a))

## [1.57.0](https://github.com/seatsurfing/seatsurfing/compare/v1.56.0...v1.57.0) (2026-02-01)


### Features

* add org setting for user's default mail notification setting ([#1673](https://github.com/seatsurfing/seatsurfing/issues/1673)) ([76a4c49](https://github.com/seatsurfing/seatsurfing/commit/76a4c49fbfc18763e88d75560da8fe4021f90f10))


### Bug Fixes

* add param length validation to sendmail ([#1677](https://github.com/seatsurfing/seatsurfing/issues/1677)) ([a573f5a](https://github.com/seatsurfing/seatsurfing/commit/a573f5a6ab655aa551ddb53abdb6bfec068f9f72))
* fix current time in booking calendar ([#1676](https://github.com/seatsurfing/seatsurfing/issues/1676)) ([339d2ed](https://github.com/seatsurfing/seatsurfing/commit/339d2ed99c8e10b19d6c1904ca1528f7df7f2916))
* validate and sanitize parameters when sending emails ([#1675](https://github.com/seatsurfing/seatsurfing/issues/1675)) ([a1ac095](https://github.com/seatsurfing/seatsurfing/commit/a1ac095bd8e48190244ed670f4abc50835e52487))

## [1.56.0](https://github.com/seatsurfing/seatsurfing/compare/v1.55.0...v1.56.0) (2026-01-30)


### Features

* replace last week by current booking stats in admin dashboard ([#1670](https://github.com/seatsurfing/seatsurfing/issues/1670)) ([e5b7b96](https://github.com/seatsurfing/seatsurfing/commit/e5b7b968cc2f8612c05fd69f90befe2ce68f04aa))


### Bug Fixes

* remove unused translations ([#1671](https://github.com/seatsurfing/seatsurfing/issues/1671)) ([f078dfb](https://github.com/seatsurfing/seatsurfing/commit/f078dfbfb2ba80706ccf934d231c908662ad213e))

## [1.55.0](https://github.com/seatsurfing/seatsurfing/compare/v1.54.0...v1.55.0) (2026-01-29)


### Features

* add user filter to admin booking UI ([#1665](https://github.com/seatsurfing/seatsurfing/issues/1665)) ([959e195](https://github.com/seatsurfing/seatsurfing/commit/959e19536e2bed6ef80b9665da5285ee906085dc))


### Bug Fixes

* **deps:** bump github.com/golang-jwt/jwt/v5 from 5.3.0 to 5.3.1 in /server ([#1667](https://github.com/seatsurfing/seatsurfing/issues/1667)) ([42f1d08](https://github.com/seatsurfing/seatsurfing/commit/42f1d0884891c902cb3feca5aed7da947fa2a1ae))
* **deps:** bump github.com/lib/pq from 1.10.9 to 1.11.1 in /server ([#1666](https://github.com/seatsurfing/seatsurfing/issues/1666)) ([78885b9](https://github.com/seatsurfing/seatsurfing/commit/78885b9db433f1a051562aa955d25d4ee0d7e3db))
* **deps:** bump github.com/valkey-io/valkey-go from 1.0.70 to 1.0.71 in /server ([#1668](https://github.com/seatsurfing/seatsurfing/issues/1668)) ([9b97ee1](https://github.com/seatsurfing/seatsurfing/commit/9b97ee14ce39d42c40bfa11ff0a3de397457056c))

## [1.54.0](https://github.com/seatsurfing/seatsurfing/compare/v1.53.6...v1.54.0) (2026-01-28)


### Features

* add filter "Today" in admin booking UI ([#1664](https://github.com/seatsurfing/seatsurfing/issues/1664)) ([29e7bcc](https://github.com/seatsurfing/seatsurfing/commit/29e7bcc029f5ff3523aa6b28c14c655b4895b6bb))
* per-user rate limits ([#1602](https://github.com/seatsurfing/seatsurfing/issues/1602)) ([f16421a](https://github.com/seatsurfing/seatsurfing/commit/f16421a2c6a9e4ffb4feb01753f600417737e731))


### Bug Fixes

* add username in booking UI navigation ([#1655](https://github.com/seatsurfing/seatsurfing/issues/1655)) ([9eed4c4](https://github.com/seatsurfing/seatsurfing/commit/9eed4c4a149fc5749ed5c28bbdb3400bc9b58401))
* **deps:** bump eslint-config-next from 16.1.4 to 16.1.5 in /ui ([#1653](https://github.com/seatsurfing/seatsurfing/issues/1653)) ([b02f69e](https://github.com/seatsurfing/seatsurfing/commit/b02f69e8f44d4eb0ae9838ecc9e56ccaa586bccf))
* **deps:** bump eslint-config-next from 16.1.5 to 16.1.6 in /ui ([#1657](https://github.com/seatsurfing/seatsurfing/issues/1657)) ([f85d1fc](https://github.com/seatsurfing/seatsurfing/commit/f85d1fcbbf0657054384c344f31266108ebafb6d))
* **deps:** bump next from 16.1.4 to 16.1.5 in /ui ([#1652](https://github.com/seatsurfing/seatsurfing/issues/1652)) ([b7b2cb6](https://github.com/seatsurfing/seatsurfing/commit/b7b2cb63b03ef75aa0ad3af1f715979b2f7c11f8))
* **deps:** bump next from 16.1.5 to 16.1.6 in /ui in the production-dependencies group across 1 directory ([#1661](https://github.com/seatsurfing/seatsurfing/issues/1661)) ([50cdaab](https://github.com/seatsurfing/seatsurfing/commit/50cdaaba4af96342d8a087de984e3290e1ca2a85))
* **deps:** bump react-dom from 19.2.3 to 19.2.4 in /ui ([#1651](https://github.com/seatsurfing/seatsurfing/issues/1651)) ([87a6931](https://github.com/seatsurfing/seatsurfing/commit/87a6931ac7f73abacdf528b32833377aa55b76ae))
* update react to 19.2.4 and pin versions of all NPM packages ([#1658](https://github.com/seatsurfing/seatsurfing/issues/1658)) ([201e671](https://github.com/seatsurfing/seatsurfing/commit/201e67101daeedf2c7ab47643ac888c773e16102))

## [1.53.6](https://github.com/seatsurfing/seatsurfing/compare/v1.53.5...v1.53.6) (2026-01-25)


### Bug Fixes

* remove update check in cloud hosting ([#1648](https://github.com/seatsurfing/seatsurfing/issues/1648)) ([9df158e](https://github.com/seatsurfing/seatsurfing/commit/9df158ed3ad7197e79fbadf2922c0d1f0a2d2a30))
* update mobile-web-app-capable meta tag ([#1647](https://github.com/seatsurfing/seatsurfing/issues/1647)) ([ef406d6](https://github.com/seatsurfing/seatsurfing/commit/ef406d6b6815f4949f783a804237fb179db56a81))

## [1.53.5](https://github.com/seatsurfing/seatsurfing/compare/v1.53.4...v1.53.5) (2026-01-23)


### Bug Fixes

* **deps:** bump @playwright/test from 1.57.0 to 1.58.0 in /e2e ([#1644](https://github.com/seatsurfing/seatsurfing/issues/1644)) ([7d9eadc](https://github.com/seatsurfing/seatsurfing/commit/7d9eadcc5843ac97513241ef3d2f53444b342cda))
* keycloak OIDC template defaults ([#1641](https://github.com/seatsurfing/seatsurfing/issues/1641)) ([a9738c7](https://github.com/seatsurfing/seatsurfing/commit/a9738c7b56e7c5b8c3fc06289e04be6ba4f108de))
* sample map is created with scale 0.0 instead of 1.0 ([#1645](https://github.com/seatsurfing/seatsurfing/issues/1645)) ([7206283](https://github.com/seatsurfing/seatsurfing/commit/7206283972ebec062460f0e5d7ae3690657a75cd))

## [1.53.4](https://github.com/seatsurfing/seatsurfing/compare/v1.53.3...v1.53.4) (2026-01-22)


### Bug Fixes

* **deps:** bump @types/node from 25.0.9 to 25.0.10 in /e2e ([#1635](https://github.com/seatsurfing/seatsurfing/issues/1635)) ([e730632](https://github.com/seatsurfing/seatsurfing/commit/e7306329f5a429b6d8e5d2b7b87c6d946b2ee6df))
* **deps:** bump @types/node from 25.0.9 to 25.0.10 in /ui ([#1636](https://github.com/seatsurfing/seatsurfing/issues/1636)) ([e35cd6a](https://github.com/seatsurfing/seatsurfing/commit/e35cd6a3a40a63baafd6ef3649c9580505768ff7))
* **deps:** bump lodash from 4.17.21 to 4.17.23 in /ui ([#1632](https://github.com/seatsurfing/seatsurfing/issues/1632)) ([7ba0e72](https://github.com/seatsurfing/seatsurfing/commit/7ba0e720bd7a97807c2d2c079fd1ec57f01ff096))
* **deps:** bump lodash-es from 4.17.22 to 4.17.23 in /ui ([#1631](https://github.com/seatsurfing/seatsurfing/issues/1631)) ([a732e13](https://github.com/seatsurfing/seatsurfing/commit/a732e13cefc4d005992dd861b8dcbb2a5ea0d6af))
* **deps:** bump prettier from 3.8.0 to 3.8.1 in /ui ([#1630](https://github.com/seatsurfing/seatsurfing/issues/1630)) ([05fffdd](https://github.com/seatsurfing/seatsurfing/commit/05fffdd5a629372d276662aa2ded245995541f80))
* escape incoming strings ([#1637](https://github.com/seatsurfing/seatsurfing/issues/1637)) ([a22e973](https://github.com/seatsurfing/seatsurfing/commit/a22e97380c17b777b65072eb5915a3e5503f6fb6))
* focus escaping on mail variables ([#1640](https://github.com/seatsurfing/seatsurfing/issues/1640)) ([096c89d](https://github.com/seatsurfing/seatsurfing/commit/096c89dcd2cf40e8679559ec857cdf6613fdf42d))
* remove obsolete fields ([#1639](https://github.com/seatsurfing/seatsurfing/issues/1639)) ([1bd2ea3](https://github.com/seatsurfing/seatsurfing/commit/1bd2ea35095dce5ead3e137aa48f09a00c2d0548))

## [1.53.3](https://github.com/seatsurfing/seatsurfing/compare/v1.53.2...v1.53.3) (2026-01-20)


### Bug Fixes

* **deps:** bump @types/node from 25.0.3 to 25.0.9 in /e2e ([#1616](https://github.com/seatsurfing/seatsurfing/issues/1616)) ([8904ce8](https://github.com/seatsurfing/seatsurfing/commit/8904ce838e2b8534ca71eb84288a98d794c3465a))
* **deps:** bump @types/node from 25.0.3 to 25.0.9 in /ui ([#1619](https://github.com/seatsurfing/seatsurfing/issues/1619)) ([2e2638a](https://github.com/seatsurfing/seatsurfing/commit/2e2638a8a801c947e89f71603d3096e060b38e67))
* **deps:** bump eslint-config-next from 16.1.1 to 16.1.4 in /ui ([#1626](https://github.com/seatsurfing/seatsurfing/issues/1626)) ([1df47d6](https://github.com/seatsurfing/seatsurfing/commit/1df47d6998751625bc48b2dce368765c0e349f08))
* **deps:** bump library/golang from 1.25.5-bookworm to 1.25.6-bookworm ([#1625](https://github.com/seatsurfing/seatsurfing/issues/1625)) ([283635c](https://github.com/seatsurfing/seatsurfing/commit/283635c7ce3750c0a2b92f27a3cdcdaf3da6a05b))
* **deps:** bump next to 16.1.4 and react to 19.2.3 ([#1629](https://github.com/seatsurfing/seatsurfing/issues/1629)) ([a081d7b](https://github.com/seatsurfing/seatsurfing/commit/a081d7ba28b7abc1b2ebafe6c719530a51a87079))
* **deps:** bump prettier from 3.7.4 to 3.8.0 in /ui ([#1617](https://github.com/seatsurfing/seatsurfing/issues/1617)) ([e2a76e9](https://github.com/seatsurfing/seatsurfing/commit/e2a76e9f521748299b16783c4c7e61ad00189512))

## [1.53.2](https://github.com/seatsurfing/seatsurfing/compare/v1.53.1...v1.53.2) (2026-01-13)


### Bug Fixes

* **deps:** bump golang.org/x/crypto from 0.46.0 to 0.47.0 in /server ([#1610](https://github.com/seatsurfing/seatsurfing/issues/1610)) ([e3858dd](https://github.com/seatsurfing/seatsurfing/commit/e3858ddbec73d4ba9f1fd7f817255695716641bf))
* disable VAT VIES check due to unreliable servers ([#1613](https://github.com/seatsurfing/seatsurfing/issues/1613)) ([05d49ef](https://github.com/seatsurfing/seatsurfing/commit/05d49efab70a9511b2d38d47b7e9ac3c8e23dadc))

## [1.53.1](https://github.com/seatsurfing/seatsurfing/compare/v1.53.0...v1.53.1) (2026-01-12)


### Bug Fixes

* improve country selection, add VAT ID validation and add company name ([#1606](https://github.com/seatsurfing/seatsurfing/issues/1606)) ([dcffd5f](https://github.com/seatsurfing/seatsurfing/commit/dcffd5f6a85245912868ad2a485d3a9c54b8c390))

## [1.53.0](https://github.com/seatsurfing/seatsurfing/compare/v1.52.2...v1.53.0) (2026-01-11)


### Features

* add optional organization address ([#1603](https://github.com/seatsurfing/seatsurfing/issues/1603)) ([8a5d1ca](https://github.com/seatsurfing/seatsurfing/commit/8a5d1caa8a1cc522c351bf3d3fa9a31f160d5453))

## [1.52.2](https://github.com/seatsurfing/seatsurfing/compare/v1.52.1...v1.52.2) (2026-01-09)


### Bug Fixes

* made CORS header configurable ([#1599](https://github.com/seatsurfing/seatsurfing/issues/1599)) ([393d557](https://github.com/seatsurfing/seatsurfing/commit/393d55761f38f284016f124616a81a415f3dc880))

## [1.52.1](https://github.com/seatsurfing/seatsurfing/compare/v1.52.0...v1.52.1) (2026-01-07)


### Bug Fixes

* improve access control checks ([#1597](https://github.com/seatsurfing/seatsurfing/issues/1597)) ([f5dd021](https://github.com/seatsurfing/seatsurfing/commit/f5dd021361db3556d4620e5368f417990e7d2aee))
* improve JWT handling ([#1595](https://github.com/seatsurfing/seatsurfing/issues/1595)) ([b7b04ac](https://github.com/seatsurfing/seatsurfing/commit/b7b04aca0e6e04816a08369cd83780984f31ea88))

## [1.52.0](https://github.com/seatsurfing/seatsurfing/compare/v1.51.0...v1.52.0) (2026-01-04)


### Features

* add ability to scale floor plans ([#1594](https://github.com/seatsurfing/seatsurfing/issues/1594)) ([e49a0d6](https://github.com/seatsurfing/seatsurfing/commit/e49a0d67a209344c660097b01269103411d2b636))
* support SVG floor plans ([#1593](https://github.com/seatsurfing/seatsurfing/issues/1593)) ([01ebf46](https://github.com/seatsurfing/seatsurfing/commit/01ebf462c671a54aabe5e3cf01af5902ec8f02ba))


### Bug Fixes

* **deps:** bump github.com/valkey-io/valkey-go from 1.0.69 to 1.0.70 in /server ([#1590](https://github.com/seatsurfing/seatsurfing/issues/1590)) ([5d84e69](https://github.com/seatsurfing/seatsurfing/commit/5d84e69255ebcc00037e0017c5411655ae980a8c))
* persist current booking filter in URL ([#1591](https://github.com/seatsurfing/seatsurfing/issues/1591)) ([1d822b8](https://github.com/seatsurfing/seatsurfing/commit/1d822b84c0470adce1b1472929a85f3b5025b197))

## [1.51.0](https://github.com/seatsurfing/seatsurfing/compare/v1.50.2...v1.51.0) (2025-12-30)


### Features

* add calender view to "my bookings" ([#1583](https://github.com/seatsurfing/seatsurfing/issues/1583)) ([2544ae5](https://github.com/seatsurfing/seatsurfing/commit/2544ae54220b0a7a0746fa6a7b9d376f512b5a4d))
* add confirmation mail for org deletion ([#1587](https://github.com/seatsurfing/seatsurfing/issues/1587)) ([9fcaab9](https://github.com/seatsurfing/seatsurfing/commit/9fcaab98db416f04077c8d9f7c3581d19c42e34c))
* add current filter to admin booking UI ([#1589](https://github.com/seatsurfing/seatsurfing/issues/1589)) ([5b1bcc4](https://github.com/seatsurfing/seatsurfing/commit/5b1bcc4f159a3e689b4071e0bff8e7f683d07fd7))
* improved date/time picker based on Flatpickr ([#1582](https://github.com/seatsurfing/seatsurfing/issues/1582)) ([3ef3722](https://github.com/seatsurfing/seatsurfing/commit/3ef3722694d52e5a883658b6179f558dabc87d9a))


### Bug Fixes

* **deps:** bump excellentexport from 3.9.10 to 3.9.11 in /ui ([#1584](https://github.com/seatsurfing/seatsurfing/issues/1584)) ([436f236](https://github.com/seatsurfing/seatsurfing/commit/436f236cc19fc51acc772ed25482834830e88d33))
* fix panic if user or org is deleted but bearer token is still valid ([#1588](https://github.com/seatsurfing/seatsurfing/issues/1588)) ([70bbbe5](https://github.com/seatsurfing/seatsurfing/commit/70bbbe59d15667412e7d23098e0879395dd198f1))
* show org language and primary contact infos on admin settings page ([#1586](https://github.com/seatsurfing/seatsurfing/issues/1586)) ([14a758d](https://github.com/seatsurfing/seatsurfing/commit/14a758da63d20c0e5975dbc7e7321a1aed74a2e7))

## [1.50.2](https://github.com/seatsurfing/seatsurfing/compare/v1.50.1...v1.50.2) (2025-12-25)


### Bug Fixes

* fix non German translation for required booking subject setting ([#1579](https://github.com/seatsurfing/seatsurfing/issues/1579)) ([0f2b641](https://github.com/seatsurfing/seatsurfing/commit/0f2b64149ed01aabae7cdeca90a3e2ff2f73edc5))
* improve recipient name in emails ([#1581](https://github.com/seatsurfing/seatsurfing/issues/1581)) ([a6495ad](https://github.com/seatsurfing/seatsurfing/commit/a6495ad6fff03711a7d0d2eb55b993bb9ac6b3be))

## [1.50.1](https://github.com/seatsurfing/seatsurfing/compare/v1.50.0...v1.50.1) (2025-12-25)


### Bug Fixes

* mail log callback not invoked when using ACS ([#1577](https://github.com/seatsurfing/seatsurfing/issues/1577)) ([0092313](https://github.com/seatsurfing/seatsurfing/commit/0092313e5fc32728088f58ae82e172a1cba4880f))

## [1.50.0](https://github.com/seatsurfing/seatsurfing/compare/v1.49.2...v1.50.0) (2025-12-25)


### Features

* add mail log ([#1571](https://github.com/seatsurfing/seatsurfing/issues/1571)) ([a32bf23](https://github.com/seatsurfing/seatsurfing/commit/a32bf23de2c18c85a0d8222b9ed0ad9191395d41))
* add setting to enable/disable recurring bookings ([#1570](https://github.com/seatsurfing/seatsurfing/issues/1570)) ([698e345](https://github.com/seatsurfing/seatsurfing/commit/698e345be2eba90c53976201c7ce3235f66cadf3))
* configurable subject behaviour ([#1567](https://github.com/seatsurfing/seatsurfing/issues/1567)) ([6d0da2f](https://github.com/seatsurfing/seatsurfing/commit/6d0da2ffb00dfdcfb754016afa3161472290c5a3))
* optional booking approver notifications ([#1573](https://github.com/seatsurfing/seatsurfing/issues/1573)) ([e1a8f59](https://github.com/seatsurfing/seatsurfing/commit/e1a8f591ab704f3df1f64b78752a50f6de66d702))


### Bug Fixes

* add error code if booking is in the past ([#1566](https://github.com/seatsurfing/seatsurfing/issues/1566)) ([a6ccdf2](https://github.com/seatsurfing/seatsurfing/commit/a6ccdf2ed34e60f087610db01c78fbf0bae50fa4))
* anonymize mail log on org delete ([#1575](https://github.com/seatsurfing/seatsurfing/issues/1575)) ([0585f45](https://github.com/seatsurfing/seatsurfing/commit/0585f4527d691db346ecd5ff8d01635f9361bea0))
* **deps:** bump eslint-config-next from 16.1.0 to 16.1.1 in /ui ([#1565](https://github.com/seatsurfing/seatsurfing/issues/1565)) ([976020c](https://github.com/seatsurfing/seatsurfing/commit/976020ccdd985c6f343db263f690510e9f33bebf))
* **deps:** bump next from 16.1.0 to 16.1.1 in /ui ([#1564](https://github.com/seatsurfing/seatsurfing/issues/1564)) ([4eb0bfb](https://github.com/seatsurfing/seatsurfing/commit/4eb0bfbd06cc10e1b1dfa2558c993affbf57e1bb))
* do not show "enter in future" error in booking interface for today ([#1568](https://github.com/seatsurfing/seatsurfing/issues/1568)) ([a048640](https://github.com/seatsurfing/seatsurfing/commit/a048640f4ead4791ea4b71799898255f3d9d77c0))
* expand navigation on viewport "large" ([#1563](https://github.com/seatsurfing/seatsurfing/issues/1563)) ([441ca04](https://github.com/seatsurfing/seatsurfing/commit/441ca04503d214dcaf9806c3a9806b09d0c3969e))
* fix element for "cancel all upcoming events" container ([#1561](https://github.com/seatsurfing/seatsurfing/issues/1561)) ([97b3d00](https://github.com/seatsurfing/seatsurfing/commit/97b3d00b5ba1b306cc79a9202016deb5fe145c63))
* move "booking colors" to separate preference tab ([#1560](https://github.com/seatsurfing/seatsurfing/issues/1560)) ([9383a24](https://github.com/seatsurfing/seatsurfing/commit/9383a24cc6bbef429e2014a1ebc5375d7144f00b))
* unify "Du", "Deine" ... in german translation ([#1574](https://github.com/seatsurfing/seatsurfing/issues/1574)) ([7eddc7f](https://github.com/seatsurfing/seatsurfing/commit/7eddc7f5797190a118e52ef84b0009509459922c))
* update translations for bookings subject setting ([#1572](https://github.com/seatsurfing/seatsurfing/issues/1572)) ([1f4d52b](https://github.com/seatsurfing/seatsurfing/commit/1f4d52be7d24fd38d3de728c9a88752c14d1068b))

## [1.49.2](https://github.com/seatsurfing/seatsurfing/compare/v1.49.1...v1.49.2) (2025-12-19)


### Bug Fixes

* add missing translation for edit space modal ([#1559](https://github.com/seatsurfing/seatsurfing/issues/1559)) ([a3cbdb7](https://github.com/seatsurfing/seatsurfing/commit/a3cbdb71760bdc60993410483c090b3c38b50e5d))
* **deps:** bump @types/node from 24.10.1 to 25.0.3 in /e2e ([#1552](https://github.com/seatsurfing/seatsurfing/issues/1552)) ([8e63efd](https://github.com/seatsurfing/seatsurfing/commit/8e63efd7d313d562b35aee35c5cbb4bd816fa791))
* **deps:** bump @types/node from 24.10.1 to 25.0.3 in /ui ([#1553](https://github.com/seatsurfing/seatsurfing/issues/1553)) ([01bf810](https://github.com/seatsurfing/seatsurfing/commit/01bf8104ac9cd3b5b3bf6823524f4bb69d088fe9))
* **deps:** bump eslint from 9.39.1 to 9.39.2 in /ui ([#1549](https://github.com/seatsurfing/seatsurfing/issues/1549)) ([c346041](https://github.com/seatsurfing/seatsurfing/commit/c346041bfa31e7041fba034df3b0912baca60cc5))
* **deps:** bump eslint-config-next from 16.0.10 to 16.1.0 in /ui ([#1556](https://github.com/seatsurfing/seatsurfing/issues/1556)) ([7f1245c](https://github.com/seatsurfing/seatsurfing/commit/7f1245c4054018237cff87133ee353762732cf11))
* **deps:** bump eslint-config-next from 16.0.7 to 16.0.10 in /ui ([#1544](https://github.com/seatsurfing/seatsurfing/issues/1544)) ([9067a40](https://github.com/seatsurfing/seatsurfing/commit/9067a40c61e3dfa793f19d51c9bd76d5634c2e64))
* **deps:** bump github.com/valkey-io/valkey-go from 1.0.68 to 1.0.69 in /server ([#1529](https://github.com/seatsurfing/seatsurfing/issues/1529)) ([49ae08c](https://github.com/seatsurfing/seatsurfing/commit/49ae08cb9cc682c18af03723c9dcfe0e59c9228d))
* **deps:** bump golang.org/x/crypto from 0.45.0 to 0.46.0 in /server ([#1536](https://github.com/seatsurfing/seatsurfing/issues/1536)) ([1097b46](https://github.com/seatsurfing/seatsurfing/commit/1097b46cfc081c4b064a68fc836b2aa8e07e981c))
* **deps:** bump golang.org/x/oauth2 from 0.33.0 to 0.34.0 in /server ([#1530](https://github.com/seatsurfing/seatsurfing/issues/1530)) ([719543e](https://github.com/seatsurfing/seatsurfing/commit/719543ef4fc85cc765fd73c1829a49de181c2067))
* **deps:** bump next from 16.0.10 to 16.1.0 in /ui ([#1555](https://github.com/seatsurfing/seatsurfing/issues/1555)) ([7e06508](https://github.com/seatsurfing/seatsurfing/commit/7e065080e15ec75219ee8c86c335fceb2142381d))
* **deps:** bump next from 16.0.7 to 16.0.10 in /ui ([#1541](https://github.com/seatsurfing/seatsurfing/issues/1541)) ([3640bd5](https://github.com/seatsurfing/seatsurfing/commit/3640bd5866c1382e2e069741a9628263cedaae7e))
* **deps:** bump next from 16.0.7 to 16.0.8 in /ui ([#1535](https://github.com/seatsurfing/seatsurfing/issues/1535)) ([4769a92](https://github.com/seatsurfing/seatsurfing/commit/4769a92b81e987763448fbbd777a09c264d34dba))
* **deps:** bump react-dom from 19.2.1 to 19.2.3 in /ui ([#1546](https://github.com/seatsurfing/seatsurfing/issues/1546)) ([03696c2](https://github.com/seatsurfing/seatsurfing/commit/03696c291b08bed22ddc84954808339da9d25701))
* show "slot conflict" error message in frontend ([#1528](https://github.com/seatsurfing/seatsurfing/issues/1528)) ([947fed7](https://github.com/seatsurfing/seatsurfing/commit/947fed76ed22b5e6c1a1bb167bf8178db4e2b4c8))

## [1.49.1](https://github.com/seatsurfing/seatsurfing/compare/v1.49.0...v1.49.1) (2025-12-06)


### Bug Fixes

* **deps:** bump eslint-config-next from 16.0.5 to 16.0.7 in /ui ([#1525](https://github.com/seatsurfing/seatsurfing/issues/1525)) ([4729c74](https://github.com/seatsurfing/seatsurfing/commit/4729c74182554b8ab95f4a21f6b0e9e857722303))
* **deps:** bump library/golang from 1.25.4-bookworm to 1.25.5-bookworm ([#1517](https://github.com/seatsurfing/seatsurfing/issues/1517)) ([a8984b7](https://github.com/seatsurfing/seatsurfing/commit/a8984b7b4156d1c91d78a232cfe18911e6f75032))
* **deps:** bump next from 16.0.5 to 16.0.7 in /ui ([#1524](https://github.com/seatsurfing/seatsurfing/issues/1524)) ([5fb93ce](https://github.com/seatsurfing/seatsurfing/commit/5fb93ce02ca2f4c24650de4d510a1cefe5cd0a6e))
* **deps:** bump prettier from 3.7.2 to 3.7.4 in /ui ([#1522](https://github.com/seatsurfing/seatsurfing/issues/1522)) ([0bd8264](https://github.com/seatsurfing/seatsurfing/commit/0bd82649af65dfbf78cac765ea87f8405c101d3e))
* **deps:** bump react from 19.2.0 to 19.2.1 in /ui ([#1523](https://github.com/seatsurfing/seatsurfing/issues/1523)) ([88b4790](https://github.com/seatsurfing/seatsurfing/commit/88b4790981fb30fe2d46705793eca6fb4c865d70))
* **deps:** bump react-dom from 19.2.0 to 19.2.1 in /ui ([#1521](https://github.com/seatsurfing/seatsurfing/issues/1521)) ([f63f86a](https://github.com/seatsurfing/seatsurfing/commit/f63f86acae8e37f390b1c2377192bb8745f6ab7a))

## [1.49.0](https://github.com/seatsurfing/seatsurfing/compare/v1.48.0...v1.49.0) (2025-11-30)


### Features

* add my booking info to existing booking popup ([#1504](https://github.com/seatsurfing/seatsurfing/issues/1504)) ([fa2edd1](https://github.com/seatsurfing/seatsurfing/commit/fa2edd15d4175a2c1a8b2a72443935560e63361d))
* add retention settings for bookings ([#1509](https://github.com/seatsurfing/seatsurfing/issues/1509)) ([20b9194](https://github.com/seatsurfing/seatsurfing/commit/20b9194df9eb2251420afb1c647055436f65aeb3))
* calDAV integration and iCal attachments for recurring bookings ([#1508](https://github.com/seatsurfing/seatsurfing/issues/1508)) ([7dbb55f](https://github.com/seatsurfing/seatsurfing/commit/7dbb55fdfa153b47323e20c2890540b97a6ce671))
* make booking links clickable in admin UI ([#1510](https://github.com/seatsurfing/seatsurfing/issues/1510)) ([2772d0d](https://github.com/seatsurfing/seatsurfing/commit/2772d0d111839d1d4e3bc562bd853753c9f45765))


### Bug Fixes

* deleting last booking should delete recurring booking ([#1507](https://github.com/seatsurfing/seatsurfing/issues/1507)) ([19a0719](https://github.com/seatsurfing/seatsurfing/commit/19a0719564fc6cba36673f78a06e80fcd985b9e6))
* **deps:** bump prettier from 3.7.1 to 3.7.2 in /ui ([#1506](https://github.com/seatsurfing/seatsurfing/issues/1506)) ([f2ec898](https://github.com/seatsurfing/seatsurfing/commit/f2ec898af5f89a5ed8bf434bcbaf5ac272ed5475))
* update user info field names for Microsoft OIDC (fix for [#1501](https://github.com/seatsurfing/seatsurfing/issues/1501)) ([#1502](https://github.com/seatsurfing/seatsurfing/issues/1502)) ([6a77488](https://github.com/seatsurfing/seatsurfing/commit/6a774887d53c01d0737a76fd7e56c6872a7ce30d))

## [1.48.0](https://github.com/seatsurfing/seatsurfing/compare/v1.47.4...v1.48.0) (2025-11-27)


### Features

* add more information to existing booking popup ([#1492](https://github.com/seatsurfing/seatsurfing/issues/1492)) ([98cbe1a](https://github.com/seatsurfing/seatsurfing/commit/98cbe1a6508a8a9f787a10aa47f5a2cce692ac9a))


### Bug Fixes

* **deps:** bump @playwright/test from 1.56.1 to 1.57.0 in /e2e ([#1494](https://github.com/seatsurfing/seatsurfing/issues/1494)) ([18d1063](https://github.com/seatsurfing/seatsurfing/commit/18d10630aeaf5dae69ca31a5a3f6038144472c62))
* **deps:** bump eslint-config-next from 16.0.4 to 16.0.5 in /ui ([#1497](https://github.com/seatsurfing/seatsurfing/issues/1497)) ([59ab2fd](https://github.com/seatsurfing/seatsurfing/commit/59ab2fd3030026a63ec7a8e8063a5419adbecf3d))
* **deps:** bump next from 16.0.4 to 16.0.5 in /ui ([#1499](https://github.com/seatsurfing/seatsurfing/issues/1499)) ([f54c592](https://github.com/seatsurfing/seatsurfing/commit/f54c592477c90046e623fb41868af32939f6e6cd))
* **deps:** bump prettier from 3.6.2 to 3.7.1 in /ui ([#1498](https://github.com/seatsurfing/seatsurfing/issues/1498)) ([8280efb](https://github.com/seatsurfing/seatsurfing/commit/8280efb1389fc2815ae887b868e3732c6e9e0348))
* fix multi-day bookings in reporting ([#1495](https://github.com/seatsurfing/seatsurfing/issues/1495)) ([f986f4a](https://github.com/seatsurfing/seatsurfing/commit/f986f4a867b3cef42d3dd89fbc155f6ce2b81a91))

## [1.47.4](https://github.com/seatsurfing/seatsurfing/compare/v1.47.3...v1.47.4) (2025-11-24)


### Bug Fixes

* **deps:** bump eslint-config-next from 16.0.3 to 16.0.4 in /ui ([#1487](https://github.com/seatsurfing/seatsurfing/issues/1487)) ([6e89d79](https://github.com/seatsurfing/seatsurfing/commit/6e89d79b553613f82a053fa37d4f31acbee8b5f8))
* **deps:** bump golang.org/x/crypto from 0.44.0 to 0.45.0 in /server ([#1482](https://github.com/seatsurfing/seatsurfing/issues/1482)) ([f97bb64](https://github.com/seatsurfing/seatsurfing/commit/f97bb64a38a157771e14478194368fe832562592))
* **deps:** bump next from 16.0.3 to 16.0.4 in /ui ([#1488](https://github.com/seatsurfing/seatsurfing/issues/1488)) ([d8c3e0d](https://github.com/seatsurfing/seatsurfing/commit/d8c3e0dbeb3d35dff382ddba4095710b564cc896))
* unset bool attributed not stored correctly ([#1486](https://github.com/seatsurfing/seatsurfing/issues/1486)) ([cc08147](https://github.com/seatsurfing/seatsurfing/commit/cc0814743c0c0a860e1f8e72332cd7976d190925))

## [1.47.3](https://github.com/seatsurfing/seatsurfing/compare/v1.47.2...v1.47.3) (2025-11-19)


### Bug Fixes

* **deps:** bump @types/node from 24.10.0 to 24.10.1 in /e2e ([#1473](https://github.com/seatsurfing/seatsurfing/issues/1473)) ([97cc9d5](https://github.com/seatsurfing/seatsurfing/commit/97cc9d51b8e198fca4aeaa5b1de656577732367b))
* **deps:** bump @types/node from 24.10.0 to 24.10.1 in /ui ([#1476](https://github.com/seatsurfing/seatsurfing/issues/1476)) ([5ca53de](https://github.com/seatsurfing/seatsurfing/commit/5ca53de22a33f3f1b93de493ab581c58053eb588))
* **deps:** bump @types/react-dom from 19.2.2 to 19.2.3 in /ui ([#1475](https://github.com/seatsurfing/seatsurfing/issues/1475)) ([1a12f93](https://github.com/seatsurfing/seatsurfing/commit/1a12f933223ace16e510f710f442d81ac5e26303))
* **deps:** bump eslint-config-next from 16.0.1 to 16.0.3 in /ui ([#1479](https://github.com/seatsurfing/seatsurfing/issues/1479)) ([4e04865](https://github.com/seatsurfing/seatsurfing/commit/4e048656c028cc8e8ea5f466ae0ac90d78cedef9))
* **deps:** bump github.com/valkey-io/valkey-go from 1.0.67 to 1.0.68 in /server ([#1472](https://github.com/seatsurfing/seatsurfing/issues/1472)) ([1eb2a1a](https://github.com/seatsurfing/seatsurfing/commit/1eb2a1accd05107f176f265586a82b4b8386fb16))
* **deps:** bump golang.org/x/crypto from 0.43.0 to 0.44.0 in /server ([#1478](https://github.com/seatsurfing/seatsurfing/issues/1478)) ([2947eb5](https://github.com/seatsurfing/seatsurfing/commit/2947eb5043cdbf1594db6a2ad813a14580ee39fa))
* **deps:** bump js-yaml from 4.1.0 to 4.1.1 in /ui ([#1481](https://github.com/seatsurfing/seatsurfing/issues/1481)) ([dd1f306](https://github.com/seatsurfing/seatsurfing/commit/dd1f30610661de7d27d3cd44a17606ec324bb5c8))
* **deps:** bump next from 16.0.1 to 16.0.3 in /ui ([#1480](https://github.com/seatsurfing/seatsurfing/issues/1480)) ([f62bd5f](https://github.com/seatsurfing/seatsurfing/commit/f62bd5f7129145755f7a90378aaccc994df739ef))
* **deps:** bump Next.js to v16 ([#1470](https://github.com/seatsurfing/seatsurfing/issues/1470)) ([37a271a](https://github.com/seatsurfing/seatsurfing/commit/37a271ad54d11e54a25052d49d8fb3dc2382d667))

## [1.47.2](https://github.com/seatsurfing/seatsurfing/compare/v1.47.1...v1.47.2) (2025-11-09)


### Bug Fixes

* **deps:** bump library/golang from 1.25.3-bookworm to 1.25.4-bookworm ([#1463](https://github.com/seatsurfing/seatsurfing/issues/1463)) ([2c12dcd](https://github.com/seatsurfing/seatsurfing/commit/2c12dcd8fdb063029091e3bca21dc5b7d1c8c1bb))
* **deps:** update Go dependencies ([#1466](https://github.com/seatsurfing/seatsurfing/issues/1466)) ([3e4c983](https://github.com/seatsurfing/seatsurfing/commit/3e4c983c17c081103aefac5632a699e4acbf414d))
* improve auth provider login handling ([#1468](https://github.com/seatsurfing/seatsurfing/issues/1468)) ([f3ee08f](https://github.com/seatsurfing/seatsurfing/commit/f3ee08f85a1f850dc0fdd9523ad47b107d066adf))
* limit max date range to 31 days for presence report ([#1467](https://github.com/seatsurfing/seatsurfing/issues/1467)) ([b4665b4](https://github.com/seatsurfing/seatsurfing/commit/b4665b42cacc91617260bc144d2ee556bd6df6ed))

## [1.47.1](https://github.com/seatsurfing/seatsurfing/compare/v1.47.0...v1.47.1) (2025-11-06)


### Bug Fixes

* do not update user's firstname and lastname if empty in IDP ([#1461](https://github.com/seatsurfing/seatsurfing/issues/1461)) ([8aa7591](https://github.com/seatsurfing/seatsurfing/commit/8aa7591492dcd414c1f38f09299e25ea171483be))
* fix name column in user admin UI ([#1460](https://github.com/seatsurfing/seatsurfing/issues/1460)) ([77c6d8a](https://github.com/seatsurfing/seatsurfing/commit/77c6d8aa43adc8573a3f1d1e347b7d5d140b05f1))

## [1.47.0](https://github.com/seatsurfing/seatsurfing/compare/v1.46.0...v1.47.0) (2025-11-06)


### Features

* add number of records and user's firstname and lastname in user admin UI ([#1443](https://github.com/seatsurfing/seatsurfing/issues/1443)) ([3af1dab](https://github.com/seatsurfing/seatsurfing/commit/3af1dab50bbc58c8f51dff0a3ca29bb0e5c8d51e))
* organizations get soft-deleted when deleted via Admin UI ([#1432](https://github.com/seatsurfing/seatsurfing/issues/1432)) ([602838e](https://github.com/seatsurfing/seatsurfing/commit/602838e90bc1fcb404e767029959a7dd3183419b))
* set first name and last name from Auth Provider / IdP ([#1452](https://github.com/seatsurfing/seatsurfing/issues/1452)) ([52af1bb](https://github.com/seatsurfing/seatsurfing/commit/52af1bb538e051a5e298472637f03f4b408b8a71))
* use date picker in admin analysis UI ([#1444](https://github.com/seatsurfing/seatsurfing/issues/1444)) ([b33fe88](https://github.com/seatsurfing/seatsurfing/commit/b33fe88be6803f7ce4f194b1029bc0b220fae144))


### Bug Fixes

* **deps:** bump @types/node from 24.9.2 to 24.10.0 in /e2e ([#1453](https://github.com/seatsurfing/seatsurfing/issues/1453)) ([975ac3a](https://github.com/seatsurfing/seatsurfing/commit/975ac3ad8edd7e2cf62e14a905b0b0bcdfbb3d25))
* **deps:** bump @types/node from 24.9.2 to 24.10.0 in /ui ([#1455](https://github.com/seatsurfing/seatsurfing/issues/1455)) ([aeacb5b](https://github.com/seatsurfing/seatsurfing/commit/aeacb5b05a44892fb16b2e354a0980830c9a82c7))
* **deps:** bump eslint from 9.38.0 to 9.39.1 in /ui ([#1456](https://github.com/seatsurfing/seatsurfing/issues/1456)) ([bb25b73](https://github.com/seatsurfing/seatsurfing/commit/bb25b73dd04f3be1e916db5f1653bec15c831f59))
* update dutch translations ([#1458](https://github.com/seatsurfing/seatsurfing/issues/1458)) ([9399b88](https://github.com/seatsurfing/seatsurfing/commit/9399b8805ed3f506b586217114df95f4441030f8))

## [1.46.0](https://github.com/seatsurfing/seatsurfing/compare/v1.45.1...v1.46.0) (2025-10-29)


### Features

* use date time picker in admin booking UI ([#1434](https://github.com/seatsurfing/seatsurfing/issues/1434)) ([4b35dec](https://github.com/seatsurfing/seatsurfing/commit/4b35dec73aa2c619284ce999544b62c16efef486))


### Bug Fixes

* **deps:** bump @types/node from 24.9.1 to 24.9.2 in /e2e ([#1441](https://github.com/seatsurfing/seatsurfing/issues/1441)) ([d663103](https://github.com/seatsurfing/seatsurfing/commit/d663103265238f953d1cd5337eb18f30e8cce5ad))
* **deps:** bump @types/node from 24.9.1 to 24.9.2 in /ui ([#1442](https://github.com/seatsurfing/seatsurfing/issues/1442)) ([e57c00f](https://github.com/seatsurfing/seatsurfing/commit/e57c00f069ade68aea7f3018ccc389b7f0d71c42))
* prevent user self-deletion ([#1439](https://github.com/seatsurfing/seatsurfing/issues/1439)) ([92b4e3b](https://github.com/seatsurfing/seatsurfing/commit/92b4e3b1d8972282b3fbdd7275aa3e59f9239076))
* remove debug logs ([#1433](https://github.com/seatsurfing/seatsurfing/issues/1433)) ([e0b55ee](https://github.com/seatsurfing/seatsurfing/commit/e0b55eeb132338a8a8006d42a7fbafd640e6ae2e))

## [1.45.1](https://github.com/seatsurfing/seatsurfing/compare/v1.45.0...v1.45.1) (2025-10-22)


### Bug Fixes

* (all) booking link on admin dashboard should show all bookings ([#1424](https://github.com/seatsurfing/seatsurfing/issues/1424)) ([4c9ed35](https://github.com/seatsurfing/seatsurfing/commit/4c9ed352849b019ca0e873b27e77d757f44d37fe))
* add number of bookings info ([#1425](https://github.com/seatsurfing/seatsurfing/issues/1425)) ([38d3fc1](https://github.com/seatsurfing/seatsurfing/commit/38d3fc1eb2c1436f1d4c7a9cf6da0ac158585d7f))
* **deps:** bump @types/node from 24.8.1 to 24.9.1 in /e2e ([#1421](https://github.com/seatsurfing/seatsurfing/issues/1421)) ([f0f066a](https://github.com/seatsurfing/seatsurfing/commit/f0f066a700fd838d5f28820add9359a79ca4ce09))
* **deps:** bump @types/node from 24.8.1 to 24.9.1 in /ui ([#1422](https://github.com/seatsurfing/seatsurfing/issues/1422)) ([73f1f34](https://github.com/seatsurfing/seatsurfing/commit/73f1f34a9ef99aee76388629dcd49d8735f01f1e))
* **deps:** bump eslint from 9.37.0 to 9.38.0 in /ui ([#1415](https://github.com/seatsurfing/seatsurfing/issues/1415)) ([dee504f](https://github.com/seatsurfing/seatsurfing/commit/dee504fffe778d60ac4b60890f2047a213957e95))
* **deps:** bump github.com/emersion/go-webdav from 0.6.0 to 0.7.0 in /server ([#1419](https://github.com/seatsurfing/seatsurfing/issues/1419)) ([fe9c282](https://github.com/seatsurfing/seatsurfing/commit/fe9c28256c6d776ae61ec18aa08832b17a75cb3a))
* remove "Backend" string from version info log ([#1423](https://github.com/seatsurfing/seatsurfing/issues/1423)) ([60ced79](https://github.com/seatsurfing/seatsurfing/commit/60ced7970b5a485ff8a06fe444253c8439dfc6cd))

## [1.45.0](https://github.com/seatsurfing/seatsurfing/compare/v1.44.2...v1.45.0) (2025-10-20)


### Features

* add dedicated localizations for en-GB and en-US ([#1413](https://github.com/seatsurfing/seatsurfing/issues/1413)) ([49e36e8](https://github.com/seatsurfing/seatsurfing/commit/49e36e86b85e8600d2a12f803c7cc6e2c875ff29))
* add name, description and timezone to location info modal ([#1411](https://github.com/seatsurfing/seatsurfing/issues/1411)) ([9465e45](https://github.com/seatsurfing/seatsurfing/commit/9465e452f14f9e0ccb591eb1ad295c108bd282b4))


### Bug Fixes

* **deps:** bump @playwright/test from 1.56.0 to 1.56.1 in /e2e ([#1401](https://github.com/seatsurfing/seatsurfing/issues/1401)) ([936ce61](https://github.com/seatsurfing/seatsurfing/commit/936ce6106c84f650c633cb67495102c5028fbb93))
* **deps:** bump @types/node from 24.7.1 to 24.8.1 in /e2e ([#1400](https://github.com/seatsurfing/seatsurfing/issues/1400)) ([e8e15ec](https://github.com/seatsurfing/seatsurfing/commit/e8e15ece9416cb50dcecb0f5087cdc2db64a49a2))
* **deps:** bump github.com/valkey-io/valkey-go from 1.0.66 to 1.0.67 in /server ([#1388](https://github.com/seatsurfing/seatsurfing/issues/1388)) ([490a18a](https://github.com/seatsurfing/seatsurfing/commit/490a18a9a93f8d3c759a02508845d7af680b1e80))
* **deps:** bump library/golang from 1.25.2-bookworm to 1.25.3-bookworm ([#1392](https://github.com/seatsurfing/seatsurfing/issues/1392)) ([9bd1288](https://github.com/seatsurfing/seatsurfing/commit/9bd1288b716b1c9ed8bef59fd2b510ef6bef65b8))
* prevent past bookings from being deleted ([#1409](https://github.com/seatsurfing/seatsurfing/issues/1409)) ([7b02583](https://github.com/seatsurfing/seatsurfing/commit/7b025836979210f241ec2bdef9f716e07bae5ddb))
* reset UI runtime config ([#1407](https://github.com/seatsurfing/seatsurfing/issues/1407)) ([2bc8ede](https://github.com/seatsurfing/seatsurfing/commit/2bc8ede4dbe66794760fca8f64ff5da4249267be))
* show currently active bookings on buddy overview ([#1410](https://github.com/seatsurfing/seatsurfing/issues/1410)) ([a44e712](https://github.com/seatsurfing/seatsurfing/commit/a44e7120993d64b381f33bd6ba66e66b411e58a8))

## [1.44.2](https://github.com/seatsurfing/seatsurfing/compare/v1.44.1...v1.44.2) (2025-10-18)


### Bug Fixes

* allow reading certain settings as non-org-admins ([#1405](https://github.com/seatsurfing/seatsurfing/issues/1405)) ([acb92d8](https://github.com/seatsurfing/seatsurfing/commit/acb92d8b43efc2ad009834c69a21a79b10bf0b76))
* **deps:** bump @types/node from 24.7.1 to 24.8.1 in /ui ([#1403](https://github.com/seatsurfing/seatsurfing/issues/1403)) ([8882311](https://github.com/seatsurfing/seatsurfing/commit/88823119cc6e0bcaea30390f3f6434b06f71d9cd))
* **deps:** bump @types/react-dom from 19.2.1 to 19.2.2 in /ui ([#1386](https://github.com/seatsurfing/seatsurfing/issues/1386)) ([46b5d8e](https://github.com/seatsurfing/seatsurfing/commit/46b5d8e3bcbf88e0be56bffb7f3099bb7c9bd172))
* **deps:** bump eslint-config-next from 15.5.4 to 15.5.6 in /ui ([#1404](https://github.com/seatsurfing/seatsurfing/issues/1404)) ([b321600](https://github.com/seatsurfing/seatsurfing/commit/b321600da1b80de083eb8f3f3432305196a395b3))
* **deps:** bump next from 15.5.4 to 15.5.6 in /ui ([#1402](https://github.com/seatsurfing/seatsurfing/issues/1402)) ([636cac3](https://github.com/seatsurfing/seatsurfing/commit/636cac3cea3d9801d965ad5bb942bef8c939cbac))
* **deps:** bump react-tooltip from 5.29.1 to 5.30.0 in /ui ([#1383](https://github.com/seatsurfing/seatsurfing/issues/1383)) ([b1ffd27](https://github.com/seatsurfing/seatsurfing/commit/b1ffd271741683b60054c196a7a101ffec12a083))
* fix cloud upgrade hint links ([#1398](https://github.com/seatsurfing/seatsurfing/issues/1398)) ([c426072](https://github.com/seatsurfing/seatsurfing/commit/c4260721eeedcbbfc09363230819a34217b37910))
* set contact info for default organization ([#1406](https://github.com/seatsurfing/seatsurfing/issues/1406)) ([0f9bb10](https://github.com/seatsurfing/seatsurfing/commit/0f9bb10a9826995d6e60f6acce47f23e48a5cb9d))

## [1.44.1](https://github.com/seatsurfing/seatsurfing/compare/v1.44.0...v1.44.1) (2025-10-14)


### Bug Fixes

* set redir parameter for login page if user is not logged in ([#1391](https://github.com/seatsurfing/seatsurfing/issues/1391)) ([2a028a8](https://github.com/seatsurfing/seatsurfing/commit/2a028a8d8f25a4b8e8a19fb1747c9e75500213bd))
* support redirect URL if already logged in ([#1390](https://github.com/seatsurfing/seatsurfing/issues/1390)) ([64734f2](https://github.com/seatsurfing/seatsurfing/commit/64734f26aa66cd6a729bb58c33c745fa9e7889f1))

## [1.44.0](https://github.com/seatsurfing/seatsurfing/compare/v1.43.1...v1.44.0) (2025-10-12)


### Features

* add ability to disable password login ([#1352](https://github.com/seatsurfing/seatsurfing/issues/1352)) ([2c38823](https://github.com/seatsurfing/seatsurfing/commit/2c38823e30ef24d25ff26ea8e990e2eca158f166))
* add created timestamp to bookings ([#1373](https://github.com/seatsurfing/seatsurfing/issues/1373)) ([5a1c4f6](https://github.com/seatsurfing/seatsurfing/commit/5a1c4f6b4374a3ff0159350d1979f3202f0b8e50))
* add icon to language selectors ([#1351](https://github.com/seatsurfing/seatsurfing/issues/1351)) ([46ff1cb](https://github.com/seatsurfing/seatsurfing/commit/46ff1cbab188bfa1bfe728ca1e651e3d91028fff))
* add user and organization plugin hooks ([#1355](https://github.com/seatsurfing/seatsurfing/issues/1355)) ([bf1251f](https://github.com/seatsurfing/seatsurfing/commit/bf1251fd07e7d11eec4cc2fa6cc07bd868d6e3ad))
* allow auto-login with DISABLE_PASSWORD_LOGIN enabled ([#1354](https://github.com/seatsurfing/seatsurfing/issues/1354)) ([2579c40](https://github.com/seatsurfing/seatsurfing/commit/2579c40f903f68385c6de51ec2e307f867fce3e4))
* allow language selection when logged in ([#1344](https://github.com/seatsurfing/seatsurfing/issues/1344)) ([d8f0e6e](https://github.com/seatsurfing/seatsurfing/commit/d8f0e6ee00049cd9b81caae1a28ef6a5c503b4f3))
* allow read-only IdPs and profile page URLs ([#1345](https://github.com/seatsurfing/seatsurfing/issues/1345)) ([8f74526](https://github.com/seatsurfing/seatsurfing/commit/8f745269c329c60909e18060ea8242aa4dd88e84))
* allow specification of first- and lastnames for users ([#1369](https://github.com/seatsurfing/seatsurfing/issues/1369)) ([f35bd54](https://github.com/seatsurfing/seatsurfing/commit/f35bd54c260d9671ce0a1a210ed9e50ce6ae5032))
* merge admin and booking ui ([#1324](https://github.com/seatsurfing/seatsurfing/issues/1324)) ([4f6cf36](https://github.com/seatsurfing/seatsurfing/commit/4f6cf3693708bd455a9353cf9e5366a43496b5c4))
* record timestamp of latest (login) activity for users ([#1375](https://github.com/seatsurfing/seatsurfing/issues/1375)) ([42bfd92](https://github.com/seatsurfing/seatsurfing/commit/42bfd9240f4ee80596a4767821193aba18793ae9))
* remove deprecated legacy global login ([#1353](https://github.com/seatsurfing/seatsurfing/issues/1353)) ([cb15c62](https://github.com/seatsurfing/seatsurfing/commit/cb15c624655144a90b5c0f654e3a2952d7953498))


### Bug Fixes

* add admin navbar logo on mobile viewport again ([#1335](https://github.com/seatsurfing/seatsurfing/issues/1335)) ([1c6662c](https://github.com/seatsurfing/seatsurfing/commit/1c6662c6587788eb75502c137a21932c660a3f78))
* add missing entities to org delete ([#1372](https://github.com/seatsurfing/seatsurfing/issues/1372)) ([26a124e](https://github.com/seatsurfing/seatsurfing/commit/26a124e2486b6625426ae7ccc4ce41a9a92607b7))
* add missing OnOrganizationCreated hook ([#1364](https://github.com/seatsurfing/seatsurfing/issues/1364)) ([8359293](https://github.com/seatsurfing/seatsurfing/commit/8359293675b5984bcb839539f7418d9531caf741))
* add support for LOGIN auth in smtp client (required i.e. for M365) ([#1337](https://github.com/seatsurfing/seatsurfing/issues/1337)) ([e4ce08d](https://github.com/seatsurfing/seatsurfing/commit/e4ce08dd3b5afe9f50618d2ea2bd7a13f8a64fd8))
* allow created at timestamp for bookings to be nil ([#1376](https://github.com/seatsurfing/seatsurfing/issues/1376)) ([90639f4](https://github.com/seatsurfing/seatsurfing/commit/90639f4bec8afdc055ea38e94e361004bf8f3a4c))
* change default dev port of ui to 3000 ([#1330](https://github.com/seatsurfing/seatsurfing/issues/1330)) ([6116bfe](https://github.com/seatsurfing/seatsurfing/commit/6116bfef61043358214a8323feb4d070bd985852))
* **deps:** bump @playwright/test from 1.55.1 to 1.56.0 in /e2e ([#1358](https://github.com/seatsurfing/seatsurfing/issues/1358)) ([60bed75](https://github.com/seatsurfing/seatsurfing/commit/60bed757f670197d76216742d56d90a8d97a08d0))
* **deps:** bump @types/node from 24.5.2 to 24.6.0 in /e2e ([#1332](https://github.com/seatsurfing/seatsurfing/issues/1332)) ([cd84505](https://github.com/seatsurfing/seatsurfing/commit/cd845051cf3cbee076d840d07c1bf05888be33fa))
* **deps:** bump @types/node from 24.5.2 to 24.6.0 in /ui ([#1333](https://github.com/seatsurfing/seatsurfing/issues/1333)) ([eacd4e7](https://github.com/seatsurfing/seatsurfing/commit/eacd4e77aab1c2e12b8fd563947b083634cd52f0))
* **deps:** bump @types/node from 24.6.0 to 24.6.2 in /e2e ([#1346](https://github.com/seatsurfing/seatsurfing/issues/1346)) ([84f24a3](https://github.com/seatsurfing/seatsurfing/commit/84f24a3f5970936dc067dc68627eb887c347d47f))
* **deps:** bump @types/node from 24.6.0 to 24.6.2 in /ui ([#1347](https://github.com/seatsurfing/seatsurfing/issues/1347)) ([f0fcb53](https://github.com/seatsurfing/seatsurfing/commit/f0fcb53efea02d99aa80eee3368031b709c70091))
* **deps:** bump @types/node from 24.6.2 to 24.7.1 in /e2e ([#1370](https://github.com/seatsurfing/seatsurfing/issues/1370)) ([98487dc](https://github.com/seatsurfing/seatsurfing/commit/98487dc953de8a3016035f7e3c572cb49fa7d47f))
* **deps:** bump @types/node from 24.6.2 to 24.7.1 in /ui ([#1371](https://github.com/seatsurfing/seatsurfing/issues/1371)) ([0c891bd](https://github.com/seatsurfing/seatsurfing/commit/0c891bdf5a34cebedbe5e2f777576d8ca873e284))
* **deps:** bump @types/react-dom from 19.2.0 to 19.2.1 in /ui ([#1362](https://github.com/seatsurfing/seatsurfing/issues/1362)) ([f914d95](https://github.com/seatsurfing/seatsurfing/commit/f914d95f2d0c672adcd954d270686954559d0f44))
* **deps:** bump eslint from 9.36.0 to 9.37.0 in /ui ([#1360](https://github.com/seatsurfing/seatsurfing/issues/1360)) ([7481708](https://github.com/seatsurfing/seatsurfing/commit/74817080152477f96b2c3f4cac29ca5af5664f89))
* **deps:** bump golang.org/x/crypto from 0.42.0 to 0.43.0 in /server ([#1368](https://github.com/seatsurfing/seatsurfing/issues/1368)) ([0ee7c45](https://github.com/seatsurfing/seatsurfing/commit/0ee7c45c9ea41b93a098e2d46da6ec0be82f9146))
* **deps:** bump golang.org/x/oauth2 from 0.31.0 to 0.32.0 in /server ([#1367](https://github.com/seatsurfing/seatsurfing/issues/1367)) ([c5cfa2a](https://github.com/seatsurfing/seatsurfing/commit/c5cfa2a179005e5777a5ae98db8bc269fc548ec5))
* **deps:** bump library/golang from 1.25-bookworm to 1.25.1-bookworm ([#1339](https://github.com/seatsurfing/seatsurfing/issues/1339)) ([8fe3385](https://github.com/seatsurfing/seatsurfing/commit/8fe3385254823d1581c4828a2e93cdb56743a5f7))
* **deps:** bump library/golang from 1.25.1-bookworm to 1.25.2-bookworm ([#1366](https://github.com/seatsurfing/seatsurfing/issues/1366)) ([f8e3885](https://github.com/seatsurfing/seatsurfing/commit/f8e38855a31238ebd90ce654ff43b3c8549d1760))
* **deps:** bump react from 19.1.1 to 19.2.0 in /ui ([#1349](https://github.com/seatsurfing/seatsurfing/issues/1349)) ([696a1c3](https://github.com/seatsurfing/seatsurfing/commit/696a1c3c5239c4ea34f50e9137f649807a886532))
* **deps:** bump react to 19.2.0 ([#1350](https://github.com/seatsurfing/seatsurfing/issues/1350)) ([f84445b](https://github.com/seatsurfing/seatsurfing/commit/f84445b8f1d47a59d7453567cbf9eb2ab83cbc78))
* **deps:** bump react-dom and @types/react-dom in /ui ([#1348](https://github.com/seatsurfing/seatsurfing/issues/1348)) ([99ae839](https://github.com/seatsurfing/seatsurfing/commit/99ae8390433f4fb3b92ef3fa35c181df6ccb6f02))
* **deps:** bump typescript from 5.8.2 to 5.9.2 in /ui ([#1326](https://github.com/seatsurfing/seatsurfing/issues/1326)) ([ebac4fb](https://github.com/seatsurfing/seatsurfing/commit/ebac4fb2bf531959ba2094a61b2273252f5df57c))
* **deps:** bump typescript from 5.9.2 to 5.9.3 in /ui ([#1341](https://github.com/seatsurfing/seatsurfing/issues/1341)) ([f671ab7](https://github.com/seatsurfing/seatsurfing/commit/f671ab74329a51b2dcae72eb28a458fc2f9941c2))
* do not show custom logo in admin UI ([#1379](https://github.com/seatsurfing/seatsurfing/issues/1379)) ([33e5cf3](https://github.com/seatsurfing/seatsurfing/commit/33e5cf353b57a1ad80a57ebf945d0f6f3941c050))
* improve file naming of ics downloads ([dd3752d](https://github.com/seatsurfing/seatsurfing/commit/dd3752de99c769b83a24d9c1e4198298f19995b3))
* include timezone information in iCal export ([#1338](https://github.com/seatsurfing/seatsurfing/issues/1338)) ([df3c1c7](https://github.com/seatsurfing/seatsurfing/commit/df3c1c77a469de8d36b470044b5e054dea7c641f))
* incorrect font color of admin search bar ([#1336](https://github.com/seatsurfing/seatsurfing/issues/1336)) ([2ef06d4](https://github.com/seatsurfing/seatsurfing/commit/2ef06d4a627daea664a7f263b2fcfe9194cf6476))
* incorrect image url ([#1363](https://github.com/seatsurfing/seatsurfing/issues/1363)) ([70bb954](https://github.com/seatsurfing/seatsurfing/commit/70bb954a3dcbb57a3fe19353886ce56a1ce47e1a))
* incorrect names ([#1334](https://github.com/seatsurfing/seatsurfing/issues/1334)) ([1b05f92](https://github.com/seatsurfing/seatsurfing/commit/1b05f92d165ac7ebf245c53a0b9ffbd5e654d552))
* preserve query string for default login redirect ([#1380](https://github.com/seatsurfing/seatsurfing/issues/1380)) ([d2c44db](https://github.com/seatsurfing/seatsurfing/commit/d2c44db47a96c38d867d8e80b5258f049ccbada6))
* set firstname and lastname for init org user ([#1377](https://github.com/seatsurfing/seatsurfing/issues/1377)) ([0383ecc](https://github.com/seatsurfing/seatsurfing/commit/0383ecc83498303351525e65f8f8aa413b08553b))
* styling of admin navbar ([#1331](https://github.com/seatsurfing/seatsurfing/issues/1331)) ([cb4a8f4](https://github.com/seatsurfing/seatsurfing/commit/cb4a8f40efff68ace73dde5d7a557883957d352a))
* **tests:** add missing test for org delete ([#1374](https://github.com/seatsurfing/seatsurfing/issues/1374)) ([f5d75d6](https://github.com/seatsurfing/seatsurfing/commit/f5d75d6241087b4264ecde7b447d615326eec9e9))

## [1.43.1](https://github.com/seatsurfing/seatsurfing/compare/v1.43.0...v1.43.1) (2025-09-27)


### Bug Fixes

* set min-width for admin ui sidebar and fix hiding texts on mobile viewport ([#1322](https://github.com/seatsurfing/seatsurfing/issues/1322)) ([fe93ea6](https://github.com/seatsurfing/seatsurfing/commit/fe93ea6f448df04378a5f6188b9a60275ff351ac))

## [1.43.0](https://github.com/seatsurfing/seatsurfing/compare/v1.42.0...v1.43.0) (2025-09-27)


### Features

* show sidebar in admin interface on mobile viewport ([#1320](https://github.com/seatsurfing/seatsurfing/issues/1320)) ([f8de296](https://github.com/seatsurfing/seatsurfing/commit/f8de296dc3c7823103f7ba48cb5eda5abf5eee94))


### Bug Fixes

* **deps:** bump github.com/valkey-io/valkey-go from 1.0.65 to 1.0.66 in /server ([#1319](https://github.com/seatsurfing/seatsurfing/issues/1319)) ([af7bbb1](https://github.com/seatsurfing/seatsurfing/commit/af7bbb14c527cf2e7fa3ae373fc7844e41af9da7))

## [1.42.0](https://github.com/seatsurfing/seatsurfing/compare/v1.41.0...v1.42.0) (2025-09-26)


### Features

* improve visibility of search bar in admin UI ([#1318](https://github.com/seatsurfing/seatsurfing/issues/1318)) ([0f04875](https://github.com/seatsurfing/seatsurfing/commit/0f04875dd6c898c67e71c177c2bcc1d892511d39))
* show default time zone on area admin page ([#1316](https://github.com/seatsurfing/seatsurfing/issues/1316)) ([0aaadab](https://github.com/seatsurfing/seatsurfing/commit/0aaadabc21f3ec6991adaac953028c2435fc97dd))


### Bug Fixes

* **deps:** bump @playwright/test from 1.55.0 to 1.55.1 in /e2e ([#1315](https://github.com/seatsurfing/seatsurfing/issues/1315)) ([eca2b7c](https://github.com/seatsurfing/seatsurfing/commit/eca2b7c42dff57d45a7ae3cfabff1536d4ffe0ec))
* **deps:** bump @types/node from 24.3.1 to 24.5.2 in /admin-ui ([#1303](https://github.com/seatsurfing/seatsurfing/issues/1303)) ([57bf92f](https://github.com/seatsurfing/seatsurfing/commit/57bf92ff53baf1ec26f58a514e97c595f6942d63))
* **deps:** bump @types/node from 24.3.1 to 24.5.2 in /booking-ui ([#1304](https://github.com/seatsurfing/seatsurfing/issues/1304)) ([4e7d627](https://github.com/seatsurfing/seatsurfing/commit/4e7d6273865b2c6247d6502d870ccf4c11739014))
* **deps:** bump @types/node from 24.3.1 to 24.5.2 in /e2e ([#1305](https://github.com/seatsurfing/seatsurfing/issues/1305)) ([f90de15](https://github.com/seatsurfing/seatsurfing/commit/f90de158aca023b53d75525e051910c82d6278b9))
* **deps:** bump eslint from 9.35.0 to 9.36.0 in /admin-ui ([#1306](https://github.com/seatsurfing/seatsurfing/issues/1306)) ([5f9aec7](https://github.com/seatsurfing/seatsurfing/commit/5f9aec7b5adccef63d08a1ab7498bb66e8deaa67))
* **deps:** bump eslint from 9.35.0 to 9.36.0 in /booking-ui ([#1307](https://github.com/seatsurfing/seatsurfing/issues/1307)) ([2e0e6d1](https://github.com/seatsurfing/seatsurfing/commit/2e0e6d1edc5e78289c7ba84929d080505e0401e2))
* **deps:** bump eslint-config-next from 15.5.3 to 15.5.4 in /admin-ui ([#1312](https://github.com/seatsurfing/seatsurfing/issues/1312)) ([d2e0837](https://github.com/seatsurfing/seatsurfing/commit/d2e0837dcfb0be5929eb6f256ca852a2b24acb85))
* **deps:** bump eslint-config-next from 15.5.3 to 15.5.4 in /booking-ui ([#1314](https://github.com/seatsurfing/seatsurfing/issues/1314)) ([b848802](https://github.com/seatsurfing/seatsurfing/commit/b848802bc83a8f5c5d43074864441d52495044bf))
* **deps:** bump github.com/valkey-io/valkey-go from 1.0.64 to 1.0.65 in /server ([#1308](https://github.com/seatsurfing/seatsurfing/issues/1308)) ([4191182](https://github.com/seatsurfing/seatsurfing/commit/4191182b7cfd7fe71b6af5b243d695d54d858606))
* **deps:** bump next from 15.5.3 to 15.5.4 in /admin-ui ([#1311](https://github.com/seatsurfing/seatsurfing/issues/1311)) ([239d366](https://github.com/seatsurfing/seatsurfing/commit/239d3660cd976887861eed44df08063945f8ba76))
* **deps:** bump next from 15.5.3 to 15.5.4 in /booking-ui ([#1313](https://github.com/seatsurfing/seatsurfing/issues/1313)) ([5b03aa9](https://github.com/seatsurfing/seatsurfing/commit/5b03aa931935a7d39e4fa43107a108e55ad7baed))
* **deps:** bump react-router-dom from 7.9.0 to 7.9.1 in /admin-ui ([#1294](https://github.com/seatsurfing/seatsurfing/issues/1294)) ([e6aff38](https://github.com/seatsurfing/seatsurfing/commit/e6aff384a2fa7d41fc6499d9af7cb4d009bcc905))
* **deps:** bump react-router-dom from 7.9.1 to 7.9.2 in /admin-ui ([#1317](https://github.com/seatsurfing/seatsurfing/issues/1317)) ([aac9607](https://github.com/seatsurfing/seatsurfing/commit/aac96079179e7149ed06c28c266515db78d1af49))
* respect location timezone when testing if booking can be canceled ([#1310](https://github.com/seatsurfing/seatsurfing/issues/1310)) ([cf32df5](https://github.com/seatsurfing/seatsurfing/commit/cf32df51c36c707e2824a899d51e8f46412731cb))

## [1.41.0](https://github.com/seatsurfing/seatsurfing/compare/v1.40.0...v1.41.0) (2025-09-13)


### Features

* add mail notifications if a booking was approved, updated or deleted ([#1282](https://github.com/seatsurfing/seatsurfing/issues/1282)) ([e2220e0](https://github.com/seatsurfing/seatsurfing/commit/e2220e0c8d0c6e392d403f704cdddf630f60b22a))
* add optional info to subject placeholder ([#1281](https://github.com/seatsurfing/seatsurfing/issues/1281)) ([85d9ab5](https://github.com/seatsurfing/seatsurfing/commit/85d9ab555a8e698a264dc3796fc4e5ed20793512))
* booking cards on admin dashboard link to filtered bookings view ([#1287](https://github.com/seatsurfing/seatsurfing/issues/1287)) ([479984d](https://github.com/seatsurfing/seatsurfing/commit/479984dcdcea21c37874800d1fd2347b183456e0))


### Bug Fixes

* add error logging when generating access token failed ([#1278](https://github.com/seatsurfing/seatsurfing/issues/1278)) ([9ab4241](https://github.com/seatsurfing/seatsurfing/commit/9ab4241bf8925880c5f245405cbf8de62fa3bcae))
* **deps:** bump eslint-config-next from 15.5.2 to 15.5.3 in /admin-ui ([#1274](https://github.com/seatsurfing/seatsurfing/issues/1274)) ([846e32f](https://github.com/seatsurfing/seatsurfing/commit/846e32f6fc80f1a6a191e076aa843e3800d98162))
* **deps:** bump eslint-config-next from 15.5.2 to 15.5.3 in /booking-ui ([#1276](https://github.com/seatsurfing/seatsurfing/issues/1276)) ([28530cc](https://github.com/seatsurfing/seatsurfing/commit/28530cca5bb0ed8375631297e5e3a0c2143988da))
* **deps:** bump next from 15.5.2 to 15.5.3 in /admin-ui ([#1273](https://github.com/seatsurfing/seatsurfing/issues/1273)) ([973797b](https://github.com/seatsurfing/seatsurfing/commit/973797bac0e1578dc42dd851b9db8c2b0a56a2c2))
* **deps:** bump next from 15.5.2 to 15.5.3 in /booking-ui ([#1275](https://github.com/seatsurfing/seatsurfing/issues/1275)) ([185faaf](https://github.com/seatsurfing/seatsurfing/commit/185faaf7bbba3dfc29e1cbd7ceace0649397aa84))
* **deps:** bump react-router-dom from 7.8.2 to 7.9.0 in /admin-ui ([#1283](https://github.com/seatsurfing/seatsurfing/issues/1283)) ([254c1b2](https://github.com/seatsurfing/seatsurfing/commit/254c1b2f23d60089e27e1283638b14abb6a0d4df))

## [1.40.0](https://github.com/seatsurfing/seatsurfing/compare/v1.39.10...v1.40.0) (2025-09-11)


### Features

* add subject to email booking notification ([#1270](https://github.com/seatsurfing/seatsurfing/issues/1270)) ([9dd7bd5](https://github.com/seatsurfing/seatsurfing/commit/9dd7bd56309efe12bd8fdebe5d45c8b09474a39d))


### Bug Fixes

* make booking subject readonly for past bookings ([#1268](https://github.com/seatsurfing/seatsurfing/issues/1268)) ([a696e64](https://github.com/seatsurfing/seatsurfing/commit/a696e64a4c5bc5ce90b69d49a752b721a4189015))
* remove public version info ([#1265](https://github.com/seatsurfing/seatsurfing/issues/1265)) ([fbaca67](https://github.com/seatsurfing/seatsurfing/commit/fbaca67004da87249191fe776d07c9f03d4c7104))
* show org's primary domain in OAuth callback URL ([#1266](https://github.com/seatsurfing/seatsurfing/issues/1266)) ([b34c1ed](https://github.com/seatsurfing/seatsurfing/commit/b34c1ed00cbac5bbb6f6f5d750f7d145f4fe026a))

## [1.39.10](https://github.com/seatsurfing/seatsurfing/compare/v1.39.9...v1.39.10) (2025-09-09)


### Bug Fixes

* add missing error logging in organization router ([#1258](https://github.com/seatsurfing/seatsurfing/issues/1258)) ([327242c](https://github.com/seatsurfing/seatsurfing/commit/327242c9c88de114b0870e9a710687d1cdf7dc36))
* add reason and error details to login failed URL ([#1259](https://github.com/seatsurfing/seatsurfing/issues/1259)) ([8608f73](https://github.com/seatsurfing/seatsurfing/commit/8608f7349a195eaa7a7dc7bfc1f59db14aa2bacb))
* do not reset approval state when updating booking ([#1261](https://github.com/seatsurfing/seatsurfing/issues/1261)) ([46bb41f](https://github.com/seatsurfing/seatsurfing/commit/46bb41fd7c4a5a2c0ac4896bb12527a82fb28c7e))
* docker healthcheck ([#1260](https://github.com/seatsurfing/seatsurfing/issues/1260)) ([be99c49](https://github.com/seatsurfing/seatsurfing/commit/be99c49825f53a99b1ca720ce386a7eab1a65852))

## [1.39.9](https://github.com/seatsurfing/seatsurfing/compare/v1.39.8...v1.39.9) (2025-09-09)


### Bug Fixes

* add missing German translations ([#1245](https://github.com/seatsurfing/seatsurfing/issues/1245)) ([64fe53d](https://github.com/seatsurfing/seatsurfing/commit/64fe53ddaad23fbb8c6d5dfda565631c82ba5beb))
* **deps:** bump @types/node from 24.3.0 to 24.3.1 in /admin-ui ([#1239](https://github.com/seatsurfing/seatsurfing/issues/1239)) ([90b18e2](https://github.com/seatsurfing/seatsurfing/commit/90b18e22165033a2b74167ee3e5538cfe38a9c2d))
* **deps:** bump @types/node from 24.3.0 to 24.3.1 in /booking-ui ([#1240](https://github.com/seatsurfing/seatsurfing/issues/1240)) ([15b8140](https://github.com/seatsurfing/seatsurfing/commit/15b8140934e17d7f133c0d7775b7bd3d166e2606))
* **deps:** bump @types/node from 24.3.0 to 24.3.1 in /e2e ([#1241](https://github.com/seatsurfing/seatsurfing/issues/1241)) ([b2aac50](https://github.com/seatsurfing/seatsurfing/commit/b2aac5000d83a1a1d431007c32ca3749bc9cbb1b))
* **deps:** bump eslint from 9.34.0 to 9.35.0 in /admin-ui ([#1247](https://github.com/seatsurfing/seatsurfing/issues/1247)) ([67f7e29](https://github.com/seatsurfing/seatsurfing/commit/67f7e29ebf6cc74f39b4618e9537eacfbeff6696))
* **deps:** bump eslint from 9.34.0 to 9.35.0 in /booking-ui ([#1248](https://github.com/seatsurfing/seatsurfing/issues/1248)) ([6203036](https://github.com/seatsurfing/seatsurfing/commit/62030367469ec9318121a90ff591fd4f5734a04a))
* **deps:** bump golang.org/x/crypto from 0.41.0 to 0.42.0 in /server ([#1252](https://github.com/seatsurfing/seatsurfing/issues/1252)) ([fb3dddf](https://github.com/seatsurfing/seatsurfing/commit/fb3dddfded7002b974cb89a4cd8ff0c0aa4487f8))
* **deps:** bump golang.org/x/oauth2 from 0.30.0 to 0.31.0 in /server ([#1253](https://github.com/seatsurfing/seatsurfing/issues/1253)) ([33ea6f0](https://github.com/seatsurfing/seatsurfing/commit/33ea6f0706e88f1ba1d7406e105ed58ea09ca5f4))
* prevent whitespaces in OAuth provider client id and client secret ([#1251](https://github.com/seatsurfing/seatsurfing/issues/1251)) ([cb125e7](https://github.com/seatsurfing/seatsurfing/commit/cb125e7f8cf577ec1c56d96f9dd485fc306512f3))

## [1.39.8](https://github.com/seatsurfing/seatsurfing/compare/v1.39.7...v1.39.8) (2025-09-03)


### Bug Fixes

* docker healthcheck ([#1236](https://github.com/seatsurfing/seatsurfing/issues/1236)) ([6e53149](https://github.com/seatsurfing/seatsurfing/commit/6e53149a62658d5d4204a29f6987157a6e91e9c7))

## [1.39.7](https://github.com/seatsurfing/seatsurfing/compare/v1.39.6...v1.39.7) (2025-08-31)


### Bug Fixes

* fix calculation for min. booking hours ([#1231](https://github.com/seatsurfing/seatsurfing/issues/1231)) ([636b30f](https://github.com/seatsurfing/seatsurfing/commit/636b30f3d311ff30ef4481819a7deb3a890cf1a1))

## [1.39.6](https://github.com/seatsurfing/seatsurfing/compare/v1.39.5...v1.39.6) (2025-08-31)


### Bug Fixes

* **deps:** bump @types/react-dom from 19.1.7 to 19.1.9 in /admin-ui ([#1229](https://github.com/seatsurfing/seatsurfing/issues/1229)) ([41406a1](https://github.com/seatsurfing/seatsurfing/commit/41406a17ccc4700171bfb5886d3beb5587a42005))
* **deps:** bump @types/react-dom from 19.1.7 to 19.1.9 in /booking-ui ([#1230](https://github.com/seatsurfing/seatsurfing/issues/1230)) ([3ea4477](https://github.com/seatsurfing/seatsurfing/commit/3ea4477350941176a24785dc56191877491bc5fc))
* **deps:** bump bootstrap from 5.3.7 to 5.3.8 in /admin-ui ([#1220](https://github.com/seatsurfing/seatsurfing/issues/1220)) ([05c6f86](https://github.com/seatsurfing/seatsurfing/commit/05c6f8608133510ff2dfcb121b543578a4d0e405))
* **deps:** bump bootstrap from 5.3.7 to 5.3.8 in /booking-ui ([#1221](https://github.com/seatsurfing/seatsurfing/issues/1221)) ([f8c1174](https://github.com/seatsurfing/seatsurfing/commit/f8c117457c7bd7d12a8c7a175bf487c9dfc9edbe))
* **deps:** bump eslint from 9.33.0 to 9.34.0 in /admin-ui ([#1216](https://github.com/seatsurfing/seatsurfing/issues/1216)) ([259be02](https://github.com/seatsurfing/seatsurfing/commit/259be02070d288afc4af55faa80650167d96c1af))
* **deps:** bump eslint from 9.33.0 to 9.34.0 in /booking-ui ([#1215](https://github.com/seatsurfing/seatsurfing/issues/1215)) ([41a1918](https://github.com/seatsurfing/seatsurfing/commit/41a1918db963c9570caefac57098d0eb18f8426b))
* **deps:** bump eslint-config-next from 15.5.0 to 15.5.2 in /admin-ui ([#1227](https://github.com/seatsurfing/seatsurfing/issues/1227)) ([6ad0947](https://github.com/seatsurfing/seatsurfing/commit/6ad0947bb14b3169077403a2220ac43757700814))
* **deps:** bump eslint-config-next from 15.5.0 to 15.5.2 in /booking-ui ([#1228](https://github.com/seatsurfing/seatsurfing/issues/1228)) ([a0a7779](https://github.com/seatsurfing/seatsurfing/commit/a0a7779099069267c29d4acf9d0e3e24bf476365))
* **deps:** bump next from 15.5.0 to 15.5.2 in /admin-ui ([#1226](https://github.com/seatsurfing/seatsurfing/issues/1226)) ([f5b7d8d](https://github.com/seatsurfing/seatsurfing/commit/f5b7d8de109374341d21f30e6f8706e6238f9dd3))
* **deps:** bump next from 15.5.0 to 15.5.2 in /booking-ui ([#1225](https://github.com/seatsurfing/seatsurfing/issues/1225)) ([c4d2938](https://github.com/seatsurfing/seatsurfing/commit/c4d2938e4caaacf3265effb9816b84ba72786ec5))
* disable password change when logging in via IdP ([#1212](https://github.com/seatsurfing/seatsurfing/issues/1212)) ([61660c9](https://github.com/seatsurfing/seatsurfing/commit/61660c9fd1b513fce8f68b20f078c85f5e29a656))

## [1.39.5](https://github.com/seatsurfing/seatsurfing/compare/v1.39.4...v1.39.5) (2025-08-24)


### Bug Fixes

* **lang:** add Spanish translation ([#1208](https://github.com/seatsurfing/seatsurfing/issues/1208)) ([ea868b5](https://github.com/seatsurfing/seatsurfing/commit/ea868b5d26873a251702e9c51be56fede130d789))

## [1.39.4](https://github.com/seatsurfing/seatsurfing/compare/v1.39.3...v1.39.4) (2025-08-22)


### Bug Fixes

* **deps:** bump @playwright/test from 1.54.2 to 1.55.0 in /e2e ([#1204](https://github.com/seatsurfing/seatsurfing/issues/1204)) ([0726e2c](https://github.com/seatsurfing/seatsurfing/commit/0726e2ccc3a66d7503cb8f28a4be9cdcf8bad9bf))
* **deps:** bump eslint-config-next from 15.4.6 to 15.5.0 in /admin-ui ([#1201](https://github.com/seatsurfing/seatsurfing/issues/1201)) ([9e07feb](https://github.com/seatsurfing/seatsurfing/commit/9e07febff08ad6cf0c746f93939c5f02982295e2))
* **deps:** bump eslint-config-next from 15.4.6 to 15.5.0 in /booking-ui ([#1203](https://github.com/seatsurfing/seatsurfing/issues/1203)) ([c317bc8](https://github.com/seatsurfing/seatsurfing/commit/c317bc8ad24f7e0ffacaa4bdfee9c91d07e53582))
* **deps:** bump next from 15.4.6 to 15.5.0 in /admin-ui ([#1200](https://github.com/seatsurfing/seatsurfing/issues/1200)) ([f5dfbd5](https://github.com/seatsurfing/seatsurfing/commit/f5dfbd5978ec11c5f20e47dc46c9a8f7fd5d52bf))
* **deps:** bump next from 15.4.6 to 15.5.0 in /booking-ui ([#1202](https://github.com/seatsurfing/seatsurfing/issues/1202)) ([9f21fac](https://github.com/seatsurfing/seatsurfing/commit/9f21fac9509c88177567cfbd8c6b2f798c5b717a))
* **deps:** bump react-router-dom from 7.8.1 to 7.8.2 in /admin-ui ([#1206](https://github.com/seatsurfing/seatsurfing/issues/1206)) ([c83e9bb](https://github.com/seatsurfing/seatsurfing/commit/c83e9bbe7a60043eb0b100fa1b8ce3b4a7ee39e4))
* **lang:** add Polish translations ([#1194](https://github.com/seatsurfing/seatsurfing/issues/1194)) ([6fbbae6](https://github.com/seatsurfing/seatsurfing/commit/6fbbae615eafd64211a5a284b35fe6f9bd95fb65))

## [1.39.3](https://github.com/seatsurfing/seatsurfing/compare/v1.39.2...v1.39.3) (2025-08-19)


### Bug Fixes

* add Portuguese translations ([#1192](https://github.com/seatsurfing/seatsurfing/issues/1192)) ([001d797](https://github.com/seatsurfing/seatsurfing/commit/001d7972e6ea27b76c4f8c0d961bad2085ae4655))
* **deps:** bump @types/node from 24.2.1 to 24.3.0 in /admin-ui ([#1184](https://github.com/seatsurfing/seatsurfing/issues/1184)) ([1b100ed](https://github.com/seatsurfing/seatsurfing/commit/1b100ed979a1e151620ef4335f32f60f86543ab2))
* **deps:** bump @types/node from 24.2.1 to 24.3.0 in /booking-ui ([#1185](https://github.com/seatsurfing/seatsurfing/issues/1185)) ([719aaab](https://github.com/seatsurfing/seatsurfing/commit/719aaabe073e316b5e61ff8e4f519193dd734262))
* **deps:** bump @types/node from 24.2.1 to 24.3.0 in /e2e ([#1186](https://github.com/seatsurfing/seatsurfing/issues/1186)) ([5566e65](https://github.com/seatsurfing/seatsurfing/commit/5566e65cebf7ebbc9d35692840138992c0ca2859))
* **deps:** bump react-router-dom from 7.8.0 to 7.8.1 in /admin-ui ([#1191](https://github.com/seatsurfing/seatsurfing/issues/1191)) ([0ad8ab2](https://github.com/seatsurfing/seatsurfing/commit/0ad8ab205001ce6c4ebf864c57fc513a4ea566b9))

## [1.39.2](https://github.com/seatsurfing/seatsurfing/compare/v1.39.1...v1.39.2) (2025-08-15)


### Bug Fixes

* improve GetAllDaysPassedSinceSignup function ([#1187](https://github.com/seatsurfing/seatsurfing/issues/1187)) ([98ed8d1](https://github.com/seatsurfing/seatsurfing/commit/98ed8d16bcbcbe6da6565ace41cb47d9ef08419d))

## [1.39.1](https://github.com/seatsurfing/seatsurfing/compare/v1.39.0...v1.39.1) (2025-08-15)


### Bug Fixes

* **deps:** bump eslint from 9.32.0 to 9.33.0 in /admin-ui ([#1179](https://github.com/seatsurfing/seatsurfing/issues/1179)) ([f3037c6](https://github.com/seatsurfing/seatsurfing/commit/f3037c68b2982fb84b5665241897a808bb251896))
* **deps:** bump eslint from 9.32.0 to 9.33.0 in /booking-ui ([#1180](https://github.com/seatsurfing/seatsurfing/issues/1180)) ([880f543](https://github.com/seatsurfing/seatsurfing/commit/880f543246c1a1f8662e16f01b4584a5e5477cb3))
* **deps:** bump library/golang from 1.24-bookworm to 1.25-bookworm ([#1182](https://github.com/seatsurfing/seatsurfing/issues/1182)) ([5062367](https://github.com/seatsurfing/seatsurfing/commit/5062367cb59760ebbb44d748cf0e17f352ed9b60))
* update german translation for "add" ([#1181](https://github.com/seatsurfing/seatsurfing/issues/1181)) ([a57e282](https://github.com/seatsurfing/seatsurfing/commit/a57e282b69877cfaa894b8c06226ad96926998d5))

## [1.39.0](https://github.com/seatsurfing/seatsurfing/compare/v1.38.3...v1.39.0) (2025-08-09)


### Features

* refactored credentials handling and persistence in frontends ([#1174](https://github.com/seatsurfing/seatsurfing/issues/1174)) ([f80b630](https://github.com/seatsurfing/seatsurfing/commit/f80b630f2a3dd713775d9ea6f812e177594d7a02))


### Bug Fixes

* **deps:** bump @types/node from 24.2.0 to 24.2.1 in /admin-ui ([#1171](https://github.com/seatsurfing/seatsurfing/issues/1171)) ([d0f1aec](https://github.com/seatsurfing/seatsurfing/commit/d0f1aecf5414d86661b079207464902c766178c8))
* **deps:** bump @types/node from 24.2.0 to 24.2.1 in /booking-ui ([#1172](https://github.com/seatsurfing/seatsurfing/issues/1172)) ([f92eb79](https://github.com/seatsurfing/seatsurfing/commit/f92eb79746513bf358ba94f46d14c679b8d113c2))
* **deps:** bump @types/node from 24.2.0 to 24.2.1 in /e2e ([#1173](https://github.com/seatsurfing/seatsurfing/issues/1173)) ([b3f344c](https://github.com/seatsurfing/seatsurfing/commit/b3f344cb53030e176e0e345e7914fc69fcca97d1))
* improve resilience when saving locations/spaces ([#1177](https://github.com/seatsurfing/seatsurfing/issues/1177)) ([0f31067](https://github.com/seatsurfing/seatsurfing/commit/0f31067d1a8ffc53a4d56fdaf4041cb4ca9a2175))
* incorrect access token expiry ([#1176](https://github.com/seatsurfing/seatsurfing/issues/1176)) ([3f0007e](https://github.com/seatsurfing/seatsurfing/commit/3f0007ea7404559f12d113ab55e5497fcdccc893))

## [1.38.3](https://github.com/seatsurfing/seatsurfing/compare/v1.38.2...v1.38.3) (2025-08-08)


### Bug Fixes

* **deps:** bump eslint-config-next from 15.4.5 to 15.4.6 in /admin-ui ([#1162](https://github.com/seatsurfing/seatsurfing/issues/1162)) ([5e4f4f7](https://github.com/seatsurfing/seatsurfing/commit/5e4f4f74ec1739107d67a5eed0f661fe8aae1d4c))
* **deps:** bump eslint-config-next from 15.4.5 to 15.4.6 in /booking-ui ([#1164](https://github.com/seatsurfing/seatsurfing/issues/1164)) ([3d32866](https://github.com/seatsurfing/seatsurfing/commit/3d32866eb484bef5265b77fe1f513a549aad71f9))
* **deps:** bump github.com/valkey-io/valkey-go from 1.0.63 to 1.0.64 in /server ([#1166](https://github.com/seatsurfing/seatsurfing/issues/1166)) ([10b7e13](https://github.com/seatsurfing/seatsurfing/commit/10b7e13c9d98f61d1ae0afb4989107cdde9531e4))
* **deps:** bump golang.org/x/crypto from 0.40.0 to 0.41.0 in /server ([#1165](https://github.com/seatsurfing/seatsurfing/issues/1165)) ([fb86183](https://github.com/seatsurfing/seatsurfing/commit/fb86183ba3132af29da31f37822315d2b5c55e89))
* **deps:** bump next from 15.4.5 to 15.4.6 in /admin-ui ([#1161](https://github.com/seatsurfing/seatsurfing/issues/1161)) ([7b43a8e](https://github.com/seatsurfing/seatsurfing/commit/7b43a8ec596df8c18892bde752c44d109f13d01b))
* **deps:** bump next from 15.4.5 to 15.4.6 in /booking-ui ([#1163](https://github.com/seatsurfing/seatsurfing/issues/1163)) ([3923062](https://github.com/seatsurfing/seatsurfing/commit/39230624183193837839079a98aeadacaed90f68))
* **deps:** bump react-router-dom from 7.7.1 to 7.8.0 in /admin-ui ([#1160](https://github.com/seatsurfing/seatsurfing/issues/1160)) ([c41155a](https://github.com/seatsurfing/seatsurfing/commit/c41155aa9e8dbe4f20644e662248101d139d11ee))
* stop polling pending approvals after logout ([#1167](https://github.com/seatsurfing/seatsurfing/issues/1167)) ([e8eb864](https://github.com/seatsurfing/seatsurfing/commit/e8eb86423d0471c29a167f731c59dd52ce68b603))

## [1.38.2](https://github.com/seatsurfing/seatsurfing/compare/v1.38.1...v1.38.2) (2025-08-07)


### Bug Fixes

* add method for selecting orgs by signup date ([#1158](https://github.com/seatsurfing/seatsurfing/issues/1158)) ([c5d59cb](https://github.com/seatsurfing/seatsurfing/commit/c5d59cbc508569da09409fc60ba15d862de578d5))
* **deps:** bump @types/node from 24.1.0 to 24.2.0 in /admin-ui ([#1150](https://github.com/seatsurfing/seatsurfing/issues/1150)) ([3ef1eb6](https://github.com/seatsurfing/seatsurfing/commit/3ef1eb6cbb18bf04332c56e9123b91ebdc4fce36))
* **deps:** bump @types/node from 24.1.0 to 24.2.0 in /booking-ui ([#1149](https://github.com/seatsurfing/seatsurfing/issues/1149)) ([aecfc37](https://github.com/seatsurfing/seatsurfing/commit/aecfc37e4c7a3759d1720450dbfa81628643f872))
* **deps:** bump @types/node from 24.1.0 to 24.2.0 in /e2e ([#1151](https://github.com/seatsurfing/seatsurfing/issues/1151)) ([c77a581](https://github.com/seatsurfing/seatsurfing/commit/c77a58107a10c1e82dc7143a1e8f160a4af64615))
* **deps:** bump react-date-picker from 11.0.0 to 12.0.1 in /admin-ui ([#1153](https://github.com/seatsurfing/seatsurfing/issues/1153)) ([1228816](https://github.com/seatsurfing/seatsurfing/commit/12288168078917e8752d4a98b3312b6cc1f9ebe3))
* **deps:** bump react-date-picker from 11.0.0 to 12.0.1 in /booking-ui ([#1154](https://github.com/seatsurfing/seatsurfing/issues/1154)) ([201e0bb](https://github.com/seatsurfing/seatsurfing/commit/201e0bb142d5c5b80de7b30af9289236f3031d83))
* **deps:** bump react-datetime-picker from 6.0.1 to 7.0.1 in /admin-ui ([#1156](https://github.com/seatsurfing/seatsurfing/issues/1156)) ([e8cc0cd](https://github.com/seatsurfing/seatsurfing/commit/e8cc0cd5463bf7f531084d79bd73fa981cc01bc5))
* **deps:** bump react-datetime-picker from 6.0.1 to 7.0.1 in /booking-ui ([#1155](https://github.com/seatsurfing/seatsurfing/issues/1155)) ([ec19d00](https://github.com/seatsurfing/seatsurfing/commit/ec19d00453a1c6edd87c97ce4f208d07507979ef))
* support conditions in email templates ([#1147](https://github.com/seatsurfing/seatsurfing/issues/1147)) ([3b550a3](https://github.com/seatsurfing/seatsurfing/commit/3b550a3dc77b270374c19c57ea2c0e263063e494))

## [1.38.1](https://github.com/seatsurfing/seatsurfing/compare/v1.38.0...v1.38.1) (2025-08-02)


### Bug Fixes

* **deps:** bump @playwright/test from 1.54.1 to 1.54.2 in /e2e ([#1144](https://github.com/seatsurfing/seatsurfing/issues/1144)) ([9e6e731](https://github.com/seatsurfing/seatsurfing/commit/9e6e731bb7bb9e0f41f4b6f141d3425ec60fc144))
* make sure random code generator always returns a 6 digit code ([#1145](https://github.com/seatsurfing/seatsurfing/issues/1145)) ([794a913](https://github.com/seatsurfing/seatsurfing/commit/794a913e246c0b9d1f7314d94bd4b7434aea7b0e))

## [1.38.0](https://github.com/seatsurfing/seatsurfing/compare/v1.37.2...v1.38.0) (2025-07-31)


### Features

* add ability to change org name and contact details in Admin UI ([#1140](https://github.com/seatsurfing/seatsurfing/issues/1140)) ([b054dc5](https://github.com/seatsurfing/seatsurfing/commit/b054dc5082d18eb03163b6455d84b98bfb333dd7))
* use custom DNS resolver in domain accessibility verification http client ([#1125](https://github.com/seatsurfing/seatsurfing/issues/1125)) ([c76fa86](https://github.com/seatsurfing/seatsurfing/commit/c76fa86d8080ddd96129a0d43792dabc21f8b04c))


### Bug Fixes

* allow images via https in booking ui in order to show custom logos ([#1132](https://github.com/seatsurfing/seatsurfing/issues/1132)) ([fb8ce27](https://github.com/seatsurfing/seatsurfing/commit/fb8ce27c2b91dc75fce9bb3679184375de0e4f62))
* **deps:** bump @types/react-dom from 19.1.6 to 19.1.7 in /admin-ui ([#1133](https://github.com/seatsurfing/seatsurfing/issues/1133)) ([a1e2548](https://github.com/seatsurfing/seatsurfing/commit/a1e2548d37f927c414f8f1cd90d88183d911c68a))
* **deps:** bump @types/react-dom from 19.1.6 to 19.1.7 in /booking-ui ([#1134](https://github.com/seatsurfing/seatsurfing/issues/1134)) ([9b8a2bd](https://github.com/seatsurfing/seatsurfing/commit/9b8a2bd592886052a4f0e73e2322a61a7b9fc4e3))
* **deps:** bump eslint-config-next from 15.4.4 to 15.4.5 in /admin-ui ([#1136](https://github.com/seatsurfing/seatsurfing/issues/1136)) ([c8fe53b](https://github.com/seatsurfing/seatsurfing/commit/c8fe53b4ad9107e1f24335f5158806ee3f36cf2d))
* **deps:** bump eslint-config-next from 15.4.4 to 15.4.5 in /booking-ui ([#1138](https://github.com/seatsurfing/seatsurfing/issues/1138)) ([ec316bc](https://github.com/seatsurfing/seatsurfing/commit/ec316bc24762cd927dd86647a0d833d990a799bb))
* **deps:** bump github.com/golang-jwt/jwt/v5 from 5.2.3 to 5.3.0 in /server ([#1139](https://github.com/seatsurfing/seatsurfing/issues/1139)) ([d0a798d](https://github.com/seatsurfing/seatsurfing/commit/d0a798d57c20b617a7333584bef89ec895a87dd0))
* **deps:** bump next from 15.4.4 to 15.4.5 in /admin-ui ([#1135](https://github.com/seatsurfing/seatsurfing/issues/1135)) ([1da8e63](https://github.com/seatsurfing/seatsurfing/commit/1da8e630de03ace6ee2561440585448dac8cded9))
* **deps:** bump next from 15.4.4 to 15.4.5 in /booking-ui ([#1137](https://github.com/seatsurfing/seatsurfing/issues/1137)) ([304ee72](https://github.com/seatsurfing/seatsurfing/commit/304ee72480f39f490e1c523a1777490dc004c585))
* **deps:** bump react-dom from 19.1.0 to 19.1.1 in /admin-ui ([#1127](https://github.com/seatsurfing/seatsurfing/issues/1127)) ([9fd6e0c](https://github.com/seatsurfing/seatsurfing/commit/9fd6e0c1360e4ec9d15aa2d018e4923e7bd031a0))
* **deps:** bump react-dom from 19.1.0 to 19.1.1 in /booking-ui ([#1130](https://github.com/seatsurfing/seatsurfing/issues/1130)) ([3fe4af8](https://github.com/seatsurfing/seatsurfing/commit/3fe4af8b8c40c82af7c0fe6b8ac6ef90a15219a3))
* **deps:** bump typescript from 5.8.3 to 5.9.2 in /commons/ts ([#1141](https://github.com/seatsurfing/seatsurfing/issues/1141)) ([97cfb8d](https://github.com/seatsurfing/seatsurfing/commit/97cfb8d1d69ddba9146674a847e0bb05e45fc94f))

## [1.37.2](https://github.com/seatsurfing/seatsurfing/compare/v1.37.1...v1.37.2) (2025-07-26)


### Bug Fixes

* **deps:** bump eslint from 9.31.0 to 9.32.0 in /admin-ui ([#1118](https://github.com/seatsurfing/seatsurfing/issues/1118)) ([c0d9f19](https://github.com/seatsurfing/seatsurfing/commit/c0d9f196fbaacc7a5bc57706027ef6170945926c))
* **deps:** bump eslint from 9.31.0 to 9.32.0 in /booking-ui ([#1122](https://github.com/seatsurfing/seatsurfing/issues/1122)) ([13f7ab1](https://github.com/seatsurfing/seatsurfing/commit/13f7ab11d2543d00b6b605fe5d2a1a7270bfb6b7))
* **deps:** bump eslint-config-next from 15.4.3 to 15.4.4 in /admin-ui ([#1117](https://github.com/seatsurfing/seatsurfing/issues/1117)) ([3acd7ce](https://github.com/seatsurfing/seatsurfing/commit/3acd7ce37e8c03554a23917e5ae5e79d7d48b21e))
* **deps:** bump eslint-config-next from 15.4.3 to 15.4.4 in /booking-ui ([#1121](https://github.com/seatsurfing/seatsurfing/issues/1121)) ([c8d1f28](https://github.com/seatsurfing/seatsurfing/commit/c8d1f284cb2288dac11ec36646131cf2d1ed25e9))
* **deps:** bump next from 15.4.3 to 15.4.4 in /admin-ui ([#1119](https://github.com/seatsurfing/seatsurfing/issues/1119)) ([4998ba2](https://github.com/seatsurfing/seatsurfing/commit/4998ba2453e37b243913362630d6dd639ba3d458))
* **deps:** bump next from 15.4.3 to 15.4.4 in /booking-ui ([#1120](https://github.com/seatsurfing/seatsurfing/issues/1120)) ([0929268](https://github.com/seatsurfing/seatsurfing/commit/0929268e538935d4f33f2ef5468128bcb3878437))

## [1.37.1](https://github.com/seatsurfing/seatsurfing/compare/v1.37.0...v1.37.1) (2025-07-24)


### Bug Fixes

* **deps:** bump @types/node from 24.0.15 to 24.1.0 in /admin-ui ([#1104](https://github.com/seatsurfing/seatsurfing/issues/1104)) ([19522e6](https://github.com/seatsurfing/seatsurfing/commit/19522e6fae7ef81c3ee2e26e70bb6aec19004f94))
* **deps:** bump @types/node from 24.0.15 to 24.1.0 in /booking-ui ([#1105](https://github.com/seatsurfing/seatsurfing/issues/1105)) ([4c2d847](https://github.com/seatsurfing/seatsurfing/commit/4c2d84730489ca38569d72d33a73af08a802edb2))
* **deps:** bump @types/node from 24.0.15 to 24.1.0 in /e2e ([#1106](https://github.com/seatsurfing/seatsurfing/issues/1106)) ([a95d46a](https://github.com/seatsurfing/seatsurfing/commit/a95d46ac145fcff4fad8035ba3ec25b334349609))
* **deps:** bump eslint-config-next from 15.4.2 to 15.4.3 in /admin-ui ([#1107](https://github.com/seatsurfing/seatsurfing/issues/1107)) ([311cc13](https://github.com/seatsurfing/seatsurfing/commit/311cc1352c09d0587392479fdf0911de2d852556))
* **deps:** bump eslint-config-next from 15.4.2 to 15.4.3 in /booking-ui ([#1109](https://github.com/seatsurfing/seatsurfing/issues/1109)) ([899895b](https://github.com/seatsurfing/seatsurfing/commit/899895b8cbefc39d93a381264d4a92a34718933d))
* **deps:** bump next from 15.4.2 to 15.4.3 in /admin-ui ([#1108](https://github.com/seatsurfing/seatsurfing/issues/1108)) ([27c94a2](https://github.com/seatsurfing/seatsurfing/commit/27c94a2d8ca93058d3fcba8ee5f6aa55877fdd20))
* **deps:** bump next from 15.4.2 to 15.4.3 in /booking-ui ([#1110](https://github.com/seatsurfing/seatsurfing/issues/1110)) ([ddd22b1](https://github.com/seatsurfing/seatsurfing/commit/ddd22b1d773762592409dce208d2a3cb92b25b1b))
* **deps:** bump react-router-dom from 7.7.0 to 7.7.1 in /admin-ui ([#1111](https://github.com/seatsurfing/seatsurfing/issues/1111)) ([2d9d0f8](https://github.com/seatsurfing/seatsurfing/commit/2d9d0f80cac7a4015451be034a507e22e0162faf))
* ensure space position is int instead of float ([#1113](https://github.com/seatsurfing/seatsurfing/issues/1113)) ([3ec437c](https://github.com/seatsurfing/seatsurfing/commit/3ec437c0c78c3f9781768c9a7ad1f43987aa8b52))

## [1.37.0](https://github.com/seatsurfing/seatsurfing/compare/v1.36.8...v1.37.0) (2025-07-20)


### Features

* add proxy to frontends in dev mode ([#1073](https://github.com/seatsurfing/seatsurfing/issues/1073)) ([f6e4a14](https://github.com/seatsurfing/seatsurfing/commit/f6e4a14edc1725ddb63b07d0bc8222f3d23c7524))
* display subscription upgrade hint in Admin UI (cloud-hosted only) ([#1075](https://github.com/seatsurfing/seatsurfing/issues/1075)) ([61bbdaa](https://github.com/seatsurfing/seatsurfing/commit/61bbdaa9cc12be9bdbb28abf09c5a489a0e063fb))
* display upgrade hints in approvals and groups page (cloud-hosted only) ([#1087](https://github.com/seatsurfing/seatsurfing/issues/1087)) ([0dcece1](https://github.com/seatsurfing/seatsurfing/commit/0dcece1e9006900b619b54847f726b1e242070de))
* feedback button in admin ui (cloud-hosted only) ([#1092](https://github.com/seatsurfing/seatsurfing/issues/1092)) ([cf81173](https://github.com/seatsurfing/seatsurfing/commit/cf81173c6351898aa4251ec781922b3986495c23))
* healthcheck route for native docker healtcheck instruction ([#1069](https://github.com/seatsurfing/seatsurfing/issues/1069)) ([654ec0b](https://github.com/seatsurfing/seatsurfing/commit/654ec0b515559b1ebe30ab25ba2dd58cda8c111a))


### Bug Fixes

* **deps:** bump @types/node from 24.0.13 to 24.0.14 in /admin-ui ([#1081](https://github.com/seatsurfing/seatsurfing/issues/1081)) ([25cc5d0](https://github.com/seatsurfing/seatsurfing/commit/25cc5d04be9d4f3722bfe230a35513db0e7a4f41))
* **deps:** bump @types/node from 24.0.13 to 24.0.14 in /booking-ui ([#1082](https://github.com/seatsurfing/seatsurfing/issues/1082)) ([b9f3b84](https://github.com/seatsurfing/seatsurfing/commit/b9f3b84caf35443a9ce200bf837920e99a0d99f1))
* **deps:** bump @types/node from 24.0.13 to 24.0.14 in /e2e ([#1085](https://github.com/seatsurfing/seatsurfing/issues/1085)) ([9834c76](https://github.com/seatsurfing/seatsurfing/commit/9834c769cfbf0999adeef80a5db5f9b0a5c904de))
* **deps:** bump @types/node from 24.0.14 to 24.0.15 in /admin-ui ([#1097](https://github.com/seatsurfing/seatsurfing/issues/1097)) ([4889541](https://github.com/seatsurfing/seatsurfing/commit/48895412a9051eaa24d0d2c5d778953c07b0e9da))
* **deps:** bump @types/node from 24.0.14 to 24.0.15 in /booking-ui ([#1101](https://github.com/seatsurfing/seatsurfing/issues/1101)) ([0880e46](https://github.com/seatsurfing/seatsurfing/commit/0880e46cea90e6a5fbeb7bc7bca0c4b13ce4c237))
* **deps:** bump @types/node from 24.0.14 to 24.0.15 in /e2e ([#1102](https://github.com/seatsurfing/seatsurfing/issues/1102)) ([49576aa](https://github.com/seatsurfing/seatsurfing/commit/49576aa973cf6d6c6b5a5b54e5e797e2dd22012d))
* **deps:** bump eslint from 9.30.1 to 9.31.0 in /admin-ui ([#1078](https://github.com/seatsurfing/seatsurfing/issues/1078)) ([130486c](https://github.com/seatsurfing/seatsurfing/commit/130486c30729e9f9258632475a820af2ff30f2ab))
* **deps:** bump eslint from 9.30.1 to 9.31.0 in /booking-ui ([#1077](https://github.com/seatsurfing/seatsurfing/issues/1077)) ([8b778d7](https://github.com/seatsurfing/seatsurfing/commit/8b778d75044a8961d45e14115042998c094b0dfb))
* **deps:** bump eslint-config-next from 15.3.5 to 15.4.1 in /admin-ui ([#1079](https://github.com/seatsurfing/seatsurfing/issues/1079)) ([0806ef9](https://github.com/seatsurfing/seatsurfing/commit/0806ef9f8f28cf8cc7d81058ed568dbd5e450afe))
* **deps:** bump eslint-config-next from 15.3.5 to 15.4.1 in /booking-ui ([#1083](https://github.com/seatsurfing/seatsurfing/issues/1083)) ([21f581e](https://github.com/seatsurfing/seatsurfing/commit/21f581ebb7d9f02fc1cfa15f8d467ce713cbd715))
* **deps:** bump eslint-config-next from 15.4.1 to 15.4.2 in /admin-ui ([#1098](https://github.com/seatsurfing/seatsurfing/issues/1098)) ([652ffc5](https://github.com/seatsurfing/seatsurfing/commit/652ffc5b8d891338c3bcbfdd923ed4f682387098))
* **deps:** bump eslint-config-next from 15.4.1 to 15.4.2 in /booking-ui ([#1100](https://github.com/seatsurfing/seatsurfing/issues/1100)) ([27f1959](https://github.com/seatsurfing/seatsurfing/commit/27f195952cffb2980b13d045b6d5d9cd8742e6e8))
* **deps:** bump next from 15.3.5 to 15.4.1 in /admin-ui ([#1080](https://github.com/seatsurfing/seatsurfing/issues/1080)) ([ef49cd5](https://github.com/seatsurfing/seatsurfing/commit/ef49cd5620456855439f425ede2667ddf6639aa5))
* **deps:** bump next from 15.3.5 to 15.4.1 in /booking-ui ([#1084](https://github.com/seatsurfing/seatsurfing/issues/1084)) ([0586e58](https://github.com/seatsurfing/seatsurfing/commit/0586e58e30770d758a516ecf4f0aba3640e886c9))
* **deps:** bump next from 15.4.1 to 15.4.2 in /admin-ui ([#1096](https://github.com/seatsurfing/seatsurfing/issues/1096)) ([54a4ba9](https://github.com/seatsurfing/seatsurfing/commit/54a4ba95344be76e79c0cdc9ebb5a6b813411f47))
* **deps:** bump next from 15.4.1 to 15.4.2 in /booking-ui ([#1099](https://github.com/seatsurfing/seatsurfing/issues/1099)) ([b2ba650](https://github.com/seatsurfing/seatsurfing/commit/b2ba65088891d0187aa761948c03e0e4913c5a3f))
* **deps:** bump react-router-dom from 7.6.3 to 7.7.0 in /admin-ui ([#1089](https://github.com/seatsurfing/seatsurfing/issues/1089)) ([7dd15b9](https://github.com/seatsurfing/seatsurfing/commit/7dd15b925f900e8be23298f5924f8f7abb69baf1))
* **deps:** bump server dependencies ([#1093](https://github.com/seatsurfing/seatsurfing/issues/1093)) ([fdfe497](https://github.com/seatsurfing/seatsurfing/commit/fdfe4973d8d70f7e71e50607d4e93d4060536486))
* **deps:** upgrade server dependencies ([#1072](https://github.com/seatsurfing/seatsurfing/issues/1072)) ([d02ec29](https://github.com/seatsurfing/seatsurfing/commit/d02ec29a503f1710d871d30e3f76f2270a5eebb5))
* disable "allow any user" checkbox if no auth provider exists ([#1091](https://github.com/seatsurfing/seatsurfing/issues/1091)) ([77cd89d](https://github.com/seatsurfing/seatsurfing/commit/77cd89d48a893295b538eabd56ba4ab6217ae975))
* highlight items in Admin UI Sidebar ([#1086](https://github.com/seatsurfing/seatsurfing/issues/1086)) ([03fb359](https://github.com/seatsurfing/seatsurfing/commit/03fb3590597d0ea3fc0febdf754115f0c448afaa))
* improve cloud upgrade hints ([#1090](https://github.com/seatsurfing/seatsurfing/issues/1090)) ([60bb808](https://github.com/seatsurfing/seatsurfing/commit/60bb8086a78ef4ac8fc58087434cb4d954a1116d))

## [1.36.8](https://github.com/seatsurfing/seatsurfing/compare/v1.36.7...v1.36.8) (2025-07-12)


### Bug Fixes

* **deps:** bump @playwright/test from 1.53.2 to 1.54.1 in /e2e ([#1068](https://github.com/seatsurfing/seatsurfing/issues/1068)) ([c56ba61](https://github.com/seatsurfing/seatsurfing/commit/c56ba61dfed6c5e3b3699e4bd382b58fe8de487a))
* **deps:** bump @types/node from 24.0.12 to 24.0.13 in /admin-ui ([#1065](https://github.com/seatsurfing/seatsurfing/issues/1065)) ([93b5718](https://github.com/seatsurfing/seatsurfing/commit/93b57185fb97d935dd9716bc2164afd2179f08d1))
* **deps:** bump @types/node from 24.0.12 to 24.0.13 in /booking-ui ([#1066](https://github.com/seatsurfing/seatsurfing/issues/1066)) ([98586b3](https://github.com/seatsurfing/seatsurfing/commit/98586b3cd0f8a0e6fcf0dfebc5ab9ec783626920))
* **deps:** bump @types/node from 24.0.12 to 24.0.13 in /e2e ([#1067](https://github.com/seatsurfing/seatsurfing/issues/1067)) ([9d26b39](https://github.com/seatsurfing/seatsurfing/commit/9d26b397b602321d09e2eecbecf3d08618ffe74c))
* **deps:** bump excellentexport from 3.9.9 to 3.9.10 in /admin-ui ([#1063](https://github.com/seatsurfing/seatsurfing/issues/1063)) ([d4f4276](https://github.com/seatsurfing/seatsurfing/commit/d4f42763f3d6fd4bef767b2208e4f96368f64e7d))

## [1.36.7](https://github.com/seatsurfing/seatsurfing/compare/v1.36.6...v1.36.7) (2025-07-09)


### Bug Fixes

* **deps:** bump @playwright/test from 1.53.1 to 1.53.2 in /e2e ([#1035](https://github.com/seatsurfing/seatsurfing/issues/1035)) ([1113653](https://github.com/seatsurfing/seatsurfing/commit/1113653602553e01a4cd0b2bda4e318a5cb1d402))
* **deps:** bump @types/node from 24.0.7 to 24.0.12 in /admin-ui ([#1060](https://github.com/seatsurfing/seatsurfing/issues/1060)) ([fbafd4c](https://github.com/seatsurfing/seatsurfing/commit/fbafd4cb73462125d87f81045e8a3d57d70c3bc4))
* **deps:** bump @types/node from 24.0.7 to 24.0.12 in /booking-ui ([#1061](https://github.com/seatsurfing/seatsurfing/issues/1061)) ([9dc94f3](https://github.com/seatsurfing/seatsurfing/commit/9dc94f34cd775a49b37c56b21a134a923796fd52))
* **deps:** bump @types/node from 24.0.7 to 24.0.12 in /e2e ([#1062](https://github.com/seatsurfing/seatsurfing/issues/1062)) ([754702d](https://github.com/seatsurfing/seatsurfing/commit/754702de90d69aed2114496988cd60845826ff9a))
* **deps:** bump eslint from 9.29.0 to 9.30.1 in /admin-ui ([#1041](https://github.com/seatsurfing/seatsurfing/issues/1041)) ([dcaa712](https://github.com/seatsurfing/seatsurfing/commit/dcaa7129b0247c4fab371bca78315d19b77b98c3))
* **deps:** bump eslint from 9.29.0 to 9.30.1 in /booking-ui ([#1043](https://github.com/seatsurfing/seatsurfing/issues/1043)) ([eabecf8](https://github.com/seatsurfing/seatsurfing/commit/eabecf88bf5688c4930a9873ebf422115f3bf3f8))
* **deps:** bump eslint-config-next from 15.3.4 to 15.3.5 in /admin-ui ([#1047](https://github.com/seatsurfing/seatsurfing/issues/1047)) ([4b9625d](https://github.com/seatsurfing/seatsurfing/commit/4b9625df0f44f00f9f4ca8b9e2df086728a8c33e))
* **deps:** bump eslint-config-next from 15.3.4 to 15.3.5 in /booking-ui ([#1049](https://github.com/seatsurfing/seatsurfing/issues/1049)) ([9aa3667](https://github.com/seatsurfing/seatsurfing/commit/9aa366728302f49cabefae10c293721d2f76e664))
* **deps:** bump next from 15.3.4 to 15.3.5 in /admin-ui ([#1048](https://github.com/seatsurfing/seatsurfing/issues/1048)) ([d703a79](https://github.com/seatsurfing/seatsurfing/commit/d703a795f557a41431b8240c1c4e74af520498f8))
* **deps:** bump next from 15.3.4 to 15.3.5 in /booking-ui ([#1050](https://github.com/seatsurfing/seatsurfing/issues/1050)) ([da2c0bd](https://github.com/seatsurfing/seatsurfing/commit/da2c0bd8071c913158f4177e28ae6b676308d4da))
* hide "cancel upcoming bookings" checkbox if not my booking ([#1038](https://github.com/seatsurfing/seatsurfing/issues/1038)) ([2dfb5d8](https://github.com/seatsurfing/seatsurfing/commit/2dfb5d8e1cb136bb1f08de539f28fb194360370a))
* remove i18next dependency ([#1046](https://github.com/seatsurfing/seatsurfing/issues/1046)) ([ad1e3af](https://github.com/seatsurfing/seatsurfing/commit/ad1e3afa5cc1a006f6da5642159ae6a599496e8b))
* show "no filters available info" in filter dialog ([#1037](https://github.com/seatsurfing/seatsurfing/issues/1037)) ([e52bfae](https://github.com/seatsurfing/seatsurfing/commit/e52bfae376000d3f5797d9224815dc2e2cc0d526))
* update fallback login link in admin login form ([#1053](https://github.com/seatsurfing/seatsurfing/issues/1053)) ([8dd59b5](https://github.com/seatsurfing/seatsurfing/commit/8dd59b5c407f8e6c92c51860e964bfaf9f3f9b9f))
* update link text to fallback login form ([#1052](https://github.com/seatsurfing/seatsurfing/issues/1052)) ([6cc0732](https://github.com/seatsurfing/seatsurfing/commit/6cc073234e1fa291d788b3020cbf1a3b55a17766))

## [1.36.6](https://github.com/seatsurfing/seatsurfing/compare/v1.36.5...v1.36.6) (2025-06-29)


### Bug Fixes

* add missing German translations ([#1028](https://github.com/seatsurfing/seatsurfing/issues/1028)) ([5c6c3db](https://github.com/seatsurfing/seatsurfing/commit/5c6c3db6d53bc7c612e1a59f7acc99f5e2f87b90))
* **deps:** bump @types/node from 24.0.4 to 24.0.5 in /admin-ui ([#1022](https://github.com/seatsurfing/seatsurfing/issues/1022)) ([ec18a16](https://github.com/seatsurfing/seatsurfing/commit/ec18a162e218a9d3ac32dd760caf51b3f8b1d8fc))
* **deps:** bump @types/node from 24.0.4 to 24.0.5 in /booking-ui ([#1023](https://github.com/seatsurfing/seatsurfing/issues/1023)) ([3cb1ebc](https://github.com/seatsurfing/seatsurfing/commit/3cb1ebc38c5c6d0c79097b80a8651d21696ec741))
* **deps:** bump @types/node from 24.0.4 to 24.0.5 in /e2e ([#1024](https://github.com/seatsurfing/seatsurfing/issues/1024)) ([96fc6d2](https://github.com/seatsurfing/seatsurfing/commit/96fc6d2400e7a1858e219d301e8cc6ce7547c762))
* **deps:** bump react-router-dom from 7.6.2 to 7.6.3 in /admin-ui ([#1021](https://github.com/seatsurfing/seatsurfing/issues/1021)) ([85cd91a](https://github.com/seatsurfing/seatsurfing/commit/85cd91a9f04a0abbc140b31ba5c5d05205c838ca))
* improved playwright test resilience ([#1025](https://github.com/seatsurfing/seatsurfing/issues/1025)) ([913a913](https://github.com/seatsurfing/seatsurfing/commit/913a913fd6a2c34f647ae96d5cbe7adf20927722))
* script for adding missing translations ([#1027](https://github.com/seatsurfing/seatsurfing/issues/1027)) ([e32da8d](https://github.com/seatsurfing/seatsurfing/commit/e32da8d94a639d9a4d7a1a80615a3690239fa19f))

## [1.36.5](https://github.com/seatsurfing/seatsurfing/compare/v1.36.4...v1.36.5) (2025-06-24)


### Bug Fixes

* **deps:** bump @types/node from 24.0.3 to 24.0.4 in /admin-ui ([#1015](https://github.com/seatsurfing/seatsurfing/issues/1015)) ([b4c36c1](https://github.com/seatsurfing/seatsurfing/commit/b4c36c12b64b21e13d2d365ac8101bdb718a865d))
* **deps:** bump @types/node from 24.0.3 to 24.0.4 in /booking-ui ([#1016](https://github.com/seatsurfing/seatsurfing/issues/1016)) ([a918273](https://github.com/seatsurfing/seatsurfing/commit/a9182739f0dcb1041f13aaf2f4b02d70fecc85c8))
* **deps:** bump @types/node from 24.0.3 to 24.0.4 in /e2e ([#1017](https://github.com/seatsurfing/seatsurfing/issues/1017)) ([f1c3f93](https://github.com/seatsurfing/seatsurfing/commit/f1c3f93ef224fcda6624df4f3e175d12e1ba0c30))
* ensure that a recurring booking includes start date's weekday (frontend) ([#1018](https://github.com/seatsurfing/seatsurfing/issues/1018)) ([a6be286](https://github.com/seatsurfing/seatsurfing/commit/a6be2868e6c1444840baef56e9cd010c74e7bf21))
* prevent crash when a weekly recurring booking does not include start date's weekday (backend) ([#1013](https://github.com/seatsurfing/seatsurfing/issues/1013)) ([ba8ade4](https://github.com/seatsurfing/seatsurfing/commit/ba8ade4b4fcf148a4c55bd2e39df64ac186903b6))
* update French translation in booking UI ([#1014](https://github.com/seatsurfing/seatsurfing/issues/1014)) ([ff1b96f](https://github.com/seatsurfing/seatsurfing/commit/ff1b96f5d6cbd73e4f605153db18db41ae9f8066))

## [1.36.4](https://github.com/seatsurfing/seatsurfing/compare/v1.36.3...v1.36.4) (2025-06-23)


### Bug Fixes

* prevent placing a recurring booking with zero actual bookings ([#1010](https://github.com/seatsurfing/seatsurfing/issues/1010)) ([4971c4f](https://github.com/seatsurfing/seatsurfing/commit/4971c4f23439bd8d399ec99c05dd999b2a2e719d))

## [1.36.3](https://github.com/seatsurfing/seatsurfing/compare/v1.36.2...v1.36.3) (2025-06-23)


### Bug Fixes

* add missing version information ([#1008](https://github.com/seatsurfing/seatsurfing/issues/1008)) ([8603b3b](https://github.com/seatsurfing/seatsurfing/commit/8603b3b17efcc6b9ab4739f5db5c1ffb838e757f))
* incorrect html escapes ([#1009](https://github.com/seatsurfing/seatsurfing/issues/1009)) ([62e9fff](https://github.com/seatsurfing/seatsurfing/commit/62e9fff805c981dac64f3d33f1b9965574222851))
* login via confluence app ([#1005](https://github.com/seatsurfing/seatsurfing/issues/1005)) ([435d4c7](https://github.com/seatsurfing/seatsurfing/commit/435d4c7939dd9839f3fb3a9689c786410d9cd7fb))
* test case for password reset ([#1007](https://github.com/seatsurfing/seatsurfing/issues/1007)) ([0817e51](https://github.com/seatsurfing/seatsurfing/commit/0817e5167b354749f18103e9e314dc3601434725))

## [1.36.2](https://github.com/seatsurfing/seatsurfing/compare/v1.36.1...v1.36.2) (2025-06-23)


### Bug Fixes

* incorrect links in mail templates ([d86897f](https://github.com/seatsurfing/seatsurfing/commit/d86897f1b153deca621c038ccd96f2f54d8b421a))
* incorrect links in mail templates ([#1004](https://github.com/seatsurfing/seatsurfing/issues/1004)) ([6310001](https://github.com/seatsurfing/seatsurfing/commit/6310001715cb316502965400a9b0cd771eb44517))

## [1.36.1](https://github.com/seatsurfing/seatsurfing/compare/v1.36.0...v1.36.1) (2025-06-23)


### Bug Fixes

* incorrect IdP URL ([#1000](https://github.com/seatsurfing/seatsurfing/issues/1000)) ([469d5d7](https://github.com/seatsurfing/seatsurfing/commit/469d5d7249c3361519d9b90911b4fdae624e571c))

## [1.36.0](https://github.com/seatsurfing/seatsurfing/compare/v1.35.4...v1.36.0) (2025-06-22)


### Features

* add in-memory-cache for settings to improve performance ([#991](https://github.com/seatsurfing/seatsurfing/issues/991)) ([bc19625](https://github.com/seatsurfing/seatsurfing/commit/bc1962507ee37f1761c1ae9a0178d51aa0be4bdf))
* allow canceling a recurring booking from the search view ([#993](https://github.com/seatsurfing/seatsurfing/issues/993)) ([08a1fd7](https://github.com/seatsurfing/seatsurfing/commit/08a1fd751d68cacb4181eefb02e67ae28b025154))
* indicate recurring bookings in admin ui ([#994](https://github.com/seatsurfing/seatsurfing/issues/994)) ([e3a01ed](https://github.com/seatsurfing/seatsurfing/commit/e3a01ed6c1750b22166ac122ae3171be3aeea801))
* recurring bookings ([#947](https://github.com/seatsurfing/seatsurfing/issues/947)) ([13b95ec](https://github.com/seatsurfing/seatsurfing/commit/13b95ecbf1a7717eadd025b50bf08f04ce32b407))
* static web exports ([#983](https://github.com/seatsurfing/seatsurfing/issues/983)) ([c735f62](https://github.com/seatsurfing/seatsurfing/commit/c735f623f1c62e45e9a0c30de1521e0058dc3c71))
* support caching via Valkey.io ([#996](https://github.com/seatsurfing/seatsurfing/issues/996)) ([52e01d3](https://github.com/seatsurfing/seatsurfing/commit/52e01d35c7b4ed11f74d7b71fac33cd5a54fb1a2))


### Bug Fixes

* **deps:** bump @playwright/test to 1.53.1 ([#988](https://github.com/seatsurfing/seatsurfing/issues/988)) ([9773e16](https://github.com/seatsurfing/seatsurfing/commit/9773e1677b6f540aa0812f9ba63cc1932ea0104b))
* encapsulate in-memory cache ([#995](https://github.com/seatsurfing/seatsurfing/issues/995)) ([4c657f9](https://github.com/seatsurfing/seatsurfing/commit/4c657f9cb6a1220761e09e7cf327b9cb3a79d732))
* omit markup when creating recurring bookings ([#990](https://github.com/seatsurfing/seatsurfing/issues/990)) ([70f7397](https://github.com/seatsurfing/seatsurfing/commit/70f7397ad7cb9268c0e03a8987c169f0911860b4))
* show number of bookings to be confirmed ([#992](https://github.com/seatsurfing/seatsurfing/issues/992)) ([9638eab](https://github.com/seatsurfing/seatsurfing/commit/9638eab6b79ae922e9866a694fbd19df510b13ea))
* warnings for deprecated env vars ([#989](https://github.com/seatsurfing/seatsurfing/issues/989)) ([ffcbcb1](https://github.com/seatsurfing/seatsurfing/commit/ffcbcb1539595ccbc1a1176e0e5302f0dffa749f))

## [1.35.4](https://github.com/seatsurfing/seatsurfing/compare/v1.35.3...v1.35.4) (2025-06-19)


### Bug Fixes

* **deps:** bump @types/node from 22.15.30 to 24.0.1 in /admin-ui ([#962](https://github.com/seatsurfing/seatsurfing/issues/962)) ([1147e82](https://github.com/seatsurfing/seatsurfing/commit/1147e82849861be68c9490a43d494d48a0f34a56))
* **deps:** bump @types/node from 22.15.30 to 24.0.1 in /booking-ui ([#963](https://github.com/seatsurfing/seatsurfing/issues/963)) ([062ec84](https://github.com/seatsurfing/seatsurfing/commit/062ec844309aac0a2738bded6d2e93fdb63e07d1))
* **deps:** bump @types/node from 22.15.30 to 24.0.1 in /e2e ([#965](https://github.com/seatsurfing/seatsurfing/issues/965)) ([a6dab6a](https://github.com/seatsurfing/seatsurfing/commit/a6dab6aac0de86b43efc387b2ad1ea97e19d8008))
* **deps:** bump @types/node from 24.0.1 to 24.0.3 in /admin-ui ([#972](https://github.com/seatsurfing/seatsurfing/issues/972)) ([328ec65](https://github.com/seatsurfing/seatsurfing/commit/328ec6598cb6d401c297afcc3cb23f00c9487cd1))
* **deps:** bump @types/node from 24.0.1 to 24.0.3 in /booking-ui ([#969](https://github.com/seatsurfing/seatsurfing/issues/969)) ([500ff84](https://github.com/seatsurfing/seatsurfing/commit/500ff842baa10a7a47f0310eabf72bb3f4bc5b49))
* **deps:** bump @types/node from 24.0.1 to 24.0.3 in /e2e ([#970](https://github.com/seatsurfing/seatsurfing/issues/970)) ([fd47c27](https://github.com/seatsurfing/seatsurfing/commit/fd47c270ede7be984466555692205343ebb18ca2))
* **deps:** bump bootstrap from 5.3.6 to 5.3.7 in /admin-ui ([#973](https://github.com/seatsurfing/seatsurfing/issues/973)) ([94d37ed](https://github.com/seatsurfing/seatsurfing/commit/94d37edd2afaf9487cab900882e10c61ad5d6991))
* **deps:** bump bootstrap from 5.3.6 to 5.3.7 in /booking-ui ([#974](https://github.com/seatsurfing/seatsurfing/issues/974)) ([2b4be7e](https://github.com/seatsurfing/seatsurfing/commit/2b4be7ed648365c8b25fe8d48985218e63ae6feb))
* **deps:** bump eslint from 9.28.0 to 9.29.0 in /admin-ui ([#966](https://github.com/seatsurfing/seatsurfing/issues/966)) ([bae4219](https://github.com/seatsurfing/seatsurfing/commit/bae421935c0e359922380ad09129831b7d42fd25))
* **deps:** bump eslint from 9.28.0 to 9.29.0 in /booking-ui ([#967](https://github.com/seatsurfing/seatsurfing/issues/967)) ([42e05b3](https://github.com/seatsurfing/seatsurfing/commit/42e05b3f5a68846f19fe4eadc83ba2f00d4a3e5f))
* **deps:** bump eslint-config-next from 15.3.3 to 15.3.4 in /admin-ui ([#975](https://github.com/seatsurfing/seatsurfing/issues/975)) ([453e34b](https://github.com/seatsurfing/seatsurfing/commit/453e34b0a4d0b303ddd85d54681530687b895e11))
* **deps:** bump eslint-config-next from 15.3.3 to 15.3.4 in /booking-ui ([#978](https://github.com/seatsurfing/seatsurfing/issues/978)) ([68c451c](https://github.com/seatsurfing/seatsurfing/commit/68c451ce4677ef8a9eafd76167a0b5034154f2ce))
* **deps:** bump i18next-browser-languagedetector from 8.1.0 to 8.2.0 in /admin-ui ([#959](https://github.com/seatsurfing/seatsurfing/issues/959)) ([8c08973](https://github.com/seatsurfing/seatsurfing/commit/8c08973caf086ea25fb18be12d31c82f4de47400))
* **deps:** bump next from 15.3.3 to 15.3.4 in /admin-ui ([#976](https://github.com/seatsurfing/seatsurfing/issues/976)) ([1711704](https://github.com/seatsurfing/seatsurfing/commit/1711704238e5f93a938c79514f08e63cf146dcdc))
* **deps:** bump next from 15.3.3 to 15.3.4 in /booking-ui ([#977](https://github.com/seatsurfing/seatsurfing/issues/977)) ([0838f87](https://github.com/seatsurfing/seatsurfing/commit/0838f879eb6178822b3199b089da9e5f39064a69))
* **deps:** bump react-i18next from 15.5.2 to 15.5.3 in /admin-ui ([#961](https://github.com/seatsurfing/seatsurfing/issues/961)) ([e8f216b](https://github.com/seatsurfing/seatsurfing/commit/e8f216bebbe8886306a8dac48df151477ec51621))
* **deps:** bump react-i18next from 15.5.2 to 15.5.3 in /booking-ui ([#964](https://github.com/seatsurfing/seatsurfing/issues/964)) ([6c27a99](https://github.com/seatsurfing/seatsurfing/commit/6c27a99adf2769796950041397be2a7be34cbb6b))
* **deps:** bump react-tooltip from 5.28.1 to 5.29.0 in /booking-ui ([#955](https://github.com/seatsurfing/seatsurfing/issues/955)) ([4aba141](https://github.com/seatsurfing/seatsurfing/commit/4aba14196c0eaf11bf906f3626ca3d1c071c007a))
* **deps:** bump react-tooltip from 5.29.0 to 5.29.1 in /booking-ui ([#971](https://github.com/seatsurfing/seatsurfing/issues/971)) ([4bcfe5c](https://github.com/seatsurfing/seatsurfing/commit/4bcfe5c3001301d6813439a22089df31534926fc))
* handle text overflow in list view ([#980](https://github.com/seatsurfing/seatsurfing/issues/980)) ([7b883b7](https://github.com/seatsurfing/seatsurfing/commit/7b883b7f0cc49e10ea48b5a613b5b2afbdc8b7ba))
* replace "organisation" by "organization" in English translation ([#960](https://github.com/seatsurfing/seatsurfing/issues/960)) ([137bb40](https://github.com/seatsurfing/seatsurfing/commit/137bb401f8027d5453f1576f224adfc559be0f4e))

## [1.35.3](https://github.com/seatsurfing/seatsurfing/compare/v1.35.2...v1.35.3) (2025-06-09)


### Bug Fixes

* move admin setting "allowAnyUser" to auth provider section and add tooltip ([#949](https://github.com/seatsurfing/seatsurfing/issues/949)) ([27090fb](https://github.com/seatsurfing/seatsurfing/commit/27090fb3c34d702d403c0ab550a42eaec44b6575))
* nginx reverse proxy improvements ([#951](https://github.com/seatsurfing/seatsurfing/issues/951)) ([831a3bf](https://github.com/seatsurfing/seatsurfing/commit/831a3bf552db044610f009e9ad3759d73469a201))
* show absolute URL for auth provider's callback URL ([#950](https://github.com/seatsurfing/seatsurfing/issues/950)) ([b5fdb5d](https://github.com/seatsurfing/seatsurfing/commit/b5fdb5d20d149e346dcf09d592c40473f0ce274f))

## [1.35.2](https://github.com/seatsurfing/seatsurfing/compare/v1.35.1...v1.35.2) (2025-06-07)


### Bug Fixes

* allow switchting between iFrames ([#945](https://github.com/seatsurfing/seatsurfing/issues/945)) ([fe4e639](https://github.com/seatsurfing/seatsurfing/commit/fe4e6399c790a07d92996c5380a7bab2f6eb78eb))

## [1.35.1](https://github.com/seatsurfing/seatsurfing/compare/v1.35.0...v1.35.1) (2025-06-07)


### Bug Fixes

* incorrect timezone when querying availability without params ([#943](https://github.com/seatsurfing/seatsurfing/issues/943)) ([29d446d](https://github.com/seatsurfing/seatsurfing/commit/29d446d107a8b22171f4c5a4d31292800a1e2cbe))

## [1.35.0](https://github.com/seatsurfing/seatsurfing/compare/v1.34.1...v1.35.0) (2025-06-07)


### Features

* split service accounts into read-only and read-write ([#936](https://github.com/seatsurfing/seatsurfing/issues/936)) ([68f2d79](https://github.com/seatsurfing/seatsurfing/commit/68f2d79956cfb303ae7cebc466282df4944da6ed))


### Bug Fixes

* **deps:** bump @types/node from 22.15.29 to 22.15.30 in /admin-ui ([#938](https://github.com/seatsurfing/seatsurfing/issues/938)) ([64453aa](https://github.com/seatsurfing/seatsurfing/commit/64453aa5eacb600a460e2605c5122a08c705bca9))
* **deps:** bump @types/node from 22.15.29 to 22.15.30 in /e2e ([#939](https://github.com/seatsurfing/seatsurfing/issues/939)) ([4832495](https://github.com/seatsurfing/seatsurfing/commit/483249524853e64cf1af60ae43ee85e1252af482))
* use correct timezone in availability endpoint ([#942](https://github.com/seatsurfing/seatsurfing/issues/942)) ([274c8aa](https://github.com/seatsurfing/seatsurfing/commit/274c8aa08f2b3290f2c322ebf5134015faf583e0))

## [1.34.1](https://github.com/seatsurfing/seatsurfing/compare/v1.34.0...v1.34.1) (2025-06-05)


### Bug Fixes

* changed several read-only endpoints to GET ([#934](https://github.com/seatsurfing/seatsurfing/issues/934)) ([7d2a150](https://github.com/seatsurfing/seatsurfing/commit/7d2a1508992f6b5083c674790e6e6e6c041b3311))
* **deps:** bump @types/node from 22.15.28 to 22.15.29 in /admin-ui ([#929](https://github.com/seatsurfing/seatsurfing/issues/929)) ([d00fa5a](https://github.com/seatsurfing/seatsurfing/commit/d00fa5af5be0c5b14c1f61a87e96e30a5c800292))
* **deps:** bump @types/node from 22.15.28 to 22.15.29 in /booking-ui ([#928](https://github.com/seatsurfing/seatsurfing/issues/928)) ([47c8d51](https://github.com/seatsurfing/seatsurfing/commit/47c8d51a6e38f550dfdaa26be3b0d73527ce9923))
* **deps:** bump @types/node from 22.15.28 to 22.15.29 in /e2e ([#930](https://github.com/seatsurfing/seatsurfing/issues/930)) ([048902f](https://github.com/seatsurfing/seatsurfing/commit/048902f4a7efb081fa6bfea4c555f60f14b8d7e3))
* **deps:** bump @types/react-dom from 19.1.5 to 19.1.6 in /admin-ui ([#932](https://github.com/seatsurfing/seatsurfing/issues/932)) ([212b1e8](https://github.com/seatsurfing/seatsurfing/commit/212b1e81cd90cccd2f17a0a0dbb86d75e9f4ecd6))
* **deps:** bump @types/react-dom from 19.1.5 to 19.1.6 in /booking-ui ([#933](https://github.com/seatsurfing/seatsurfing/issues/933)) ([77e6184](https://github.com/seatsurfing/seatsurfing/commit/77e6184a031057c2bc5eafef96c7c7a47a9989f7))
* **deps:** bump eslint from 9.27.0 to 9.28.0 in /admin-ui ([#925](https://github.com/seatsurfing/seatsurfing/issues/925)) ([b014d6b](https://github.com/seatsurfing/seatsurfing/commit/b014d6b3034a8164b4977948bdf7c16227baedc4))
* **deps:** bump eslint from 9.27.0 to 9.28.0 in /booking-ui ([#926](https://github.com/seatsurfing/seatsurfing/issues/926)) ([6b8614d](https://github.com/seatsurfing/seatsurfing/commit/6b8614ddac4829de09b9013225ec1bbcfed70233))
* **deps:** bump react-router-dom from 7.6.1 to 7.6.2 in /admin-ui ([#931](https://github.com/seatsurfing/seatsurfing/issues/931)) ([55e3227](https://github.com/seatsurfing/seatsurfing/commit/55e3227163f00be6bc91bdd666a9aee7d479763d))

## [1.34.0](https://github.com/seatsurfing/seatsurfing/compare/v1.33.2...v1.34.0) (2025-06-02)


### Features

* endpoint for querying a single space's availability ([#924](https://github.com/seatsurfing/seatsurfing/issues/924)) ([0408cec](https://github.com/seatsurfing/seatsurfing/commit/0408cec7439987ada262936e6706605638e31368))
* option for mandatory booking subjects per space  ([#921](https://github.com/seatsurfing/seatsurfing/issues/921)) ([d6c6555](https://github.com/seatsurfing/seatsurfing/commit/d6c6555cf7d4d1e268862b4806d4d4968d0f6857))
* service accounts ([#923](https://github.com/seatsurfing/seatsurfing/issues/923)) ([bed7c72](https://github.com/seatsurfing/seatsurfing/commit/bed7c72c71f9c897d6174a5f2c63c8c814d2b895))

## [1.33.2](https://github.com/seatsurfing/seatsurfing/compare/v1.33.1...v1.33.2) (2025-06-01)


### Bug Fixes

* **deps:** bump @types/node from 22.15.21 to 22.15.24 in /admin-ui ([#909](https://github.com/seatsurfing/seatsurfing/issues/909)) ([3e9c8f7](https://github.com/seatsurfing/seatsurfing/commit/3e9c8f75e95bb6cffbcddb55870e5c2009c2ff3f))
* **deps:** bump @types/node from 22.15.21 to 22.15.24 in /booking-ui ([#910](https://github.com/seatsurfing/seatsurfing/issues/910)) ([2c8ad06](https://github.com/seatsurfing/seatsurfing/commit/2c8ad0649af71ef806937ea65d91a0acf3e6d5b9))
* **deps:** bump @types/node from 22.15.21 to 22.15.24 in /e2e ([#911](https://github.com/seatsurfing/seatsurfing/issues/911)) ([8c085a9](https://github.com/seatsurfing/seatsurfing/commit/8c085a992afcca06769f497c940829b4881e3c47))
* **deps:** bump @types/node from 22.15.24 to 22.15.28 in /admin-ui ([#914](https://github.com/seatsurfing/seatsurfing/issues/914)) ([53dd296](https://github.com/seatsurfing/seatsurfing/commit/53dd29603a3fbdb7c49477cc18a0f2182b57db1b))
* **deps:** bump @types/node from 22.15.24 to 22.15.28 in /booking-ui ([#918](https://github.com/seatsurfing/seatsurfing/issues/918)) ([c20713e](https://github.com/seatsurfing/seatsurfing/commit/c20713e5c149de6bef541778f73d4d33194ecabe))
* **deps:** bump @types/node from 22.15.24 to 22.15.28 in /e2e ([#920](https://github.com/seatsurfing/seatsurfing/issues/920)) ([061242e](https://github.com/seatsurfing/seatsurfing/commit/061242e7023945e7ece9d437bde44b79f12f6623))
* **deps:** bump eslint-config-next from 15.3.2 to 15.3.3 in /admin-ui ([#916](https://github.com/seatsurfing/seatsurfing/issues/916)) ([ac13d84](https://github.com/seatsurfing/seatsurfing/commit/ac13d84d585a08bf942a486e6a7e0d48263a1a27))
* **deps:** bump eslint-config-next from 15.3.2 to 15.3.3 in /booking-ui ([#917](https://github.com/seatsurfing/seatsurfing/issues/917)) ([338c2c1](https://github.com/seatsurfing/seatsurfing/commit/338c2c164f38e604495bc94ff7df51e7985e8139))
* **deps:** bump i18next from 25.2.0 to 25.2.1 in /commons/ts ([#904](https://github.com/seatsurfing/seatsurfing/issues/904)) ([32b5dc0](https://github.com/seatsurfing/seatsurfing/commit/32b5dc08d6f234b99ef9906a0deadf141bb3d811))
* **deps:** bump next from 15.3.2 to 15.3.3 in /admin-ui ([#915](https://github.com/seatsurfing/seatsurfing/issues/915)) ([9bbac5a](https://github.com/seatsurfing/seatsurfing/commit/9bbac5ab19d16abecc2836c253588e07eb9c1592))
* **deps:** bump next from 15.3.2 to 15.3.3 in /booking-ui ([#919](https://github.com/seatsurfing/seatsurfing/issues/919)) ([26fd159](https://github.com/seatsurfing/seatsurfing/commit/26fd1594e4d6c6dbd304ac8ce1b9111ce8211e9d))
* **deps:** bump react-router-dom from 7.6.0 to 7.6.1 in /admin-ui ([#903](https://github.com/seatsurfing/seatsurfing/issues/903)) ([dad6b7f](https://github.com/seatsurfing/seatsurfing/commit/dad6b7f27c67756f0d4d5d0893257887250352b7))

## [1.33.1](https://github.com/seatsurfing/seatsurfing/compare/v1.33.0...v1.33.1) (2025-05-24)


### Bug Fixes

* incorrect i18n redirects in admin and booking ui ([#900](https://github.com/seatsurfing/seatsurfing/issues/900)) ([2d096f6](https://github.com/seatsurfing/seatsurfing/commit/2d096f68f845059c563db7ba11a7997f724a8d37))

## [1.33.0](https://github.com/seatsurfing/seatsurfing/compare/v1.32.2...v1.33.0) (2025-05-22)


### Features

* add PUBLIC_SCHEME and PUBLIC_PORT environment variables ([#899](https://github.com/seatsurfing/seatsurfing/issues/899)) ([54353b2](https://github.com/seatsurfing/seatsurfing/commit/54353b22439810f598744e9edc557c51db79dd32))
* intuitive way of navigating the map by adding react-zoom-pan-pinch to the Booking UI ([#885](https://github.com/seatsurfing/seatsurfing/issues/885)) ([da4eae7](https://github.com/seatsurfing/seatsurfing/commit/da4eae73417e0eb3df56ecf377f3dae1f55178f8))


### Bug Fixes

* check for empty UUID in /auth/verify ([#892](https://github.com/seatsurfing/seatsurfing/issues/892)) ([d1d9e14](https://github.com/seatsurfing/seatsurfing/commit/d1d9e1410fafd6a0b149c744eaedae1ea772cb09))
* **deps:** bump @types/node from 22.15.18 to 22.15.21 in /admin-ui ([#889](https://github.com/seatsurfing/seatsurfing/issues/889)) ([5c94526](https://github.com/seatsurfing/seatsurfing/commit/5c94526d1fc7237f2ff00919c65eb3b12c6e8268))
* **deps:** bump @types/node from 22.15.18 to 22.15.21 in /booking-ui ([#890](https://github.com/seatsurfing/seatsurfing/issues/890)) ([afd4216](https://github.com/seatsurfing/seatsurfing/commit/afd42169d0181467d189c9d4689454ca2c29538b))
* **deps:** bump @types/node from 22.15.18 to 22.15.21 in /e2e ([#891](https://github.com/seatsurfing/seatsurfing/issues/891)) ([fc2e380](https://github.com/seatsurfing/seatsurfing/commit/fc2e38039843010328c106a52aeae1c4890c8384))
* **deps:** bump eslint from 9.26.0 to 9.27.0 in /admin-ui ([#875](https://github.com/seatsurfing/seatsurfing/issues/875)) ([d1cdc2b](https://github.com/seatsurfing/seatsurfing/commit/d1cdc2b81a1e941f70fda9bdff5a5fa42c0ee6a6))
* **deps:** bump eslint from 9.26.0 to 9.27.0 in /booking-ui ([#880](https://github.com/seatsurfing/seatsurfing/issues/880)) ([ee9b7b7](https://github.com/seatsurfing/seatsurfing/commit/ee9b7b75cd85e4e665c0af6f3600016a07657908))
* **deps:** bump golang-jwt to v5 ([#894](https://github.com/seatsurfing/seatsurfing/issues/894)) ([489c6ee](https://github.com/seatsurfing/seatsurfing/commit/489c6ee881bd82a816b9d117dbe2f6118ccc07e1))
* **deps:** bump i18next from 25.1.3 to 25.2.0 in /commons/ts ([#879](https://github.com/seatsurfing/seatsurfing/issues/879)) ([a68f1ce](https://github.com/seatsurfing/seatsurfing/commit/a68f1ce03fb234c56c539c11d4eb28c432b17c7a))
* **deps:** bump react-i18next from 15.5.1 to 15.5.2 in /admin-ui ([#896](https://github.com/seatsurfing/seatsurfing/issues/896)) ([d4e7433](https://github.com/seatsurfing/seatsurfing/commit/d4e743362f3a4a7bb20db848b0616ccc314c0706))
* **deps:** bump react-i18next from 15.5.1 to 15.5.2 in /booking-ui ([#897](https://github.com/seatsurfing/seatsurfing/issues/897)) ([dcea359](https://github.com/seatsurfing/seatsurfing/commit/dcea3599904d2d3b0ab3fe0b212947a6b2731d3b))
* improve auth/verify handling (accept user id directly) ([#873](https://github.com/seatsurfing/seatsurfing/issues/873)) ([877d481](https://github.com/seatsurfing/seatsurfing/commit/877d4819f7ed9c82d384b9ce3c335a303c9609b0))
* make i18n redirect more resilient ([#898](https://github.com/seatsurfing/seatsurfing/issues/898)) ([06f9163](https://github.com/seatsurfing/seatsurfing/commit/06f916390d100cf3e110f8d59294e33b34ec44cb))
* remove obsolete dev mode ajax prefixes ([#895](https://github.com/seatsurfing/seatsurfing/issues/895)) ([4944194](https://github.com/seatsurfing/seatsurfing/commit/49441944b3c05bb46f472cc7ff819b0afc32b925))
* remove obsolete route ([#893](https://github.com/seatsurfing/seatsurfing/issues/893)) ([78f4d00](https://github.com/seatsurfing/seatsurfing/commit/78f4d00a169875e0dca4965ba041aa23e48c9dd1))
* remove unused spaces from MiniMap component to fix tests and improve performance ([#887](https://github.com/seatsurfing/seatsurfing/issues/887)) ([5571624](https://github.com/seatsurfing/seatsurfing/commit/5571624a58e24754f92b5a2a4221c0820bdb6a31))

## [1.32.2](https://github.com/seatsurfing/seatsurfing/compare/v1.32.1...v1.32.2) (2025-05-17)


### Bug Fixes

* **deps:** bump i18next from 25.1.2 to 25.1.3 in /commons/ts ([#866](https://github.com/seatsurfing/seatsurfing/issues/866)) ([a0b10ad](https://github.com/seatsurfing/seatsurfing/commit/a0b10adc3f34259ec7f286190865f72e9f0705ca))
* improved resilience and logging for auth providers ([#871](https://github.com/seatsurfing/seatsurfing/issues/871)) ([b1ab0a4](https://github.com/seatsurfing/seatsurfing/commit/b1ab0a40de72bf4ac71c0ceccaa5febd97109192))

## [1.32.1](https://github.com/seatsurfing/seatsurfing/compare/v1.32.0...v1.32.1) (2025-05-15)


### Bug Fixes

* **deps:** update server dependencies ([#868](https://github.com/seatsurfing/seatsurfing/issues/868)) ([a21f6f1](https://github.com/seatsurfing/seatsurfing/commit/a21f6f1e95beb5a8ea5c4e7405ea23034b6d33be))
* enforce minimum length for group name ([#865](https://github.com/seatsurfing/seatsurfing/issues/865)) ([4b6d8ad](https://github.com/seatsurfing/seatsurfing/commit/4b6d8ad9b5448a5dfcd29553a8dace7f45c4c4e0))

## [1.32.0](https://github.com/seatsurfing/seatsurfing/compare/v1.31.1...v1.32.0) (2025-05-14)


### Features

* add ability to approve bookings ([#857](https://github.com/seatsurfing/seatsurfing/issues/857)) ([6425ed5](https://github.com/seatsurfing/seatsurfing/commit/6425ed53be365208b6480e2020716d36d5263e2e))
* add ability to specify approver and allowed booker groups per space ([#850](https://github.com/seatsurfing/seatsurfing/issues/850)) ([f840abc](https://github.com/seatsurfing/seatsurfing/commit/f840abc7ff9c0a09b47086527b9689a778619516))
* add user groups support ([#829](https://github.com/seatsurfing/seatsurfing/issues/829)) ([5b05a83](https://github.com/seatsurfing/seatsurfing/commit/5b05a83f7f7efbcf3d9b7905cbbe54183ea2798c))
* feature flag for auth providers ([#862](https://github.com/seatsurfing/seatsurfing/issues/862)) ([f01703a](https://github.com/seatsurfing/seatsurfing/commit/f01703a7f15675fe4ce2ad37f970894194d50b2f))
* restrict space-booking by group memberships ([#851](https://github.com/seatsurfing/seatsurfing/issues/851)) ([fbec1da](https://github.com/seatsurfing/seatsurfing/commit/fbec1da168c980c57a06aeb1771505388511526c))


### Bug Fixes

* check feature flag when creating an auth provider ([#863](https://github.com/seatsurfing/seatsurfing/issues/863)) ([93afe03](https://github.com/seatsurfing/seatsurfing/commit/93afe03da0a85b75d098d24dc180b8dc9c346db5))
* **deps:** bump @types/node from 22.15.17 to 22.15.18 in /admin-ui ([#860](https://github.com/seatsurfing/seatsurfing/issues/860)) ([fd6a19c](https://github.com/seatsurfing/seatsurfing/commit/fd6a19c2c419e17f300979526968137327abee81))
* **deps:** bump @types/node from 22.15.17 to 22.15.18 in /e2e ([#861](https://github.com/seatsurfing/seatsurfing/issues/861)) ([2c5bc97](https://github.com/seatsurfing/seatsurfing/commit/2c5bc97475857530c81a211767a5d53f9082ccfb))
* **deps:** bump @types/node from 22.15.3 to 22.15.17 in /admin-ui ([#846](https://github.com/seatsurfing/seatsurfing/issues/846)) ([aede052](https://github.com/seatsurfing/seatsurfing/commit/aede052910ce0b002acc5de413f5975621368bf8))
* **deps:** bump @types/node from 22.15.3 to 22.15.17 in /booking-ui ([#848](https://github.com/seatsurfing/seatsurfing/issues/848)) ([9821513](https://github.com/seatsurfing/seatsurfing/commit/9821513c74a952c2614f9df0351a67e6c6baa89b))
* **deps:** bump @types/node from 22.15.3 to 22.15.17 in /e2e ([#849](https://github.com/seatsurfing/seatsurfing/issues/849)) ([907ba87](https://github.com/seatsurfing/seatsurfing/commit/907ba87ba609580c1e54b4bbf8b80ba404976efb))
* **deps:** bump @types/react-dom from 19.1.3 to 19.1.5 in /admin-ui ([#858](https://github.com/seatsurfing/seatsurfing/issues/858)) ([0426826](https://github.com/seatsurfing/seatsurfing/commit/042682617ba10020a59596f4e17116dc4fe211d4))
* **deps:** bump @types/react-dom from 19.1.3 to 19.1.5 in /booking-ui ([#859](https://github.com/seatsurfing/seatsurfing/issues/859)) ([ab13e85](https://github.com/seatsurfing/seatsurfing/commit/ab13e8522ed417aa37810c5a725753ba2a6f0709))
* **deps:** bump bootstrap from 5.3.5 to 5.3.6 in /admin-ui ([#832](https://github.com/seatsurfing/seatsurfing/issues/832)) ([891d4b3](https://github.com/seatsurfing/seatsurfing/commit/891d4b32c434c7448ab8aeaba33c2d9d9ef00378))
* **deps:** bump bootstrap from 5.3.5 to 5.3.6 in /booking-ui ([#835](https://github.com/seatsurfing/seatsurfing/issues/835)) ([5bbd5b8](https://github.com/seatsurfing/seatsurfing/commit/5bbd5b88a4bc749b2f5bf25fd0a2b657c0054d24))
* **deps:** bump eslint from 9.25.1 to 9.26.0 in /admin-ui ([#831](https://github.com/seatsurfing/seatsurfing/issues/831)) ([13fa44e](https://github.com/seatsurfing/seatsurfing/commit/13fa44eb56fa79a7c5f8b23b267b03de93f710c9))
* **deps:** bump eslint from 9.25.1 to 9.26.0 in /booking-ui ([#830](https://github.com/seatsurfing/seatsurfing/issues/830)) ([5c50b40](https://github.com/seatsurfing/seatsurfing/commit/5c50b400b0c55a1d1df707b2beebfb3d6c858646))
* **deps:** bump eslint-config-next from 15.3.1 to 15.3.2 in /admin-ui ([#840](https://github.com/seatsurfing/seatsurfing/issues/840)) ([f61d72f](https://github.com/seatsurfing/seatsurfing/commit/f61d72fd7858e73b8a24a089e29348a7f7979da3))
* **deps:** bump eslint-config-next from 15.3.1 to 15.3.2 in /booking-ui ([#844](https://github.com/seatsurfing/seatsurfing/issues/844)) ([f05f6d0](https://github.com/seatsurfing/seatsurfing/commit/f05f6d021df94b98bb51f8580696a1e9c88f8e1c))
* **deps:** bump i18next from 25.0.2 to 25.1.1 in /commons/ts ([#836](https://github.com/seatsurfing/seatsurfing/issues/836)) ([a5419be](https://github.com/seatsurfing/seatsurfing/commit/a5419be40dd565177bcd009b4dbf8e1b2b2fa745))
* **deps:** bump i18next from 25.1.1 to 25.1.2 in /commons/ts ([#856](https://github.com/seatsurfing/seatsurfing/issues/856)) ([c2acaba](https://github.com/seatsurfing/seatsurfing/commit/c2acaba4cb7332e319c28cc51b24f38cc42758a1))
* **deps:** bump next from 15.3.1 to 15.3.2 in /admin-ui ([#839](https://github.com/seatsurfing/seatsurfing/issues/839)) ([39b35b3](https://github.com/seatsurfing/seatsurfing/commit/39b35b3d0724d214c133cb1d8ad4cac37322ba40))
* **deps:** bump next from 15.3.1 to 15.3.2 in /booking-ui ([#842](https://github.com/seatsurfing/seatsurfing/issues/842)) ([e98d90b](https://github.com/seatsurfing/seatsurfing/commit/e98d90b18512b092f78e4492a8b83a0fb08e4614))
* **deps:** bump react-bootstrap from 2.10.9 to 2.10.10 in /admin-ui ([#852](https://github.com/seatsurfing/seatsurfing/issues/852)) ([28de7ea](https://github.com/seatsurfing/seatsurfing/commit/28de7eac544c317c1947c6eaab4ef3821f3091bd))
* **deps:** bump react-bootstrap from 2.10.9 to 2.10.10 in /booking-ui ([#855](https://github.com/seatsurfing/seatsurfing/issues/855)) ([e1eb065](https://github.com/seatsurfing/seatsurfing/commit/e1eb06527c298d49e62c762e68020f58a8d5652c))
* **deps:** bump react-router-dom from 7.5.3 to 7.6.0 in /admin-ui ([#847](https://github.com/seatsurfing/seatsurfing/issues/847)) ([f273a31](https://github.com/seatsurfing/seatsurfing/commit/f273a312e9539c74edb6cb2028fef582c5d0d8e9))

## [1.31.1](https://github.com/seatsurfing/seatsurfing/compare/v1.31.0...v1.31.1) (2025-05-02)


### Bug Fixes

* improve html email formatting ([#827](https://github.com/seatsurfing/seatsurfing/issues/827)) ([07d3322](https://github.com/seatsurfing/seatsurfing/commit/07d332225d567435fa279ab72849fd8154c922d4))

## [1.31.0](https://github.com/seatsurfing/seatsurfing/compare/v1.30.0...v1.31.0) (2025-05-01)


### Features

* add email footer support ([#811](https://github.com/seatsurfing/seatsurfing/issues/811)) ([0e029d0](https://github.com/seatsurfing/seatsurfing/commit/0e029d0b2f2154c99600a64d59dbb3f6b9389ca8))
* add mail notifications ([#824](https://github.com/seatsurfing/seatsurfing/issues/824)) ([b69494f](https://github.com/seatsurfing/seatsurfing/commit/b69494ffade72c6ce80f840e99156d416b6b4370))
* add support for html emails ([#813](https://github.com/seatsurfing/seatsurfing/issues/813)) ([a5db476](https://github.com/seatsurfing/seatsurfing/commit/a5db476962198a7e8768dbb3e1d7798b6d54fb74))


### Bug Fixes

* allow admin welcome screen skipping ([#823](https://github.com/seatsurfing/seatsurfing/issues/823)) ([62148f9](https://github.com/seatsurfing/seatsurfing/commit/62148f9159d1943f9d8055133256f08a622d1f9c))
* **deps:** bump @types/node from 22.14.1 to 22.15.3 in /admin-ui ([#816](https://github.com/seatsurfing/seatsurfing/issues/816)) ([b884d8d](https://github.com/seatsurfing/seatsurfing/commit/b884d8d3a99e3755b232065cf24f37b237f987f5))
* **deps:** bump @types/node from 22.14.1 to 22.15.3 in /booking-ui ([#814](https://github.com/seatsurfing/seatsurfing/issues/814)) ([2335ec2](https://github.com/seatsurfing/seatsurfing/commit/2335ec28eda0ecbdd93ac2ef58e89107ae47bfd1))
* **deps:** bump @types/node from 22.14.1 to 22.15.3 in /e2e ([#817](https://github.com/seatsurfing/seatsurfing/issues/817)) ([dac6200](https://github.com/seatsurfing/seatsurfing/commit/dac62008646d5dbba4ad9f41c44402a5bce91859))
* **deps:** bump @types/react-dom from 19.1.2 to 19.1.3 in /admin-ui ([#821](https://github.com/seatsurfing/seatsurfing/issues/821)) ([c47595f](https://github.com/seatsurfing/seatsurfing/commit/c47595f7dca85e6142f273afda30df9ca83bd68d))
* **deps:** bump @types/react-dom from 19.1.2 to 19.1.3 in /booking-ui ([#822](https://github.com/seatsurfing/seatsurfing/issues/822)) ([de06610](https://github.com/seatsurfing/seatsurfing/commit/de06610f2ca8b777b6f0c0dac321a8fc0ab4ba67))
* **deps:** bump i18next from 25.0.1 to 25.0.2 in /commons/ts ([#815](https://github.com/seatsurfing/seatsurfing/issues/815)) ([2378a1a](https://github.com/seatsurfing/seatsurfing/commit/2378a1a68abe53685795042efc7aef2102697fcd))
* **deps:** bump i18next-browser-languagedetector from 8.0.5 to 8.1.0 in /admin-ui ([#820](https://github.com/seatsurfing/seatsurfing/issues/820)) ([62a1f56](https://github.com/seatsurfing/seatsurfing/commit/62a1f56f7b6d5ba34cd6e0eb2ba70beaa6a2f840))
* **deps:** bump react-router-dom from 7.5.2 to 7.5.3 in /admin-ui ([#819](https://github.com/seatsurfing/seatsurfing/issues/819)) ([9d0029b](https://github.com/seatsurfing/seatsurfing/commit/9d0029b2bb9e1a12ca46a0842c3217eeece98ddf))
* send booking mail notification on update ([#826](https://github.com/seatsurfing/seatsurfing/issues/826)) ([83ba352](https://github.com/seatsurfing/seatsurfing/commit/83ba352d3eada216ffb014e64764838c46153562))
* support attachments when sending mails via ACS ([#825](https://github.com/seatsurfing/seatsurfing/issues/825)) ([cd3b954](https://github.com/seatsurfing/seatsurfing/commit/cd3b9544a68f66a6c13b105b9482093db7644be1))

## [1.30.0](https://github.com/seatsurfing/seatsurfing/compare/v1.29.3...v1.30.0) (2025-04-24)


### Features

* add ability to download iCalendar (.ics) events ([#807](https://github.com/seatsurfing/seatsurfing/issues/807)) ([bf630ef](https://github.com/seatsurfing/seatsurfing/commit/bf630efac91dfad9b8c55213872a354ab571d963))


### Bug Fixes

* **deps:** bump @playwright/test from 1.51.1 to 1.52.0 in /e2e ([#793](https://github.com/seatsurfing/seatsurfing/issues/793)) ([11298a3](https://github.com/seatsurfing/seatsurfing/commit/11298a38e27e047620e277686b0e58fae3e1c0dc))
* **deps:** bump @types/node from 22.14.0 to 22.14.1 in /admin-ui ([#780](https://github.com/seatsurfing/seatsurfing/issues/780)) ([26e2e45](https://github.com/seatsurfing/seatsurfing/commit/26e2e453f1e53caa491260780693e6266acb2dc9))
* **deps:** bump @types/node from 22.14.0 to 22.14.1 in /booking-ui ([#781](https://github.com/seatsurfing/seatsurfing/issues/781)) ([6b1beaa](https://github.com/seatsurfing/seatsurfing/commit/6b1beaabadefee903a543afd2df6563859015286))
* **deps:** bump @types/node from 22.14.0 to 22.14.1 in /e2e ([#782](https://github.com/seatsurfing/seatsurfing/issues/782)) ([46f2302](https://github.com/seatsurfing/seatsurfing/commit/46f23025773826ab4af4ad00db0d8e72eb3c8a78))
* **deps:** bump eslint from 9.24.0 to 9.25.1 in /admin-ui ([#800](https://github.com/seatsurfing/seatsurfing/issues/800)) ([7bcc12a](https://github.com/seatsurfing/seatsurfing/commit/7bcc12a66aabcb0b6ddc5549c10669822ea9cf99))
* **deps:** bump eslint from 9.24.0 to 9.25.1 in /booking-ui ([#802](https://github.com/seatsurfing/seatsurfing/issues/802)) ([c144f37](https://github.com/seatsurfing/seatsurfing/commit/c144f3722207e42c463ba64151edbab9c777bd4d))
* **deps:** bump eslint-config-next from 15.3.0 to 15.3.1 in /admin-ui ([#790](https://github.com/seatsurfing/seatsurfing/issues/790)) ([61ac4a7](https://github.com/seatsurfing/seatsurfing/commit/61ac4a779c4b9882813778a1d1a7ae775fd85dc2))
* **deps:** bump eslint-config-next from 15.3.0 to 15.3.1 in /booking-ui ([#792](https://github.com/seatsurfing/seatsurfing/issues/792)) ([f96af83](https://github.com/seatsurfing/seatsurfing/commit/f96af83a028308ef2574222ba56f4dd39b768462))
* **deps:** bump i18next from 24.2.3 to 25.0.1 in /commons/ts ([#794](https://github.com/seatsurfing/seatsurfing/issues/794)) ([80f7065](https://github.com/seatsurfing/seatsurfing/commit/80f706513d2f84ceb2845eed8af864d68de558f5))
* **deps:** bump i18next-browser-languagedetector from 8.0.4 to 8.0.5 in /admin-ui ([#801](https://github.com/seatsurfing/seatsurfing/issues/801)) ([c0ee28d](https://github.com/seatsurfing/seatsurfing/commit/c0ee28db2e3094678e373e126551bb41293ac5a7))
* **deps:** bump next from 15.3.0 to 15.3.1 in /admin-ui ([#788](https://github.com/seatsurfing/seatsurfing/issues/788)) ([f751ceb](https://github.com/seatsurfing/seatsurfing/commit/f751ceb76a17103545be7afbce8c404670576b35))
* **deps:** bump next from 15.3.0 to 15.3.1 in /booking-ui ([#791](https://github.com/seatsurfing/seatsurfing/issues/791)) ([7c50de0](https://github.com/seatsurfing/seatsurfing/commit/7c50de017469cd2640b3dcb7d4086afbdfe61329))
* **deps:** bump react-i18next from 15.4.1 to 15.5.1 in /admin-ui ([#803](https://github.com/seatsurfing/seatsurfing/issues/803)) ([8431c03](https://github.com/seatsurfing/seatsurfing/commit/8431c039f1597a26764b7d3f0f246c6b9f1f0429))
* **deps:** bump react-i18next from 15.4.1 to 15.5.1 in /booking-ui ([#804](https://github.com/seatsurfing/seatsurfing/issues/804)) ([10afd52](https://github.com/seatsurfing/seatsurfing/commit/10afd52d174094bd09eb1a1367a62122169d0947))
* **deps:** bump react-router-dom from 7.5.0 to 7.5.1 in /admin-ui ([#789](https://github.com/seatsurfing/seatsurfing/issues/789)) ([300dfb6](https://github.com/seatsurfing/seatsurfing/commit/300dfb607903b37c283dfbd43cbed798242d7dab))
* **deps:** bump react-router-dom from 7.5.1 to 7.5.2 in /admin-ui ([#805](https://github.com/seatsurfing/seatsurfing/issues/805)) ([1d58926](https://github.com/seatsurfing/seatsurfing/commit/1d58926913d43958e207eacd9d413e31c2469553))

## [1.29.3](https://github.com/seatsurfing/seatsurfing/compare/v1.29.2...v1.29.3) (2025-04-21)


### Bug Fixes

* add welcome screen support to admin ui ([#796](https://github.com/seatsurfing/seatsurfing/issues/796)) ([acf5c6b](https://github.com/seatsurfing/seatsurfing/commit/acf5c6bb5f5a64fd339b2ebdf51aaf7d4c9df01d))

## [1.29.2](https://github.com/seatsurfing/seatsurfing/compare/v1.29.1...v1.29.2) (2025-04-15)


### Bug Fixes

* too much logging in domain accessibility verification ([#783](https://github.com/seatsurfing/seatsurfing/issues/783)) ([19d551d](https://github.com/seatsurfing/seatsurfing/commit/19d551d8f3bd4419ebb143927213133143ccf5f0))

## [1.29.1](https://github.com/seatsurfing/seatsurfing/compare/v1.29.0...v1.29.1) (2025-04-13)


### Bug Fixes

* improve plugin display in Admin UI ([#778](https://github.com/seatsurfing/seatsurfing/issues/778)) ([3c34a23](https://github.com/seatsurfing/seatsurfing/commit/3c34a2374367433ac4e0d8c723879d8d547857b6))

## [1.29.0](https://github.com/seatsurfing/seatsurfing/compare/v1.28.0...v1.29.0) (2025-04-10)


### Features

* domain accessibility validation ([#760](https://github.com/seatsurfing/seatsurfing/issues/760)) ([6b3de16](https://github.com/seatsurfing/seatsurfing/commit/6b3de168c5eaefd30dc7a66453c74ee2b8ee2af3))
* introduce feature flags for 'no user limit' and 'custom domains' ([#758](https://github.com/seatsurfing/seatsurfing/issues/758)) ([9b920e2](https://github.com/seatsurfing/seatsurfing/commit/9b920e2846b2bae41d0b1277dbc0c2f07ac8a3eb))


### Bug Fixes

* align error message in search widget (Booking UI) ([#769](https://github.com/seatsurfing/seatsurfing/issues/769)) ([92dcfbc](https://github.com/seatsurfing/seatsurfing/commit/92dcfbc8a7bd4de66d65e4eecc9b8df5684359d9))
* **deps:** bump @types/node from 22.13.13 to 22.14.0 in /admin-ui ([#747](https://github.com/seatsurfing/seatsurfing/issues/747)) ([ca318ce](https://github.com/seatsurfing/seatsurfing/commit/ca318ce57b11dbf35c12d38d63ca659d09e1b9b5))
* **deps:** bump @types/node from 22.13.13 to 22.14.0 in /booking-ui ([#750](https://github.com/seatsurfing/seatsurfing/issues/750)) ([e0d8a6c](https://github.com/seatsurfing/seatsurfing/commit/e0d8a6c8851b6ed16f3d95dd51c2203fc32d2448))
* **deps:** bump @types/node from 22.13.13 to 22.14.0 in /e2e ([#751](https://github.com/seatsurfing/seatsurfing/issues/751)) ([41d4275](https://github.com/seatsurfing/seatsurfing/commit/41d4275312d1f97b3f46fba51c6eaf3865c6f31b))
* **deps:** bump @types/react-dom from 19.0.4 to 19.1.1 in /admin-ui ([#748](https://github.com/seatsurfing/seatsurfing/issues/748)) ([75c14cd](https://github.com/seatsurfing/seatsurfing/commit/75c14cdf3d6da4046b02878765cedc413fa7a7a6))
* **deps:** bump @types/react-dom from 19.0.4 to 19.1.1 in /booking-ui ([#749](https://github.com/seatsurfing/seatsurfing/issues/749)) ([19f1345](https://github.com/seatsurfing/seatsurfing/commit/19f13456af5ceea712352251f202a5c8402bd170))
* **deps:** bump @types/react-dom from 19.1.1 to 19.1.2 in /admin-ui ([#771](https://github.com/seatsurfing/seatsurfing/issues/771)) ([6b90a19](https://github.com/seatsurfing/seatsurfing/commit/6b90a19b76214459a9990034a8d41a1f4aa5f11c))
* **deps:** bump @types/react-dom from 19.1.1 to 19.1.2 in /booking-ui ([#776](https://github.com/seatsurfing/seatsurfing/issues/776)) ([5312e0a](https://github.com/seatsurfing/seatsurfing/commit/5312e0a44b39702bfd03133f6e3960555180bae5))
* **deps:** bump bootstrap from 5.3.3 to 5.3.5 in /admin-ui ([#756](https://github.com/seatsurfing/seatsurfing/issues/756)) ([ef0b727](https://github.com/seatsurfing/seatsurfing/commit/ef0b72725e87b021e14db5f591d440b580770bc9))
* **deps:** bump bootstrap from 5.3.3 to 5.3.5 in /booking-ui ([#757](https://github.com/seatsurfing/seatsurfing/issues/757)) ([ed14a7b](https://github.com/seatsurfing/seatsurfing/commit/ed14a7b2d791242543a797234df6b3e0a534deeb))
* **deps:** bump eslint from 9.23.0 to 9.24.0 in /admin-ui ([#766](https://github.com/seatsurfing/seatsurfing/issues/766)) ([5614f75](https://github.com/seatsurfing/seatsurfing/commit/5614f75748bffdb1d9b216390b7cbc8226470fb8))
* **deps:** bump eslint from 9.23.0 to 9.24.0 in /booking-ui ([#764](https://github.com/seatsurfing/seatsurfing/issues/764)) ([792d69e](https://github.com/seatsurfing/seatsurfing/commit/792d69eace706a99942fcd48d05699afa926c921))
* **deps:** bump eslint-config-next from 15.2.4 to 15.3.0 in /admin-ui ([#772](https://github.com/seatsurfing/seatsurfing/issues/772)) ([a718aab](https://github.com/seatsurfing/seatsurfing/commit/a718aab0b948adaf69e2ed1f32ce6a218115c22b))
* **deps:** bump eslint-config-next from 15.2.4 to 15.3.0 in /booking-ui ([#775](https://github.com/seatsurfing/seatsurfing/issues/775)) ([6f7f60b](https://github.com/seatsurfing/seatsurfing/commit/6f7f60b270e4186b9557d4f2b0627c324ba75d16))
* **deps:** bump next from 15.2.4 to 15.3.0 in /admin-ui ([#773](https://github.com/seatsurfing/seatsurfing/issues/773)) ([dfa5dfe](https://github.com/seatsurfing/seatsurfing/commit/dfa5dfe7d661f76d89f849a24e20dbb28cfe578c))
* **deps:** bump next from 15.2.4 to 15.3.0 in /booking-ui ([#774](https://github.com/seatsurfing/seatsurfing/issues/774)) ([57b5655](https://github.com/seatsurfing/seatsurfing/commit/57b5655e0a5a5226312a31473abe9f7225ce59f8))
* **deps:** bump react-router-dom from 7.4.1 to 7.5.0 in /admin-ui ([#755](https://github.com/seatsurfing/seatsurfing/issues/755)) ([48b04b7](https://github.com/seatsurfing/seatsurfing/commit/48b04b7a51cd14f357fbd16ad7a8d37791a750ce))
* **deps:** bump react-tooltip from 5.28.0 to 5.28.1 in /booking-ui ([#767](https://github.com/seatsurfing/seatsurfing/issues/767)) ([d40fae8](https://github.com/seatsurfing/seatsurfing/commit/d40fae88b69b496201869c46d1baf7435c4eb26e))
* **deps:** bump typescript from 5.8.2 to 5.8.3 in /commons/ts ([#765](https://github.com/seatsurfing/seatsurfing/issues/765)) ([c822e2c](https://github.com/seatsurfing/seatsurfing/commit/c822e2cd04046b96eb87731f3669727ba22da1ea))
* improve adding and checking custom domains ([#777](https://github.com/seatsurfing/seatsurfing/issues/777)) ([9cacc6c](https://github.com/seatsurfing/seatsurfing/commit/9cacc6c14cd569da86bb5deadbb27bccd8578027))
* prevent clipping of search widget (Booking UI) ([#768](https://github.com/seatsurfing/seatsurfing/issues/768)) ([b30ce06](https://github.com/seatsurfing/seatsurfing/commit/b30ce06bc73775703b1ceb6f81c567f3bf38043d))
* remove domain accessibility validation excludes ([#762](https://github.com/seatsurfing/seatsurfing/issues/762)) ([2398814](https://github.com/seatsurfing/seatsurfing/commit/2398814dfe4a6f89c84b9d2bf9dd02a4eb234d82))
* use path instead of full uri in whitelist check ([#761](https://github.com/seatsurfing/seatsurfing/issues/761)) ([adb7ca9](https://github.com/seatsurfing/seatsurfing/commit/adb7ca92890430a9d5e246b6282bf4012c468b34))

## [1.28.0](https://github.com/seatsurfing/seatsurfing/compare/v1.27.4...v1.28.0) (2025-03-31)


### Features

* add Estonian translation for Booking UI ([#732](https://github.com/seatsurfing/seatsurfing/issues/732)) ([b5f106a](https://github.com/seatsurfing/seatsurfing/commit/b5f106a64098742721f44c9fe8bb77c4e748f176))


### Bug Fixes

* **deps:** bump react-dom from 19.0.0 to 19.1.0 in /admin-ui ([#738](https://github.com/seatsurfing/seatsurfing/issues/738)) ([430658e](https://github.com/seatsurfing/seatsurfing/commit/430658e34bb9805fce3abaa620a931764cd9e9fd))
* **deps:** bump react-dom from 19.0.0 to 19.1.0 in /booking-ui ([#739](https://github.com/seatsurfing/seatsurfing/issues/739)) ([44e1571](https://github.com/seatsurfing/seatsurfing/commit/44e1571e35da43f24b3ec3ffe4d79af83606b239))
* **deps:** bump react-router-dom from 7.4.0 to 7.4.1 in /admin-ui ([#737](https://github.com/seatsurfing/seatsurfing/issues/737)) ([f03b939](https://github.com/seatsurfing/seatsurfing/commit/f03b9394dd53b1e734c52c6cfc45c20425f06688))
* display version on preferences page in Admin UI ([#726](https://github.com/seatsurfing/seatsurfing/issues/726)) ([df48d44](https://github.com/seatsurfing/seatsurfing/commit/df48d445b31086f9592f851290f785757ff1f6e2))
* error "dial tcp &lt;IP&gt;:443: connect: connection refused" when connected via HTTP ([#741](https://github.com/seatsurfing/seatsurfing/issues/741)) ([f1da980](https://github.com/seatsurfing/seatsurfing/commit/f1da9809ddd259dc51e8f8cbe8dbebc86474c768))
* make language changes persistent ([#735](https://github.com/seatsurfing/seatsurfing/issues/735)) ([f33355d](https://github.com/seatsurfing/seatsurfing/commit/f33355d39a5b5d0ad4e77e4dbbae2286ac6af718))
* remove FRONTEND_URL and PUBLIC_URL ([#733](https://github.com/seatsurfing/seatsurfing/issues/733)) ([108d555](https://github.com/seatsurfing/seatsurfing/commit/108d555aab290e19306b37c54973167b43b467db))
* remove obsolete params from development run script ([#742](https://github.com/seatsurfing/seatsurfing/issues/742)) ([1c8a9f0](https://github.com/seatsurfing/seatsurfing/commit/1c8a9f092a7d20ee68d81a4aaedb8d3bca1a04d7))

## [1.27.4](https://github.com/seatsurfing/seatsurfing/compare/v1.27.3...v1.27.4) (2025-03-25)


### Bug Fixes

* **deps:** bump @types/node from 22.13.11 to 22.13.13 in /booking-ui ([#710](https://github.com/seatsurfing/seatsurfing/issues/710)) ([cf0df3c](https://github.com/seatsurfing/seatsurfing/commit/cf0df3c9b58198ad5392d195880e57db76455ace))
* multi-day bookings can fail ([#723](https://github.com/seatsurfing/seatsurfing/issues/723)) ([88eff18](https://github.com/seatsurfing/seatsurfing/commit/88eff18fa5f655eff4286f09e29b379d13ec2f24))

## [1.27.3](https://github.com/seatsurfing/seatsurfing/compare/v1.27.2...v1.27.3) (2025-03-25)


### Bug Fixes

* **deps:** bump @types/node from 22.13.11 to 22.13.13 in /e2e ([#712](https://github.com/seatsurfing/seatsurfing/issues/712)) ([5d6e10a](https://github.com/seatsurfing/seatsurfing/commit/5d6e10a4f7976831a4f30e666a72f7c58aff32b8))
* **deps:** bump eslint from 9.22.0 to 9.23.0 in /admin-ui ([#711](https://github.com/seatsurfing/seatsurfing/issues/711)) ([2a857d1](https://github.com/seatsurfing/seatsurfing/commit/2a857d12184fe66547d0950e760af0cf374307e3))
* **deps:** bump eslint from 9.22.0 to 9.23.0 in /booking-ui ([#713](https://github.com/seatsurfing/seatsurfing/issues/713)) ([dee7a19](https://github.com/seatsurfing/seatsurfing/commit/dee7a1994e44019edea4a84fc781810f5d021ce6))
* **deps:** bump eslint-config-next from 15.2.3 to 15.2.4 in /admin-ui ([#718](https://github.com/seatsurfing/seatsurfing/issues/718)) ([befecbb](https://github.com/seatsurfing/seatsurfing/commit/befecbb39449b19f822dc0f9cd5624cba862b134))
* **deps:** bump eslint-config-next from 15.2.3 to 15.2.4 in /booking-ui ([#720](https://github.com/seatsurfing/seatsurfing/issues/720)) ([7fb3b29](https://github.com/seatsurfing/seatsurfing/commit/7fb3b29b4600fa11eda993dc2ec88346d77e9160))
* **deps:** bump next from 15.2.3 to 15.2.4 in /admin-ui ([#717](https://github.com/seatsurfing/seatsurfing/issues/717)) ([9ff7c46](https://github.com/seatsurfing/seatsurfing/commit/9ff7c469dbf8b0e3a7876d1e42528349b429bba2))
* **deps:** bump next from 15.2.3 to 15.2.4 in /booking-ui ([#719](https://github.com/seatsurfing/seatsurfing/issues/719)) ([e219e88](https://github.com/seatsurfing/seatsurfing/commit/e219e880ab3e21e003ceacbc3b3e9e83b824268e))
* translation differences between Admin and Booking UI ([#721](https://github.com/seatsurfing/seatsurfing/issues/721)) ([51a689d](https://github.com/seatsurfing/seatsurfing/commit/51a689d444be530b80e3b36c3fac6948954269ab))

## [1.27.2](https://github.com/seatsurfing/seatsurfing/compare/v1.27.1...v1.27.2) (2025-03-24)


### Bug Fixes

* optimize language handling in Admin and Booking UI ([#714](https://github.com/seatsurfing/seatsurfing/issues/714)) ([37e64d4](https://github.com/seatsurfing/seatsurfing/commit/37e64d461811dd8fd3c368a66efd21752846a523))

## [1.27.1](https://github.com/seatsurfing/seatsurfing/compare/v1.27.0...v1.27.1) (2025-03-24)


### Bug Fixes

* max booking duration not respected in daily basis booking mode ([#705](https://github.com/seatsurfing/seatsurfing/issues/705)) ([8db649e](https://github.com/seatsurfing/seatsurfing/commit/8db649e855cfdd1a12ea250092c2c894e2c37cd2))

## [1.27.0](https://github.com/seatsurfing/seatsurfing/compare/v1.26.3...v1.27.0) (2025-03-24)


### Features

* add ability to assign attributes to spaces in Admin UI ([#696](https://github.com/seatsurfing/seatsurfing/issues/696)) ([8fda071](https://github.com/seatsurfing/seatsurfing/commit/8fda071e4064d1ec55d6df22e25ab5819e88884c))
* show and search for space attributes in Booking UI ([#702](https://github.com/seatsurfing/seatsurfing/issues/702)) ([7419470](https://github.com/seatsurfing/seatsurfing/commit/7419470d61ee8bebbc05a41609099b1ee3bd00ce))


### Bug Fixes

* add missing translations ([#699](https://github.com/seatsurfing/seatsurfing/issues/699)) ([067e3ed](https://github.com/seatsurfing/seatsurfing/commit/067e3eda7a9a9c74d4be893718316bdbfbcbcbb9))
* add plugin init support ([#700](https://github.com/seatsurfing/seatsurfing/issues/700)) ([a26654f](https://github.com/seatsurfing/seatsurfing/commit/a26654f8ff215e354cd3944bc863a51c5ed4661e))
* **deps:** bump @types/node from 22.13.10 to 22.13.11 in /admin-ui ([#692](https://github.com/seatsurfing/seatsurfing/issues/692)) ([1f247db](https://github.com/seatsurfing/seatsurfing/commit/1f247db4ba425ff4873ea2c6cb5edeb9cce2b205))
* **deps:** bump @types/node from 22.13.10 to 22.13.11 in /booking-ui ([#693](https://github.com/seatsurfing/seatsurfing/issues/693)) ([6c112ed](https://github.com/seatsurfing/seatsurfing/commit/6c112ed48512206bd903d18ee6c26588d91b4468))
* **deps:** bump @types/node from 22.13.10 to 22.13.11 in /e2e ([#694](https://github.com/seatsurfing/seatsurfing/issues/694)) ([c34f392](https://github.com/seatsurfing/seatsurfing/commit/c34f39261475f6f58740f9ef6bb46d56c4515700))
* **deps:** bump react-router-dom from 7.3.0 to 7.4.0 in /admin-ui ([#691](https://github.com/seatsurfing/seatsurfing/issues/691)) ([3577f2c](https://github.com/seatsurfing/seatsurfing/commit/3577f2c16a1325514bc127d13e78cbeca8e677b3))
* omit location in space response ([#698](https://github.com/seatsurfing/seatsurfing/issues/698)) ([a343a62](https://github.com/seatsurfing/seatsurfing/commit/a343a6268041051f245ba5a7f27f4c72af917e1f))

## [1.26.3](https://github.com/seatsurfing/seatsurfing/compare/v1.26.2...v1.26.3) (2025-03-18)


### Bug Fixes

* add auth provider template for Okta ([#689](https://github.com/seatsurfing/seatsurfing/issues/689)) ([ea7410c](https://github.com/seatsurfing/seatsurfing/commit/ea7410cd67cc3e058c5d38ac1bbf0edd940e1fe6))
* **deps:** bump @playwright/test from 1.51.0 to 1.51.1 in /e2e ([#681](https://github.com/seatsurfing/seatsurfing/issues/681)) ([4e48cef](https://github.com/seatsurfing/seatsurfing/commit/4e48cef97e2b42b7d5af92cf91a1c19e2620817d))
* **deps:** bump eslint-config-next from 15.2.2 to 15.2.3 in /admin-ui ([#684](https://github.com/seatsurfing/seatsurfing/issues/684)) ([ac9f286](https://github.com/seatsurfing/seatsurfing/commit/ac9f286ee9b79649694baa059370e300a32b8792))
* **deps:** bump eslint-config-next from 15.2.2 to 15.2.3 in /booking-ui ([#685](https://github.com/seatsurfing/seatsurfing/issues/685)) ([bc7af15](https://github.com/seatsurfing/seatsurfing/commit/bc7af15c840b8ad46389ed53dfddd30dc403ac5d))
* **deps:** bump next from 15.2.2 to 15.2.3 in /admin-ui ([#683](https://github.com/seatsurfing/seatsurfing/issues/683)) ([015cb8f](https://github.com/seatsurfing/seatsurfing/commit/015cb8faa7847ea32b68858c440449888548179c))
* **deps:** bump next from 15.2.2 to 15.2.3 in /booking-ui ([#686](https://github.com/seatsurfing/seatsurfing/issues/686)) ([6ce69c4](https://github.com/seatsurfing/seatsurfing/commit/6ce69c48773dd50ed02863b6385f484a4b9d9480))
* prevent crash when reading email address from auth provider response fails ([#688](https://github.com/seatsurfing/seatsurfing/issues/688)) ([d452961](https://github.com/seatsurfing/seatsurfing/commit/d4529618a2457712d978afbd29473fcfb3855072))

## [1.26.2](https://github.com/seatsurfing/seatsurfing/compare/v1.26.1...v1.26.2) (2025-03-17)


### Bug Fixes

* improve compatibility with Postgres &lt; v16 ([#679](https://github.com/seatsurfing/seatsurfing/issues/679)) ([65a3186](https://github.com/seatsurfing/seatsurfing/commit/65a3186035346d5cf9ae8ab562442329769bebbe))

## [1.26.1](https://github.com/seatsurfing/seatsurfing/compare/v1.26.0...v1.26.1) (2025-03-16)


### Bug Fixes

* improve ACS error handling ([#673](https://github.com/seatsurfing/seatsurfing/issues/673)) ([7de5e54](https://github.com/seatsurfing/seatsurfing/commit/7de5e540bbf3d1926ec2d7cb7a73d3af5e9a2829))
* perform database schema updates more resilient ([#676](https://github.com/seatsurfing/seatsurfing/issues/676)) ([c066560](https://github.com/seatsurfing/seatsurfing/commit/c066560b97a09158e3533b95b52858f2109c1d19))

## [1.26.0](https://github.com/seatsurfing/seatsurfing/compare/v1.25.1...v1.26.0) (2025-03-15)


### Features

* add Azure Communication Services (ACS) as alternative to SMTP for sending mails ([#672](https://github.com/seatsurfing/seatsurfing/issues/672)) ([4d49d9f](https://github.com/seatsurfing/seatsurfing/commit/4d49d9fa6e48771a9a7409abbb39f2da301f5bda))


### Bug Fixes

* add GetOrgIDsByValue() method to Settings ([#670](https://github.com/seatsurfing/seatsurfing/issues/670)) ([559d550](https://github.com/seatsurfing/seatsurfing/commit/559d5508f1a7eddca121f576004e90906cab01d3))
* **deps:** bump @babel/runtime from 7.23.6 to 7.26.10 in /commons/ts ([#669](https://github.com/seatsurfing/seatsurfing/issues/669)) ([c9a355f](https://github.com/seatsurfing/seatsurfing/commit/c9a355f020917b3dd8efa6c51064fe501ce01ed4))
* **deps:** bump @babel/runtime from 7.26.0 to 7.26.10 in /booking-ui ([#668](https://github.com/seatsurfing/seatsurfing/issues/668)) ([f9237a0](https://github.com/seatsurfing/seatsurfing/commit/f9237a090b7069e6fc63732a69f6fc387e4c728c))
* **deps:** bump i18next from 24.2.2 to 24.2.3 in /commons/ts ([#660](https://github.com/seatsurfing/seatsurfing/issues/660)) ([b612f22](https://github.com/seatsurfing/seatsurfing/commit/b612f225e1bc8d7fae671ca8f62a5f87839996fa))

## [1.25.1](https://github.com/seatsurfing/seatsurfing/compare/v1.25.0...v1.25.1) (2025-03-14)


### Bug Fixes

* frame-src ([#664](https://github.com/seatsurfing/seatsurfing/issues/664)) ([f5d2ac3](https://github.com/seatsurfing/seatsurfing/commit/f5d2ac3fb62f97146a1834668796878dbf682542))
* redirect to actual domain ([#662](https://github.com/seatsurfing/seatsurfing/issues/662)) ([7e5059e](https://github.com/seatsurfing/seatsurfing/commit/7e5059e5c53beb1f8607890ce65914c4d3c42866))
* show 404 if org not found ([#666](https://github.com/seatsurfing/seatsurfing/issues/666)) ([3fa34a4](https://github.com/seatsurfing/seatsurfing/commit/3fa34a41e1b1ea65430b4ef7d79c6123187394aa))
* typo ([#665](https://github.com/seatsurfing/seatsurfing/issues/665)) ([bc4f8ad](https://github.com/seatsurfing/seatsurfing/commit/bc4f8ad102d16ab86d11ad759e86c6705c06939b))

## [1.25.0](https://github.com/seatsurfing/seatsurfing/compare/v1.24.3...v1.25.0) (2025-03-13)


### Features

* add ability to set primary domain ([#640](https://github.com/seatsurfing/seatsurfing/issues/640)) ([3209a0e](https://github.com/seatsurfing/seatsurfing/commit/3209a0ef6ad218007c9026331b8988b0ef020fd5))
* add ARIA labels to Booking UI form for improved accessibility ([#639](https://github.com/seatsurfing/seatsurfing/issues/639)) ([a503a04](https://github.com/seatsurfing/seatsurfing/commit/a503a04b988912b3656e91ea15e807b09af860e0))
* improve password reset process ([#656](https://github.com/seatsurfing/seatsurfing/issues/656)) ([126d02c](https://github.com/seatsurfing/seatsurfing/commit/126d02c73fa348b3ce3e3ca2eca928d12d5d79a9))
* prevent deleting .seatsurfing.app domains ([#641](https://github.com/seatsurfing/seatsurfing/issues/641)) ([b89c802](https://github.com/seatsurfing/seatsurfing/commit/b89c802cfbc0036c4427bb04d8f6bebad74dc905))
* remove obsolete signup router ([#637](https://github.com/seatsurfing/seatsurfing/issues/637)) ([cd47606](https://github.com/seatsurfing/seatsurfing/commit/cd4760630c34602040ff6899de728b5fb68c4cdd))
* use real email address as username ([#627](https://github.com/seatsurfing/seatsurfing/issues/627)) ([4e824d7](https://github.com/seatsurfing/seatsurfing/commit/4e824d71edb06fc083d8bf79ca080c04ef8e1e8e))


### Bug Fixes

* create first org user with org admin role ([#644](https://github.com/seatsurfing/seatsurfing/issues/644)) ([46cdc81](https://github.com/seatsurfing/seatsurfing/commit/46cdc81cdc76249f8a31d8eec74dea746626f6e2))
* **deps:** bump @babel/runtime from 7.26.0 to 7.26.10 in /admin-ui ([#654](https://github.com/seatsurfing/seatsurfing/issues/654)) ([4145a98](https://github.com/seatsurfing/seatsurfing/commit/4145a98d0c7f5b701a958fa89122d335ae9f6a0d))
* **deps:** bump @playwright/test from 1.50.1 to 1.51.0 in /e2e ([#636](https://github.com/seatsurfing/seatsurfing/issues/636)) ([9aa36c8](https://github.com/seatsurfing/seatsurfing/commit/9aa36c8f479d51660cc66f65243ea8898dd94a80))
* **deps:** bump @types/node from 22.13.5 to 22.13.10 in /e2e ([#643](https://github.com/seatsurfing/seatsurfing/issues/643)) ([112d909](https://github.com/seatsurfing/seatsurfing/commit/112d909dba1f2dd6ef00a2f3f30fcb8bcea7e324))
* **deps:** bump eslint-config-next from 15.2.1 to 15.2.2 in /admin-ui ([#650](https://github.com/seatsurfing/seatsurfing/issues/650)) ([506e68b](https://github.com/seatsurfing/seatsurfing/commit/506e68b881cf7597f7e40453f47ea0887c135733))
* **deps:** bump eslint-config-next from 15.2.1 to 15.2.2 in /booking-ui ([#652](https://github.com/seatsurfing/seatsurfing/issues/652)) ([9910830](https://github.com/seatsurfing/seatsurfing/commit/99108307206ff843ce4fea400efc14845de4daeb))
* **deps:** bump next from 15.2.1 to 15.2.2 in /admin-ui ([#649](https://github.com/seatsurfing/seatsurfing/issues/649)) ([f4dd028](https://github.com/seatsurfing/seatsurfing/commit/f4dd02829380454a68185e8d8ccd82a3a997772a))
* **deps:** bump next from 15.2.1 to 15.2.2 in /booking-ui ([#651](https://github.com/seatsurfing/seatsurfing/issues/651)) ([c12ad75](https://github.com/seatsurfing/seatsurfing/commit/c12ad753ede650fd8d882fe0876629f295fb4d19))
* **deps:** bump next to 15.2.1 ([#642](https://github.com/seatsurfing/seatsurfing/issues/642)) ([b52819c](https://github.com/seatsurfing/seatsurfing/commit/b52819cf127f439101fc0d13c13bc4dbafb49399))
* **deps:** bump react-router-dom from 7.2.0 to 7.3.0 in /admin-ui ([#638](https://github.com/seatsurfing/seatsurfing/issues/638)) ([40af9a2](https://github.com/seatsurfing/seatsurfing/commit/40af9a2169fe3dd82ee658fc6de3dead92cb8dd7))
* **deps:** bump typescript from 5.7.3 to 5.8.2 in /commons/ts ([#626](https://github.com/seatsurfing/seatsurfing/issues/626)) ([cfbcbc0](https://github.com/seatsurfing/seatsurfing/commit/cfbcbc01d7803b8d3d4789b150dd2266d70c1593))
* domain handling ([#646](https://github.com/seatsurfing/seatsurfing/issues/646)) ([d744fe2](https://github.com/seatsurfing/seatsurfing/commit/d744fe251885eec23b42ff893e7758d976afbd9c))
* improve legacy login ([#657](https://github.com/seatsurfing/seatsurfing/issues/657)) ([a52ad78](https://github.com/seatsurfing/seatsurfing/commit/a52ad789653af853b1e0791d1f0f5270f34eb395))
* improve primary domain setting ([#659](https://github.com/seatsurfing/seatsurfing/issues/659)) ([97797ad](https://github.com/seatsurfing/seatsurfing/commit/97797adf100d17681b7419123e3dcd0a0405a9dd))
* remove obsolete files ([#655](https://github.com/seatsurfing/seatsurfing/issues/655)) ([bb0a8b0](https://github.com/seatsurfing/seatsurfing/commit/bb0a8b04f616db1942eaec28ed94a4c1197506df))
* use organization primary domain instead of global frontend url ([#661](https://github.com/seatsurfing/seatsurfing/issues/661)) ([7ae59b5](https://github.com/seatsurfing/seatsurfing/commit/7ae59b57771c8722b2f4749eb1d38c85eeb001f7))

## [1.24.3](https://github.com/seatsurfing/seatsurfing/compare/v1.24.2...v1.24.3) (2025-02-27)


### Bug Fixes

* **deps:** bump @types/node from 22.13.4 to 22.13.5 in /admin-ui ([#609](https://github.com/seatsurfing/seatsurfing/issues/609)) ([e9a7715](https://github.com/seatsurfing/seatsurfing/commit/e9a7715f39d05b389c6e98538f18bdc1d6971a76))
* **deps:** bump @types/node from 22.13.4 to 22.13.5 in /booking-ui ([#612](https://github.com/seatsurfing/seatsurfing/issues/612)) ([828fbb3](https://github.com/seatsurfing/seatsurfing/commit/828fbb3874412872dc59ab6b676904f38bab2e9b))
* **deps:** bump @types/node from 22.13.4 to 22.13.5 in /e2e ([#613](https://github.com/seatsurfing/seatsurfing/issues/613)) ([5578409](https://github.com/seatsurfing/seatsurfing/commit/55784095ec474d595825f2ca2875f7cf713cce75))
* **deps:** bump eslint from 9.20.1 to 9.21.0 in /admin-ui ([#608](https://github.com/seatsurfing/seatsurfing/issues/608)) ([733aa24](https://github.com/seatsurfing/seatsurfing/commit/733aa24f43b28befcb09a9647ff47e2c98bdc5a8))
* **deps:** bump eslint from 9.20.1 to 9.21.0 in /booking-ui ([#611](https://github.com/seatsurfing/seatsurfing/issues/611)) ([32eaa3e](https://github.com/seatsurfing/seatsurfing/commit/32eaa3e4b769aa72aff493c38d9c4aeed2ecbef0))
* **deps:** bump i18next-browser-languagedetector from 8.0.3 to 8.0.4 in /admin-ui ([#604](https://github.com/seatsurfing/seatsurfing/issues/604)) ([60e0c2b](https://github.com/seatsurfing/seatsurfing/commit/60e0c2bbb22fe3bf5bba825f7e1538862ab841c3))
* **deps:** bump react-icons from 5.4.0 to 5.5.0 in /booking-ui ([#600](https://github.com/seatsurfing/seatsurfing/issues/600)) ([5aa8828](https://github.com/seatsurfing/seatsurfing/commit/5aa88284642ea7ea73863b04607750713b21371a))
* **deps:** bump react-rnd from 10.4.14 to 10.5.2 in /admin-ui ([#616](https://github.com/seatsurfing/seatsurfing/issues/616)) ([659e8e2](https://github.com/seatsurfing/seatsurfing/commit/659e8e23c3902ab759b545a9cb309d05ca26b1ac))
* **deps:** bump react-router-dom from 7.1.5 to 7.2.0 in /admin-ui ([#599](https://github.com/seatsurfing/seatsurfing/issues/599)) ([c97f7f0](https://github.com/seatsurfing/seatsurfing/commit/c97f7f0a32ffcb7f2fe9ac25ea5e79e01cf7cd8a))
* list user bookings according to location's timezone ([#619](https://github.com/seatsurfing/seatsurfing/issues/619)) ([76196b2](https://github.com/seatsurfing/seatsurfing/commit/76196b29e045d891c1d1162f8010ddefaf3af51d))

## [1.24.2](https://github.com/seatsurfing/seatsurfing/compare/v1.24.1...v1.24.2) (2025-02-19)


### Bug Fixes

* allow plugin in docker container ([#601](https://github.com/seatsurfing/seatsurfing/issues/601)) ([4e69419](https://github.com/seatsurfing/seatsurfing/commit/4e69419b6800f3b7788b7110302a33760161d53b))

## [1.24.1](https://github.com/seatsurfing/seatsurfing/compare/v1.24.0...v1.24.1) (2025-02-19)


### Bug Fixes

* **deps:** bump @types/react-dom from 19.0.3 to 19.0.4 in /admin-ui ([#592](https://github.com/seatsurfing/seatsurfing/issues/592)) ([b5582fb](https://github.com/seatsurfing/seatsurfing/commit/b5582fbb256ece8f12c744ea37002508705da3f9))
* **deps:** bump @types/react-dom from 19.0.3 to 19.0.4 in /booking-ui ([#593](https://github.com/seatsurfing/seatsurfing/issues/593)) ([2e585ab](https://github.com/seatsurfing/seatsurfing/commit/2e585abc29379ac3315f2d11e47fe2a8dc3d0970))
* **deps:** bump react-i18next from 15.4.0 to 15.4.1 in /admin-ui ([#596](https://github.com/seatsurfing/seatsurfing/issues/596)) ([519c8a1](https://github.com/seatsurfing/seatsurfing/commit/519c8a1468c59d10303e8ff14db4a3f2b1276292))
* **deps:** bump react-i18next from 15.4.0 to 15.4.1 in /booking-ui ([#597](https://github.com/seatsurfing/seatsurfing/issues/597)) ([11129b2](https://github.com/seatsurfing/seatsurfing/commit/11129b277e41fb23cf08691c0b516d8e52fe6f4f))
* frontend plugin support ([#598](https://github.com/seatsurfing/seatsurfing/issues/598)) ([80fc5c3](https://github.com/seatsurfing/seatsurfing/commit/80fc5c344f06c04c97e153eee50437af00ede5f6))
* remove backplane ([#594](https://github.com/seatsurfing/seatsurfing/issues/594)) ([77703da](https://github.com/seatsurfing/seatsurfing/commit/77703da5e13c1cfa01b477ee1432c28af76e8d98))

## [1.24.0](https://github.com/seatsurfing/seatsurfing/compare/v1.23.2...v1.24.0) (2025-02-16)


### Features

* create/verify jwt with asymmetric RSA algorithm ([#583](https://github.com/seatsurfing/seatsurfing/issues/583)) ([6521e94](https://github.com/seatsurfing/seatsurfing/commit/6521e94f1efec87464fd78d20044c11f90da4317))
* plugin support ([#591](https://github.com/seatsurfing/seatsurfing/issues/591)) ([e384975](https://github.com/seatsurfing/seatsurfing/commit/e3849756a281fa532db9fc0c3264f760c45f1371))


### Bug Fixes

* **deps:** bump @types/node from 22.13.1 to 22.13.4 in /admin-ui ([#579](https://github.com/seatsurfing/seatsurfing/issues/579)) ([e1150ce](https://github.com/seatsurfing/seatsurfing/commit/e1150ce4ab13cd481e11c3ac65df60cfe3d4f52c))
* **deps:** bump @types/node from 22.13.1 to 22.13.4 in /booking-ui ([#581](https://github.com/seatsurfing/seatsurfing/issues/581)) ([8c527cb](https://github.com/seatsurfing/seatsurfing/commit/8c527cbc4e808579922175f85ff485141a2b8764))
* **deps:** bump @types/node from 22.13.1 to 22.13.4 in /e2e ([#582](https://github.com/seatsurfing/seatsurfing/issues/582)) ([bb3c0c8](https://github.com/seatsurfing/seatsurfing/commit/bb3c0c83e066920eadc6c6d187045fa69262fa1f))
* **deps:** bump golang from 1.23-bookworm to 1.24-bookworm ([#577](https://github.com/seatsurfing/seatsurfing/issues/577)) ([f84b1f1](https://github.com/seatsurfing/seatsurfing/commit/f84b1f1362bc32ac79cd7c68f930eb8e4a7bd568))
* **deps:** bump i18next-browser-languagedetector from 8.0.2 to 8.0.3 in /admin-ui ([#580](https://github.com/seatsurfing/seatsurfing/issues/580)) ([8575c86](https://github.com/seatsurfing/seatsurfing/commit/8575c86b8b6473e2825f08639724781bcbd36d01))
* duplicate keys on analytics page ([#586](https://github.com/seatsurfing/seatsurfing/issues/586)) ([fc05165](https://github.com/seatsurfing/seatsurfing/commit/fc051651e497ada90a40a044c22483e84438ef9e))
* improve iframe height handling ([#585](https://github.com/seatsurfing/seatsurfing/issues/585)) ([8ee0141](https://github.com/seatsurfing/seatsurfing/commit/8ee01417a819ab1ef292d12840fea01cb3ba7a94))
* server docker build ([#589](https://github.com/seatsurfing/seatsurfing/issues/589)) ([e86d3ea](https://github.com/seatsurfing/seatsurfing/commit/e86d3ea55182ba963cec134f703ef4ddf19fb514))

## [1.23.2](https://github.com/seatsurfing/seatsurfing/compare/v1.23.1...v1.23.2) (2025-02-13)


### Bug Fixes

* cloud runtime detection ([#573](https://github.com/seatsurfing/seatsurfing/issues/573)) ([223fb2c](https://github.com/seatsurfing/seatsurfing/commit/223fb2cfdf5ace3a211ac5baf3e9151bdb7de32b))

## [1.23.1](https://github.com/seatsurfing/seatsurfing/compare/v1.23.0...v1.23.1) (2025-02-12)


### Bug Fixes

* **deps:** bump eslint from 9.20.0 to 9.20.1 in /admin-ui ([#565](https://github.com/seatsurfing/seatsurfing/issues/565)) ([36086e5](https://github.com/seatsurfing/seatsurfing/commit/36086e5cdd52e494dec9995e27eb2c0492f3804b))
* **deps:** bump eslint from 9.20.0 to 9.20.1 in /booking-ui ([#569](https://github.com/seatsurfing/seatsurfing/issues/569)) ([3f10af8](https://github.com/seatsurfing/seatsurfing/commit/3f10af8782ccdbb9e2110c7345f7c916cb6bb712))
* **deps:** bump eslint-config-next from 15.1.6 to 15.1.7 in /admin-ui ([#566](https://github.com/seatsurfing/seatsurfing/issues/566)) ([05b7999](https://github.com/seatsurfing/seatsurfing/commit/05b7999b3e661ffadf92dc17703fcd144d973457))
* **deps:** bump eslint-config-next from 15.1.6 to 15.1.7 in /booking-ui ([#568](https://github.com/seatsurfing/seatsurfing/issues/568)) ([52a2941](https://github.com/seatsurfing/seatsurfing/commit/52a2941d8a273a84d5bbd973bab6cd13d8e3b4ad))
* **deps:** bump next from 15.1.6 to 15.1.7 in /admin-ui ([#567](https://github.com/seatsurfing/seatsurfing/issues/567)) ([05e56ee](https://github.com/seatsurfing/seatsurfing/commit/05e56eecb720f852e7eb1b05929acde5a8021833))
* **deps:** bump next from 15.1.6 to 15.1.7 in /booking-ui ([#570](https://github.com/seatsurfing/seatsurfing/issues/570)) ([eb8104d](https://github.com/seatsurfing/seatsurfing/commit/eb8104d756125427bf9f9218030dad03c5d76a06))
* include cloud upgrade option ([#571](https://github.com/seatsurfing/seatsurfing/issues/571)) ([ac92ac0](https://github.com/seatsurfing/seatsurfing/commit/ac92ac0523b1cddeb54ffa3a029d4a5056025247))

## [1.23.0](https://github.com/seatsurfing/seatsurfing/compare/v1.22.5...v1.23.0) (2025-02-10)


### Features

* allow cancel booking from map ([#558](https://github.com/seatsurfing/seatsurfing/issues/558)) ([350fd17](https://github.com/seatsurfing/seatsurfing/commit/350fd17ea7bb153ed704bb1a4698e85626f349cf))


### Bug Fixes

* **deps:** bump @types/node from 22.13.0 to 22.13.1 in /admin-ui ([#549](https://github.com/seatsurfing/seatsurfing/issues/549)) ([fb3b14c](https://github.com/seatsurfing/seatsurfing/commit/fb3b14c31ef73af07046e26a3b8a1c058da1d336))
* **deps:** bump @types/node from 22.13.0 to 22.13.1 in /booking-ui ([#550](https://github.com/seatsurfing/seatsurfing/issues/550)) ([4cd5c98](https://github.com/seatsurfing/seatsurfing/commit/4cd5c983065fd0a9fb68d53b7b05a69f938ff1ee))
* **deps:** bump @types/node from 22.13.0 to 22.13.1 in /e2e ([#551](https://github.com/seatsurfing/seatsurfing/issues/551)) ([000798e](https://github.com/seatsurfing/seatsurfing/commit/000798e51e6ace8401f1410614cdab91137fbda9))
* **deps:** bump eslint from 9.19.0 to 9.20.0 in /admin-ui ([#559](https://github.com/seatsurfing/seatsurfing/issues/559)) ([6a99783](https://github.com/seatsurfing/seatsurfing/commit/6a997834ef1c11af6ff250646a8ac4878cf4738f))
* **deps:** bump eslint from 9.19.0 to 9.20.0 in /booking-ui ([#560](https://github.com/seatsurfing/seatsurfing/issues/560)) ([e452ccd](https://github.com/seatsurfing/seatsurfing/commit/e452ccd53b5a1f7c15d003ced96f2ebd07925a33))
* **deps:** bump golang.org/x/crypto from 0.32.0 to 0.33.0 ([#561](https://github.com/seatsurfing/seatsurfing/issues/561)) ([58a4964](https://github.com/seatsurfing/seatsurfing/commit/58a49646ca5daecf5d9f192d9fa1d6a782276486))
* **deps:** bump golang.org/x/oauth2 from 0.25.0 to 0.26.0 ([#548](https://github.com/seatsurfing/seatsurfing/issues/548)) ([d00188c](https://github.com/seatsurfing/seatsurfing/commit/d00188c6b8e62911576ff3121d6122b563e911e5))
* **deps:** bump next-i18next from 15.4.1 to 15.4.2 in /admin-ui ([#555](https://github.com/seatsurfing/seatsurfing/issues/555)) ([fed1eaf](https://github.com/seatsurfing/seatsurfing/commit/fed1eaf6142995cae83fd2315d3455dde790b59a))
* **deps:** bump next-i18next from 15.4.1 to 15.4.2 in /booking-ui ([#556](https://github.com/seatsurfing/seatsurfing/issues/556)) ([8d66537](https://github.com/seatsurfing/seatsurfing/commit/8d66537553eb51f8bd0ba4416b9cebdd4c811a81))
* enable sample location in new org by default ([#562](https://github.com/seatsurfing/seatsurfing/issues/562)) ([7e8b18d](https://github.com/seatsurfing/seatsurfing/commit/7e8b18d8cfcaf343ace3683464ff4f935a611b41))
* handle all locations disabled ([#563](https://github.com/seatsurfing/seatsurfing/issues/563)) ([9c2851a](https://github.com/seatsurfing/seatsurfing/commit/9c2851ae95897480d04d359131ff3eee5572e4ba))
* incorrect disabled button style ([#564](https://github.com/seatsurfing/seatsurfing/issues/564)) ([300f775](https://github.com/seatsurfing/seatsurfing/commit/300f7750725d9c827c8107e1bf59e2c22d1b5d4c))

## [1.22.5](https://github.com/seatsurfing/seatsurfing/compare/v1.22.4...v1.22.5) (2025-02-04)


### Bug Fixes

* floor plan issues due to strict csp ([#546](https://github.com/seatsurfing/seatsurfing/issues/546)) ([a8ffa2e](https://github.com/seatsurfing/seatsurfing/commit/a8ffa2e5d7f0db62198f6f83f847bed5a5880d26))

## [1.22.4](https://github.com/seatsurfing/seatsurfing/compare/v1.22.3...v1.22.4) (2025-02-03)


### Bug Fixes

* added content security policy (csp) ([#543](https://github.com/seatsurfing/seatsurfing/issues/543)) ([530e158](https://github.com/seatsurfing/seatsurfing/commit/530e158ed4f601fcdcaabccc16a12d875394db62))
* **deps:** bump @playwright/test from 1.49.1 to 1.50.1 in /e2e ([#538](https://github.com/seatsurfing/seatsurfing/issues/538)) ([f47e01b](https://github.com/seatsurfing/seatsurfing/commit/f47e01b2111b4466d64303e7359b04f30c2a2576))
* **deps:** bump @types/node from 22.10.10 to 22.13.0 in /admin-ui ([#539](https://github.com/seatsurfing/seatsurfing/issues/539)) ([bd31ee5](https://github.com/seatsurfing/seatsurfing/commit/bd31ee5a43633877f84a2097d725909b56540df3))
* **deps:** bump @types/node from 22.10.10 to 22.13.0 in /booking-ui ([#541](https://github.com/seatsurfing/seatsurfing/issues/541)) ([6afae7c](https://github.com/seatsurfing/seatsurfing/commit/6afae7cc9e1c7475c18e71950cd41d3eddb03337))
* **deps:** bump @types/node from 22.10.10 to 22.13.0 in /e2e ([#542](https://github.com/seatsurfing/seatsurfing/issues/542)) ([8fc5179](https://github.com/seatsurfing/seatsurfing/commit/8fc51791e2c691dff45aad9a638f2fd75a34be71))
* **deps:** bump eslint from 9.18.0 to 9.19.0 in /admin-ui ([#524](https://github.com/seatsurfing/seatsurfing/issues/524)) ([f92f09a](https://github.com/seatsurfing/seatsurfing/commit/f92f09af8b8b15a6299e7333a28ae58e05ded830))
* **deps:** bump eslint from 9.18.0 to 9.19.0 in /booking-ui ([#527](https://github.com/seatsurfing/seatsurfing/issues/527)) ([9f2f0c3](https://github.com/seatsurfing/seatsurfing/commit/9f2f0c325553149dabcb2539fbe7a3702715ba66))
* **deps:** bump excellentexport from 3.9.7 to 3.9.9 in /admin-ui ([#535](https://github.com/seatsurfing/seatsurfing/issues/535)) ([b09d7ae](https://github.com/seatsurfing/seatsurfing/commit/b09d7ae053c14cba0f58c6afd02d0e390096e4e5))
* **deps:** bump i18next from 24.2.1 to 24.2.2 in /commons/ts ([#528](https://github.com/seatsurfing/seatsurfing/issues/528)) ([c5228b8](https://github.com/seatsurfing/seatsurfing/commit/c5228b805238b276968dfe65ffddb01c86bfd4bc))
* **deps:** bump react-bootstrap from 2.10.8 to 2.10.9 in /admin-ui ([#534](https://github.com/seatsurfing/seatsurfing/issues/534)) ([3c6d4e9](https://github.com/seatsurfing/seatsurfing/commit/3c6d4e92157264ed7ffb5c2a6e48ea8c65d4d514))
* **deps:** bump react-bootstrap from 2.10.8 to 2.10.9 in /booking-ui ([#537](https://github.com/seatsurfing/seatsurfing/issues/537)) ([39ba2dd](https://github.com/seatsurfing/seatsurfing/commit/39ba2ddf3299b3d3c787d00f979664feb5e965b2))
* **deps:** bump react-router-dom from 7.1.3 to 7.1.5 in /admin-ui ([#540](https://github.com/seatsurfing/seatsurfing/issues/540)) ([0584ada](https://github.com/seatsurfing/seatsurfing/commit/0584adaba32f40e0292da1b8161894133340fd3d))
* stricter csp in production mode ([#545](https://github.com/seatsurfing/seatsurfing/issues/545)) ([b93c0fe](https://github.com/seatsurfing/seatsurfing/commit/b93c0fe415255dd43aafe7ec6740e6f917eaca38))

## [1.22.3](https://github.com/seatsurfing/seatsurfing/compare/v1.22.2...v1.22.3) (2025-01-30)


### Bug Fixes

* allow previous signup domains ([#533](https://github.com/seatsurfing/seatsurfing/issues/533)) ([3f9cae1](https://github.com/seatsurfing/seatsurfing/commit/3f9cae1e3c865ba2cc312b2e6457c9d9283fbe98))
* moved from seatsurfing.app to seatsurfing.io ([#531](https://github.com/seatsurfing/seatsurfing/issues/531)) ([ec6124e](https://github.com/seatsurfing/seatsurfing/commit/ec6124ea679affe515425bdbdba5bb11eacb72b6))

## [1.22.2](https://github.com/seatsurfing/seatsurfing/compare/v1.22.1...v1.22.2) (2025-01-28)


### Bug Fixes

* add robots.txt ([#520](https://github.com/seatsurfing/seatsurfing/issues/520)) ([9198e15](https://github.com/seatsurfing/seatsurfing/commit/9198e15497e28b7495327dd86884e22f3a50491f))
* **deps:** bump @types/node from 22.10.7 to 22.10.10 in /admin-ui ([#515](https://github.com/seatsurfing/seatsurfing/issues/515)) ([7138269](https://github.com/seatsurfing/seatsurfing/commit/713826921e4534555cf8d0de5d51f014aae15066))
* **deps:** bump @types/node from 22.10.7 to 22.10.10 in /booking-ui ([#516](https://github.com/seatsurfing/seatsurfing/issues/516)) ([a1c3a90](https://github.com/seatsurfing/seatsurfing/commit/a1c3a905b1afeab2b97434be411c022efeb05ce4))
* **deps:** bump @types/node from 22.10.7 to 22.10.10 in /e2e ([#518](https://github.com/seatsurfing/seatsurfing/issues/518)) ([aa23157](https://github.com/seatsurfing/seatsurfing/commit/aa2315754645c071b145b174a401859d18503f7e))
* **deps:** bump eslint-config-next from 15.1.4 to 15.1.6 in /admin-ui ([#510](https://github.com/seatsurfing/seatsurfing/issues/510)) ([9cd33a9](https://github.com/seatsurfing/seatsurfing/commit/9cd33a90572e0d7f85078ab28f0327e1ad686ac2))
* **deps:** bump eslint-config-next from 15.1.4 to 15.1.6 in /booking-ui ([#512](https://github.com/seatsurfing/seatsurfing/issues/512)) ([5300806](https://github.com/seatsurfing/seatsurfing/commit/5300806d39c2284b2c3abf3765f0703ea479de60))
* **deps:** bump i18next-http-backend from 3.0.1 to 3.0.2 in /admin-ui ([#514](https://github.com/seatsurfing/seatsurfing/issues/514)) ([7983bee](https://github.com/seatsurfing/seatsurfing/commit/7983beee8a8cecd729d19d706a881f79ab758789))
* **deps:** bump i18next-http-backend from 3.0.1 to 3.0.2 in /booking-ui ([#517](https://github.com/seatsurfing/seatsurfing/issues/517)) ([462f2c1](https://github.com/seatsurfing/seatsurfing/commit/462f2c1a5ae9f89e7515cc005b9707cb3f69a906))
* **deps:** bump next from 15.1.4 to 15.1.6 in /admin-ui ([#509](https://github.com/seatsurfing/seatsurfing/issues/509)) ([af9e15b](https://github.com/seatsurfing/seatsurfing/commit/af9e15bf54378f4e82ecaafc72fe7467989cbc0a))
* **deps:** bump next from 15.1.4 to 15.1.6 in /booking-ui ([#511](https://github.com/seatsurfing/seatsurfing/issues/511)) ([66a56e6](https://github.com/seatsurfing/seatsurfing/commit/66a56e661f928c00c76a3d8e76b3e34d7d67bd96))
* **deps:** bump react-bootstrap from 2.10.7 to 2.10.8 in /admin-ui ([#506](https://github.com/seatsurfing/seatsurfing/issues/506)) ([142cf5d](https://github.com/seatsurfing/seatsurfing/commit/142cf5d9aa76c3355ba11549f1ee62d01e2a8d2c))
* **deps:** bump react-bootstrap from 2.10.7 to 2.10.8 in /booking-ui ([#507](https://github.com/seatsurfing/seatsurfing/issues/507)) ([e9290d1](https://github.com/seatsurfing/seatsurfing/commit/e9290d1069edb9d4406f33f910788dd6f43a3379))
* **deps:** bump react-router-dom from 7.1.2 to 7.1.3 in /admin-ui ([#505](https://github.com/seatsurfing/seatsurfing/issues/505)) ([54eb029](https://github.com/seatsurfing/seatsurfing/commit/54eb0295b0b113a8d3913ad24c589da25fcd6b61))
* replace robots.txt with noindex meta tag ([#522](https://github.com/seatsurfing/seatsurfing/issues/522)) ([f9e5a1e](https://github.com/seatsurfing/seatsurfing/commit/f9e5a1e90bf86ac4f0326236bdf9cef4b4896108))

## [1.22.1](https://github.com/seatsurfing/seatsurfing/compare/v1.22.0...v1.22.1) (2025-01-16)


### Bug Fixes

* **deps:** bump @types/node from 22.10.5 to 22.10.7 in /admin-ui ([#496](https://github.com/seatsurfing/seatsurfing/issues/496)) ([dafcbf5](https://github.com/seatsurfing/seatsurfing/commit/dafcbf5bbaacfbbb61762b678f310c02ce82c3b9))
* **deps:** bump @types/node from 22.10.5 to 22.10.7 in /booking-ui ([#497](https://github.com/seatsurfing/seatsurfing/issues/497)) ([8a24f81](https://github.com/seatsurfing/seatsurfing/commit/8a24f81b4046f55411d46e0ab235925718427f8b))
* **deps:** bump @types/node from 22.10.5 to 22.10.7 in /e2e ([#498](https://github.com/seatsurfing/seatsurfing/issues/498)) ([72eb5f4](https://github.com/seatsurfing/seatsurfing/commit/72eb5f4cf776ece854ba44885f72cf5e9eea94da))
* **deps:** bump @types/react-dom from 19.0.2 to 19.0.3 in /admin-ui ([#484](https://github.com/seatsurfing/seatsurfing/issues/484)) ([c366e36](https://github.com/seatsurfing/seatsurfing/commit/c366e3699f507b0c999c0a45f7452b5895c948f8))
* **deps:** bump @types/react-dom from 19.0.2 to 19.0.3 in /booking-ui ([#487](https://github.com/seatsurfing/seatsurfing/issues/487)) ([4a45ca5](https://github.com/seatsurfing/seatsurfing/commit/4a45ca54bc9399d378ae29d2839562f0fedab52c))
* **deps:** bump eslint from 9.17.0 to 9.18.0 in /admin-ui ([#485](https://github.com/seatsurfing/seatsurfing/issues/485)) ([48aba0d](https://github.com/seatsurfing/seatsurfing/commit/48aba0d83a9aafb18b2531a8a13b83cb0e73690d))
* **deps:** bump eslint from 9.17.0 to 9.18.0 in /booking-ui ([#486](https://github.com/seatsurfing/seatsurfing/issues/486)) ([da79b94](https://github.com/seatsurfing/seatsurfing/commit/da79b94c87d6cb8d33ce688759cde52519e9c672))
* **deps:** bump react-router-dom from 7.1.1 to 7.1.2 in /admin-ui ([#495](https://github.com/seatsurfing/seatsurfing/issues/495)) ([03417d8](https://github.com/seatsurfing/seatsurfing/commit/03417d8319fbd3dc62a8b5e87c821b84fc5ffb58))
* inconsistent date format ([#499](https://github.com/seatsurfing/seatsurfing/issues/499)) ([7104841](https://github.com/seatsurfing/seatsurfing/commit/71048411825a18a782b5f55c685f7f7e567ae841))

## [1.22.0](https://github.com/seatsurfing/seatsurfing/compare/v1.21.1...v1.22.0) (2025-01-11)


### Features

* add additional filtering options ([#466](https://github.com/seatsurfing/seatsurfing/issues/466)) ([8c6b184](https://github.com/seatsurfing/seatsurfing/commit/8c6b184c3632ebb6caed9f747c2043d4f0bce0e3))
* connect calendars via CalDAV ([#481](https://github.com/seatsurfing/seatsurfing/issues/481)) ([d720430](https://github.com/seatsurfing/seatsurfing/commit/d720430e4f3109b3320b7d755a864099313aa876))


### Bug Fixes

* buddy filter not working correctly ([#470](https://github.com/seatsurfing/seatsurfing/issues/470)) ([e65b2ee](https://github.com/seatsurfing/seatsurfing/commit/e65b2ee589fe472f7c893558af886b407e07f47f))
* **deps:** bump @types/node from 22.10.2 to 22.10.3 in /admin-ui ([#458](https://github.com/seatsurfing/seatsurfing/issues/458)) ([a157e02](https://github.com/seatsurfing/seatsurfing/commit/a157e0231e3c0a46ee9435a9beb43168cc44ad4d))
* **deps:** bump @types/node from 22.10.2 to 22.10.3 in /booking-ui ([#459](https://github.com/seatsurfing/seatsurfing/issues/459)) ([4ddc230](https://github.com/seatsurfing/seatsurfing/commit/4ddc230a3604e5c9d371ded18af3bcffc6dd1528))
* **deps:** bump @types/node from 22.10.2 to 22.10.3 in /e2e ([#460](https://github.com/seatsurfing/seatsurfing/issues/460)) ([4cd8d15](https://github.com/seatsurfing/seatsurfing/commit/4cd8d152877ae7f7613634da75d640281a0b5a47))
* **deps:** bump @types/node from 22.10.3 to 22.10.5 in /admin-ui ([#467](https://github.com/seatsurfing/seatsurfing/issues/467)) ([9063bee](https://github.com/seatsurfing/seatsurfing/commit/9063bee4e80dc1c06c6778aa6936ebb5647391ba))
* **deps:** bump @types/node from 22.10.3 to 22.10.5 in /booking-ui ([#468](https://github.com/seatsurfing/seatsurfing/issues/468)) ([6a693af](https://github.com/seatsurfing/seatsurfing/commit/6a693af54e0838f307fcc11032f56da6d7616782))
* **deps:** bump @types/node from 22.10.3 to 22.10.5 in /e2e ([#469](https://github.com/seatsurfing/seatsurfing/issues/469)) ([87039fc](https://github.com/seatsurfing/seatsurfing/commit/87039fcba05b3403d363c1c37717f43db6861133))
* **deps:** bump braces from 3.0.2 to 3.0.3 in /booking-ui ([#462](https://github.com/seatsurfing/seatsurfing/issues/462)) ([91042b3](https://github.com/seatsurfing/seatsurfing/commit/91042b3103273e419e101636c02a263ec1889e00))
* **deps:** bump eslint-config-next from 15.1.3 to 15.1.4 in /admin-ui ([#476](https://github.com/seatsurfing/seatsurfing/issues/476)) ([2608f25](https://github.com/seatsurfing/seatsurfing/commit/2608f258eaea1ef72142072ee25dfa8aadabc723))
* **deps:** bump eslint-config-next from 15.1.3 to 15.1.4 in /booking-ui ([#478](https://github.com/seatsurfing/seatsurfing/issues/478)) ([3ebe883](https://github.com/seatsurfing/seatsurfing/commit/3ebe883820c4bb3e34481cd6d4b12cbc16165ccc))
* **deps:** bump golang.org/x/crypto from 0.31.0 to 0.32.0 ([#471](https://github.com/seatsurfing/seatsurfing/issues/471)) ([a031c60](https://github.com/seatsurfing/seatsurfing/commit/a031c604179db7ed5984002cd03c782b42ba44d0))
* **deps:** bump golang.org/x/oauth2 from 0.24.0 to 0.25.0 ([#472](https://github.com/seatsurfing/seatsurfing/issues/472)) ([8c9877e](https://github.com/seatsurfing/seatsurfing/commit/8c9877e0307e29a5e19d50b2de90cf56f7356efe))
* **deps:** bump i18next from 24.2.0 to 24.2.1 in /commons/ts ([#473](https://github.com/seatsurfing/seatsurfing/issues/473)) ([a435bae](https://github.com/seatsurfing/seatsurfing/commit/a435baee13785f8e5f718b23f5fd01e927174ae2))
* **deps:** bump next from 15.1.3 to 15.1.4 in /admin-ui ([#475](https://github.com/seatsurfing/seatsurfing/issues/475)) ([3314b7a](https://github.com/seatsurfing/seatsurfing/commit/3314b7ac4092942f2c9a398c66aff3f22425391e))
* **deps:** bump next from 15.1.3 to 15.1.4 in /booking-ui ([#477](https://github.com/seatsurfing/seatsurfing/issues/477)) ([d29e09d](https://github.com/seatsurfing/seatsurfing/commit/d29e09d2b59eec921af7697438b09065f9e32811))
* **deps:** bump typescript from 5.7.2 to 5.7.3 in /commons/ts ([#479](https://github.com/seatsurfing/seatsurfing/issues/479)) ([0a6ff63](https://github.com/seatsurfing/seatsurfing/commit/0a6ff6360371b6ebdb0260fbc9c182cb73885904))
* incorrect Italian Booking UI translations ([#457](https://github.com/seatsurfing/seatsurfing/issues/457)) ([44ac139](https://github.com/seatsurfing/seatsurfing/commit/44ac1397bb6eb8ffc496be27899dfc35bec6a8ba))
* **ui:** disable CalDAV buttons instead of hiding ([#482](https://github.com/seatsurfing/seatsurfing/issues/482)) ([d475b45](https://github.com/seatsurfing/seatsurfing/commit/d475b458664d8f08bdbe643be6f830143f5acc36))

## [1.21.1](https://github.com/seatsurfing/seatsurfing/compare/v1.21.0...v1.21.1) (2025-01-01)


### Bug Fixes

* **deps:** bump react to v19 ([#456](https://github.com/seatsurfing/seatsurfing/issues/456)) ([c8bafd8](https://github.com/seatsurfing/seatsurfing/commit/c8bafd86d818b69e07bdab4fb32bfdaf4d12581b))
* **deps:** bump react-i18next from 15.2.0 to 15.4.0 in /booking-ui ([#454](https://github.com/seatsurfing/seatsurfing/issues/454)) ([df83f37](https://github.com/seatsurfing/seatsurfing/commit/df83f3795f715f761c376492e11004000018780f))

## [1.21.0](https://github.com/seatsurfing/seatsurfing/compare/v1.20.3...v1.21.0) (2024-12-29)


### Features

* add ability to disable locations ([#450](https://github.com/seatsurfing/seatsurfing/issues/450)) ([110d1f2](https://github.com/seatsurfing/seatsurfing/commit/110d1f2a359eeeda4d65888ad740c863bf616ee3))
* add missing Italian translations to Booking UI ([#443](https://github.com/seatsurfing/seatsurfing/issues/443)) ([bfd20cf](https://github.com/seatsurfing/seatsurfing/commit/bfd20cf3eb549681b70cc982b8a0948ce3271ce7))
* add support for location attributes ([#448](https://github.com/seatsurfing/seatsurfing/issues/448)) ([1ec6687](https://github.com/seatsurfing/seatsurfing/commit/1ec6687aa71a645b1cc89910004e7908ba4cc2e8))
* add support for OAuth2 / OIDC logout urls (issue [#391](https://github.com/seatsurfing/seatsurfing/issues/391)) ([#451](https://github.com/seatsurfing/seatsurfing/issues/451)) ([dc7a4e9](https://github.com/seatsurfing/seatsurfing/commit/dc7a4e9fa1132201c027e559695c804079e6ac7e))


### Bug Fixes

* **deps:** bump @playwright/test from 1.48.2 to 1.49.0 in /e2e ([#383](https://github.com/seatsurfing/seatsurfing/issues/383)) ([00a162b](https://github.com/seatsurfing/seatsurfing/commit/00a162b65b47c2edd25028a109bccf7479ea611b))
* **deps:** bump @playwright/test from 1.49.0 to 1.49.1 in /e2e ([#407](https://github.com/seatsurfing/seatsurfing/issues/407)) ([9a1ac9a](https://github.com/seatsurfing/seatsurfing/commit/9a1ac9aea158c2fc05ac86e83d0f0df13aceb3fc))
* **deps:** bump @types/node from 22.10.1 to 22.10.2 in /admin-ui ([#412](https://github.com/seatsurfing/seatsurfing/issues/412)) ([f64c234](https://github.com/seatsurfing/seatsurfing/commit/f64c2340c02026a8228d37051e73ba8ab099a2df))
* **deps:** bump @types/node from 22.10.1 to 22.10.2 in /booking-ui ([#414](https://github.com/seatsurfing/seatsurfing/issues/414)) ([f90659a](https://github.com/seatsurfing/seatsurfing/commit/f90659a0722e4bdeef526cea586ba8036a809a1f))
* **deps:** bump @types/node from 22.10.1 to 22.10.2 in /e2e ([#416](https://github.com/seatsurfing/seatsurfing/issues/416)) ([4f16f98](https://github.com/seatsurfing/seatsurfing/commit/4f16f983db0389d3794b01578b0524c2912b77ea))
* **deps:** bump @types/node from 22.9.0 to 22.10.1 in /e2e ([#382](https://github.com/seatsurfing/seatsurfing/issues/382)) ([27c016a](https://github.com/seatsurfing/seatsurfing/commit/27c016a4273fb70a1553160e670ce23c392533f8))
* **deps:** bump eslint from 9.16.0 to 9.17.0 in /admin-ui ([#424](https://github.com/seatsurfing/seatsurfing/issues/424)) ([f9d9391](https://github.com/seatsurfing/seatsurfing/commit/f9d9391aaf92a85d7c15888699ab90c30350826f))
* **deps:** bump eslint from 9.16.0 to 9.17.0 in /booking-ui ([#426](https://github.com/seatsurfing/seatsurfing/issues/426)) ([561cb1a](https://github.com/seatsurfing/seatsurfing/commit/561cb1a8b57d84aa291ad4d709eb1d1a2c01bcb0))
* **deps:** bump eslint-config-next from 15.0.3 to 15.0.4 in /admin-ui ([#397](https://github.com/seatsurfing/seatsurfing/issues/397)) ([9d4d373](https://github.com/seatsurfing/seatsurfing/commit/9d4d373e5a365b4e2357aa549f5e0a9fc7e45b94))
* **deps:** bump eslint-config-next from 15.0.3 to 15.0.4 in /booking-ui ([#398](https://github.com/seatsurfing/seatsurfing/issues/398)) ([d03a2be](https://github.com/seatsurfing/seatsurfing/commit/d03a2bea57c8ba14da69ebfe9a40eaa7e466170f))
* **deps:** bump eslint-config-next from 15.0.4 to 15.1.0 in /admin-ui ([#410](https://github.com/seatsurfing/seatsurfing/issues/410)) ([2c34e80](https://github.com/seatsurfing/seatsurfing/commit/2c34e80a763b225adaf6acd383253bb74136e0d1))
* **deps:** bump eslint-config-next from 15.0.4 to 15.1.0 in /booking-ui ([#415](https://github.com/seatsurfing/seatsurfing/issues/415)) ([42a28a3](https://github.com/seatsurfing/seatsurfing/commit/42a28a36b27a5995e48e5b593c83be394c8bf61d))
* **deps:** bump eslint-config-next from 15.1.0 to 15.1.2 in /admin-ui ([#437](https://github.com/seatsurfing/seatsurfing/issues/437)) ([89eb1d7](https://github.com/seatsurfing/seatsurfing/commit/89eb1d79a206a9f9b31e603ac38a140f00c0d1df))
* **deps:** bump eslint-config-next from 15.1.0 to 15.1.2 in /booking-ui ([#440](https://github.com/seatsurfing/seatsurfing/issues/440)) ([d3dd2f2](https://github.com/seatsurfing/seatsurfing/commit/d3dd2f2e0850eede99daaf20b335b740fdef38be))
* **deps:** bump eslint-config-next from 15.1.2 to 15.1.3 in /admin-ui ([#445](https://github.com/seatsurfing/seatsurfing/issues/445)) ([230f7e0](https://github.com/seatsurfing/seatsurfing/commit/230f7e03d0b5e4acc706f0926b03bda1cc4be9ee))
* **deps:** bump eslint-config-next from 15.1.2 to 15.1.3 in /booking-ui ([#446](https://github.com/seatsurfing/seatsurfing/issues/446)) ([6c94bc4](https://github.com/seatsurfing/seatsurfing/commit/6c94bc43a082b60edadfecb6d5506b80a132e3d3))
* **deps:** bump golang.org/x/crypto from 0.30.0 to 0.31.0 ([#409](https://github.com/seatsurfing/seatsurfing/issues/409)) ([9602bd7](https://github.com/seatsurfing/seatsurfing/commit/9602bd7a5ad743590016118a38bca783e9808a10))
* **deps:** bump i18next from 23.14.0 to 24.0.5 in /commons/ts ([#380](https://github.com/seatsurfing/seatsurfing/issues/380)) ([8d454b6](https://github.com/seatsurfing/seatsurfing/commit/8d454b65b653e78c361b67a8b15104c904e9f26e))
* **deps:** bump i18next from 24.0.5 to 24.1.0 in /commons/ts ([#420](https://github.com/seatsurfing/seatsurfing/issues/420)) ([ae12b16](https://github.com/seatsurfing/seatsurfing/commit/ae12b16d31a393234b87307571ef3526ad6348f5))
* **deps:** bump i18next from 24.1.0 to 24.1.2 in /commons/ts ([#430](https://github.com/seatsurfing/seatsurfing/issues/430)) ([0cfea82](https://github.com/seatsurfing/seatsurfing/commit/0cfea82dc35571f6e7926142e04d468098504998))
* **deps:** bump i18next from 24.1.2 to 24.2.0 in /commons/ts ([#442](https://github.com/seatsurfing/seatsurfing/issues/442)) ([4deda09](https://github.com/seatsurfing/seatsurfing/commit/4deda09fc894f393dc70a67e7d8a4244f608b216))
* **deps:** bump i18next-browser-languagedetector from 8.0.0 to 8.0.2 in /admin-ui ([#404](https://github.com/seatsurfing/seatsurfing/issues/404)) ([7004391](https://github.com/seatsurfing/seatsurfing/commit/7004391ecc9b66c76c0918d4d0b28369a9962952))
* **deps:** bump nanoid from 3.3.6 to 3.3.8 in /admin-ui ([#421](https://github.com/seatsurfing/seatsurfing/issues/421)) ([65263e0](https://github.com/seatsurfing/seatsurfing/commit/65263e078f822c23023f5e0ce5bab9b80eb0f9b2))
* **deps:** bump nanoid from 3.3.7 to 3.3.8 in /booking-ui ([#408](https://github.com/seatsurfing/seatsurfing/issues/408)) ([2cf4c43](https://github.com/seatsurfing/seatsurfing/commit/2cf4c4320e0c4fde7adfbc87d8f0437255f844b3))
* **deps:** bump next from 15.0.3 to 15.0.4 in /admin-ui ([#396](https://github.com/seatsurfing/seatsurfing/issues/396)) ([3636644](https://github.com/seatsurfing/seatsurfing/commit/3636644e3e55e49f966b7d995998fb4cf393011a))
* **deps:** bump next from 15.0.3 to 15.0.4 in /booking-ui ([#399](https://github.com/seatsurfing/seatsurfing/issues/399)) ([8646796](https://github.com/seatsurfing/seatsurfing/commit/8646796b2df5487d65e6878d334614eec3d9cc1c))
* **deps:** bump next from 15.0.4 to 15.1.0 in /admin-ui ([#411](https://github.com/seatsurfing/seatsurfing/issues/411)) ([33dd40f](https://github.com/seatsurfing/seatsurfing/commit/33dd40f26b83b735b071f091952ec969aeb8f1a3))
* **deps:** bump next from 15.0.4 to 15.1.0 in /booking-ui ([#413](https://github.com/seatsurfing/seatsurfing/issues/413)) ([86ad2cd](https://github.com/seatsurfing/seatsurfing/commit/86ad2cd0b7fae83c4b29d3383099828d71c625d3))
* **deps:** bump next from 15.1.0 to 15.1.2 in /admin-ui ([#438](https://github.com/seatsurfing/seatsurfing/issues/438)) ([39d65b7](https://github.com/seatsurfing/seatsurfing/commit/39d65b725772f777a2b018ccfd44a294acc8efe0))
* **deps:** bump next from 15.1.0 to 15.1.2 in /booking-ui ([#439](https://github.com/seatsurfing/seatsurfing/issues/439)) ([6c3f37c](https://github.com/seatsurfing/seatsurfing/commit/6c3f37c56529bc57c4ba4f16967a82a954ff64c3))
* **deps:** bump next from 15.1.2 to 15.1.3 in /admin-ui ([#444](https://github.com/seatsurfing/seatsurfing/issues/444)) ([e93d557](https://github.com/seatsurfing/seatsurfing/commit/e93d55716f7bb2f74e85ae2377c4534527ea3dea))
* **deps:** bump next from 15.1.2 to 15.1.3 in /booking-ui ([#447](https://github.com/seatsurfing/seatsurfing/issues/447)) ([8e4d0f2](https://github.com/seatsurfing/seatsurfing/commit/8e4d0f2c39b82420c845b8b5608f6702066f2b72))
* **deps:** bump react and react-dom in /admin-ui ([#400](https://github.com/seatsurfing/seatsurfing/issues/400)) ([ff3bea8](https://github.com/seatsurfing/seatsurfing/commit/ff3bea8a20a09d765b2d0b041412fc28ac38cbe7))
* **deps:** bump react-bootstrap from 2.10.6 to 2.10.7 in /admin-ui ([#425](https://github.com/seatsurfing/seatsurfing/issues/425)) ([801e597](https://github.com/seatsurfing/seatsurfing/commit/801e597b18f1507b2210d83e24f854aa1793666b))
* **deps:** bump react-bootstrap from 2.10.6 to 2.10.7 in /booking-ui ([#427](https://github.com/seatsurfing/seatsurfing/issues/427)) ([de5f8cc](https://github.com/seatsurfing/seatsurfing/commit/de5f8cc069566ef7aee8d685d5da33def7330eae))
* **deps:** bump react-i18next from 15.1.3 to 15.1.4 in /admin-ui ([#405](https://github.com/seatsurfing/seatsurfing/issues/405)) ([d0ab3cc](https://github.com/seatsurfing/seatsurfing/commit/d0ab3ccd80a0e65ee792e23067ebbea7536978b6))
* **deps:** bump react-i18next from 15.1.3 to 15.1.4 in /booking-ui ([#406](https://github.com/seatsurfing/seatsurfing/issues/406)) ([8baa655](https://github.com/seatsurfing/seatsurfing/commit/8baa655160c76936a34ea8f0d72ff19b36d0fe28))
* **deps:** bump react-i18next from 15.1.4 to 15.2.0 in /booking-ui ([#419](https://github.com/seatsurfing/seatsurfing/issues/419)) ([1fb5059](https://github.com/seatsurfing/seatsurfing/commit/1fb5059303303096ab4a341fc1b72cc90e0c4759))
* **deps:** bump react-rnd from 10.4.13 to 10.4.14 in /admin-ui ([#433](https://github.com/seatsurfing/seatsurfing/issues/433)) ([f2238d4](https://github.com/seatsurfing/seatsurfing/commit/f2238d4cd023a8d0da449165231d709839c607ed))
* **deps:** bump react-router-dom from 7.0.2 to 7.1.1 in /admin-ui ([#441](https://github.com/seatsurfing/seatsurfing/issues/441)) ([7be83e9](https://github.com/seatsurfing/seatsurfing/commit/7be83e9c70ec3c417a074916456bc7aabeb63791))
* **deps:** bump typescript from 5.5.4 to 5.7.2 in /commons/ts ([#381](https://github.com/seatsurfing/seatsurfing/issues/381)) ([966f9a7](https://github.com/seatsurfing/seatsurfing/commit/966f9a7a70862ed3863b0b6900e76335fdbd1fba))

## [1.20.3](https://github.com/seatsurfing/backend/compare/1.20.2...v1.20.3) (2024-12-04)


### Bug Fixes

* bump @types/node from 22.9.0 to 22.9.1 in /admin-ui ([#343](https://github.com/seatsurfing/backend/issues/343)) ([f78a7cf](https://github.com/seatsurfing/backend/commit/f78a7cfe9b5e583bd4b41ced437d14143391e8ef))
* bump @types/node from 22.9.0 to 22.9.1 in /booking-ui ([#344](https://github.com/seatsurfing/backend/issues/344)) ([064739d](https://github.com/seatsurfing/backend/commit/064739d4b9e5bf95036b462b0091fb3e7078839b))
* **deps:** bump @types/node from 22.10.0 to 22.10.1 in /admin-ui ([#368](https://github.com/seatsurfing/backend/issues/368)) ([011b399](https://github.com/seatsurfing/backend/commit/011b3999ecf78985b4b2bd26cbfc23ec43626621))
* **deps:** bump @types/node from 22.10.0 to 22.10.1 in /booking-ui ([#369](https://github.com/seatsurfing/backend/issues/369)) ([6c1cf1f](https://github.com/seatsurfing/backend/commit/6c1cf1f09528d469a52355db2071bc7e1b447e1e))
* **deps:** bump @types/node from 22.9.1 to 22.9.3 in /admin-ui ([#358](https://github.com/seatsurfing/backend/issues/358)) ([c8cf3a6](https://github.com/seatsurfing/backend/commit/c8cf3a6e500a344874343d79a08d9bb3f569b66b))
* **deps:** bump @types/node from 22.9.1 to 22.9.3 in /booking-ui ([#360](https://github.com/seatsurfing/backend/issues/360)) ([d5c848b](https://github.com/seatsurfing/backend/commit/d5c848b154e1c419bb132aa802d22aa08e44d43a))
* **deps:** bump @types/node from 22.9.3 to 22.10.0 in /admin-ui ([#362](https://github.com/seatsurfing/backend/issues/362)) ([72f45fe](https://github.com/seatsurfing/backend/commit/72f45fe4c58853776a499940baef86bfe38e57ed))
* **deps:** bump @types/node from 22.9.3 to 22.10.0 in /booking-ui ([#365](https://github.com/seatsurfing/backend/issues/365)) ([5254df9](https://github.com/seatsurfing/backend/commit/5254df98096364c0bfd62f4647be2ef117483e73))
* **deps:** bump eslint from 9.15.0 to 9.16.0 in /admin-ui ([#372](https://github.com/seatsurfing/backend/issues/372)) ([a533cbc](https://github.com/seatsurfing/backend/commit/a533cbc5317eaef6333168895ed29a0ef1669f7b))
* **deps:** bump eslint from 9.15.0 to 9.16.0 in /booking-ui ([#373](https://github.com/seatsurfing/backend/issues/373)) ([1cb1825](https://github.com/seatsurfing/backend/commit/1cb18259e0e72779fdb03656354fc03a59f866f6))
* **deps:** bump golang.org/x/crypto from 0.29.0 to 0.30.0 ([#377](https://github.com/seatsurfing/backend/issues/377)) ([7a493f9](https://github.com/seatsurfing/backend/commit/7a493f97e8303ce1ab3fc051f16569e5587e7c7b))
* **deps:** bump i18next-http-backend from 2.7.0 to 3.0.1 in /admin-ui ([#352](https://github.com/seatsurfing/backend/issues/352)) ([50fcfd6](https://github.com/seatsurfing/backend/commit/50fcfd68ffbcb860122b0de8b4283bf8928e93fd))
* **deps:** bump i18next-http-backend from 2.7.0 to 3.0.1 in /booking-ui ([#353](https://github.com/seatsurfing/backend/issues/353)) ([5d1acf7](https://github.com/seatsurfing/backend/commit/5d1acf78a2912502cfc5f748f0e66dd9db9b34cb))
* **deps:** bump react-bootstrap from 2.10.5 to 2.10.6 in /admin-ui ([#357](https://github.com/seatsurfing/backend/issues/357)) ([c36b31f](https://github.com/seatsurfing/backend/commit/c36b31f30a245e17b4c09be7a4e15bd9e9c98c72))
* **deps:** bump react-bootstrap from 2.10.5 to 2.10.6 in /booking-ui ([#359](https://github.com/seatsurfing/backend/issues/359)) ([382c097](https://github.com/seatsurfing/backend/commit/382c09728367b70411fb9700e53ffca0b689b8ca))
* **deps:** bump react-i18next from 15.1.1 to 15.1.2 in /admin-ui ([#363](https://github.com/seatsurfing/backend/issues/363)) ([666d30c](https://github.com/seatsurfing/backend/commit/666d30c8528583ff76b84842edf21fc0f7c5cf92))
* **deps:** bump react-i18next from 15.1.1 to 15.1.2 in /booking-ui ([#364](https://github.com/seatsurfing/backend/issues/364)) ([c798ce7](https://github.com/seatsurfing/backend/commit/c798ce77e8d5df3400b75d7af27297c9f8e44ef9))
* **deps:** bump react-i18next from 15.1.2 to 15.1.3 in /admin-ui ([#370](https://github.com/seatsurfing/backend/issues/370)) ([49ff0f3](https://github.com/seatsurfing/backend/commit/49ff0f35f958672535d7c9c0d5de7b8ef9b3fabb))
* **deps:** bump react-i18next from 15.1.2 to 15.1.3 in /booking-ui ([#371](https://github.com/seatsurfing/backend/issues/371)) ([17cd8c9](https://github.com/seatsurfing/backend/commit/17cd8c95643c4b0e48a02e612cc406c6c5c6c34e))
* **deps:** bump react-router-dom from 6.28.0 to 7.0.1 in /admin-ui ([#355](https://github.com/seatsurfing/backend/issues/355)) ([5bae1fa](https://github.com/seatsurfing/backend/commit/5bae1fa72bab32a946ca9a14c73c686a460c80b0))
* **deps:** bump react-router-dom from 7.0.1 to 7.0.2 in /admin-ui ([#374](https://github.com/seatsurfing/backend/issues/374)) ([a97e266](https://github.com/seatsurfing/backend/commit/a97e266ee2fe752a5839d1c614a06e25620886ff))
