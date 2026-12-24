# Changelog

## 1.4.4

- Add Windows Firewall synchronization for PortProxy rules.
- Add filtered and selected rule batch editing with a compact column mode.
- Hide the console window during Windows Firewall operations.

## 1.4.4-beta.4

- Replace the persistent batch edit text row with a single toolbar switch.
- Show compact edit icons above editable columns only while batch mode is enabled.

## 1.4.4-beta.3

- Hide the console window while synchronizing Windows Firewall rules.
- Add batch edit buttons above each editable table column.
- Open a focused batch edit dialog for the selected column.

## 1.4.4-beta.2

- Fix Windows Firewall rule creation on systems where `group` is not accepted by `netsh`.
- Make the batch edit entry visible in the main toolbar.
- Show the firewall option's label in the rule dialog.

## 1.4.4-beta.1

- Add batch editing for the currently filtered or selected rules.
- Add an optional Windows Firewall inbound TCP rule per PortProxy rule.
- Remove managed firewall access when a PortProxy rule is disabled or deleted.

## 1.4.3

- Migrate to MyGo 1.0.0-beta.6 and its retained UI API.
- Update dialogs, table, sidebar list, styling, localization, and updater integration.

## 1.4.3-beta.1

- Migrate to MyGo 1.0.0-beta.6 and its retained UI API.
- Update dialogs, table, sidebar list, styling, localization, and updater integration.

## 1.4.2

- Full reimplementation of the Windows `netsh interface portproxy` manager
  with mygo's native UI.
- Dark desktop sidebar with group management, status/type filters, live
  search and pagination.
- Inline enable/disable switches, dedicated aligned Actions column, and a
  confirmation dialog before deleting rules.
- English and 简体中文 interface, light and dark themes.
- Signed auto-updates from GitHub Releases; in-place overwrite installs.
- Windows-only: single instance, elevated on launch, quits on window close.
