package protos

const (
	MIMS_ID_NOT_EXIST = "mimsIdNotExist"
	MIMS_ID_INVALID   = "mimsIdInvalid"
	MIMS_ID_MAX       = "mimsIdMax"
	MIMS_ERROR_AUTH   = "mimsErrorAuth"
	MIMS_ERROR_STATUS = "mimsErrorStatus"
	MIMS_ERROR_ARGS   = "mimsErrorArgs"
)

type LogAnalysisRes struct {
	Url string `json:"url"`
}
