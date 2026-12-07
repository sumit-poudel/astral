package model

import "github.com/sumit-poudel/astral/internal/db"

type TemplateData struct {
	UserName        string
	UserID          int32
	IsAuthenticated bool
	Products        []db.GetProductsRow
	Product         db.GetProductRow
}
