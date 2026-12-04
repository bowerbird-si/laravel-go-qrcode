// Package laravelqr integrates QR responses and template functions with Laravel for Go.
package laravelqr

import (
	"context"
	"html/template"
	"net/http"

	"github.com/bowerbird-si/laravel-go-qrcode"
	"go.laravel.com"
	"go.laravel.com/web"
)

// Package installs a QR generator as a Laravel service and registers view helpers.
// Its zero value installs the default generator.
type Package struct {
	generator qrcode.Generator
}

// New prepares a Laravel package with application-wide QR options.
func New(opts ...qrcode.Option) (Package, error) {
	g, err := qrcode.New(opts...)
	return Package{generator: g}, err
}

// Register installs the generator and qrcode and qrcodeSrc template functions.
// Both template functions accept text followed by optional qrcode.Option values.
func (p Package) Register(app *laravel.Registrar) error {
	app.Services(p)
	app.ViewFuncs(func(context.Context) template.FuncMap {
		return template.FuncMap{
			"qrcode":    p.inlineSVG,
			"qrcodeSrc": p.pngSource,
		}
	})
	return nil
}

// From returns the generator installed on the current Laravel application.
// Like laravel.ServicesOf, it panics if ctx has no application scope or the package is missing.
func From(ctx context.Context) qrcode.Generator {
	return laravel.ServicesOf[Package](ctx).generator
}

// Response renders a QR image with the selected format's MIME type.
// The package must be installed on the application associated with ctx.
func Response(ctx context.Context, text string, format qrcode.Format, opts ...qrcode.Option) (*web.Response, error) {
	g, err := From(ctx).With(opts...)
	if err != nil {
		return nil, err
	}
	body, err := g.Generate(text, format)
	if err != nil {
		return nil, err
	}
	header := http.Header{}
	header.Set("Content-Type", format.ContentType())
	return &web.Response{Status: http.StatusOK, Header: header, Body: body}, nil
}

func (p Package) inlineSVG(text string, opts ...qrcode.Option) (template.HTML, error) {
	g, err := p.generator.With(opts...)
	if err != nil {
		return "", err
	}
	body, err := g.SVG(text)
	if err != nil {
		return "", err
	}
	// The SVG contains only renderer-produced geometry, colors, and attributes.
	return template.HTML(body), nil
}

func (p Package) pngSource(text string, opts ...qrcode.Option) (template.URL, error) {
	g, err := p.generator.With(opts...)
	if err != nil {
		return "", err
	}
	source, err := g.DataURI(text, qrcode.PNGFormat)
	if err != nil {
		return "", err
	}
	// DataURI wrote the PNG and the MIME type. No input string is used as a URL.
	return template.URL(source), nil
}
