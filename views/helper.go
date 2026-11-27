package views

import "github.com/sumit-poudel/astral/cmd/web/model"

func (temp *Tempalate) getUserName(data model.TemplateData) string {
	if data.IsAuthenticated {
		return string(data.UserName[0])
	}
	return "usr"
}
