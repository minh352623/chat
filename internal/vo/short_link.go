package vo

type CreateShortLinkReq struct {
	Target        string      `json:"target"`
	Domain        string      `json:"domain"`
	CustomURL     string      `json:"customurl"`
	Password      string      `json:"password"`
	ExpireIn      interface{} `json:"expire_in"` // null or string
	Description   string      `json:"description"`
	OgTitle       string      `json:"og_title"`
	OgSiteName    string      `json:"og_site_name"`
	OgDescription string      `json:"og_description"`
	OgImg         string      `json:"og_img"`
}

type CreateShortLinkRes struct {
	ID   string `json:"id"`
	Link string `json:"link"`
}

type RoomInviteData struct {
	Type       string `json:"type"`
	RoomID     string `json:"room_id"`
	InviteCode string `json:"invite_code"`
	Name       string `json:"name"`
	Logo       string `json:"logo"`
}
