# goinput

Transport-agnostic input-event batch codec + Windows SendInput injector.
Pure syscalls, no cgo: the codec (`Marshal`/`Unmarshal`) is portable, and
injection targets windows/amd64 and windows/386.

Part of the screen-stream family: [godesktopdup](https://github.com/shinkar94/godesktopdup) (DDA capture) → [goframeproc](https://github.com/shinkar94/goframeproc) (frame processing) → [goencode](https://github.com/shinkar94/goencode) (NV12 → H.264 Annex-B) → delivery (WebRTC / WebCodecs) → **goinput** closes the control loop, feeding viewer input events back into the Windows machine. [gogdidesktop](https://github.com/shinkar94/gogdidesktop) is the GDI capture fallback on the same pipeline.

## Wire format

One little-endian GINP envelope per batch: a 10-byte header
(`"GINP"`, version=1, flags=0, seq u16 advisory, count u16 1..64) followed by
type-tagged fixed-size events — MoveAbs, MoveRel, Button, Wheel, Key, Text.
Decoding is strict and fail-closed: unknown version/flags/kind, truncation,
count mismatch or trailing bytes reject the whole batch, so a malformed
batch injects nothing.

## Example

```go
inj, err := goinput.New()
if err != nil {
	return err
}
defer inj.Close()

batch, err := goinput.Marshal([]goinput.Event{
	{Kind: goinput.KindMoveAbs, X: 32768, Y: 16384},
	{Kind: goinput.KindKey, VK: 0x1B, Scan: 0x01},
})
if err != nil {
	return err
}
err = inj.Apply(batch) // injects in order; one goroutine, like goencode.Encoder
```

`Apply` expects decoded (valid) batches — hand `Marshal` output or
`Unmarshal` results to it. Injection uses scan codes for keys; the `VK`
field is verification/logging only.

## Security boundary

**Anyone who can reach the input endpoint can inject arbitrary input -
full control of the owner's interactive session.** Treat the transport
endpoint as an owner-level capability:

- keep the listener on loopback only (never a public or LAN interface),
- apply an origin allowlist on any WebSocket/HTTP front end,
- default to echo mode (decode + ack, never inject) until explicitly armed.

Injection is also subject to UIPI: `SendInput` from a non-elevated process
is silently blocked while an elevated window has focus — events vanish
without an error.

## Status

Source is on GitHub (`main`); no release tag yet — `go get github.com/shinkar94/goinput` resolves after v0.1.0 is tagged.
