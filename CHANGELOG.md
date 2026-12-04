# Changelog

## [0.19.0] - 2026-12-04

### Added

- `impart_rule_test_case`: the `ctx_value` assertion type checks a value that a rule stored with `ctx.setValue`. Set `key` and `condition`, and set `expected` for every condition except `exists` and `not_exists`. Before this change, reading a test case that had a `ctx_value` assertion failed.

### Changed

- `impart_rule_test_case`: `expected` is now optional, because `exists` and `not_exists` take no value. Every other assertion type still requires it.

## [0.18.0] - 2026-10-23

### Added

- Documented support for OpenTofu 1.6 and later, alongside Terraform 1.5 and later. The provider is unchanged; the same binary serves both CLIs. See the new "Using the provider with OpenTofu" guide.
- `-address` flag for `-debug` sessions, so a debugger can attach under OpenTofu (`-address=registry.opentofu.org/impart-security/impart`). The default address is unchanged.

### Changed

- `impart_monitor`: `description` is now optional and may be empty.

### Fixed

- Documentation examples now validate as written: the registry front page no longer references an undeclared connector data source, resource examples declare the resources they reference and ship the files they load, and the `impart_rule_client_identifier_storage` example no longer uses `storage_id` (an attribute of `impart_rule_client_identifier`).

## [0.17.0] - 2026-08-19

### Added

- `impart_core_rule_config` now installs the rule on create and uninstalls it on destroy, so Terraform can manage a core rule the organization hasn't installed yet. Previously the resource could only configure an already-installed rule. Changing `slug` now forces replacement (uninstall the old rule, install the new one).

## [0.16.1] - 2026-08-09

### Changed

- Updated dependencies.

## [0.16.0] - 2026-07-30

### Changed

- **Breaking:** `impart_monitor` now sends its notifications through a `notifications` block — each entry has `notification_template_id`, `connector_id`, and an optional `destination` — replacing the removed `notification_template_ids` attribute. This matches the normalized routing model where the monitor owns the connector/destination binding.
- **Breaking:** notification templates are now message-only. `impart_notification_template` no longer accepts (or exports) `connector_id` or `destination`; a template carries just `name`, `subject`, and `payload`. Point a monitor's `notifications` block at the template instead.

## [0.15.1] - 2026-04-26

### Changed

- Updated dependencies.

## [0.15.0] - 2026-02-28

### Added

- Added support for Aho-Corasick (kind = aho_corasick), Regular Expression (kind = regex), and Glob (kind = glob) lists.

### Changed

- Updated dependencies.

## [0.14.2] - 2025-12-02

### Changed

- Updated dependencies.

## [0.14.1] - 2025-09-11

### Changed

- Allow creation of `add` lists with empty `items`.

## [0.14.0] - 2025-09-09

### Fixed

- Fixed list state for IP range of single IP.

### Added

- Added support for static lists (functionality = `none`).

## [0.13.5] - 2025-09-02

### Fixed

- Fixed `impart_rule_dependencies` to manage rule recipes state.

## [0.13.4] - 2025-08-27

### Fixed

- Fixed `impart_core_rule_config` deletion.
- Fixed `impart_list` not setting description attribute on create.

## [0.13.3] - 2025-08-25

### Fixed

- Fixed `impart_core_rule_config` slug state issue.

## [0.13.2] - 2025-08-20

### Changed

- Updated dependencies.

## [0.13.1] - 2025-08-13

### Changed

- Force replacement on rule script dependency update.

## [0.13.0] - 2025-08-05

### Added

- Added spec learning configuration.

## [0.12.2] - 2025-07-22

### Fixed

- Fixed tag metadata create/update.

## [0.12.1] - 2025-06-25

### Changed

- Updated dependencies.

## [0.12.0] - 2025-05-19

### Added

- impart_rule resource which support recipe rule type.
- impart_core_rule_config to manage core rules.
- impart_rule_client_identifier to manage client identifiers.
- impart_rule_client_identifier_storage to manage client identifier storages.

### Changed

- Deprecated impart_rule_script to migrate to impart_rule.
- Deprecated impart_rule_script_dependencies to migrate to impart_rule_dependencies.
- Updated dependencies.

## [0.11.1] - 2025-04-22

### Changed

- Updated dependencies.

## [0.11.0] - 2025-03-18

### Added

- impart_external_link resource.

## [0.10.1] - 2025-01-09

### Changed

- Updated dependencies.

## [0.10.0] - 2024-11-07

### Added

- description attribute to impart_list resource

### Changed

- impart_list implementation to use PUT lists and PATCH list items endpoints

## [0.9.0] - 2024-10-29

### Added

- impart_label resource
- impart_tag_metadata resource
- labels attribute to rule scripts, rule test cases, lists, monitors, tags
- description attribute to test cases messages and assertions

## [0.8.3] - 2024-09-12

### Changed

- Added required attribute to impart_rule_test_case resource

### Fixed

- Errors on empty descriptions for impart_rule_test_case and impart_rule_script resources
- Array validation for impart_rule_test_case

## [0.8.2] - 2024-08-23

### Changed

- Added blocking_effect to impart_rule_script resource

## [0.8.1] - 2024-08-06

### Changed

- Added assertions to impart_rule_test_case resource

## [0.8.0] - 2024-07-24

### Changed

- Added impart_rule_test_case resource

## [0.7.0] - 2024-07-17

### Changed

- Added list functionality attribute

## [0.6.4] - 2024-07-10

### Changed

- Ignore api new fields fields
- Updated dependencies

## [0.6.3] - 2024-06-25

### Fixed

- Unnecessary diff for list of ips
- Rule script dependencies plan

## [0.6.2] - 2024-06-24

### Fixed

- Handle list ordering
- Ip list state
- Ignore items when not set

## [0.6.1] - 2024-06-11

### Fixed

- rule script content udpate

## [0.6.0] - 2024-06-11

### Added

- impart_list to manage lists
- impart_api_binding disabled attribute

## [0.5.0] - 2024-04-09

- Add impart_rule_script_dependencies resource

## [0.4.0] - 2024-03-28

- Add impart_connector Terraform data source
- Add impart_notification_template Terraform resource
- Add impart_monitor Terraform resource

## [0.3.0] - 2024-02-14

### Changed

- Add json support for the log binding configuration
- Add pattern_type field
- Rename grok_pattern to pattern

## [0.2.1] - 2024-01-16

### Changed

- Generate examples for log and api bindings

## [0.2.0] - 2024-01-16

### Changed

- Fixed source hash validation
- Renamed impart_binding to impart_api_binding
- Added advanced optios to impart_api_binding
- Added impart_log_binding

## [0.1.2] - 2023-12-29

### Changed

- Updated deps

## [0.1.1] - 2023-05-25

### Changed

- Updated docs

## [0.1.0] - 2023-05-02

### Added

- Initial release
