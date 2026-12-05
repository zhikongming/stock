package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/zhikongming/stock/biz/dal"
	"github.com/zhikongming/stock/biz/model"
	"github.com/zhikongming/stock/utils"
)

const (
	MaxLimitUpReportJobNum = 50
	GetLastNStockPriceNum  = 15
)

func getReportCurDateAndPreDate() (string, string) {
	curTime := time.Now()
	// 九点半之前的用昨天的数据.
	if curTime.Hour() < 9 || (curTime.Hour() == 9 && curTime.Minute() < 30) {
		curTime = curTime.AddDate(0, 0, -1)
	}
	if utils.IsWeekend(curTime) {
		curTime = curTime.AddDate(0, 0, -1)
		if utils.IsWeekend(curTime) {
			curTime = curTime.AddDate(0, 0, -1)
		}
	}
	preTime := curTime.AddDate(0, 0, -1)
	if utils.IsWeekend(preTime) {
		preTime = preTime.AddDate(0, 0, -1)
		if utils.IsWeekend(preTime) {
			preTime = preTime.AddDate(0, 0, -1)
		}
	}
	return utils.FormatDate(curTime), utils.FormatDate(preTime)
}

func transferLimitUpStock(cache *dal.Cache) []*model.LimitUpStock {
	if cache == nil {
		return nil
	}
	var result []*model.EasyMoneyLimitUpStock
	err := json.Unmarshal([]byte(cache.DataValue), &result)
	if err != nil {
		return nil
	}
	data := make([]*model.LimitUpStock, 0)
	for _, item := range result {
		data = append(data, &model.LimitUpStock{
			Code:         utils.GetFullStockCodeOfNumber(item.C),
			Name:         item.N,
			Change:       utils.Float64KeepDecimal(item.Zdp, 2),
			Amount:       item.Amount,
			Fund:         item.Fund,
			LimitUpCount: item.Lbc,
			IndustryName: item.Hybk,
			Zttj:         fmt.Sprintf("%d天%d板", item.Zttj.Days, item.Zttj.Ct),
		})
	}
	return data
}

func GetLimitUpReport(ctx context.Context) (*model.LimitUpReport, error) {
	// 获取最新两个交易日的数据
	curDate, preDate := getReportCurDateAndPreDate()
	// 获取两个交易日的封板数据
	client := GetCozeCache()
	curData, err := client.GetAndSetLimitUpReport(ctx, curDate)
	if err != nil {
		return nil, err
	}
	preData, err := client.GetAndSetLimitUpReport(ctx, preDate)
	if err != nil {
		return nil, err
	}
	ret := &model.LimitUpReport{
		CurData: transferLimitUpStock(curData),
		PreData: transferLimitUpStock(preData),
	}
	return ret, nil
}

func CalculateLimitUpCount(stockPriceList []*dal.StockPrice) int {
	if len(stockPriceList) < 2 {
		return 0
	}
	if stockPriceList[0].PriceClose <= 1.0 {
		return 0
	}
	rate := GetLimitUpRate(utils.GetStockCodeNumber(stockPriceList[0].CompanyCode))
	count := 0
	for idx := 0; idx < len(stockPriceList)-1; idx++ {
		current := stockPriceList[idx]
		previous := stockPriceList[idx+1]
		if IsLimitUpWithRate(previous.PriceClose, current.PriceClose, rate) {
			count++
		} else {
			break
		}
	}
	return count
}

func IsLimitUpWithRate(prevClose, current float64, rate float64) bool {
	// 1. 使用精度偏移量处理 (Precision Offset)
	// 金融计算中，为了处理 18.837 这种刚好在边缘的情况，
	// 我们可以计算出理论涨幅后，取 2 位小数的截断值。

	// 计算公式：floor(prevClose * (1 + rate) * 100 + 0.00001) / 100
	// 加上 0.00001 是为了防止浮点数表示 18.837 变成 18.836999999999 的误差
	limitUpPrice := math.Floor(prevClose*rate*100+0.00001) / 100

	// 2. 只要当前价大于或等于这个截断计算出的价格，即为涨停
	// 在 14.49 * 1.3 = 18.837 的情况下，limitUpPrice 会得到 18.83
	return current >= limitUpPrice
}

func GetLimitUpRate(stockCode string) float64 {
	// 创业板（300/301开头）
	if strings.HasPrefix(stockCode, "30") || strings.HasPrefix(stockCode, "301") {
		return 1.20
	}
	// 科创板（688开头）
	if strings.HasPrefix(stockCode, "688") {
		return 1.20
	}
	// 北交所（已知前缀列表，根据实际情况持续补充）
	if strings.HasPrefix(stockCode, "8") || strings.HasPrefix(stockCode, "43") ||
		strings.HasPrefix(stockCode, "82") || strings.HasPrefix(stockCode, "83") ||
		strings.HasPrefix(stockCode, "87") || strings.HasPrefix(stockCode, "88") ||
		strings.HasPrefix(stockCode, "920") || strings.HasPrefix(stockCode, "921") ||
		strings.HasPrefix(stockCode, "922") {
		return 1.30
	}
	// 主板（其余代码）
	return 1.10
}

func GetLimitUpMaxPercent(stockCode string) int {
	return int(utils.Float64KeepDecimal((GetLimitUpRate(stockCode)-1.0)*100, 0))
}
