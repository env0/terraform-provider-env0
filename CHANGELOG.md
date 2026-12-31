# Changelog

## [1.46.1](https://github.com/env0/terraform-provider-env0/compare/v1.46.0...v1.46.1) (2026-12-31)


### Bug Fixes

* **deps:** Update non-major ([#1220](https://github.com/env0/terraform-provider-env0/issues/1220)) ([2d32a1d](https://github.com/env0/terraform-provider-env0/commit/2d32a1dd02e6fa35443990c20ba27e7224d4c581))

## [1.46.0](https://github.com/env0/terraform-provider-env0/compare/v1.45.0...v1.46.0) (2026-12-30)


### Features

* Support the organization IP allowlist with deny rules (APO-2084) ([#1218](https://github.com/env0/terraform-provider-env0/issues/1218)) ([07bc337](https://github.com/env0/terraform-provider-env0/commit/07bc337570833474d9f339cdfee01f05ed299740))


### Bug Fixes

* **deps:** Update non-major ([#1212](https://github.com/env0/terraform-provider-env0/issues/1212)) ([028c7d6](https://github.com/env0/terraform-provider-env0/commit/028c7d61cc890e4dec93b2fcb405e4de4d33e7e6))
* Say which permission ip_allowlist needs (APO-2328) ([#1222](https://github.com/env0/terraform-provider-env0/issues/1222)) ([720e008](https://github.com/env0/terraform-provider-env0/commit/720e00844672f46c3c1b5973c89ccb2e6b554bfc))

## [1.45.0](https://github.com/env0/terraform-provider-env0/compare/v1.44.0...v1.45.0) (2026-12-20)


### Features

* Support Multi Select List variables (APO-2037) ([#1214](https://github.com/env0/terraform-provider-env0/issues/1214)) ([cc2d893](https://github.com/env0/terraform-provider-env0/commit/cc2d893360159d356da1de368f124a137dc10182))

## [1.44.0](https://github.com/env0/terraform-provider-env0/compare/v1.43.0...v1.44.0) (2026-12-20)


### Features

* Support Azure DevOps managed identity in env0_vcs_connection (APO-2026) ([#1213](https://github.com/env0/terraform-provider-env0/issues/1213)) ([c7c99e0](https://github.com/env0/terraform-provider-env0/commit/c7c99e0dc6d6368ae69af837d0f2d0ae875111e0))


### Bug Fixes

* **deps:** Update non-major ([#1177](https://github.com/env0/terraform-provider-env0/issues/1177)) ([4e8bb9f](https://github.com/env0/terraform-provider-env0/commit/4e8bb9f073f0e99bc29830aa6c2b7821756d0ecd))

## [1.43.0](https://github.com/env0/terraform-provider-env0/compare/v1.42.1...v1.43.0) (2026-12-15)


### Features

* Add tags to env0_template (APO-1983) ([#1205](https://github.com/env0/terraform-provider-env0/issues/1205)) ([dff05b5](https://github.com/env0/terraform-provider-env0/commit/dff05b5070083cc1de21cb478fd38fcba796e17d))


### Bug Fixes

* Say runner instead of agent in descriptions (APO-2108) ([#1209](https://github.com/env0/terraform-provider-env0/issues/1209)) ([a522777](https://github.com/env0/terraform-provider-env0/commit/a5227772c1a7caab6676537481c7fc0efe88ce43))

## [1.42.1](https://github.com/env0/terraform-provider-env0/compare/v1.42.0...v1.42.1) (2026-12-09)


### Bug Fixes

* Read one env0_api_key by id instead of listing every key (APO-1921) ([#1203](https://github.com/env0/terraform-provider-env0/issues/1203)) ([7da92fe](https://github.com/env0/terraform-provider-env0/commit/7da92fe57540a445529122904bedf4664501f4f7))

## [1.42.0](https://github.com/env0/terraform-provider-env0/compare/v1.41.0...v1.42.0) (2026-12-06)


### Features

* Add max_requests_per_minute provider argument (APO-1734) ([#1186](https://github.com/env0/terraform-provider-env0/issues/1186)) ([1f326fa](https://github.com/env0/terraform-provider-env0/commit/1f326fa3cc4643568ed968eea7107741f618e9aa))

## [1.41.0](https://github.com/env0/terraform-provider-env0/compare/v1.40.0...v1.41.0) (2026-12-03)


### Features

* Update a git token value in place (APO-1880) ([#1198](https://github.com/env0/terraform-provider-env0/issues/1198)) ([fa161d9](https://github.com/env0/terraform-provider-env0/commit/fa161d917a8ba95b2bd5fd72464857c7b192b858))


### Bug Fixes

* Batch environment and template reads while the refresh is rate-bound (APO-1866) ([#1197](https://github.com/env0/terraform-provider-env0/issues/1197)) ([a629a98](https://github.com/env0/terraform-provider-env0/commit/a629a98a1facd4ca90a954786d10256627f573eb))

## [1.40.0](https://github.com/env0/terraform-provider-env0/compare/v1.39.1...v1.40.0) (2026-12-01)


### Features

* Accept AZURE_STORAGE in env0_log_forwarding (APO-1765) ([#1191](https://github.com/env0/terraform-provider-env0/issues/1191)) ([24231e0](https://github.com/env0/terraform-provider-env0/commit/24231e014241934a2c979c9bff13c8f2b1a6a9ff))

## [1.39.1](https://github.com/env0/terraform-provider-env0/compare/v1.39.0...v1.39.1) (2026-11-30)


### Bug Fixes

* Reject template_id changes while prevent_auto_deploy is true (APO-1822) ([#1192](https://github.com/env0/terraform-provider-env0/issues/1192)) ([3efc668](https://github.com/env0/terraform-provider-env0/commit/3efc668e02752b0ba3a04e775a69d2fcdfc9754c))

## [1.39.0](https://github.com/env0/terraform-provider-env0/compare/v1.38.2...v1.39.0) (2026-11-26)


### Features

* Add require_destroy_environment_permission to env0_organization_policy (ATL-827) ([#1188](https://github.com/env0/terraform-provider-env0/issues/1188)) ([783f23c](https://github.com/env0/terraform-provider-env0/commit/783f23c7180a8b539438e862fea7f3dbbfd54796))

## [1.38.2](https://github.com/env0/terraform-provider-env0/compare/v1.38.1...v1.38.2) (2026-11-23)


### Bug Fixes

* Skip unused environment reads during refresh (APO-1734) ([#1187](https://github.com/env0/terraform-provider-env0/issues/1187)) ([fff1e82](https://github.com/env0/terraform-provider-env0/commit/fff1e82e8b7ab9ba24288a992c389a871009826b))

## [1.38.1](https://github.com/env0/terraform-provider-env0/compare/v1.38.0...v1.38.1) (2026-11-23)


### Bug Fixes

* Name the field in pattern validation errors (APO-1641) ([#1184](https://github.com/env0/terraform-provider-env0/issues/1184)) ([b76ea96](https://github.com/env0/terraform-provider-env0/commit/b76ea96af2a88a5507cb6ea3083ea93c26b03827))

## [1.38.0](https://github.com/env0/terraform-provider-env0/compare/v1.37.0...v1.38.0) (2026-11-19)


### Features

* Add env0_approval_policy data source (APO-1657) ([#1181](https://github.com/env0/terraform-provider-env0/issues/1181)) ([3c39902](https://github.com/env0/terraform-provider-env0/commit/3c399024c01b2a082d5e0008209a5a2311e7b109))


### Bug Fixes

* Mark data source id and lookup attributes as Computed (APO-1657) ([#1182](https://github.com/env0/terraform-provider-env0/issues/1182)) ([059a7fb](https://github.com/env0/terraform-provider-env0/commit/059a7fb57d9a7b392f2a39fe1d626d66e8495692))

## [1.37.0](https://github.com/env0/terraform-provider-env0/compare/v1.36.0...v1.37.0) (2026-11-19)


### Features

* Accept LATEST_ALLOWED_FROM_CODE for Terraform and OpenTofu versions (APO-1641) ([#1180](https://github.com/env0/terraform-provider-env0/issues/1180)) ([f952276](https://github.com/env0/terraform-provider-env0/commit/f9522760b8ab1b71b401f027439747c56759ccd2))


### Bug Fixes

* Reset policy booleans to their defaults when deleting env0_organization_policy (ATL-702) ([#1172](https://github.com/env0/terraform-provider-env0/issues/1172)) ([e6cc195](https://github.com/env0/terraform-provider-env0/commit/e6cc195ea5a1d67e75161a4f7d50431ccb3f52bd))
* Stop the provider crashing on parallel env0_team lookups (APO-1537) ([#1178](https://github.com/env0/terraform-provider-env0/issues/1178)) ([3e01528](https://github.com/env0/terraform-provider-env0/commit/3e015281a4f1e21e0d040406740a20d96f64e893))

## [1.36.0](https://github.com/env0/terraform-provider-env0/compare/v1.35.1...v1.36.0) (2026-11-08)


### Features

* Set per-agent IP allowlists on env0_agent_pool (APO-1371) ([#1166](https://github.com/env0/terraform-provider-env0/issues/1166)) ([a0b249e](https://github.com/env0/terraform-provider-env0/commit/a0b249ed326fe3fc20450ae4be1dee416c641a1f))


### Bug Fixes

* **deps:** Update module github.com/cenkalti/backoff/v4 to v7 ([#1162](https://github.com/env0/terraform-provider-env0/issues/1162)) ([2ca7949](https://github.com/env0/terraform-provider-env0/commit/2ca79495fc028d928925e8e94b9e8473bcc16d13))
* **deps:** Update module github.com/onsi/ginkgo to v2 ([#1163](https://github.com/env0/terraform-provider-env0/issues/1163)) ([b42a171](https://github.com/env0/terraform-provider-env0/commit/b42a1714bcb04745dccc1ed66640f771cfd463b4))
* **deps:** Update module google.golang.org/grpc to v1.83.2 [SECURITY] ([#1169](https://github.com/env0/terraform-provider-env0/issues/1169)) ([c2b5ce8](https://github.com/env0/terraform-provider-env0/commit/c2b5ce8a68f882bc79fb0006e6dd979d722305b4))
* **deps:** Update non-major ([#1160](https://github.com/env0/terraform-provider-env0/issues/1160)) ([4ff8f83](https://github.com/env0/terraform-provider-env0/commit/4ff8f83a061864125a31bf41ec7a1fd0a65def0c))
* Send organizationId when reading variables from a repository ([#1173](https://github.com/env0/terraform-provider-env0/issues/1173)) ([5133b67](https://github.com/env0/terraform-provider-env0/commit/5133b67784eb292669079dc362a2296eeefbbb7e))

## [1.35.1](https://github.com/env0/terraform-provider-env0/compare/v1.35.0...v1.35.1) (2026-11-02)


### Bug Fixes

* **deps:** Update module google.golang.org/grpc to v1.83.1 [SECURITY] ([#1157](https://github.com/env0/terraform-provider-env0/issues/1157)) ([b6b62a2](https://github.com/env0/terraform-provider-env0/commit/b6b62a2180919212b32161ac2d73234ad38a0927))
