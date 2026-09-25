package commands

import (
	"strings"
	"testing"

	"github.com/KevinCowleys/osmo-live/pkg/ble"
)

func TestConstructWiFiConnectPacketUsesByteLengths(t *testing.T) {
	pkt, err := ConstructWiFiConnectPacket("café", "秘密")
	if err != nil {
		t.Fatalf("ConstructWiFiConnectPacket returned error: %v", err)
	}

	wantSSIDBytes := len([]byte("café"))
	if got := int(pkt.Payload[0]); got != wantSSIDBytes {
		t.Fatalf("SSID length = %d, want %d", got, wantSSIDBytes)
	}
	passwordOffset := 1 + wantSSIDBytes
	if got := int(pkt.Payload[passwordOffset]); got != len([]byte("秘密")) {
		t.Fatalf("password length = %d, want %d", got, len([]byte("秘密")))
	}
}

func TestConstructWiFiConnectPacketRejectsOversizedField(t *testing.T) {
	if _, err := ConstructWiFiConnectPacket(strings.Repeat("x", 256), "password"); err == nil {
		t.Fatal("expected oversized SSID to be rejected")
	}
	if _, err := ConstructWiFiConnectPacket("ssid", strings.Repeat("x", 256)); err == nil {
		t.Fatal("expected oversized password to be rejected")
	}
	if _, err := ConstructWiFiConnectPacket(strings.Repeat("s", 200), strings.Repeat("p", 50)); err == nil {
		t.Fatal("expected oversized combined Wi-Fi payload to be rejected")
	}
}

func TestConstructRTMPStartPacketRejectsInvalidBitrate(t *testing.T) {
	for _, bitrate := range []int{-1, 65536} {
		if _, err := ConstructRTMPStartPacket("rtmp://127.0.0.1/live/test", ble.Resolution1080p, ble.Framerate30, bitrate); err == nil {
			t.Fatalf("expected bitrate %d to be rejected", bitrate)
		}
	}
	if _, err := ConstructRTMPStartPacket(strings.Repeat("r", 229), ble.Resolution1080p, ble.Framerate30, 6000); err == nil {
		t.Fatal("expected RTMP URL that exceeds the packet limit to be rejected")
	}
}
