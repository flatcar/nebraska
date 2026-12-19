# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Security

- **golang.org/x/net → v0.61.0, golang.org/x/text → v0.43.0:** Picks up fixes for GO-2026-6617, GO-2026-6612, GO-2026-6611, GO-2026-6603 and GO-2026-6629. Nebraska's default setup does not use the affected code paths. `govulncheck` still reports GO-2026-5932 (`golang.org/x/crypto/openpgp` is unmaintained, no fix), which remains an indirect dependency through `github.com/google/go-github` v28.

### Breaking Changes

- **PostgreSQL 14+ is now a hard requirement.** Nebraska connects through `pgx/v5`, which [supports only the PostgreSQL major releases still maintained upstream](https://github.com/jackc/pgx#supported-go-and-postgresql-versions), currently 14 and newer.

  **Operators running PostgreSQL 13 or older must upgrade their database before upgrading Nebraska.** PostgreSQL 17.x is recommended. See the [Upgrade PostgreSQL](https://github.com/flatcar/nebraska/tree/main/charts/nebraska#upgrade-postgresql) migration guide for step-by-step instructions.
- **Cascaded Nebraska syncers must run this release or newer to consume channels where floor packages are configured;** older syncers receive `NoUpdate`. Does not affect regular Flatcar clients.
- The `nebraska_application_instances_per_channel` metric has a new `arch` label, so channels sharing a name across architectures (for example amd64 and aarch64 `stable`) are now separate series instead of being summed. Queries that select a series by `application`, `version` and `channel` should sum over `arch` to keep their previous totals. ([#1672](https://github.com/flatcar/nebraska/pull/1672))

### Added

- **Pluggable database password provider:** The database password can now be supplied by Go code through the `api.DBPasswordProvider` interface instead of being carried in `NEBRASKA_DB_URL`. It is consulted before every physical connection, so credentials that expire, such as cloud IAM tokens, are picked up without a restart.
- **Custom CA Certificate for TLS:** Added `--ca-file` flag to trust additional CA certificates for TLS verification (e.g., internal CA, Let's Encrypt staging). Applies to the OIDC provider client and the syncer. Supports multiple PEM-encoded certs, additive to system CAs. Also exposed as `config.caFile` in the Helm chart. ([#1370](https://github.com/flatcar/nebraska/pull/1370))
- **OEM Attribute Capture:** Instances now store OEM and Aleph version information from Omaha update requests. ([#1286](https://github.com/flatcar/nebraska/pull/1286))
- **OEM/platform distribution per group:** A new `GET /api/apps/{appIDorProductID}/groups/{groupID}/oem_breakdown` endpoint reports how many instances in a group are running on each hardware or cloud platform, alongside a percentage, using the OEM value instances already report. Instances with no OEM are grouped as `unknown`. ([#1479](https://github.com/flatcar/nebraska/pull/1479))
- **Multi-Step Updates with Floor Packages:** Added support for mandatory intermediate update versions (floor packages) that clients must install before reaching the target version. This enables safe migration paths for breaking changes by ensuring clients update through specific versions in order. Floor packages can be configured per channel with optional reasons and are architecture-specific. ([#1195](https://github.com/flatcar/nebraska/pull/1195))
- **Optional least-privilege database roles:** `NEBRASKA_MIGRATIONS_DB_URL` runs schema migrations over a separate, short-lived connection, so the serving connection no longer has to own the schema. Both connections must point at the same database in the same cluster. When it is set and names a different user than `NEBRASKA_DB_URL`, Nebraska grants the admin and runtime table privileges to two `NOLOGIN` roles named after the database, `nebraska_admin_<database>` and `nebraska_runtime_<database>`, and adds the serving user to one of them. Those two roles are created if they do not already exist, which needs `CREATE ROLE` on the migrations role. Groundwork for the distributed topology described in [RFC #1375](https://github.com/flatcar/nebraska/issues/1375); which of the two roles a node is granted is decided by `NEBRASKA_INSTANCE_MODE`. Deployments that do not set `NEBRASKA_MIGRATIONS_DB_URL` are unaffected: no roles are created and no table privileges change. ([#1575](https://github.com/flatcar/nebraska/pull/1575))
- **Node roles for a distributed deployment:** `NEBRASKA_INSTANCE_MODE`, also settable with `--instance-mode`, places a node as `single` (the default), `control` or `edge`. An edge node keeps serving Omaha update checks and every read, but refuses the admin endpoints with HTTP 403 and is granted `nebraska_runtime_<database>` rather than `nebraska_admin_<database>`, so the database rejects an admin write even if the HTTP guard is bypassed. It also refuses to start with `--enable-syncer`, since the syncer creates packages and moves channels. `control` and `edge` both require `NEBRASKA_MIGRATIONS_DB_URL` to name a different user than `NEBRASKA_DB_URL`, because without that separation there is no database boundary at all. Any value other than the three above stops the process at startup. Part of the distributed topology described in [RFC #1375](https://github.com/flatcar/nebraska/issues/1375). Deployments that do not set `NEBRASKA_INSTANCE_MODE` are unaffected. ([#1613](https://github.com/flatcar/nebraska/pull/1613))
- **Package labels:** A package can carry key/value strings, set through the `labels` field of the package API. Nebraska does not interpret them. The update response sends them to clients as `<label key="..." value="..."/>` elements inside a `<labels>` element of the package. Packages without labels produce the same response as before, and updating a package without the `labels` field keeps its current labels. ([#1658](https://github.com/flatcar/nebraska/pull/1658))
- **Node-local group overrides:** On a control or edge node, a new `local_overrides` endpoint changes that node's own overrides of a group's policy without touching the group default that a control node replicates out. `/config` now reports the node's `instance_mode`. Part of the distributed topology described in [RFC #1375](https://github.com/flatcar/nebraska/issues/1375). ([#1688](https://github.com/flatcar/nebraska/pull/1688))
- **Two-pane group view:** On control and edge nodes, a group's page shows the default policy next to the policy in effect on the node, and the node can change its own overrides. Part of the distributed topology described in [RFC #1375](https://github.com/flatcar/nebraska/issues/1375). ([#1696](https://github.com/flatcar/nebraska/pull/1696))
- **Edge nodes in the web UI:** On an edge node, adding, editing and deleting applications, groups, channels and packages are disabled, and the header shows whether a node is a control or edge node. Part of the distributed topology described in [RFC #1375](https://github.com/flatcar/nebraska/issues/1375). ([#1696](https://github.com/flatcar/nebraska/pull/1696))

### Changed

- **macOS development support:** Backend build and helper scripts (`run-all.sh`, `setup_local_db.sh`, `check_pkg_test.sh`) now also work out of the box on macOS by removing GNU-specific dependencies and setting `CGO_ENABLED ?= 0`. ([#374](https://github.com/flatcar/nebraska/issues/374))
- **Unsupported HTTP methods on API routes now return 405:** for example `HEAD /api/apps`, or `GET /api/instances/{id}` which is registered for `PUT` only. These previously returned 200 with `index.html`. ([#1506](https://github.com/flatcar/nebraska/pull/1506))
- **Per-group runtime state moved to node-local `group_local` sidecar:** `rollout_in_progress` plus a nullable override column for each `policy_*` column on `groups` now live on a new `group_local` table, in preparation for the distributed Nebraska topology described in [RFC #1375](https://github.com/flatcar/nebraska/issues/1375). The safe-mode auto-pause brake writes the local override instead of mutating the admin default; reads return `COALESCE(override, default)`. The JSON contract is unchanged on single nodes. ([#1396](https://github.com/flatcar/nebraska/pull/1396))
- **Activity events split across runtime-local and admin tables:** Admin-originated activity events (channel package updates) are now stored in a separate `admin_activity` table, in preparation for the distributed Nebraska topology described in [RFC #1375](https://github.com/flatcar/nebraska/issues/1375). The JSON contract is unchanged. ([#1398](https://github.com/flatcar/nebraska/pull/1398))
- **Package Management UI Improvements:**
  - Replaced POST with idempotent PUT operation for floor package management
  - Package list UI now updates immediately after blacklist changes
  - Channel edit dialog filters out blacklisted packages from selection
  - Floor package selection prevents choosing blacklisted packages with clear visual feedback
- Improved reverse domain ID validation regex to eliminate inefficient nested quantifiers flagged by CodeQL, and extracted it into a shared constant with tests. ([#1222](https://github.com/flatcar/nebraska/pull/1222))
- Update checks do much less database work, especially during rollouts in large groups. An update timeout given in months now counts calendar months.
### Removed
### Bugfixes

- **Instance stats and rollout policy no longer depend on the Postgres session time zone.** Queries in `dbreads` compared `timestamptz` columns against `now() at time zone 'utc'`, which returns a plain timestamp that Postgres converts back using the session time zone, shifting every window by the session's UTC offset. Dashboard instance counts were wrong, and granted updates aged incorrectly: west of UTC they timed out early, which with safe mode on disables updates for the whole group, and east of UTC they stayed counted and held the concurrent update limit full. Nebraska now compares against plain `now()`, and pins `timezone=UTC` on the connection when the DSN does not set one. ([#1541](https://github.com/flatcar/nebraska/issues/1541))
- Fixed missing error checks on database row iteration in `GetGroupVersionCountTimeline` method, which could silently return truncated metrics.
- Fixed package blacklist changes not appearing in UI immediately after save
- Fixed instance statistics query that returned incorrect group dashboard counts. ([#1356](https://github.com/flatcar/nebraska/pull/1356), thanks to Thilo Fromm)
- Fixed deleting an application or group on a control node leaving behind the rows each edge writes itself (`group_local`, `activity`, `event`, `instance_application`, `instance_status_history`). Logical replication skips foreign key actions on a subscriber, so two triggers now repeat them there. ([#1632](https://github.com/flatcar/nebraska/issues/1632))
- Fixed saving a group on a control node copying its safe-mode brake into the shared default, which paused updates on every edge. A node's own overrides are now returned separately under `local_overrides`. ([#1631](https://github.com/flatcar/nebraska/issues/1631))
- Fixed edge nodes, and Nebraska instances that share a database, not seeing applications and groups created, renamed or deleted elsewhere until they restarted. Application and group ids are now looked up in the database on every request. ([#1630](https://github.com/flatcar/nebraska/issues/1630))
- Fixed `nebraska_application_instances_per_channel` counting instances that stopped checking in, and dropping instances whose group has no channel assigned. ([#1653](https://github.com/flatcar/nebraska/pull/1653))
- Fixed instance statistics queries returning empty results on non-UTC database sessions by making timestamp literals timezone independent. ([#1682](https://github.com/flatcar/nebraska/pull/1682))
- Fixed proxies treating Omaha responses as cacheable; they now carry `Cache-Control: no-store`.
- Fixed update checks sent without a ping getting no update when the instance had not checked in for over a day.

## [4.0.3] - 26/10/2026

### Bugfixes

- Fixed GitHub login not being required when opening `/apps` or `/instances` pages directly, which showed an empty application list instead of the login page.
- Fixed tapping a time zone in the group policy dialog on a touch screen not selecting it.
- Fixed the page crashing when the channels blacklist in the package dialog is closed with Escape or Tab.

## [4.0.2] - 23/10/2026

### Bugfixes

- Fixed the package picker in the channel dialog crashing the page when an application has more than 750 packages.
- Fixed the instance details page requesting the application, instance and status history in an endless loop while open.

## [4.0.1] - 22/10/2026

### Security

- **Go 1.27.3:** Rebuild Nebraska with a supported, patched Go release, including the certificate trust mitigation for [CVE-2026-111943](https://pkg.go.dev/vuln/GO-2026-6809). Backend and updater builds and CI now require Go 1.27.3.
- **Alpine 3.24.3:** Refresh the runtime image and its CA certificates, replacing Alpine 3.21.3.

### Changed

- Update golangci-lint for Go 1.27 support and regenerate the embedded OpenAPI specification with the new toolchain.
- Correct the status-history error log to format the resolved limit rather than its optional pointer, as required by the updated lint checks.
- No application API, database schema, configuration, or frontend dependency changes. No migration is required when upgrading from 4.0.0.

## [4.0.0] - 02/09/2026

### Security

- **OIDC access token audience validation:** Before this release the backend checked only the signature, the issuer and the expiry time of a token. It therefore accepted any token from the configured issuer. This included a token that the provider issued for a different application in the same realm or tenant, and an ID token sent in place of an access token.

  Nebraska now also checks the `aud` claim of the token. That claim must contain the audience you configure for the backend API. [RFC 9700](https://www.rfc-editor.org/rfc/rfc9700) section 2.3, which is BCP 240, requires every resource server to verify on every request that a token was meant for it, and to refuse the request if it was not. It names the `aud` claim defined in [RFC 9068](https://www.rfc-editor.org/rfc/rfc9068) as a way to do that. Nebraska also rejects a token that clearly says it is an ID token. A token whose header type is `at+jwt` is accepted as an access token. A token that carries a Keycloak `typ` claim with the value `ID` is rejected. A token that says nothing about its kind is accepted.

  Nebraska does not follow the rule in RFC 9068 section 4 that requires rejecting any token whose header type is not `at+jwt`. Most providers issue access tokens with a plain `JWT` header, so that rule would reject them. In those setups the audience check is what separates an access token from an ID token.

- **SQL injection in the group version timeline:** the `groupID` path parameter was put straight into three SQL statements in the version timeline query path, so a crafted value could change those queries. All three now bind `groupID` as a query parameter. The `groupID` of the endpoint is also declared as a UUID in the OpenAPI spec, so a malformed value is rejected before it reaches the database.

### Breaking Changes

- **OIDC access token audience is now required.** A deployment that uses `--auth-mode=oidc` must set `--oidc-audience` to the audience that its identity provider puts in API access tokens. Nebraska refuses to start without it. Setting the flag is not enough on its own. The provider must really put that value in the `aud` claim of the access token. If it does not, Nebraska starts normally but then rejects every request. Keycloak does not support the `audience` request parameter, so you have to add an audience mapper that puts the value into the access token. Dex issues access tokens whose audience is the client ID. `--auth-mode=noop` and `--auth-mode=github` are not affected. `--oidc-skip-audience-check` brings back the old behaviour so you can migrate in steps, but it is insecure. See the [OIDC Migration Guide](docs/oidc-migration-guide.md).

- **ID tokens are no longer accepted as access tokens.** Nebraska rejects a bearer token that says it is an ID token. In practice this affects Keycloak, which marks the kind of a token using a `typ` claim with the value `ID`. A provider that does not mark the kind of a token is not affected. Dex marks neither kind and gives both types of token the same audience and the same claims, so Nebraska cannot tell them apart there. Treat a Dex ID token as being as sensitive as an access token. This change only breaks a deployment that puts the API audience into ID tokens as well as access tokens, which is not the Keycloak default.

### Added

- **OIDC UserInfo endpoint for role extraction ([#1279](https://github.com/flatcar/nebraska/pull/1279)):** some providers do not place group membership in the access token. `--oidc-use-userinfo` makes the backend call the provider's UserInfo endpoint instead, using the same `--oidc-roles-path` to locate the roles. The token is verified before it is forwarded, so only an access token issued for this API reaches the provider.

## [3.0.0] - 28/11/2025

### Semantic Versioning Correction

**This release corrects a versioning mistake in v2.13.0.** Version 2.13.0 contained breaking changes to OIDC authentication that should have triggered a major version bump per [Semantic Versioning](https://semver.org) principles.

**This release contains functionally identical code to v2.13.0.** The only difference is the corrected version number and this documentation update.

#### What this means for you:

- **If you're currently on v2.13.0:** You have already completed the necessary OIDC migration. Updating to 3.0.0 is optional and only corrects the version label. No additional migration or configuration changes are required.

- **If you're on v2.12.0 or earlier:** Upgrade to v3.0.0 and follow the [OIDC Migration Guide](docs/oidc-migration-guide.md). The migration requirements are identical to those documented for v2.13.0.

- **For new deployments:** Use v3.0.0 (not v2.13.0).

We apologize for this versioning mistake and have updated our release process to prevent similar issues in the future.

### Security

- **OIDC Implementation Refactor - Authorization Code Flow with PKCE** ([nebraska#642](https://github.com/flatcar/nebraska/pull/642))
  - Tokens no longer exposed in server logs or query parameters
  - Frontend handles OIDC flow directly with identity provider using PKCE (Proof Key for Code Exchange)
  - In-memory token storage prevents XSS vulnerabilities
  - Stateless backend architecture eliminates session storage related vulnerabilities

### Breaking Changes

- **OIDC Authentication**: Complete refactor requiring migration (see [OIDC Migration Guide](docs/oidc-migration-guide.md))
  - **Removed configuration options**:
    - `--oidc-client-secret` / `NEBRASKA_OIDC_CLIENT_SECRET` - OIDC now requires public client type
    - `--oidc-valid-redirect-urls` - No longer needed with direct frontend flow
    - `--oidc-session-secret` / `NEBRASKA_OIDC_SESSION_SECRET` - Backend is now stateless
    - `--oidc-session-crypt-key` / `NEBRASKA_OIDC_SESSION_CRYPT_KEY` - No server-side sessions
  - **Removed API endpoints**:
    - `GET /login` - Frontend initiates OIDC flow directly with provider
    - `POST /login/token` - Password grant type no longer supported
    - `GET /login/cb` now returns 501 for OIDC mode (GitHub mode only)
  - **Changed default scopes**: From `openid,offline_access` to `openid,profile,email`
  - **Migration requirements**:
    - OIDC provider must be reconfigured from confidential to public client type
    - CORS must be enabled for Nebraska domain on OIDC provider if it is not hosted under the same domain
    - Recommended: Enable session cookies on OIDC provider for seamless SSO re-authentication
      - Configure SSO session duration to 8-12 hours (idle timeout) and 1-7 days (maximum lifetime) based on your security requirements
      - **Keycloak**: Configure "SSO Session Max" and "SSO Session Idle Timeout" under Realm Settings → Sessions
      - **Auth0**: Configure "Maximum Session Lifetime" and "Idle Session Lifetime" under Tenant Settings → Advanced → Session Expiration
      - NOTE: Many times, these SSO session attributes are already set by default
    - When access tokens get lost after page refresh, the OIDC provider automatically re-authenticates users if SSO session is still active (no password re-entry required)
    - Recommended: Configure OIDC provider access token expiration to 1-8 hours (should be less than the SSO maximum session lifetime)

### Changed

- helm/postgresql: temporarily overwrite PostgreSQL subchart images to the Bitnami Legacy registry (`bitnamilegacy/*`) to restore Helm chart deployments after Bitnami Docker Hub deprecations. This is a short-term workaround only; Bitnami Legacy images are archived and will not receive security updates.
- backend: OIDC authentication refactored to use standard SPA authentication pattern with stateless JWT validation ([nebraska#642](https://github.com/flatcar/nebraska/pull/642))
- frontend: Implements OIDC Authorization Code Flow with PKCE directly, removing backend proxy ([nebraska#642](https://github.com/flatcar/nebraska/pull/642))
- api: Note that `oidcCookieAuth` security scheme in OpenAPI spec was never implemented and should be removed in future cleanup


## [v2.13.0] - 21/10/2025 - INCORRECTLY VERSIONED - USE v3.0.0 INSTEAD

**VERSIONING NOTICE:** This release was published with breaking changes as a minor version, which violates semantic versioning. The functionally identical v3.0.0 release corrects this with the proper major version bump. **For new deployments, use v3.0.0 instead.** Existing v2.13.0 users may upgrade to v3.0.0 to align with correct versioning, but no code or configuration changes are required.

### Security
- **OIDC Implementation Refactor - Authorization Code Flow with PKCE** ([nebraska#642](https://github.com/flatcar/nebraska/pull/642))
  - Tokens no longer exposed in server logs or query parameters
  - Frontend handles OIDC flow directly with identity provider using PKCE (Proof Key for Code Exchange)
  - In-memory token storage prevents XSS vulnerabilities
  - Stateless backend architecture eliminates session storage related vulnerabilities

### Breaking Changes
- **OIDC Authentication**: Complete refactor requiring migration (see [OIDC Migration Guide](docs/oidc-migration-guide.md))
  - **Removed configuration options**:
    - `--oidc-client-secret` / `NEBRASKA_OIDC_CLIENT_SECRET` - OIDC now requires public client type
    - `--oidc-valid-redirect-urls` - No longer needed with direct frontend flow
    - `--oidc-session-secret` / `NEBRASKA_OIDC_SESSION_SECRET` - Backend is now stateless
    - `--oidc-session-crypt-key` / `NEBRASKA_OIDC_SESSION_CRYPT_KEY` - No server-side sessions
  - **Removed API endpoints**:
    - `GET /login` - Frontend initiates OIDC flow directly with provider
    - `POST /login/token` - Password grant type no longer supported
    - `GET /login/cb` now returns 501 for OIDC mode (GitHub mode only)
  - **Changed default scopes**: From `openid,offline_access` to `openid,profile,email`
  - **Migration requirements**:
    - OIDC provider must be reconfigured from confidential to public client type
    - CORS must be enabled for Nebraska domain on OIDC provider if it is not hosted under the same domain
    - Recommended: Enable session cookies on OIDC provider for seamless SSO re-authentication
      - Configure SSO session duration to 8-12 hours (idle timeout) and 1-7 days (maximum lifetime) based on your security requirements
      - **Keycloak**: Configure "SSO Session Max" and "SSO Session Idle Timeout" under Realm Settings → Sessions
      - **Auth0**: Configure "Maximum Session Lifetime" and "Idle Session Lifetime" under Tenant Settings → Advanced → Session Expiration
      - NOTE: Many times, these SSO session attributes are already set by default
    - When access tokens get lost after page refresh, the OIDC provider automatically re-authenticates users if SSO session is still active (no password re-entry required)
    - Recommended: Configure OIDC provider access token expiration to 1-8 hours (should be less than the SSO maximum session lifetime)

### Changed

- helm/postgresql: temporarily overwrite PostgreSQL subchart images to the Bitnami Legacy registry (`bitnamilegacy/*`) to restore Helm chart deployments after Bitnami Docker Hub deprecations. This is a short-term workaround only; Bitnami Legacy images are archived and will not receive security updates.
- backend: OIDC authentication refactored to use standard SPA authentication pattern with stateless JWT validation ([nebraska#642](https://github.com/flatcar/nebraska/pull/642))
- frontend: Implements OIDC Authorization Code Flow with PKCE directly, removing backend proxy ([nebraska#642](https://github.com/flatcar/nebraska/pull/642))
- api: Note that `oidcCookieAuth` security scheme in OpenAPI spec was never implemented and should be removed in future cleanup

## [v2.12.0] - 28/08/2025

### Security
- **form-data@4.0.3 → v4.0.4**
  - Fixes CVE-2025-7783 (GHSA-fjxv-7rqg-78g4): Critical vulnerability (CVSS 9.4) where form-data uses Math.random() for selecting multipart/form-data boundary values. This predictable randomness could allow attackers to inject additional parameters into requests (HTTP Parameter Pollution), potentially making arbitrary requests to internal systems. Affected versions: <2.5.4, 3.0.0-3.0.3, 4.0.0-4.0.3. Fixed in: 2.5.4, 3.0.4, 4.0.4. Updated via npm audit fix. ([#1146](https://github.com/flatcar/nebraska/pull/1146))
- **github.com/go-viper/mapstructure/v2 → v2.3.0**  
  - Fixes GHSA-fv92-fjc5-jj9h: Prevents sensitive information leakage in error messages during type conversion failures (https://github.com/flatcar/nebraska/pull/1099)

### Breaking Changes

- Postgresql 17.x is now the tested and default version. For existing Kubernetes deployment, you might need to run a manual intervention (see: [charts/nebraska/README.md](https://github.com/flatcar/nebraska/blob/main/charts/nebraska/README.md#upgrade-postgresql))([nebraska#1088](https://github.com/flatcar/nebraska/pull/1088))

### Added

- helm: add ability to specify extra annotations and labels for pods, PVCs, ingress, deployments, and other resources ([nebraska#1097](https://github.com/flatcar/nebraska/pull/1097/files))

### Changed

- backend: updated kinvolk references to flatcar ([nebraska#1091](https://github.com/flatcar/nebraska/pull/1091/files))
- backend: migrate from go-bindata to embed ([nebraska#1132](https://github.com/flatcar/nebraska/pull/1132))
- backend: update go to v1.24 ([nebraska#1130](https://github.com/flatcar/nebraska/pull/1130/files))
- updater: update go to v1.24 and remove final kinvolk references ([nebraska#1151](https://github.com/flatcar/nebraska/pull/1151/files))

### Bugfixes

## [v2.11.0] - 17/06/2025

### Security

- **Dependency Audit & Vulnerability Mitigation:**
  - In the pursuite of a clean `npm audit` outcome free of vulnerabilities removed legacy CRA/Webpack dependencies that relied on unmaintained libraries, posing ongoing security risks. [See the Internal / Maintenance Notes](#internal--maintenance-notes) for further details.
- **golang.org/x/net → v0.38.0**
  - Fixes CVE-2025-22870 and CVE-2025-22872 in the HTML tokenizer/parser (https://github.com/flatcar/nebraska/pull/1016)
- **golang.org/x/crypto → v0.35.0**
  - Patches CVE-2025-22869 in SSH server implementations to prevent DoS via untransmitted pending content (https://github.com/flatcar/nebraska/pull/1001)

### Added

- **Tooling Upgrades:**
  - Migrated the build system from Webpack (CRA) to Vite to achieve faster build time and modern native ES module support.
- Add `new_release.md` template based on Flatcar release guidelines (https://github.com/flatcar/nebraska/pull/1002)

### Changed

- **TypeScript Enhancements:**
  - Simplified the `tsconfig.json` file and enabled stricter type-checking settings.
  - Addressed some newly surfaced TypeScript warnings and errors
- Bump Helm chart versions: app → v2.10.0, charts → v1.3.0 (https://github.com/flatcar/nebraska/pull/1012)

### Internal / Maintenance Notes

- The legacy CRA/Webpack setup, although reliable in the early stages, has become increasingly difficult to maintain due to slow update cycles and performance inefficiencies.
- Transitioning to Vite and Vitest was driven by the need for a modern build and testing environment that offers faster development cycles, improved maintainability, and a cleaner security profile.
- Switched from Jest to Vitest to leverage a Vite-native testing environment, enhancing overall developer experience with faster test cycles.
- Upgraded react router to v7 (https://github.com/flatcar/nebraska/pull/1048)
- improved HMR
- Updated and standardized ESLint and Prettier configurations.
- Removed the deprecated `headlamp` dependency.
- Introduced `eslint.config.js` to centralize and simplify linting rules.
- Moved `index.html` from the `public/` folder to the root (`frontend/`) to better align with Vite’s optimal project structure and optimized the file for Vite usage.
- Reformatted and cleaned up End-to-End (E2E) test files to enhance clarity and consistency.
- Add badges to README for CI/status/integration (https://github.com/flatcar/nebraska/pull/993)

### Refactors & Improvements

- **MUI Upgrade:**
  - Minor visual improvements
    by upgrading @mui/material, @mui/system, @mui/icons-material, @mui/utils, @mui/styles, @mui/styled-engine-sc to ^7.0.0 (https://github.com/flatcar/nebraska/pull/1040/files)
- **Icon Management:**
  - Refactored the icon builder to utilize the new Iconify API for improved performance and maintainability.
- **General Codebase Improvements:**
  - Optimized import arrangements and removed unused parameters across multiple functions.
  - Enhanced the `package.json` scripts for development, testing, and build processes.
  - Updated various minor and major dependencies to maintain compatibility and stability.

---

## [v2.10.0] - 15/04/2025

### Security

- **Dependency & Infrastructure Security:**
  - Upgraded Docker base images.
  - Updated critical security libraries:
    - Upgraded `github/coreos/go-oidc/v3` and `golang.org/x/oauth2` to patch known vulnerabilities.
    - Bumped `golang.org/x/crypto` to version 0.31.0.
  - Increased session management security by enforcing the HttpOnly flag on session cookies.
- **CI/CD Pipeline Enhancements:**
  - Updated GitHub Actions, Docker build tools, and various npm packages to incorporate the latest security patches.
- **Vulnerability Mitigations:**
  - Patched dependencies to mitigate potential vulnerabilities.

### Added

- **Documentation & Process:**
  - Updated the Helm chart defaults to support new container image branding and released Helm chart version 1.2.0.

### Changed

- **Backend Improvements:**
  - Upgraded core Go dependencies:
    - Bumped Go to version 1.23.
    - Updated authentication libraries (`github/coreos/go-oidc/v3` to v3.14.1 and `golang.org/x/oauth2` to v0.29.0).
    - Enhanced concurrency support with `golang.org/x/sync` updated to v0.13.0.
  - Adjusted default OIDC scopes so that refresh tokens are requested only if the access token has expired.
- **Frontend Enhancements:**
  - **UI/UX Updates:**
    - Upgraded from React 16 to 18.
    - Upgraded from MUI4 to MUI5:
      - Updated input field variants, component APIs, and snapshots to reflect styling changes.
      - Fixed several unit tests affected by stricter type and style checks.
  - **Dependency Updates & Refactoring:**
    - Upgraded multiple npm dependencies (e.g., `@typescript-eslint/eslint-plugin` from 8.18.1 to 8.25.0 and `@types/node` from 14.18.63 to 22.13.1).
    - Updated the API query construction in `api.ts` to use native URLSearchParams, replacing deprecated packages.
    - Extracted UI labels and text into separate language resources to simplify translation.
- **CI/CD & DevOps:**
  - Modernized workflows:
    - Bumped GitHub Actions (e.g., `actions/setup-python`, `actions/setup-go`, `actions/setup-node`, `actions/checkout`) and Docker actions (`docker/setup-buildx-action`, `docker/setup-qemu-action`) to their latest versions.
- **General Dependency Updates:**
  - Updated various backend and frontend dependencies:
    - For example, `github/labstack/echo/v4` was updated from v4.12.0 to v4.13.3.
    - Updated other dependencies such as `github.com/stretchr/testify`, `github.com/golangci/golangci-lint`, `github.com/jmoiron/sqlx`, and several indirect dependencies (e.g., `path-to-regexp`, `express`, `tough-cookie`, `browserify-sign`, `async`, `url-parse`).

### Deprecated

- Deprecated the legacy `golint` linter in favor of the actively maintained [revive](https://github.com/mgechev/revive).
- Phasing out the old querystring package in favor of native `URLSearchParams` in frontend code.
- Gradually deprecating outdated Formik properties in favor of newer component APIs.

### Removed

- Removed deprecated Formik render props and unused translation keys to simplify the codebase.
- Cleaned up legacy Docker Compose configurations, replacing them with the standard `docker compose` command in CI workflows.

### Fixed

- **Tooling & Integration:**
  - Fixed issues with the server API code generation tool by updating `oapi-codegen` and related dependencies.
  - Adjusted CI workflows to prevent version conflicts (e.g., with `github/codeql-action` and `actions/checkout`).

### Internal / Maintenance Notes

- **Testing:**
  - Integrated Playwright end-to-end tests for frontend workflows into the CI pipeline.
  - Increased test coverage.
  - Upgraded Storybook to version 8 with updated story definitions affecting snapshot tests.
- **Tooling Configurations:**
  - Updated ESLint configurations and TypeScript versions for compatibility with newer libraries (e.g., React, MUI).
- **Static Code Analysis & Cleanup:**
  - Fixed formatting issues and resolved localization warnings to declutter the development console.

---
