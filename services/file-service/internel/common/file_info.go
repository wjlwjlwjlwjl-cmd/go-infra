package common

type FileUploadInfo struct {
	FileID string `json:"file_id"`
	URL    string `json:"url"`
	Code   int    `json:"code"`
}

type FileDownloadInfo struct {
	URL  string `json:"url"`
	Code int    `json:"code"`
}
