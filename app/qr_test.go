package main

import (
	"bytes"
	"errors"
	"image/png"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
)

// decodeQRCode returns the text of a PNG that holds nothing but an upright code
// and its white margin, as the served image and a screenshot of it on the page
// do. It tells the decoder so, and the decoder then does not search the picture
// for the code: that search misses some clean codes, depending on their text.
func decodeQRCode(content []byte) (string, error) {
	image, err := png.Decode(bytes.NewReader(content))
	if err != nil {
		return "", err
	}
	bitmap, err := gozxing.NewBinaryBitmapFromImage(image)
	if err != nil {
		return "", err
	}
	pictureOfOnlyACode := map[gozxing.DecodeHintType]any{gozxing.DecodeHintType_PURE_BARCODE: true}
	decoded, err := qrcode.NewQRCodeReader().Decode(bitmap, pictureOfOnlyACode)
	if err != nil {
		return "", err
	}
	return decoded.GetText(), nil
}

func requestQRCode(server http.Handler, code, host string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodGet, "/api/rooms/"+code+"/qr", nil)
	if host != "" {
		request.Host = host
	}
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, request)
	return rec
}

func TestGetRoomQrCode_HoldsTheJoinURL(t *testing.T) {
	tests := []struct{ name, publicURL, host, wantBase string }{
		{"WHEN no public URL is set THEN the address uses the request host", "", "192.168.1.20:8080", "http://192.168.1.20:8080"},
		{"WHEN a public URL is set THEN the address starts with it", "https://qa.example.com", "internal:8080", "https://qa.example.com"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			check, err := newContractCheck()
			if err != nil {
				t.Fatal(err)
			}
			server := check.wrap(newServerWithPublicURL(tc.publicURL))
			opened := requestOpenRoom(t, server)

			rec := requestQRCode(server, strings.ToLower(opened.Code), tc.host)

			decoded, err := decodeQRCode(rec.Body.Bytes())
			if err != nil || rec.Header().Get("Content-Type") != "image/png" {
				t.Fatalf("answer %d %q: %v", rec.Code, rec.Header().Get("Content-Type"), err)
			}
			if want := tc.wantBase + "/#/rooms/" + opened.Code; decoded != want {
				t.Errorf("the code holds %q, want %q", decoded, want)
			}
			if strings.Contains(decoded, opened.PresenterKey) {
				t.Error("the code holds the presenter key")
			}
			if err := check.err(); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestGetRoomQrCode_SameAddressAsTheRoomsJoinURL(t *testing.T) {
	server := contractCheckedServer(t)
	opened := requestOpenRoom(t, server)

	decoded, err := decodeQRCode(requestQRCode(server, opened.Code, "").Body.Bytes())

	if err != nil || decoded != opened.JoinURL {
		t.Errorf("the code holds %q (%v), want the joinUrl %q", decoded, err, opened.JoinURL)
	}
}

func TestGetRoomQrCode_Refusals(t *testing.T) {
	tests := []struct {
		name, code, host string
		knownRoom        bool
	}{
		{"WHEN no room has the code THEN it is not found", "NOROOM", "", false},
		{"WHEN the host makes the address too long for a QR code THEN it is not found", "", strings.Repeat("a", 3000), true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := contractCheckedServer(t)
			code := tc.code
			if tc.knownRoom {
				code = requestOpenRoom(t, server).Code
			}

			rec := requestQRCode(server, code, tc.host)

			want := `{"message":"` + roomNotFoundMessage + `"}`
			if rec.Code != http.StatusNotFound || strings.TrimSpace(rec.Body.String()) != want {
				t.Errorf("got %d %.100s, want 404 %s", rec.Code, rec.Body, want)
			}
		})
	}
}

func TestGetRoomQrCode_LongestAddressStillFits(t *testing.T) {
	address := "http://" + strings.Repeat("a", maxQRTextBytes-len("http://"))

	content, err := qrCodePNG(address)

	if err != nil || len(content) == 0 {
		t.Errorf("drawing %d bytes: %v", len(address), err)
	}
}

func TestQRCodePNG_TextBeyondTheCapacity_IsAnError(t *testing.T) {
	if _, err := qrCodePNG(strings.Repeat("a", 5000)); err == nil {
		t.Error("want an error")
	}
}

// goneClient takes the headers and then fails every write, as a connection that
// the client has closed does.
type goneClient struct{ *httptest.ResponseRecorder }

func (goneClient) Write([]byte) (int, error) { return 0, errors.New("the client has gone") }

func TestGetRoomQrCode_ClientGoneWhileWriting_IsLogged(t *testing.T) {
	server := contractCheckedServer(t)
	code := requestOpenRoom(t, server).Code
	var logged bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(previous) })

	server.ServeHTTP(goneClient{httptest.NewRecorder()}, httptest.NewRequest(http.MethodGet, "/api/rooms/"+code+"/qr", nil))

	if !strings.Contains(logged.String(), "writing the response: the client has gone") {
		t.Errorf("logged %q", logged.String())
	}
}
