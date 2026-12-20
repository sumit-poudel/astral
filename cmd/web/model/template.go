package model

import "github.com/sumit-poudel/astral/internal/db"

type TemplateData struct {
	User            db.FetchUserRow
	UserProfile     db.GetPublicProfileRow
	IsAuthenticated bool
	Products        []db.GetProductsRow
	Product         db.GetProductRow
	DMSidebar       []db.GetDMSidebarRow
	SelectedRoom    string
	SelectedPeer    db.GetRoomPeerRow
	Messages        []db.Conversation
}
