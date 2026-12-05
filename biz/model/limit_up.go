package model

type LimitUpReport struct {
	CurData []*LimitUpStock `json:"cur_data"`
	PreData []*LimitUpStock `json:"pre_data"`
}

type LimitUpStock struct {
	Code         string  `json:"code"`
	Name         string  `json:"name"`
	Change       float64 `json:"change"`
	Amount       int64   `json:"amount"`
	Fund         int64   `json:"fund"`
	LimitUpCount int     `json:"limit_up_count"`
	IndustryName string  `json:"industry_name"`
	Zttj         string  `json:"zttj"`
}

type EasyMoneyLimitUpResp struct {
	Data *EasyMoneyLimitData `json:"data"`
}

type EasyMoneyLimitData struct {
	Count     int                      `json:"tc"`
	Date      int                      `json:"qdate"`
	StockList []*EasyMoneyLimitUpStock `json:"pool"`
}

type EasyMoneyLimitUpStock struct {
	C      string  `json:"c"`
	M      int     `json:"m"`
	N      string  `json:"n"`
	P      int     `json:"p"`
	Zdp    float64 `json:"zdp"`
	Amount int64   `json:"amount"`
	Ltsz   float64 `json:"ltsz"`
	Tshare float64 `json:"tshare"`
	Hs     float64 `json:"hs"`
	Lbc    int     `json:"lbc"`
	Fbt    int     `json:"fbt"`
	Lbt    int     `json:"lbt"`
	Fund   int64   `json:"fund"`
	Zbc    int     `json:"zbc"`
	Hybk   string  `json:"hybk"`
	Zttj   struct {
		Days int `json:"days"`
		Ct   int `json:"ct"`
	} `json:"zttj"`
}
