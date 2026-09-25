package ble

import "testing"

func TestCharacteristicKind(t *testing.T) {
	tests := []struct {
		name string
		uuid string
		want string
	}{
		{name: "short preferred write", uuid: "FFF5", want: osmoWriteUUID},
		{name: "full preferred write", uuid: "0000fff5-0000-1000-8000-00805f9b34fb", want: osmoWriteUUID},
		{name: "legacy write", uuid: "0000FFF3-0000-1000-8000-00805F9B34FB", want: osmoLegacyWriteUUID},
		{name: "notify", uuid: "fff4", want: osmoNotifyUUID},
		{name: "unrelated", uuid: "1234", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := characteristicKind(tt.uuid); got != tt.want {
				t.Fatalf("characteristicKind(%q) = %q, want %q", tt.uuid, got, tt.want)
			}
		})
	}
}
