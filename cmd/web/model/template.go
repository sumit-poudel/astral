package model

import "github.com/sumit-poudel/astral/internal/db"

type UserProfile struct {
	PublicProfileInfo db.GetPublicProfileRow
	RoomID            string
	IsOwned           bool
	UserProducts      []db.GetUserProductsRow
}

type TemplateData struct {
	User            db.FetchUserRow
	UserProfile     UserProfile
	IsAuthenticated bool
	Products        []db.GetProductsRow
	Product         db.GetProductRow
	DMSidebar       []db.GetDMSidebarRow
	SelectedRoom    string
	SelectedPeer    db.GetRoomPeerRow
	Messages        []db.Conversation
}
