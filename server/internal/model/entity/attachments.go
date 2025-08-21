// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// Attachments is the golang structure for table attachments.
type Attachments struct {
	Id             uint64 `json:"id"             orm:"id"              ` //
	AttachId       string `json:"attachId"       orm:"attach_id"       ` //
	MessageId      string `json:"messageId"      orm:"message_id"      ` //
	AttachmentType string `json:"attachmentType" orm:"attachment_type" ` //
	FileName       string `json:"fileName"       orm:"file_name"       ` //
	FileSize       int64  `json:"fileSize"       orm:"file_size"       ` //
	StorageType    string `json:"storageType"    orm:"storage_type"    ` //
	StoragePath    string `json:"storagePath"    orm:"storage_path"    ` //
	Thumbnail      []byte `json:"thumbnail"      orm:"thumbnail"       ` //
	Vectorized     int    `json:"vectorized"     orm:"vectorized"      ` //
	DataSummary    string `json:"dataSummary"    orm:"data_summary"    ` //
	MimeType       string `json:"mimeType"       orm:"mime_type"       ` //
	CreatedAt      int64  `json:"createdAt"      orm:"created_at"      ` //
}
