package shared

type AdWriteRightSidebar struct {
	WritePost WritePost `json:"writePost"`
}

type WritePost struct {
	BtnText string `json:"btnText"`
}
