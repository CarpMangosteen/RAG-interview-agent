// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// Conversations is the golang structure for table conversations.
type Conversations struct {
	Id         uint64 `json:"id"         orm:"id"          ` //
	ConvId     string `json:"convId"     orm:"conv_id"     ` //
	Title      string `json:"title"      orm:"title"       ` //
	CreatedAt  int64  `json:"createdAt"  orm:"created_at"  ` //
	UpdatedAt  int64  `json:"updatedAt"  orm:"updated_at"  ` //
	Settings   string `json:"settings"   orm:"settings"    ` //
	IsArchived int    `json:"isArchived" orm:"is_archived" ` //
	IsPinned   int    `json:"isPinned"   orm:"is_pinned"   ` //
}
