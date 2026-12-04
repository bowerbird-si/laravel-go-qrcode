package qrcode

import (
	"errors"
	"fmt"
	"image/color"
	"strings"
)

var (
	// ErrInvalidOption indicates an option or option combination cannot be used.
	ErrInvalidOption = errors.New("qrcode: invalid option")
	// ErrInvalidPayload indicates empty text or an invalid structured payload.
	ErrInvalidPayload = errors.New("qrcode: invalid payload")
	// ErrUnencodable indicates text cannot be encoded with the selected character set.
	ErrUnencodable = errors.New("qrcode: text cannot be encoded")
	// ErrDataTooLong indicates the payload exceeds QR capacity at the selected correction level.
	ErrDataTooLong = errors.New("qrcode: payload exceeds QR capacity")
)

// MaxSize is the largest supported width and height in pixels.
const MaxSize = 4096

// Generator holds reusable QR settings. Its zero value uses the default settings.
type Generator struct {
	initialized bool
	size        int
	margin      int
	level       Level
	encoding    string
	foreground  color.NRGBA
	background  color.NRGBA
	style       Style
	styleSize   float64
	eyeShape    EyeShape
	eyes        [3]eyePaint
	gradient    *gradient
	logo        *logo
}

// Option configures a Generator. Use the option functions to construct one.
type Option func(*Generator) error

// New creates a generator with the supplied options applied in order.
func New(opts ...Option) (Generator, error) {
	return Generator{}.With(opts...)
}

// With returns a copy of the generator with additional options applied in order.
func (g Generator) With(opts ...Option) (Generator, error) {
	g = g.defaults()
	for _, opt := range opts {
		if opt == nil {
			return Generator{}, fmt.Errorf("%w: nil option", ErrInvalidOption)
		}
		if err := opt(&g); err != nil {
			return Generator{}, err
		}
	}
	return g, nil
}

func (g Generator) defaults() Generator {
	if g.initialized {
		return g
	}
	return Generator{
		initialized: true,
		size:        100,
		encoding:    "ISO-8859-1",
		foreground:  color.NRGBA{A: 255},
		background:  color.NRGBA{R: 255, G: 255, B: 255, A: 255},
	}
}

// Size sets the output width and height in pixels, equivalent to PHP size.
func Size(px int) Option {
	return func(g *Generator) error {
		if px < 1 || px > MaxSize {
			return fmt.Errorf("%w: size must be between 1 and %d", ErrInvalidOption, MaxSize)
		}
		g.size = px
		return nil
	}
}

// Margin sets the quiet zone on each side in modules, equivalent to PHP margin.
func Margin(modules int) Option {
	return func(g *Generator) error {
		if modules < 0 || modules > MaxSize {
			return fmt.Errorf("%w: margin must be between 0 and %d", ErrInvalidOption, MaxSize)
		}
		g.margin = modules
		return nil
	}
}

// ErrorCorrection selects the correction level, equivalent to PHP errorCorrection.
func ErrorCorrection(level Level) Option {
	return func(g *Generator) error {
		if level > High {
			return fmt.Errorf("%w: unknown correction level %d", ErrInvalidOption, level)
		}
		g.level = level
		return nil
	}
}

// Encoding selects the symbol's character set, equivalent to PHP encoding.
// The text passed to Encode and the render methods is always UTF-8.
func Encoding(name string) Option {
	name = strings.ToUpper(name)
	if name == "SHIFT_JIS" || name == "SJIS" {
		name = "SHIFT-JIS"
	}
	return func(g *Generator) error {
		if _, ok := charsets[name]; !ok {
			return fmt.Errorf("%w: unknown character encoding %q", ErrInvalidOption, name)
		}
		g.encoding = name
		return nil
	}
}

// Foreground sets the default color of dark modules, equivalent to PHP color.
func Foreground(c color.NRGBA) Option {
	return func(g *Generator) error {
		g.foreground = c
		return nil
	}
}

// Background sets the symbol's background color, equivalent to PHP backgroundColor.
func Background(c color.NRGBA) Option {
	return func(g *Generator) error {
		g.background = c
		return nil
	}
}
