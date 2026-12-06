package views

import (
	"embed"
	"strings"
)

//go:embed static
var Files embed.FS

type Tempalate struct {
	PublicBase string
}

func NewTemplate(publicBase string) *Tempalate {
	return &Tempalate{PublicBase: publicBase}
}

func (t *Tempalate) CoverURL(key string) string {
	return strings.TrimRight(t.PublicBase, "/") + "/" + key
}
