package model

// HotStock 热点个股信息
type HotStock struct {
	Code string `json:"code"`
	Name string `json:"name,omitempty"`
}

type HotStockPercent struct {
	Code    string  `json:"code"`
	Name    string  `json:"name"`
	Topic   string  `json:"topic"`
	Percent float64 `json:"percent"`
}

// HotTopic 热点题材（含多个个股）
type HotTopic struct {
	Name   string      `json:"name"`
	Stocks []*HotStock `json:"stocks"`
}

// UpdateHotTopicReq 更新热点数据请求（全量替换某天数据）
type UpdateHotTopicReq struct {
	Date   string      `json:"date"`   // 日期，格式 YYYY-MM-DD
	Topics []*HotTopic `json:"topics"` // 热点题材列表
}

// GetHotTopicResp 获取热点数据响应
type GetHotTopicResp struct {
	Date   string      `json:"date"`
	Topics []*HotTopic `json:"topics"`
}

// GetMarketDataResp 获取市场数据响应
type GetMarketDataResp struct {
	UpStockCount            int                `json:"up_stock_count"`             // 上涨股票数量
	DownStockCount          int                `json:"down_stock_count"`           // 下跌股票数量
	UpStockPercent          float64            `json:"up_stock_percent"`           // 上涨股票占比
	LimitUpStockCount       int                `json:"limit_up_stock_count"`       // 涨停股票数量
	LimitDownStockCount     int                `json:"limit_down_stock_count"`     // 跌停股票数量
	LimitDownStocks         []*LimitUpStock    `json:"limit_down_stocks"`          // 跌停股票列表
	YesterdayLimitUpStocks  []*LimitUpStock    `json:"yesterday_limit_up_stocks"`  // 昨日涨停股票列表
	YesterdayLimitUpPercent float64            `json:"yesterday_limit_up_percent"` // 昨日涨停股票数量涨跌幅
	ZhabanStocks            []*LimitUpStock    `json:"zhaban_stocks"`              // 炸板股票列表
	HotStocks               []*HotStockPercent `json:"hot_stocks"`                 // 热点个股列表
}

type UpDownBasicData struct {
	ZdtDataUp    int `json:"zdt_data_up"`
	ZdtDataDown  int `json:"zdt_data_down"`
	ZdfbDataUp   int `json:"zdfb_data_up"`
	ZdfbDataDown int `json:"zdfb_data_down"`
}
