package views

import "embed"

//go:embed static
var Files embed.FS

type Tempalate struct {
}

func NewTemplate() *Tempalate {
	return &Tempalate{}
}
