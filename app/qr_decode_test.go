package main

import "testing"

// The decoder's search for a code in a picture misses some clean codes,
// depending on the text. The code of this address is one that it misses.
const addressTheSearchMisses = "http://192.168.1.20:8080/#/rooms/5GTMRV"

func TestDecodeQRCode_CodeThatASearchMisses_IsRead(t *testing.T) {
	content, err := qrCodePNG(addressTheSearchMisses)
	if err != nil {
		t.Fatal(err)
	}

	decoded, err := decodeQRCode(content)

	if err != nil || decoded != addressTheSearchMisses {
		t.Errorf("decoded %q: %v, want %q", decoded, err, addressTheSearchMisses)
	}
}
