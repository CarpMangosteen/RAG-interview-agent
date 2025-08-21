// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// Messages is the golang structure for table messages.
type Messages struct {
	Id             uint64 `json:"id"             orm:"id"              ` //
	MsgId          string `json:"msgId"          orm:"msg_id"          ` //
	ConversationId string `json:"conversationId" orm:"conversation_id" ` //
	ParentId       string `json:"parentId"       orm:"parent_id"       ` //
	Role           string `json:"role"           orm:"role"            ` //
	Content        string `json:"content"        orm:"content"         ` //
	CreatedAt      int64  `json:"createdAt"      orm:"created_at"      ` //
	OrderSeq       int64  `json:"orderSeq"       orm:"order_seq"       ` //
	TokenCount     int64  `json:"tokenCount"     orm:"token_count"     ` //
	Status         string `json:"status"         orm:"status"          ` //
	Metadata       string `json:"metadata"       orm:"metadata"        ` //
	IsContextEdge  int    `json:"isContextEdge"  orm:"is_context_edge" ` //
	IsVariant      int    `json:"isVariant"      orm:"is_variant"      ` //
}
