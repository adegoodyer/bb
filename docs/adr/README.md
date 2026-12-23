# Architecture decision records

Each file records one decision about how bb is built: why it was needed, what was chosen, what else was considered and what follows. [design.md](../design.md) holds the full mapping from gh to Bitbucket and links to these where it argues a choice.

Records 0001 to 0006 were written when the decisions were made. Records 0007 onwards were added on 2026-12-23 from the design document, DEVELOPMENT.md and the git history and say "not recorded" where no reason was written down.

| ADR | Status | Summary |
| --- | --- | --- |
| [0001-bitbucket-cloud-only](0001-bitbucket-cloud-only.md) | accepted (2026-12-12) | Bitbucket Cloud only |
| [0002-scratch-build-on-go-gh](0002-scratch-build-on-go-gh.md) | accepted (2026-12-12) | Build from scratch on go-gh, not a fork of cli/cli |
| [0003-gh-compatible-json-fields](0003-gh-compatible-json-fields.md) | accepted (2026-12-12) | gh-compatible `--json` fields |
| [0004-gh-names-with-bitbucket-aliases](0004-gh-names-with-bitbucket-aliases.md) | accepted (2026-12-12) | gh command names, Bitbucket names as aliases |
| [0005-removed-issues-and-wikis](0005-removed-issues-and-wikis.md) | accepted (2026-12-12) | Explain Bitbucket's removed issues and wikis |
| [0006-several-accounts](0006-several-accounts.md) | accepted (2026-12-13) | Several accounts, identified by email and chosen by workspace |
| [0007-hand-written-api-client](0007-hand-written-api-client.md) | accepted (2026-12-12) | A hand-written API client, not generated from the OpenAPI spec |
| [0008-email-and-api-token-login](0008-email-and-api-token-login.md) | accepted (2026-12-12) | Log in with an email and an Atlassian API token, OAuth later |
| [0009-keyring-with-file-fallback](0009-keyring-with-file-fallback.md) | accepted (2026-12-12) | Keep tokens in the operating system keyring, with a file as the fallback |
| [0010-stubbed-tests-and-opt-in-live-tests](0010-stubbed-tests-and-opt-in-live-tests.md) | accepted (2026-12-12) | Test against stubbed HTTP in CI and keep live tests opt-in |
| [0011-no-telemetry-or-update-notice](0011-no-telemetry-or-update-notice.md) | accepted (2026-12-12) | No telemetry and no update-available notice |
| [0012-homebrew-tap-deferred](0012-homebrew-tap-deferred.md) | accepted (2026-12-12) | Defer a Homebrew tap |
| [0013-never-move-a-pushed-tag](0013-never-move-a-pushed-tag.md) | accepted (2026-12-12) | Never move or recreate a pushed tag |
| [0014-credentials-only-to-bitbucket-hosts](0014-credentials-only-to-bitbucket-hosts.md) | accepted (2026-12-12) | Send credentials only to Bitbucket's own hosts |
| [0015-flag-help-formatted-in-bb](0015-flag-help-formatted-in-bb.md) | accepted (2026-12-12) | Format flag help in bb, not with pflag |
| [0016-downloads-as-own-command](0016-downloads-as-own-command.md) | accepted (2026-12-12) | Repository Downloads get their own command, not gh's release |
| [0017-glab-names-for-commands-gh-lacks](0017-glab-names-for-commands-gh-lacks.md) | accepted (2026-12-13) | Name commands gh lacks as glab does |
| [0018-check-what-bitbucket-accepts-silently](0018-check-what-bitbucket-accepts-silently.md) | accepted (2026-12-13) | Check in bb what Bitbucket accepts without validating |
