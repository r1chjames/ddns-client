package rest

type UpdateMessage struct {
	RecordSetIp   string `json:"RecordSetIp"`
	RecordSetName string `json:"RecordSetName"`
}
