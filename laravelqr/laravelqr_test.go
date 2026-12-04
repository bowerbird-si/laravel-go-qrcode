package laravelqr_test

import (
	"bytes"
	"encoding/base64"
	"errors"
	"html"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/bowerbird-si/laravel-go-qrcode"
	"github.com/bowerbird-si/laravel-go-qrcode/laravelqr"
	"github.com/makiuchi-d/gozxing"
	reading "github.com/makiuchi-d/gozxing/qrcode"
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func TestLaravelRouteAndView(t *testing.T) {
	const payload = "<ticket>&/42"
	pkg, err := laravelqr.New(qrcode.Size(232), qrcode.Margin(4))
	if err != nil {
		t.Fatal(err)
	}
	app, err := laravel.New(laravel.Options{
		Config:   laraveltest.Config(),
		Packages: []laravel.Package{pkg},
		Views: fstest.MapFS{
			"ticket.html": {Data: []byte(`<div>{{ qrcode . }}</div><img src="{{ qrcodeSrc . }}" alt="Ticket QR code">`)},
		},
		Routes: laravel.Routes{Web: func(router *routing.Router, _ *config.Config) {
			router.Get("/ticket", func(*web.Request) *web.Response {
				return web.View("ticket", payload)
			})
			router.Get("/ticket.png", func(r *web.Request) *web.Response {
				response, err := laravelqr.Response(r.Context(), payload, qrcode.PNGFormat, qrcode.Size(290))
				if err != nil {
					return web.Fail(err)
				}
				return response
			})
			router.Get("/ticket.eps", func(r *web.Request) *web.Response {
				response, err := laravelqr.Response(r.Context(), payload, qrcode.EPSFormat)
				if err != nil {
					return web.Fail(err)
				}
				return response
			})
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := app.Close(); err != nil {
			t.Error(err)
		}
	})

	raster := request(t, app, "/ticket.png")
	if got := raster.Header().Get("Content-Type"); got != "image/png" {
		t.Fatalf("PNG Content-Type = %q", got)
	}
	assertPNG(t, raster.Body.Bytes(), payload, 290)

	eps := request(t, app, "/ticket.eps")
	if got := eps.Header().Get("Content-Type"); got != "application/postscript" {
		t.Fatalf("EPS Content-Type = %q", got)
	}
	if !strings.HasPrefix(eps.Body.String(), "%!PS-Adobe-3.0 EPSF-3.0") {
		t.Fatal("EPS response does not contain PostScript")
	}

	page := request(t, app, "/ticket").Body.String()
	if !strings.Contains(page, `<div><svg xmlns="http://www.w3.org/2000/svg" width="232"`) ||
		strings.Contains(page, "<ticket>") {
		t.Fatalf("view does not contain safe standalone markup: %.160s", page)
	}
	_, base64PNG, ok := strings.Cut(page, `<img src="data:image/png;base64,`)
	if !ok {
		t.Fatal("view has no PNG data URI in the img src attribute")
	}
	base64PNG, _, _ = strings.Cut(base64PNG, `"`)
	pngBytes, err := base64.StdEncoding.DecodeString(html.UnescapeString(base64PNG))
	if err != nil {
		t.Fatal(err)
	}
	assertPNG(t, pngBytes, payload, 232)
}

func TestLaravelOptionsError(t *testing.T) {
	if _, err := laravelqr.New(qrcode.Size(0)); !errors.Is(err, qrcode.ErrInvalidOption) {
		t.Fatalf("got %v, want invalid option", err)
	}
}

func request(t *testing.T, app *laravel.App, path string) *httptest.ResponseRecorder {
	t.Helper()
	response := httptest.NewRecorder()
	app.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
	if response.Code != http.StatusOK {
		t.Fatalf("%s status %d: %s", path, response.Code, response.Body)
	}
	return response
}

func assertPNG(t *testing.T, data []byte, want string, side int) {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != side || img.Bounds().Dy() != side {
		t.Fatalf("PNG dimensions = %v, want %d square", img.Bounds(), side)
	}
	binary, err := gozxing.NewBinaryBitmapFromImage(img)
	if err != nil {
		t.Fatal(err)
	}
	result, err := reading.NewQRCodeReader().Decode(binary, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := result.GetText(); got != want {
		t.Errorf("decoded %q, want %q", got, want)
	}
}
