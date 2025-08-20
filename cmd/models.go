package main

type Currency struct {
	CurID           int     `json:"Cur_ID"`
	CurAbbreviation string  `json:"Cur_Abbreviation"`
	CurScale        int     `json:"Cur_Scale"`
	OfficialRate    float64 `json:"Cur_OfficialRate"`
}
