# Osmo Action 4 direct BLE-to-RTMP notes

This note records the reproducible path used while investigating an Osmo
Action 4. It contains protocol identifiers only; do not put Wi-Fi names,
passwords, private IP addresses, or RTMP tokens in logs, examples, or commits.

## Transport discovery

The Action 4 exposes the DJI service `FFF0` with these characteristics:

| Characteristic | Role |
| --- | --- |
| `FFF4` | notifications from the camera |
| `FFF5` | writes to the camera on the tested Action 4 |
| `FFF3` | legacy/variant write fallback retained for compatibility |

Only `FFF4` should be subscribed to. The write characteristic must not be
treated as a notification source. Both `osmo-live` and `node-osmo` now prefer
`FFF5` and fall back to `FFF3` when the preferred characteristic is absent.

## Action 4 stream sequence

The working sequence is:

1. Pair using the existing DJI handshake (`0x07/0x45`).
2. Stop any previous stream (`0x02/0x8e`).
3. Ask the camera to prepare for live streaming (`0x02/0xe1`).
4. Send the Wi-Fi SSID and password (`0x07/0x47`).
5. For Action 4, send the stabilization/configuration command to target
   `0x0102` (`0x02/0x8e`).
6. Send the RTMP URL and stream parameters (`0x08/0x78`).
7. Treat the `0x2c/0x8c` response as the transition to streaming.

The response identifiers observed for the intermediate states are
`0x92/0x80`, `0xc8/0xea`, `0x12/0x8c`, `0x19/0x8c`, `0x2d/0x8c`, and
`0x2c/0x8c` respectively. Some Action 4 firmware applies the configuration
but does not emit the expected `0x2d/0x8c` acknowledgement. After bounded
retries, `osmo-live` proceeds to the RTMP request rather than remaining stuck
in configuration.

## Safe reproduction

Use placeholders in shell history and documentation:

```sh
go build -o osmo-live main.go
sudo ./osmo-live \
  -scan \
  -ssid "$OSMO_WIFI_SSID" \
  -password "$OSMO_WIFI_PASSWORD" \
  -rtmp "rtmp://HOST:1935/live/action4"
```

Verify the RTMP ingest with a local client or VLC. The camera must be in its
normal shooting/live-stream preparation UI; USB Webcam/File Transfer mode is
not the direct BLE control path.

## Remaining uncertainties

- Firmware and regional variants may expose only `FFF3`, hence the fallback.
- The configuration acknowledgement omission is firmware-dependent and is
  currently handled as a bounded Action 4-compatible fallback.
- The RTMP payload currently covers the known 480p/720p/1080p and 25/30 fps
  combinations. Other camera modes and newer firmware fields remain untested.
