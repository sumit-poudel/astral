package views

import (
	"embed"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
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

func (temp *Tempalate) parseTime(lastTxt pgtype.Timestamptz) string {
	return lastTxt.Time.Format("03:04 PM")
}

func (temp *Tempalate) toString(value any) string {
	return fmt.Sprintf("%v", value)
}
