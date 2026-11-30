package main

import (
	"context"
	"fmt"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/chromedp"
)

// qrCodeLoaded is true once the QR image has arrived and can be seen.
const qrCodeLoaded = `(() => { const e = document.querySelector('[data-testid="qr-code"]'); return !!e && e.complete && e.naturalWidth > 0 })()`

// scanQRCode decodes a picture of the QR code as the page shows it, which is
// what a camera pointed at the screen sees.
func (p *page) scanQRCode() (string, error) {
	p.waitUntil("the QR image has loaded", qrCodeLoaded)
	picture := runOnPage(p, "picturing the QR code", chromedp.Screenshot(byTestID("qr-code"), chromedp.NodeVisible))
	text, err := decodeQRCode(picture)
	if err != nil {
		return "", fmt.Errorf("decoding the QR code on the page: %w", err)
	}
	return text, nil
}

// openAddress opens a full address, such as one decoded from a QR code.
func (p *page) openAddress(address string) {
	runOnPage(p, "opening "+address, chromedp.Navigate(address))
}

func (p *page) useDarkColours() {
	runOnPage(p, "using the dark colour scheme", chromedp.Func(func(ctx context.Context, target *chromedp.Target) error {
		_, err := cdp.Call(ctx, target, emulation.SetEmulatedMedia, emulation.SetEmulatedMediaParams{
			Features: []*emulation.MediaFeature{{Name: "prefers-color-scheme", Value: "dark"}},
		})
		return err
	}))
}

func (p *page) resize(width, height int64) {
	runOnPage(p, "resizing the window", chromedp.EmulateViewport(width, height))
}
