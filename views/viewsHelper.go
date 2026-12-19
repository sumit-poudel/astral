package views

import (
	"fmt"
)

func (temp *Tempalate) getUserName(username string) string {
	if username == "" {
		return "?"
	}
	return string(username[0])
}

func (temp *Tempalate) toString(value any) string {
	return fmt.Sprintf("%v", value)
}
