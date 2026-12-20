package views

import (
	"embed"
	"fmt"
	"strings"
)

//go:embed static
var Files embed.FS

type Tempalate struct {
	PublicBase string
	ServerURL  string
}

func NewTemplate(publicBase, serverURL string) *Tempalate {
	return &Tempalate{PublicBase: publicBase, ServerURL: serverURL}
}

func (t *Tempalate) CoverURL(key string) string {
	return strings.TrimRight(t.PublicBase, "/") + "/" + key
}

func (temp *Tempalate) getUserName(username string) string {
	if username == "" {
		return "?"
	}
	return string(username[0])
}

func (temp *Tempalate) toString(value any) string {
	return fmt.Sprintf("%v", value)
}
