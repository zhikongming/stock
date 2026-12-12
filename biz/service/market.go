package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/zhikongming/stock/biz/dal"
	"github.com/zhikongming/stock/biz/model"
	"github.com/zhikongming/stock/utils"
)

const (
	MaxMarketJobNum = 10
)

// UpdateHotTopic 更新热点题材和个股数据（全量替换）
func UpdateHotTopic(ctx context.Context, req *model.UpdateHotTopicReq) error {
	if req.Date == "" {
		return fmt.Errorf("date is required")
	}
	if len(req.Topics) == 0 {
		return fmt.Errorf("topics is required")
	}

	// 序列化为 JSON 字符串存储
	topicsJSON, err := json.Marshal(req.Topics)
	if err != nil {
		return fmt.Errorf("marshal topics failed: %v", err)
	}

	record := &dal.HotTopicRecord{
		Date:   req.Date,
		Topics: string(topicsJSON),
	}

	return dal.UpsertHotTopic(ctx, record)
}

// GetHotTopic 获取热点题材和个股数据
func GetHotTopic(ctx context.Context, date string) (*model.GetHotTopicResp, error) {
	var record *dal.HotTopicRecord
	var err error

	if date != "" {
		record, err = dal.GetHotTopicByDate(ctx, date)
	} else {
		record, err = dal.GetLatestHotTopic(ctx)
	}
	if err != nil {
		return nil, err
	}
	if record == nil {
		return nil, nil
	}

	// 反序列化 JSON
	var topics []*model.HotTopic
	if err := json.Unmarshal([]byte(record.Topics), &topics); err != nil {
		return nil, fmt.Errorf("unmarshal topics failed: %v", err)
	}

	return &model.GetHotTopicResp{
		Date:   utils.FormatDate(utils.ParseDateWithRegion(record.Date)),
		Topics: topics,
	}, nil
}

// GetMarketData 获取市场概况数据
func GetMarketData(ctx context.Context) (*model.GetMarketDataResp, error) {
	resp := &model.GetMarketDataResp{
		LimitDownStocks:        make([]*model.LimitUpStock, 0),
		YesterdayLimitUpStocks: make([]*model.LimitUpStock, 0),
		ZhabanStocks:           make([]*model.LimitUpStock, 0),
		HotStocks:              make([]*model.HotStockPercent, 0),
	}

	jobList := make([]func() (interface{}, error), 0)
	jobList = append(jobList, getUpDownStockTask(ctx, resp))
	jobList = append(jobList, getYesterdayLimitUpStockTask(ctx, resp))
	jobList = append(jobList, getDownStockTask(ctx, resp))
	jobList = append(jobList, getZhabanStockTask(ctx, resp))
	// 获取热点股票的涨跌幅
	record, err := dal.GetLatestHotTopic(ctx)
	if err != nil {
		return nil, err
	}
	if record == nil {
		return nil, nil
	}
	// 反序列化 JSON
	var topics []*model.HotTopic
	if err := json.Unmarshal([]byte(record.Topics), &topics); err != nil {
		return nil, fmt.Errorf("unmarshal topics failed: %v", err)
	}
	for _, topic := range topics {
		for _, stock := range topic.Stocks {
			jobList = append(jobList, getStockChangeTask(ctx, resp, topic.Name, stock))
		}
	}
	_, err = utils.ConcurrentActuator(jobList, MaxMarketJobNum)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

func getUpDownStockTask(ctx context.Context, resp *model.GetMarketDataResp) func() (interface{}, error) {
	return func() (interface{}, error) {
		// 获取涨跌个数的数据
		client := NewEastMoneyClient()
		data, err := client.GetRemoteUpDownBasicData(ctx)
		if err != nil {
			return nil, err
		}
		resp.UpStockCount = data.ZdfbDataUp
		resp.DownStockCount = data.ZdfbDataDown
		resp.UpStockPercent = utils.Float64KeepDecimal(float64(resp.UpStockCount)/float64(resp.UpStockCount+resp.DownStockCount)*100, 2)
		resp.LimitUpStockCount = data.ZdtDataUp
		resp.LimitDownStockCount = data.ZdtDataDown
		return resp, nil
	}
}

func getYesterdayLimitUpStockTask(ctx context.Context, resp *model.GetMarketDataResp) func() (interface{}, error) {
	return func() (interface{}, error) {
		// 获取昨日涨停个数的数据
		client := NewEastMoneyClient()
		data, err := client.GetRemoteYesterdayLimitUpStock(ctx, utils.FormatDate2(time.Now()))
		if err != nil {
			return nil, err
		}
		// 缓存数据
		respByte, _ := json.Marshal(data)
		cache := &dal.Cache{
			DataValue: string(respByte),
		}
		resp.YesterdayLimitUpStocks = transferLimitUpStock(cache)
		s := 0.0
		for _, item := range resp.YesterdayLimitUpStocks {
			s += item.Change
		}
		if len(resp.YesterdayLimitUpStocks) > 0 {
			resp.YesterdayLimitUpPercent = utils.Float64KeepDecimal(s/float64(len(resp.YesterdayLimitUpStocks)), 2)
		}
		return resp, nil
	}
}

func getDownStockTask(ctx context.Context, resp *model.GetMarketDataResp) func() (interface{}, error) {
	return func() (interface{}, error) {
		// 获取跌停个数的数据
		client := NewEastMoneyClient()
		data, err := client.GetRemoteDownStock(ctx, utils.FormatDate2(time.Now()))
		if err != nil {
			return nil, err
		}
		// 缓存数据
		respByte, _ := json.Marshal(data)
		cache := &dal.Cache{
			DataValue: string(respByte),
		}
		resp.LimitDownStocks = transferLimitUpStock(cache)
		return resp, nil
	}
}

func getZhabanStockTask(ctx context.Context, resp *model.GetMarketDataResp) func() (interface{}, error) {
	return func() (interface{}, error) {
		// 获取涨停个数的数据
		client := NewEastMoneyClient()
		data, err := client.GetRemoteZhabanStock(ctx, utils.FormatDate2(time.Now()))
		if err != nil {
			return nil, err
		}
		// 缓存数据
		respByte, _ := json.Marshal(data)
		cache := &dal.Cache{
			DataValue: string(respByte),
		}
		resp.ZhabanStocks = transferLimitUpStock(cache)
		return resp, nil
	}
}

func getStockChangeTask(ctx context.Context, resp *model.GetMarketDataResp, topicName string, stock *model.HotStock) func() (interface{}, error) {
	return func() (interface{}, error) {
		// 获取股票的涨跌幅数据
		client := NewBaiduClient()
		priceList, err := client.GetRemoteStockMinute(ctx, stock.Code)
		if err != nil {
			return nil, err
		}
		if len(priceList) == 0 {
			return nil, nil
		}
		// 取最后一个数据
		lastPrice := priceList[len(priceList)-1]
		resp.HotStocks = append(resp.HotStocks, &model.HotStockPercent{
			Code:    stock.Code,
			Name:    stock.Name,
			Topic:   topicName,
			Percent: lastPrice.Percent,
		})
		return resp, nil
	}
}
