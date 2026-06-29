package mq

// TransferData : 将要写到rabbitmq的数据的结构体
type TransferData struct {
	FileHash    string `json:"file_hash,omitempty"`
	CurLocation string `json:"cur_location,omitempty"`
	// 由于我这个项目是没有分层的，所以这个字段其实是预留的
	DestLocation string `json:"dest_location,omitempty"`
}
