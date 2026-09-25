package commands

import (
	"fmt"

	"github.com/KevinCowleys/osmo-live/pkg/ble"
	"github.com/KevinCowleys/osmo-live/pkg/protocol"
)

var seqID uint16 = 0x1000

func getSeqID() uint16 {
	seqID++
	return seqID
}

func packByteString(value string) ([]byte, error) {
	data := []byte(value)
	if len(data) > 255 {
		return nil, fmt.Errorf("value is too long for DJI BLE length prefix: %d bytes", len(data))
	}
	return append([]byte{byte(len(data))}, data...), nil
}

func checkedPacket(packet *protocol.Packet) (*protocol.Packet, error) {
	if _, err := packet.Encode(); err != nil {
		return nil, fmt.Errorf("packet validation failed: %w", err)
	}
	return packet, nil
}

// Updated Wifi Packet for node-osmo protocol
// ConstructWiFiConnectPacket sends WiFi credentials
func ConstructWiFiConnectPacket(ssid, password string) (*protocol.Packet, error) {
	ssidData, err := packByteString(ssid)
	if err != nil {
		return nil, fmt.Errorf("SSID: %w", err)
	}
	passwordData, err := packByteString(password)
	if err != nil {
		return nil, fmt.Errorf("password: %w", err)
	}
	payload := append(ssidData, passwordData...)

	return checkedPacket(&protocol.Packet{
		Target:     0x0702,
		SequenceID: 0x8c19,
		CmdType:    0x40,
		CmdSet:     0x07,
		CmdID:      0x47,
		Payload:    payload,
	})
}

// ConstructRTMPStartPacket builds the start command
func ConstructRTMPStartPacket(url string, res ble.DjiResolution, fps ble.DjiFramerate, bitrate int) (*protocol.Packet, error) {
	// DjiResolution and DjiFramerate map directly to the protocol bytes
	resByte := uint8(res)
	fpsByte := uint8(fps)

	if bitrate == 0 {
		bitrate = 6000
	}
	if bitrate < 0 || bitrate > 0xffff {
		return nil, fmt.Errorf("bitrate must fit in uint16 Kbps, got %d", bitrate)
	}
	urlData, err := packByteString(url)
	if err != nil {
		return nil, fmt.Errorf("RTMP URL: %w", err)
	}
	bitrateLE := []byte{uint8(bitrate & 0xff), uint8((bitrate >> 8) & 0xff)}

	// RTMP Payload Structure
	// [0x00, 0x2e, 0x00, Res, Bitrate_L, Bitrate_H, 0x02, 0x00, FPS, 0x00, 0x00, 0x00, URL_Len, 0x00, URL...]

	payload := []byte{0x00, 0x2e, 0x00, resByte}
	payload = append(payload, bitrateLE...)
	payload = append(payload, []byte{0x02, 0x00, fpsByte, 0x00, 0x00, 0x00}...)

	payload = append(payload, urlData[0], 0)
	payload = append(payload, urlData[1:]...)

	return checkedPacket(&protocol.Packet{
		Target:     0x0802,
		SequenceID: 0x8c2c,
		CmdType:    0x40,
		CmdSet:     0x08,
		CmdID:      0x78,
		Payload:    payload,
	})
}
