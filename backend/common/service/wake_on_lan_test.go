package service

import (
	"net"
	"testing"
)

func TestBuildMagicPacket(t *testing.T) {
	mac := net.HardwareAddr{0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0xFF}
	packet := buildMagicPacket(mac)

	if len(packet) != 102 {
		t.Fatalf("len(packet) = %d, want 102", len(packet))
	}

	for index := 0; index < 6; index++ {
		if packet[index] != 0xFF {
			t.Fatalf("packet[%d] = %x, want ff", index, packet[index])
		}
	}

	for block := 0; block < 16; block++ {
		start := 6 + block*6
		for offset := 0; offset < 6; offset++ {
			if packet[start+offset] != mac[offset] {
				t.Fatalf("packet block %d offset %d = %x, want %x", block, offset, packet[start+offset], mac[offset])
			}
		}
	}
}

func TestParseMACAddressAcceptsHyphenatedMAC(t *testing.T) {
	mac, err := parseMACAddress("aa-bb-cc-dd-ee-ff")
	if err != nil {
		t.Fatalf("parseMACAddress returned error: %v", err)
	}

	if mac.String() != "aa:bb:cc:dd:ee:ff" {
		t.Fatalf("mac.String() = %q, want aa:bb:cc:dd:ee:ff", mac.String())
	}
}

func TestParseMACAddressRejectsInvalidMAC(t *testing.T) {
	if _, err := parseMACAddress("not-a-mac"); err == nil {
		t.Fatal("parseMACAddress returned nil error, want error")
	}
}
