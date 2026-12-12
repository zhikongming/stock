package service

import (
	"context"
	"time"

	"github.com/zhikongming/stock/biz/model"
)

type RemoteClient interface {
	GetRemoteStockCode(ctx context.Context, code string) (*model.StockBasicDataCompany, error)
	GetRemoteStockRelation(ctx context.Context, code string) ([]*model.StockRelationItem, error)
	GetRemoteStockDaily(ctx context.Context, code string, dateTime time.Time) (*model.StockDailyData, error)
	GetRemoteStockMinute(ctx context.Context, code string) ([]*model.StockMinuteData, error)
	GetRemoteStockByKLineType(ctx context.Context, code string, startTime time.Time, endTime time.Time, kLineType model.KLineType) (*model.StockDailyData, error)

	GetRemoteStockIndustry(ctx context.Context) ([]*model.IndustryItem, error)
	GetRemoteStockIndustryDetail(ctx context.Context, code string) ([]*model.StockItem, error)

	GetLatestRemoteFundFlow(ctx context.Context) ([]*model.FundFlowData, error)
	GetRemoteFundFlowByCode(ctx context.Context, code string) ([]*model.FundFlowData, error)

	GetRemoteShareholder(ctx context.Context, code string, date string) (*model.Top10Shareholder, error)

	GetRemoteUnusualStock(ctx context.Context) ([]*model.UnusualStock, error)
	GetRemoteSpecialUnusualStock(ctx context.Context) ([]*model.UnusualStock, error)
	GetRemoteMarketRisk(ctx context.Context) ([]*model.UnusualStock, error)
	GetRemoteUnusualPredict(ctx context.Context) ([]*model.UnusualPredict, error)

	GetRemoteLimitUpStock(ctx context.Context, date string) ([]*model.EasyMoneyLimitUpStock, error)
	GetRemoteYesterdayLimitUpStock(ctx context.Context, date string) ([]*model.EasyMoneyLimitUpStock, error)
	GetRemoteDownStock(ctx context.Context, date string) ([]*model.EasyMoneyLimitUpStock, error)
	GetRemoteZhabanStock(ctx context.Context, date string) ([]*model.EasyMoneyLimitUpStock, error)

	GetRemoteUpDownBasicData(ctx context.Context) (*model.UpDownBasicData, error)
}
