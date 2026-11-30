package main

import (
	"bytes"
	"fmt"
	"image/png"
	"log"
	"net/http"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
)

const (
	qrSizePixels = 512
	// Medium error correction, so a code on a projector still scans with glare.
	qrErrorCorrection = "M"
	// A QR code of this level holds a little more than this.
	maxQRTextBytes = 2000
)

func (a roomAPI) getRoomQrCode(w http.ResponseWriter, r *http.Request) {
	found, ok := a.rooms.find(r.PathValue("code"))
	if !ok {
		refuse(w, http.StatusNotFound, roomNotFoundMessage)
		return
	}
	address := joinURL(a.publicURL, r, found.code)
	// Only a made-up Host header makes an address too long for a QR code. The
	// contract lists no refusal but 404, so that request gets one.
	if len(address) > maxQRTextBytes {
		refuse(w, http.StatusNotFound, roomNotFoundMessage)
		return
	}
	image, err := qrCodePNG(address)
	if err != nil {
		log.Printf("drawing a QR code: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	if _, err := w.Write(image); err != nil {
		log.Printf("writing the response: %v", err)
	}
}

// qrCodePNG draws text as a QR code with the white margin a scanner needs.
func qrCodePNG(text string) ([]byte, error) {
	hints := map[gozxing.EncodeHintType]any{gozxing.EncodeHintType_ERROR_CORRECTION: qrErrorCorrection}
	matrix, err := qrcode.NewQRCodeWriter().Encode(text, gozxing.BarcodeFormat_QR_CODE, qrSizePixels, qrSizePixels, hints)
	if err != nil {
		return nil, fmt.Errorf("encoding the QR code: %w", err)
	}
	var image bytes.Buffer
	if err := png.Encode(&image, matrix); err != nil {
		return nil, fmt.Errorf("encoding the PNG: %w", err)
	}
	return image.Bytes(), nil
}
