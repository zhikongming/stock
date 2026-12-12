package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/zhikongming/stock/biz/model"
	"github.com/zhikongming/stock/utils"
)

const (
	EastMoneyDomain  = "https://datacenter.eastmoney.com"
	EastMoneyDomain2 = "https://push2.eastmoney.com"
	EastMoneyDomain3 = "https://push2his.eastmoney.com"
	EastMoneyDomain4 = "https://mobappconfig.securities.eastmoney.com"
	EastMoneyDomain5 = "https://dycalchis.eastmoney.com"
	EastMoneyDomain6 = "https://push2ex.eastmoney.com"

	EastMoneyBasicPath                 = "/securities/api/data/v1/get"
	EastMoneyStockRelationPath         = "/api/qt/stock/get"
	EastMoneyStockDailyPath            = "/api/qt/stock/kline/get"
	EastMoneyIndustryPath              = "/api/qt/clist/get"
	EastMoneyFundFlowPath              = "/api/qt/stock/fflow/daykline/get"
	EastMoneyMarketRiskPath            = "/emcfg/stock_monitor.json"
	EastMoneyUnusualPredictPath        = "/price-anomaly/list"
	EastMoneyLimitUpStockPath          = "/getTopicZTPool"
	EastMoneyYesterdayLimitUpStockPath = "/getYesterdayZTPool"
	EastMoneyDownStockPath             = "/getTopicDTPool"
	EastMoneyZhabanStockPath           = "/getTopicZBPool"
	EastMoneyUpDownBasicDataPath       = "/securities/api/data/get"

	KLineTypeDay   = "101"
	KLineType30Min = "30"
)

var (
	NidList = []string{
		"",
		"nid18=0cfe7939fce0dc8345a1cfa0f070d98c;",
		"nid18=04f8a68737c7fe9b73c36e870f1788eb;",
		"nid18=01cf360e98c63eceacc1f7098d943859;",
	}
)

type EastMoneyClient struct {
}

func NewEastMoneyClient() RemoteClient {
	return &EastMoneyClient{}
}

func (c *EastMoneyClient) GetEastMoneyCode(code string) string {
	for _, pref := range utils.StockPrefixList {
		if strings.HasPrefix(code, pref) {
			return fmt.Sprintf("%s.%s", code[len(pref):], pref)
		}
	}
	return code
}

func (c *EastMoneyClient) GetFullStockCode(code string) string {
	for matchPrefix, codePrefix := range utils.CodeToPrefixMap {
		if strings.HasPrefix(code, matchPrefix) {
			return fmt.Sprintf("%s%s", codePrefix, code)
		}
	}
	return code
}

func (c *EastMoneyClient) GetEastMoneyId(code string) string {
	for prefName, prefCode := range utils.StockIdMap {
		if strings.HasPrefix(code, prefName) {
			return fmt.Sprintf("%s.%s", prefCode, code[len(prefName):])
		}
	}
	return code
}

func (c *EastMoneyClient) GetRemoteStockCode(ctx context.Context, code string) (*model.StockBasicDataCompany, error) {
	path := fmt.Sprintf("%s%s", EastMoneyDomain, EastMoneyBasicPath)
	params := map[string]string{
		"reportName": "RPT_F10_BASIC_ORGINFO",
		"columns":    "ALL",
		"filter":     fmt.Sprintf("(SECUCODE=\"%s\")", c.GetEastMoneyCode(code)),
	}
	headers := map[string]string{
		"Cookie": NidList[len(NidList)-1],
	}
	resp, err := DoGet(ctx, path, params, headers)
	if err != nil {
		return nil, err
	}

	var ret model.EMGetRemoteStockBasicResp
	err = json.Unmarshal(resp, &ret)
	if err != nil {
		log.Printf("json unmarshal failed: %v", err)
		return nil, err
	}

	if len(ret.Result.Data) > 0 {
		return &model.StockBasicDataCompany{
			OrgShortNameCN: ret.Result.Data[0].SecretaryNameAbbr,
			ClassiName:     "",
			ListedDate:     utils.TimeToTimestamp(utils.ParseTime(ret.Result.Data[0].ListingDate)) * 1000,
		}, nil
	}

	return nil, fmt.Errorf("stock code not found")
}

func (c *EastMoneyClient) GetRemoteStockRelation(ctx context.Context, code string) ([]*model.StockRelationItem, error) {
	path := fmt.Sprintf("%s%s", EastMoneyDomain2, EastMoneyStockRelationPath)
	params := map[string]string{
		"fields": "f57%2Cf58%2Cf256",
		"secid":  c.GetEastMoneyId(code),
	}
	headers := map[string]string{
		"Cookie": NidList[len(NidList)-1],
	}
	resp, err := DoGet(ctx, path, params, headers)
	if err != nil {
		return nil, err
	}

	var ret model.EMStockRelationResp
	err = json.Unmarshal(resp, &ret)
	if err != nil {
		log.Printf("json unmarshal failed: %v", err)
		return nil, err
	}

	hkcode := ""
	hkname := ""
	for k, v := range ret.Data {
		switch k {
		case "f256":
			valueStr := fmt.Sprintf("%v", v)
			if len(valueStr) > 0 {
				hkcode = valueStr
			}
		case "f58":
			valueStr := fmt.Sprintf("%v", v)
			if len(valueStr) > 0 {
				hkname = valueStr
			}
		}
	}
	if len(hkcode) > 0 && len(hkname) > 0 {
		return []*model.StockRelationItem{
			{
				Symbol: hkcode,
				Name:   hkname,
			},
		}, nil
	}

	return nil, nil
}

func (c *EastMoneyClient) GetRemoteStockDaily(ctx context.Context, code string, dateTime time.Time) (*model.StockDailyData, error) {
	return c.GetRemoteStockBasic(ctx, code, dateTime, KLineTypeDay)
}

func (c *EastMoneyClient) GetRemoteStockBasic(ctx context.Context, code string, dateTime time.Time, kLintType string) (*model.StockDailyData, error) {
	path := fmt.Sprintf("%s%s", EastMoneyDomain3, EastMoneyStockDailyPath)
	params := map[string]string{
		"secid":   c.GetEastMoneyId(code),
		"end":     utils.FormatDate2(dateTime),
		"fields1": "f1,f2,f3,f4,f5,f6",
		"fields2": "f51,f52,f53,f54,f55,f56,f57,f58,f59,f60,f61",
		"klt":     kLintType,
		"fqt":     "1",
		"lmt":     "300",
	}
	var resp []byte
	var err error
	for i := 0; i < len(NidList); i++ {
		idx := emCache.GetCookieIndex()
		headers := map[string]string{
			"Cookie": NidList[idx],
		}
		resp, err = DoGet(ctx, path, params, headers)
		if err == nil {
			break
		}
		emCache.SetCookieIndex(idx + 1)
	}

	var ret model.EMGetRemoteStockDailyResp
	err = json.Unmarshal(resp, &ret)
	if err != nil {
		log.Printf("json unmarshal failed: %v", err)
		return nil, err
	}

	data := &model.StockDailyData{
		Column: []string{
			"timestamp",
			"high",
			"low",
			"open",
			"close",
			"amount",
		},
		Item: make([][]interface{}, 0),
	}
	for _, item := range ret.Data.Klines {
		itemList := strings.Split(item, ",")
		if len(itemList) < 7 {
			continue
		}
		timestamp := ParseTimeByKLineType(itemList[0], kLintType)
		open := itemList[1]
		close := itemList[2]
		high := itemList[3]
		low := itemList[4]
		amount := itemList[6]
		data.Item = append(data.Item, []interface{}{
			utils.TimeToTimestamp(timestamp) * 1000,
			high,
			low,
			open,
			close,
			amount,
		})
	}
	return data, nil
}

func ParseTimeByKLineType(date string, kLineType string) time.Time {
	switch kLineType {
	case KLineType30Min:
		return utils.ParseShortTime(date)
	}
	return utils.ParseDate(date)
}

func (c *EastMoneyClient) GetRemoteStockByKLineType(ctx context.Context, code string, startTime time.Time, endTime time.Time, kLineType model.KLineType) (*model.StockDailyData, error) {
	var localKLineType string
	switch kLineType {
	case model.KLineTypeDay:
		localKLineType = KLineTypeDay
	case model.KLineType30Min:
		localKLineType = KLineType30Min
	}
	return c.GetRemoteStockBasic(ctx, code, endTime, localKLineType)
}

func (c *EastMoneyClient) GetRemoteStockIndustry(ctx context.Context) ([]*model.IndustryItem, error) {
	path := fmt.Sprintf("%s%s", EastMoneyDomain2, EastMoneyIndustryPath)
	params := map[string]string{
		"fs":     "m:90+s:4+f:!50",
		"fields": "f12,f14",
		"fid":    "f13",
		"pn":     "1",
		"pz":     "200",
	}
	headers := map[string]string{}
	pn := 1
	count := 0
	data := make([]*model.IndustryItem, 0)
	for {
		params["pn"] = fmt.Sprintf("%d", pn)
		pn++
		resp, err := DoGet(ctx, path, params, headers)
		if err != nil {
			return nil, err
		}

		var ret model.EMGetRemoteStockIndustryResp
		err = json.Unmarshal(resp, &ret)
		if err != nil {
			log.Printf("json unmarshal failed: %v", err)
			return nil, err
		}

		if ret.Data != nil && ret.Data.Total > 0 {
			for _, item := range ret.Data.Diff {
				d := &model.IndustryItem{}
				if code, ok := item["f12"]; ok {
					d.Code = fmt.Sprintf("%v", code)
				}
				if name, ok := item["f14"]; ok {
					d.Name = fmt.Sprintf("%v", name)
				}
				data = append(data, d)
			}
		}
		count += len(ret.Data.Diff)
		if count >= ret.Data.Total {
			break
		}
	}

	return data, nil
}

func (c *EastMoneyClient) GetRemoteStockIndustryDetail(ctx context.Context, code string) ([]*model.StockItem, error) {
	path := fmt.Sprintf("%s%s", EastMoneyDomain2, EastMoneyIndustryPath)
	params := map[string]string{
		"fs":     fmt.Sprintf("b:%s", code),
		"fields": "f12,f14",
		"pn":     "1",
		"pz":     "1000",
	}
	count := 0
	pn := 1
	data := make([]*model.StockItem, 0)
	for {
		params["pn"] = fmt.Sprintf("%d", pn)
		pn++
		headers := map[string]string{}
		resp, err := DoGet(ctx, path, params, headers)
		if err != nil {
			return nil, err
		}
		var ret model.EMGetRemoteStockIndustryResp
		err = json.Unmarshal(resp, &ret)
		if err != nil {
			log.Printf("json unmarshal failed: %v", err)
			return nil, err
		}

		if ret.Data != nil && ret.Data.Total > 0 {
			for _, item := range ret.Data.Diff {
				d := &model.StockItem{}
				if code, ok := item["f12"]; ok {
					codeStr := fmt.Sprintf("%v", code)
					// 200开头的属于港股，忽略板块走势内
					if strings.HasPrefix(codeStr, utils.IgnoreCode) {
						continue
					}
					d.Code = c.GetFullStockCode(codeStr)
				}
				if name, ok := item["f14"]; ok {
					d.Name = fmt.Sprintf("%v", name)
				}
				data = append(data, d)
			}

			count += len(ret.Data.Diff)
			if count >= ret.Data.Total {
				break
			}
		} else {
			break
		}
	}

	return data, nil
}

func (c *EastMoneyClient) GetLatestRemoteFundFlow(ctx context.Context) ([]*model.FundFlowData, error) {
	data := make([]*model.FundFlowData, 0)

	path := fmt.Sprintf("%s%s", EastMoneyDomain2, EastMoneyIndustryPath)
	pageSize := 100
	params := map[string]string{
		"fid":    "f62",
		"po":     "1",
		"pz":     fmt.Sprintf("%d", pageSize),
		"np":     "1",
		"fltt":   "2",
		"invt":   "2",
		"fs":     "m:0+t:6+f:!2,m:0+t:13+f:!2,m:0+t:80+f:!2,m:1+t:2+f:!2,m:1+t:23+f:!2,m:0+t:7+f:!2,m:1+t:3+f:!2",
		"fields": "f12,f14,f2,f3,f62,f184,f66,f69,f72,f75,f78,f81,f84,f87,f204,f205,f124,f1,f13",
	}
	pageOffset := 1
	for {
		params["pn"] = fmt.Sprintf("%d", pageOffset)
		resp, err := DoGet(ctx, path, params, nil)
		if err != nil {
			return nil, err
		}

		var ret model.EMGetRemoteFundFlowResp
		err = json.Unmarshal(resp, &ret)
		if err != nil {
			log.Printf("json unmarshal failed: %v", err)
			return nil, err
		}

		if ret.Data == nil || ret.Data.Total <= 0 {
			break
		}
		for _, item := range ret.Data.Diff {
			d := &model.FundFlowData{}
			if code, ok := item["f12"]; ok {
				d.Code = c.GetFullStockCode(fmt.Sprintf("%v", code))
			}
			if name, ok := item["f14"]; ok {
				d.Name = fmt.Sprintf("%v", name)
			}
			if mainInflowAmount, ok := item["f62"]; ok {
				d.MainInflowAmount = int64(utils.ToFloat64(mainInflowAmount))
			}
			if extremeLargeInflowAmount, ok := item["f66"]; ok {
				d.ExtremeLargeInflowAmount = int64(utils.ToFloat64(extremeLargeInflowAmount))
			}
			if largeInflowAmount, ok := item["f72"]; ok {
				d.LargeInflowAmount = int64(utils.ToFloat64(largeInflowAmount))
			}
			if mediumInflowAmount, ok := item["f78"]; ok {
				d.MediumInflowAmount = int64(utils.ToFloat64(mediumInflowAmount))
			}
			if smallInflowAmount, ok := item["f84"]; ok {
				d.SmallInflowAmount = int64(utils.ToFloat64(smallInflowAmount))
			}
			if priceClose, ok := item["f2"]; ok {
				d.PriceClose = utils.ToFloat64(priceClose)
			}
			data = append(data, d)
		}

		if ret.Data.Total <= pageSize*pageOffset {
			break
		}

		pageOffset++
	}

	return data, nil
}

func (c *EastMoneyClient) GetRemoteFundFlowByCode(ctx context.Context, code string) ([]*model.FundFlowData, error) {
	data := make([]*model.FundFlowData, 0)

	path := fmt.Sprintf("%s%s", EastMoneyDomain3, EastMoneyFundFlowPath)
	params := map[string]string{
		"lmt":     "0",
		"klt":     "101",
		"fields1": "f1,f2,f3,f7",
		"fields2": "f51,f52,f53,f54,f55,f56,f57,f58,f59,f60,f61,f62,f63,f64,f65",
		"secid":   c.GetEastMoneyId(code),
	}
	headers := map[string]string{}
	resp, err := DoGet(ctx, path, params, headers)
	if err != nil {
		return nil, err
	}

	var ret model.EMGetRemoteDailyFundFlowResp
	err = json.Unmarshal(resp, &ret)
	if err != nil {
		log.Printf("json unmarshal failed: %v", err)
		return nil, err
	}

	if ret.Data == nil {
		return nil, fmt.Errorf("data is nil of %s", code)
	}

	for _, item := range ret.Data.Klines {
		itemList := strings.Split(item, ",")
		if len(itemList) < 14 {
			continue
		}
		data = append(data, &model.FundFlowData{
			Code:                     ret.Data.Code,
			Name:                     ret.Data.Name,
			MainInflowAmount:         int64(utils.ToFloat64(itemList[1])),
			ExtremeLargeInflowAmount: int64(utils.ToFloat64(itemList[5])),
			LargeInflowAmount:        int64(utils.ToFloat64(itemList[4])),
			MediumInflowAmount:       int64(utils.ToFloat64(itemList[3])),
			SmallInflowAmount:        int64(utils.ToFloat64(itemList[2])),
			PriceClose:               utils.ToFloat64(itemList[11]),
			Date:                     itemList[0],
		})
	}

	return data, nil
}

func (c *EastMoneyClient) GetRemoteShareholder(ctx context.Context, code string, date string) (*model.Top10Shareholder, error) {
	return nil, fmt.Errorf("not implemented")
}

func (c *EastMoneyClient) GetRemoteStockMinute(ctx context.Context, code string) ([]*model.StockMinuteData, error) {
	return nil, fmt.Errorf("not implemented")
}

func (c *EastMoneyClient) GetRemoteUnusualStock(ctx context.Context) ([]*model.UnusualStock, error) {
	path := fmt.Sprintf("%s%s", EastMoneyDomain, EastMoneyBasicPath)
	params := map[string]string{
		"pageNumber":   "1",
		"pageSize":     "100",
		"sortTypes":    "-1,-1",
		"sortColumns":  "NOTICE_DATE,END_DATE",
		"source":       "SECURITIES",
		"client":       "APP",
		"reportName":   "RPT_APP_UNUSUALBASIC",
		"columns":      "SECUCODE,SECURITY_CODE,SECURITY_NAME_ABBR,UNUSUAL_TYPE,START_DATE,END_DATE,INFO_CODE,NOTICE_DATE,UNUSUAL_REASON,UNUSUAL_REASON_TYPE,MRAKET_TYPE",
		"quoteColumns": "",
		"filter":       "(UNUSUAL_TYPE=\"001\")",
		"v":            "06945155531701716",
	}
	resp, err := DoGet(ctx, path, params, nil)
	if err != nil {
		return nil, err
	}
	var ret model.EMGetUnusualStockResp
	err = json.Unmarshal(resp, &ret)
	if err != nil {
		log.Printf("json unmarshal failed: %v", err)
		return nil, err
	}
	data := make([]*model.UnusualStock, 0)
	for _, item := range ret.Result.Data {
		data = append(data, &model.UnusualStock{
			Code:          TransferEmCodeToStandard(item.SecuCode),
			Name:          item.SecretaryNameAbbr,
			Type:          model.UnusualTypeNormal,
			StartDate:     utils.FormatDate(utils.ParseTime(item.StartDate)),
			EndDate:       utils.FormatDate(utils.ParseTime(item.EndDate)),
			NoticeDate:    utils.FormatDate(utils.ParseTime(item.NoticeDate)),
			UnusualType:   item.UnusualReasonType,
			UnusualReason: item.UnusualReason,
		})
	}
	return data, nil
}

func (c *EastMoneyClient) GetRemoteSpecialUnusualStock(ctx context.Context) ([]*model.UnusualStock, error) {
	path := fmt.Sprintf("%s%s", EastMoneyDomain, EastMoneyBasicPath)
	params := map[string]string{
		"pageNumber":   "1",
		"pageSize":     "100",
		"sortTypes":    "-1,-1",
		"sortColumns":  "NOTICE_DATE,END_DATE",
		"source":       "SECURITIES",
		"client":       "APP",
		"reportName":   "RPT_APP_UNUSUALBASIC",
		"columns":      "SECUCODE,SECURITY_CODE,SECURITY_NAME_ABBR,UNUSUAL_TYPE,START_DATE,END_DATE,INFO_CODE,NOTICE_DATE,UNUSUAL_REASON,UNUSUAL_REASON_TYPE,MRAKET_TYPE,PREDICT_START_DATE,PREDICT_END_DATE,IS_HIS",
		"quoteColumns": "",
		"filter":       "(UNUSUAL_TYPE=\"002\")(IS_HIS=\"1\")",
		"v":            "06945155531701716",
	}
	resp, err := DoGet(ctx, path, params, nil)
	if err != nil {
		return nil, err
	}
	var ret model.EMGetUnusualStockResp
	err = json.Unmarshal(resp, &ret)
	if err != nil {
		log.Printf("json unmarshal failed: %v", err)
		return nil, err
	}
	data := make([]*model.UnusualStock, 0)
	for _, item := range ret.Result.Data {
		data = append(data, &model.UnusualStock{
			Code:          TransferEmCodeToStandard(item.SecuCode),
			Name:          item.SecretaryNameAbbr,
			Type:          model.UnusualTypeSpecial,
			StartDate:     utils.FormatDate(utils.ParseTime(item.PredictStartDate)),
			EndDate:       utils.FormatDate(utils.ParseTime(item.PredictEndDate)),
			NoticeDate:    utils.FormatDate(utils.ParseTime(item.NoticeDate)),
			UnusualType:   item.UnusualReasonType,
			UnusualReason: item.UnusualReason,
		})
	}
	return data, nil
}

func (c *EastMoneyClient) GetRemoteMarketRisk(ctx context.Context) ([]*model.UnusualStock, error) {
	path := fmt.Sprintf("%s%s", EastMoneyDomain4, EastMoneyMarketRiskPath)
	resp, err := DoGet(ctx, path, nil, nil)
	if err != nil {
		return nil, err
	}
	var ret []*model.EMMarketRisk
	err = json.Unmarshal(resp, &ret)
	if err != nil {
		log.Printf("json unmarshal failed: %v", err)
		return nil, err
	}
	data := make([]*model.UnusualStock, 0)
	for _, item := range ret {
		data = append(data, &model.UnusualStock{
			Code:       utils.GetFullStockCodeOfNumber(item.StockCode),
			Name:       item.StockName,
			Type:       model.UnusualTypeMarketRisk,
			StartDate:  item.ValidateStartDate,
			EndDate:    item.ValidateEndDate,
			NoticeDate: "0001-01-01",
		})
	}
	return data, nil
}

func TransferEmCodeToStandard(code string) string {
	idx := strings.Index(code, ".")
	if idx == -1 {
		return code
	}
	return strings.ToUpper(code[idx+1:]) + code[:idx]
}

func (c *EastMoneyClient) GetRemoteUnusualPredict(ctx context.Context) ([]*model.UnusualPredict, error) {
	path := fmt.Sprintf("%s%s", EastMoneyDomain5, EastMoneyUnusualPredictPath)
	params := map[string]string{
		"team":     "h5",
		"product":  "EastMoney",
		"client":   "WAP",
		"version":  "9001",
		"name":     "WAP",
		"user":     "12",
		"pageSize": "200",
		"pageNo":   "1",
	}
	resp, err := DoGet(ctx, path, params, nil)
	if err != nil {
		return nil, err
	}
	var ret *model.EMUnusualPredictResp
	err = json.Unmarshal(resp, &ret)
	if err != nil {
		log.Printf("json unmarshal failed: %v", err)
		return nil, err
	}
	data := make([]*model.UnusualPredict, 0)
	for _, item := range ret.Data {
		data = append(data, &model.UnusualPredict{
			Date:          utils.FormatDate(utils.ParseDate2(fmt.Sprintf("%d", ret.Date))),
			Code:          utils.GetFullStockCodeOfNumber(item.C),
			Name:          item.N,
			PredictType:   model.PredictType(item.O),
			ChangeRate:    item.A,
			DeviationDay:  item.D,
			DeviationRate: item.X,
			PredictRate:   item.T,
			RuleType:      item.E,
		})
	}
	return data, nil
}

func (c *EastMoneyClient) GetRemoteCommonStock(ctx context.Context, date string, p string, s string) ([]*model.EasyMoneyLimitUpStock, error) {
	path := fmt.Sprintf("%s%s", EastMoneyDomain6, p)
	pageSize := 500
	params := map[string]string{
		"ut":       "7eea3edcaed734bea9cbfc24409ed989",
		"dpt":      "wz.ztzt",
		"pagesize": fmt.Sprintf("%d", pageSize),
		"sort":     s,
		"date":     date,
	}
	pageIndex := 0
	data := make([]*model.EasyMoneyLimitUpStock, 0)
	for {
		params["Pageindex"] = fmt.Sprintf("%d", pageIndex)
		resp, err := DoGet(ctx, path, params, nil)
		if err != nil {
			return nil, err
		}
		var ret model.EasyMoneyLimitUpResp
		err = json.Unmarshal(resp, &ret)
		if err != nil {
			log.Printf("json unmarshal failed: %v", err)
			return nil, err
		}
		if ret.Data == nil {
			return nil, fmt.Errorf("data is nil")
		}
		data = append(data, ret.Data.StockList...)
		if len(ret.Data.StockList) <= pageSize {
			break
		}
		pageIndex++
	}
	return data, nil
}

func (c *EastMoneyClient) GetRemoteLimitUpStock(ctx context.Context, date string) ([]*model.EasyMoneyLimitUpStock, error) {
	return c.GetRemoteCommonStock(ctx, date, EastMoneyLimitUpStockPath, "fbt:asc")
}

func (c *EastMoneyClient) GetRemoteYesterdayLimitUpStock(ctx context.Context, date string) ([]*model.EasyMoneyLimitUpStock, error) {
	return c.GetRemoteCommonStock(ctx, date, EastMoneyYesterdayLimitUpStockPath, "zs:desc")
}

func (c *EastMoneyClient) GetRemoteDownStock(ctx context.Context, date string) ([]*model.EasyMoneyLimitUpStock, error) {
	return c.GetRemoteCommonStock(ctx, date, EastMoneyDownStockPath, "fund:asc")
}

func (c *EastMoneyClient) GetRemoteZhabanStock(ctx context.Context, date string) ([]*model.EasyMoneyLimitUpStock, error) {
	return c.GetRemoteCommonStock(ctx, date, EastMoneyZhabanStockPath, "fbt:asc")
}

func (c *EastMoneyClient) GetRemoteUpDownBasicData(ctx context.Context) (*model.UpDownBasicData, error) {
	path := fmt.Sprintf("%s%s", EastMoneyDomain, EastMoneyUpDownBasicDataPath)
	params := map[string]string{
		"type": "RPTAAA_DMSK_TS_CHANGESTATISTICS",
	}
	resp, err := DoGet(ctx, path, params, nil)
	if err != nil {
		return nil, err
	}
	var ret model.EMGetUpDownBasicDataResp
	err = json.Unmarshal(resp, &ret)
	if err != nil {
		log.Printf("json unmarshal failed: %v", err)
		return nil, err
	}
	data := &model.UpDownBasicData{}
	if len(ret.Result.Data) > 0 {
		d := ret.Result.Data[0]
		data.ZdfbDataUp = d.IND1
		data.ZdfbDataDown = d.IND2
		data.ZdtDataUp = d.IND3
		data.ZdtDataDown = d.IND5
	}
	return data, nil
}
