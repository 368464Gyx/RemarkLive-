package search

type FronSearchtDB struct {
	Findstring string `json:"findstring"`
}

type FindProjectDB struct {
	Id          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Type        string `json:"type"`
	Account     string `json:"account"`
	Date        string `json:"date"`
	Pid         string `json:"pid"`
	Praise      int    `json:"praise"`
	Remark      int    `json:"remark"`
}
