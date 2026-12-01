# Changelog

## v0.1.0 - unreleased

### Added

- GINP batch codec: little-endian envelope (magic "GINP", version, flags,
  advisory seq, count 1..64) + type-tagged fixed-size events (MoveAbs,
  MoveRel, Button, Wheel, Key, Text); strict fail-closed `Unmarshal`
  (unknown version/flags/kind, truncation, count mismatch, trailing bytes,
  lone surrogates reject the whole batch) and validating `Marshal`.
- `Injector` over user32 `SendInput` (windows/amd64, windows/386): DPI
  awareness at construction, MoveAbs quantized round-to-nearest over the
  virtual screen (`MOUSEEVENTF_VIRTUALDESK` for multi-monitor), scan-code
  key injection, UTF-16 Text typed as UNICODE down/up pairs in one call,
  mouse and keyboard never mixed in one SendInput call.
- Per-arch Win32 INPUT layout table with a self-check
  (`internal/win.CheckInputLayout`), exercised under WOW64 for 386.
- Live injection tests behind a GOINPUT_LIVE=1 + non-CI + interactive-desktop
  guard chain (mouse roundtrip, F13 key state, wheel inject-only).
