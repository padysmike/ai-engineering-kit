package main

import (
	"fmt"
	"strings"
	"testing"
)

const (
	phoneWidthPixels   = 360
	desktopWidthPixels = 1280
	longWordLength     = 280
)

type box struct{ Left, Right, Top, Bottom, Width float64 }

func (p *page) boxOf(testID string) box {
	script := fmt.Sprintf(`(r => ({ left: r.left, right: r.right, top: r.top, bottom: r.bottom, width: r.width }))(document.querySelector(%q).getBoundingClientRect())`, string(byTestID(testID)))
	return readOnPage[box](p, script)
}

func createRoomOnScreen(ui *uiServer, width int) *page {
	host := ui.visitor()
	host.setScreenWidth(width)
	host.open("/")
	host.click("create-room")
	host.text("room-code")
	return host
}

func assertNoSidewaysScroll(t *testing.T, p *page) {
	t.Helper()
	if scrollWidth, windowWidth := p.pageAndWindowWidths(); scrollWidth > windowWidth {
		t.Errorf("the page is %d pixels wide in a window %d pixels wide, so it scrolls sideways", scrollWidth, windowWidth)
	}
}

func TestUI_Room_LongWordOnPhone_WrapsWithoutSidewaysScroll(t *testing.T) {
	ui := startUI(t)
	host := createRoomOnScreen(ui, phoneWidthPixels)
	longWord := strings.Repeat("w", longWordLength)

	host.fill("question-input", longWord)
	host.click("ask-question")

	host.waitForQuestion(longWord, 0)
	assertNoSidewaysScroll(t, host)
}

func TestUI_Start_Desktop_RoomScreenStaysHidden(t *testing.T) {
	ui := startUI(t)
	visitor := ui.visitor()
	visitor.setScreenWidth(desktopWidthPixels)

	visitor.open("/")

	visitor.waitForText("service-status", "ok")
	if visitor.isVisible("room-code") || visitor.isVisible("question-list") {
		t.Error("the room screen is shown on the start screen")
	}
}

func TestUI_RoomLayout(t *testing.T) {
	tests := []struct {
		name   string
		width  int
		assert func(t *testing.T, form, list box)
	}{
		{
			name:  "WHEN the screen is 360 pixels wide THEN the ask form is above the list",
			width: phoneWidthPixels,
			assert: func(t *testing.T, form, list box) {
				if form.Bottom > list.Top {
					t.Errorf("ask form %+v is not above the list %+v", form, list)
				}
			},
		},
		{
			name:  "WHEN the screen is 1280 pixels wide THEN the ask form is beside the wider list",
			width: desktopWidthPixels,
			assert: func(t *testing.T, form, list box) {
				if form.Right > list.Left || form.Bottom < list.Top || list.Bottom < form.Top {
					t.Errorf("ask form %+v is not beside the list %+v", form, list)
				}
				if list.Width <= form.Width {
					t.Errorf("list is %.0f pixels wide, ask form %.0f: want the list wider", list.Width, form.Width)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ui := startUI(t)
			host := createRoomOnScreen(ui, tt.width)

			form, list := host.boxOf("question-input"), host.boxOf("question-list")

			tt.assert(t, form, list)
			assertNoSidewaysScroll(t, host)
		})
	}
}
