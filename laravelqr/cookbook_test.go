package laravelqr_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/bowerbird-si/laravel-go-qrcode"
	"github.com/bowerbird-si/laravel-go-qrcode/laravelqr"
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func TestCookbookLaravelRouteAndViewOverrides(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 24, 24))
	for y := 0; y < 24; y++ {
		for x := 0; x < 24; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 37, G: 99, B: 235, A: 255})
		}
	}
	var logoBuf bytes.Buffer
	if err := png.Encode(&logoBuf, img); err != nil {
		t.Fatal(err)
	}
	logoPNG := logoBuf.Bytes()

	pkg, err := laravelqr.New(
		qrcode.Size(240),
		qrcode.Margin(4),
		qrcode.Encoding("UTF-8"),
	)
	if err != nil {
		t.Fatal(err)
	}

	app, err := laravel.New(laravel.Options{
		Config:   laraveltest.Config(),
		Packages: []laravel.Package{pkg},
		Views: fstest.MapFS{
			"badge.html": {Data: []byte(`<div class="qr-svg">{{ qrcode .URL .Rounded }}</div><img src="{{ qrcodeSrc .URL .Logo }}" alt="Branded check-in QR">`)},
		},
		Routes: laravel.Routes{Web: func(router *routing.Router, _ *config.Config) {
			router.Get("/badge", func(*web.Request) *web.Response {
				return web.View("badge", map[string]any{
					"URL":     "https://example.test/check-in/42",
					"Rounded": qrcode.ModuleStyle(qrcode.Round, 0.5),
					"Logo":    qrcode.LogoBytes(logoPNG, 0.2),
				})
			})
			router.Get("/tickets/42.png", func(r *web.Request) *web.Response {
				resp, err := laravelqr.Response(
					r.Context(),
					"https://example.test/tickets/42",
					qrcode.PNGFormat,
					qrcode.Size(320),
				)
				if err != nil {
					return web.Fail(err)
				}
				return resp
			})
			router.Get("/email-bytes", func(r *web.Request) *web.Response {
				pngBytes, err := laravelqr.From(r.Context()).PNG("https://example.test/tickets/42")
				if err != nil {
					return web.Fail(err)
				}
				header := http.Header{}
				header.Set("Content-Type", "image/png")
				return &web.Response{Status: http.StatusOK, Header: header, Body: pngBytes}
			})
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/badge", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("/badge status = %d: %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, "<svg ") || !strings.Contains(body, "data:image/png;base64,") {
		t.Fatalf("unexpected badge HTML: %s", body)
	}

	for _, path := range []string{"/tickets/42.png", "/email-bytes"} {
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/png" {
			t.Fatalf("%s status=%d content-type=%q", path, rec.Code, rec.Header().Get("Content-Type"))
		}
	}
}
