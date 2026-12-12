const domain = "http://localhost:6789";
const filterCodeUrl = "/filter/stock/code";
const syncStockCodeUrl = "/task/stock/code";
const getCodeDataUrl = "/stock/code";
const getStockReportUrl = "/stock/report";
const updateStockReportUrl = "/stock/report";
const getPriceDataUrl = "/analyze/trend/code";
const getDataBankUrl = "/data/bank";
const getDataIndustryUrl = "/industry/bank";
const getIndustryTrendUrl = "/industry/trend"
const getIndustryBasicUrl = "/industry/basic"
const getIndustryRelationUrl = "/industry/relation"
const addSubscribeStrategyUrl = "/subscribe/strategy"
const getSubscribeStrategyUrl = "/subscribe/strategy"
const deleteSubscribeStrategyUrl = "/subscribe/strategy"
const getStockInfoUrl = "/info/stock";
const addWatcherUrl = "/stock/watcher"
const getWatcherUrl = "/stock/watcher"
const deleteWatcherUrl = "/stock/watcher"
const updateWatcherUrl = "/stock/watcher"
const filterThirdBuyCodeUrl = "/filter/third/buy"
const updatePriceAnalyseUrl = "/analyze/price"
const getPriceAnalyseUrl = "/analyze/price"
const queryShareholderReportUrl = "/analyze/shareholder"
const queryVolumeReportUrl = "/analyze/volume/report"
const queryLimitUpReportUrl = "/analyze/limitup/report"
const queryUpTrendReportUrl = "/analyze/up_trend/report"
const queryUnusualStockUrl = "/unusual/stock"
const queryUnusualPredictUrl = "/unusual/predict"
const getHotTopicUrl = "/market/hot_topic"
const updateHotTopicUrl = "/market/hot_topic"  // POST 更新
const getMarketDataUrl = "/market/data"

// 概念管理API
const getConceptsUrl = "/concept/list"
const addConceptUrl = "/concept/add"
const deleteConceptUrl = "/concept/delete"
const getConceptStocksUrl = "/concept/stocks"
const addConceptStockUrl = "/concept/stock/add"
const deleteConceptStockUrl = "/concept/stock/delete"


const ChartPropertyMap = {
    "shareholderNumber": {
        "title": "股东人数变化趋势",
        "legend": "股东人数",
        "serieName": "股东人数"
    },
    "interestRate": {
        "title": "财报当期净息差变化趋势",
        "legend": "净息差",
        "serieName": "净息差"
    },
    "interestRatePeriod": {
        "title": "单季度净息差变化趋势",
        "legend": "净息差",
        "serieName": "净息差"
    },
    "ldRate": {
        "title": "财报当期贷款收益率&存款成本率变化趋势",
        "legend": "贷款收益率&存款成本率",
        "serieName": "贷款收益率&存款成本率"
    },
    "ldRatePeriod": {
        "title": "单季度贷款收益率&存款成本率变化趋势",
        "legend": "贷款收益率&存款成本率",
        "serieName": "贷款收益率&存款成本率"
    },
    "impairmentLoss": {
        "title": "当期信用减值损失",
        "legend": "信用减值损失",
        "serieName": "信用减值损失"
    },
    "totalBalance": {
        "title": "当期不良余额",
        "legend": "不良余额",
        "serieName": "不良余额"
    },
    "totalRate": {
        "title": "当期不良率",
        "legend": "不良率",
        "serieName": "不良率"
    },
    "newBalance": {
        "title": "当期新增不良余额",
        "legend": "新增不良",
        "serieName": "新增不良"
    },
    "newRate": {
        "title": "当期新增不良率",
        "legend": "新增不良率",
        "serieName": "新增不良率"
    },
    "coverageRate": {
        "title": "当期拨备覆盖率",
        "legend": "拨备覆盖率",
        "serieName": "拨备覆盖率"
    },
    "adequacyRate": {
        "title": "当期核心一级资本充足率",
        "legend": "核心一级资本充足率",
        "serieName": "核心一级资本充足率"
    },
    "roe": {
        "title": "当期ROE",
        "legend": "ROE",
        "serieName": "ROE"
    },
    "roa": {
        "title": "当期ROA",
        "legend": "ROA",
        "serieName": "ROA"
    },
    "rorwa": {
        "title": "当期RORWA",
        "legend": "RORWA",
        "serieName": "RORWA"
    }
}

const INDUSTRY_INFLOW = "industry_inflow";
const STOCK_INFLOW = "stock_inflow";
const MAX_OPEN_CODE_COUNT = 10;
const BTN_TYPE_INDUSTRY = "industry";
const BTN_TYPE_STOCK = "stock";
const CODE_TYPE_INDUSTRY = "industry";
const CODE_TYPE_STOCK = "stock";
const THIRD_BUY_STORAGE_KEY = "third_buy_subscribed";
const MATCH_STOCK_STRATEGY = "match_stock_strategy";

async function getPriceData(code, start_date, line_type) {
    let line_type_int = parseInt(line_type);
    const requestBody = {
        "code": code,
        "start_date": start_date,
        "k_line_type": line_type_int,
    };
    const response = await fetch(domain + getPriceDataUrl, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify(requestBody)
    });
    return response.json();
}

async function getCodeData() {
    const response = await fetch(domain + getCodeDataUrl, {
        method: 'GET',
        headers: {
            'Content-Type': 'application/json'
        }
    });
    return response.json();
}

async function getIndustryBasicData() {
    const response = await fetch(domain + getIndustryBasicUrl, {
        method: 'GET',
        headers: {
            'Content-Type': 'application/json'
        }
    });
    return response.json();
}

async function getIndustryTrendData(industry, days, endDate) {
    const url = domain + getIndustryTrendUrl;
    const urlObj = new URL(url);
    urlObj.searchParams.set("days", days);
    if (industry != "") {
        urlObj.searchParams.set("industry_code", industry);
    }
    if (endDate != "") {
        urlObj.searchParams.set("end_date", endDate);
    }

    const response = await fetch(urlObj.toString(), {
        method: 'GET',
        headers: {
            'Content-Type': 'application/json'
        }
    });
    return response.json();
}

async function getIndustryRelationData(relationType, days) {
    const url = domain + getIndustryRelationUrl;
    const urlObj = new URL(url);
    urlObj.searchParams.set("days", days);
    if (relationType == "") {
        urlObj.searchParams.set("is_split_industry", true);
    }

    const response = await fetch(urlObj.toString(), {
        method: 'GET',
        headers: {
            'Content-Type': 'application/json'
        }
    });
    return response.json();
}

async function filterCode(endDate, macdFast, macdSlow, macdLength, selectedOptions, bollingPosition) {
    const url = domain + filterCodeUrl;
    let requestBody = {}
    if (endDate) {
        requestBody["date"] = endDate;
    }
    let macdFastF = parseFloat(macdFast);
    let macdSlowF = parseFloat(macdSlow);
    let macdLengthI = parseInt(macdLength);
    if ((macdFastF != 0.0 || macdSlowF!= 0.0) && macdLengthI!= 0) {
        requestBody["macd_filter"] = {}
        if (macdFastF!= 0.0) {
            requestBody["macd_filter"]["max_last_dif"] = macdFastF;
        }
        if (macdSlowF!= 0.0) {
            requestBody["macd_filter"]["max_last_dea"] = macdSlowF;
        }
        requestBody["macd_filter"]["min_length"] = macdLengthI;
    }
    if (selectedOptions.length > 0) {
        requestBody["ma_filter"] = {}
        let localMap = {}
        for (let i = 0; i < selectedOptions.length; i++) {
            let option = selectedOptions[i];
            localMap[option] = i+1;
        }
        if ("ma5" in localMap) {
            requestBody["ma_filter"]["ma5_position"] = localMap["ma5"];
        }
        if ("ma10" in localMap) {
            requestBody["ma_filter"]["ma10_position"] = localMap["ma10"];
        }
        if ("ma20" in localMap) {
            requestBody["ma_filter"]["ma20_position"] = localMap["ma20"];
        }
        if ("ma30" in localMap) {
            requestBody["ma_filter"]["ma30_position"] = localMap["ma30"];
        }
        if ("ma60" in localMap) {
            requestBody["ma_filter"]["ma60_position"] = localMap["ma60"];
        }
    }
    if (bollingPosition.length > 0) {
        requestBody["bolling_filter"] = {
            "bolling_position": bollingPosition
        }
    }
    const response = await fetch(url, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify(requestBody)
    });
    return response.json();
}

function getSuggestOperation(s) {
    if (s == "buy") {
        return "买入";
    } else if (s == "sell") {
        return "卖出";
    }
    return "暂无";
}

function getBollingPosition(s) {
    if (s == "up") {
        return "上轨";
    } else if (s == "down") {
        return "下轨";
    } else if (s == "mid") {
        return "中轨";
    }
    return "暂无";
}

async function syncStockCode(code) {
    const url = domain + syncStockCodeUrl;
    let requestBody = {
        "code": code,
        "business_type": 2
    };
    const response = await fetch(url, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify(requestBody)
    });
    return response;
}

async function getStockReport(code, year, reportType, disableMsg) {
    const url = domain + getStockReportUrl;
    const params = {
        "code": code,
        "year": year,
        "report_type": reportType,
        "disable_msg": disableMsg
    };

    const baseUrl = new URL(url);
    Object.entries(params).forEach(([key, value]) => {
        baseUrl.searchParams.append(key, value);
    });
    const response = await fetch(baseUrl, {
        method: 'GET',
        headers: {
            'Content-Type': 'application/json'
        }
    });
    return response;
}

async function updateStockReport(code, year, reportType, industryType, measurement, report, comment) {
    const url = domain + updateStockReportUrl;
    let requestBody = {
        "code": code,
        "year": parseInt(year),
        "report_type": parseInt(reportType),
        "industry_type": parseInt(industryType),
        "measurement": measurement,
        "report": report,
        "comment": comment,
    };
    const response = await fetch(url, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify(requestBody)
    })
    return response;
}

async function getPriceAnalyseResult(stockCodeList) {
    const url = domain + getPriceAnalyseUrl;
    const response = await fetch(url, {
        method: 'GET',
        headers: {
            'Content-Type': 'application/json'
        }
    })
    return response.json();
}

function getReportTypeString(reportType) {
    if (reportType == 1) {
        return "一季报";
    } else if (reportType == 2) {
        return "中报";
    }   else if (reportType == 3) {
        return "三季报";
    }   else if (reportType == 4) {
        return "年报";
    }
    return "";
}

function getPreMOMYearAndReportType(year, reportType) {
    let ret = {};
    ret["year"] = parseInt(year);
    if (reportType == 1) {
        ret["report_type"] = 4;
        ret["year"] = ret["year"]-1;
    } else {
        ret["report_type"] = reportType-1;
    }
    return ret;
}

function getReportTypeString2(reportType) {
    if (reportType == 1) {
        return "Q1";
    } else if (reportType == 2) {
        return "Q2";
    }   else if (reportType == 3) {
        return "Q3";
    }   else if (reportType == 4) {
        return "Q4";
    }
    return "";
}

function getPeriodReportTypeString(reportType) {
    if (reportType == 1) {
        return "第一季度";
    } else if (reportType == 2) {
        return "第二季度";
    } else if (reportType == 3) {
        return "第三季度";
    } else if (reportType == 4) {
        return "第四季度";
    }
}

async function getBankTraceData(code) {
    const url = domain + getDataBankUrl;
    const params = {
        "code": code
    };

    const baseUrl = new URL(url);
    Object.entries(params).forEach(([key, value]) => {
        baseUrl.searchParams.append(key, value);
    });
    const response = await fetch(baseUrl, {
        method: 'GET',
        headers: {
            'Content-Type': 'application/json'
        }
    });
    return response;
}

async function getIndustryTraceData(industryType) {
    const url = domain + getDataIndustryUrl;
    const params = {
        "industry_type": industryType
    };

    const baseUrl = new URL(url);
    Object.entries(params).forEach(([key, value]) => {
        baseUrl.searchParams.append(key, value);
    });
    const response = await fetch(baseUrl, {
        method: 'GET',
        headers: {
            'Content-Type': 'application/json'
        }
    });
    return response;
}

async function addSubscribeStrategyData(strategy) {
    const url = domain + addSubscribeStrategyUrl;
    const response = await fetch(url, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify(strategy)
    });
    return response;
}

async function getSubscribeStrategyData() {
    const url = domain + getSubscribeStrategyUrl;
    const response = await fetch(url, {
        method: 'GET',
        headers: {
            'Content-Type': 'application/json'
        }
    });
    return response;
}

async function deleteSubscribeStrategyData(id) {
    const url = domain + deleteSubscribeStrategyUrl;
    const response = await fetch(url, {
        method: 'DELETE',
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify({"id": id})
    });
    return response;
}

async function getStockInfoData(name, similarChecked, volumeChecked, businessChecked, shareholderChecked) {
    const url = domain + getStockInfoUrl;
    const params = {
        "name": name,
        "similar_checked": similarChecked,
        "volume_price_checked": volumeChecked,
        "business_checked": businessChecked,
        "shareholder_checked": shareholderChecked,
    };

    const baseUrl = new URL(url);
    Object.entries(params).forEach(([key, value]) => {
        baseUrl.searchParams.append(key, value);
    });
    const response = await fetch(baseUrl, {
        method: 'GET',
        headers: {
            'Content-Type': 'application/json'
        }
    });
    return response.json();
}

async function addWatcherData(name, stocks) {
    const url = domain + addWatcherUrl;
    let requestBody = {
        "name": name,
        "stock_code_list": stocks
    };
    const response = await fetch(url, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify(requestBody)
    });
    return response;
}

async function deleteWatcherData(id) {
    const url = domain + deleteWatcherUrl;
    const response = await fetch(url, {
        method: 'DELETE',
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify({"id": id})
    });
    return response;
}

async function getWatchersData() {
    const url = domain + getWatcherUrl;
    const response = await fetch(url, {
        method: 'GET',
        headers: {
            'Content-Type': 'application/json'
        }
    });
    return response.json();
}

async function getWatcherDataById(id) {
    const url = domain + getWatcherUrl;
    const params = {
        "id": id
    };

    const baseUrl = new URL(url);
    Object.entries(params).forEach(([key, value]) => {
        baseUrl.searchParams.append(key, value);
    });
    const response = await fetch(baseUrl, {
        method: 'GET',
        headers: {
            'Content-Type': 'application/json'
        }
    });
    return response.json();
}

async function filterThirdBuyCode(params) {
    const url = domain + filterThirdBuyCodeUrl;
    const response = await fetch(url, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify(params)
    });
    return response.json();
}

async function updatePriceAnalyse(params) {
    const url = domain + updatePriceAnalyseUrl;
    const response = await fetch(url, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify(params)
    });
    return response.json();
}

// 查询股东报告
async function queryShareholderReport(conditions) {
    const url = domain + queryShareholderReportUrl;
    const data = {
        "data": conditions
    }
    const response = await fetch(url, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify(data)
    });

    return response.json();
}

// 获取成交量报告数据
async function fetchVolumeReport() {
    const url = domain + queryVolumeReportUrl;
    const response = await fetch(url, {
        method: 'GET',
        headers: {
            'Content-Type': 'application/json'
        }
    });
    return response.json();
}

// 获取涨停报告报告数据
async function fetchLimitUpReport() {
    const url = domain + queryLimitUpReportUrl;
    const response = await fetch(url, {
        method: 'GET',
        headers: {
            'Content-Type': 'application/json'
        }
    });
    return response.json();
}

// 获取上升趋势报告数据
async function fetchUpTrendReport(type = 0) {
    const url = domain + queryUpTrendReportUrl;
    const baseUrl = new URL(url);
    baseUrl.searchParams.append('type', type);
    const response = await fetch(baseUrl, {
        method: 'GET',
        headers: {
            'Content-Type': 'application/json'
        }
    });
    return response.json();
}

// 概念管理API
async function getConcepts(withChange = false) {
    const url = domain + getConceptsUrl;
    const params = {"with_change": withChange};
    const baseUrl = new URL(url);
    Object.entries(params).forEach(([key, value]) => {
        baseUrl.searchParams.append(key, value);
    });
    const response = await fetch(baseUrl, {
        method: 'GET',
        headers: {
            'Content-Type': 'application/json'
        }
    });
    return response.json();
}

async function addConcept(name) {
    const url = domain + addConceptUrl;
    const response = await fetch(url, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify({"name": name})
    });
    return response;
}

async function deleteConcept(id) {
    const url = domain + deleteConceptUrl;
    const response = await fetch(url, {
        method: 'DELETE',
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify({"id": id})
    });
    return response;
}

async function getConceptStocks(conceptId) {
    const url = domain + getConceptStocksUrl;
    const params = {"concept_id": conceptId};
    const baseUrl = new URL(url);
    Object.entries(params).forEach(([key, value]) => {
        baseUrl.searchParams.append(key, value);
    });
    const response = await fetch(baseUrl, {
        method: 'GET',
        headers: {
            'Content-Type': 'application/json'
        }
    });
    return response.json();
}

async function addConceptStock(conceptId, stockCode) {
    const url = domain + addConceptStockUrl;
    const response = await fetch(url, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify({"concept_id": conceptId, "stock_code": stockCode})
    });
    return response;
}

async function deleteConceptStock(conceptId, stockCode) {
    const url = domain + deleteConceptStockUrl;
    const response = await fetch(url, {
        method: 'DELETE',
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify({"concept_id": conceptId, "stock_code": stockCode})
    });
    return response;
}

// 获取异常股票数据
async function fetchUnusualStock() {
    const response = await fetch(domain + queryUnusualStockUrl, {
        method: 'GET',
        headers: {
            'Content-Type': 'application/json'
        }
    });
    return response.json();
}

 // 获取异动预测数据
 async function fetchUnusualPredict() {
    const response = await fetch(domain + queryUnusualPredictUrl, {
        method: 'GET',
        headers: {
            'Content-Type': 'application/json'
        }
    });
    return response.json();
}

// 获取市场概况数据
async function fetchMarketData() {
    const response = await fetch(domain + getMarketDataUrl, {
        method: 'GET',
        headers: { 'Content-Type': 'application/json' }
    });
    return response.json();
}

// 获取热点题材和个股
async function fetchHotTopic(date = '') {
    const url = domain + getHotTopicUrl;
    const baseUrl = new URL(url);
    if (date) {
        baseUrl.searchParams.append('date', date);
    }
    const response = await fetch(baseUrl, {
        method: 'GET',
        headers: {
            'Content-Type': 'application/json'
        }
    });
    return response.json();
}

// 更新热点题材数据（POST）— 全量覆盖指定日期
async function updateHotTopic(reqBody) {
    const url = domain + updateHotTopicUrl;
    const response = await fetch(url, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(reqBody)
    });
    return response.json();
}

function getLoanRateTitle(name) {
    return name + "-贷款收益率";
}

function getDepositRateTitle(name) {
    return name + "-存款成本率";
}

function getUrlParamsMap() {
    const urlParams = new URLSearchParams(window.location.search);
    const paramsMap = new Map();
    urlParams.forEach((value, key) => {
        paramsMap.set(key, value);
    });
    return paramsMap;
}

function getQueryParam(name) {
    const urlParams = getUrlParamsMap();
    return urlParams.get(name);
}

function formatAmountSmart(amount) {
    if (typeof amount !== 'number' || isNaN(amount)) {
        return 'Invalid';
    }

    const absAmount = Math.abs(amount);

    // 单位配置
    const units = [
        { threshold: 1e12, unit: '万亿', divisor: 1e12 },
        { threshold: 1e8, unit: '亿', divisor: 1e8 },
        { threshold: 1e4, unit: '万', divisor: 1e4 },
        { threshold: 0, unit: '', divisor: 1 }
    ];

    // 找到合适的单位
    const selectedUnit = units.find(unit => absAmount >= unit.threshold);

    // 计算转换后的值
    const convertedValue = absAmount / selectedUnit.divisor;

    // 智能决定小数位数
    let decimalPlaces;
    if (convertedValue >= 100) {
        decimalPlaces = 0;           // 大于100，显示整数
    } else if (convertedValue >= 10) {
        decimalPlaces = 1;           // 10-100之间，显示1位小数
    } else {
        decimalPlaces = 2;           // 小于10，显示2位小数
    }

    // 格式化数字
    let formattedValue = convertedValue.toFixed(decimalPlaces);

    // 移除多余的尾随0
    if (decimalPlaces > 0) {
        formattedValue = parseFloat(formattedValue).toString();
    }

    // 添加符号和单位
    return (amount < 0 ? '-' : '') + formattedValue + selectedUnit.unit;
}

function IsStockCode(code) {
    return code.length === 6 && /^\d+$/.test(code);
}

function IsIndustryCode(code) {
    suffix = code.slice(-2);
    return code.length === 6 && code.startsWith("BK") && /^\d+$/.test(suffix);
}

function getEastmoneyFullScreenChartUrl(code, type) {
    if (type === CODE_TYPE_INDUSTRY) {
        return "https://quote.eastmoney.com/bk/90." + code + ".html#fullScreenChart";
    } else if (type === CODE_TYPE_STOCK) {
        return "https://quote.eastmoney.com/" + code + ".html#fullScreenChart";
    } else {
        return "";
    }
}

function getXueqiuStockUrl(code) {
    return "https://xueqiu.com/S/" + code;
}

function getEastmoneyIndustryChartUrlWithTime(oldUrl) {
    const url = new URL(oldUrl);
    const params = url.searchParams;
    params.set('time', Date.now());
    return url.toString();
}

// 格式化金额（带正负号）
function formatMoney(value) {
    const num = parseFloat(value);
    const absVal = Math.abs(num).toFixed(2);
    if (num > 0) {
        return `<span class="positive">+${absVal}</span>`;
    } else if (num < 0) {
        return `<span class="negative">-${absVal}</span>`;
    } else {
        return `0.00`;
    }
}

function formatMoney2(value) {
    if (value[0] === '-') {
        return `<span class="positive">${value}</span>`;
    }
    return `<span class="negative">+${value}</span>`;
}

// 格式化涨跌幅
function formatChange(value) {
    const num = parseFloat(value);
    if (num > 0) {
        return `<span class="positive">+${num.toFixed(2)}%</span>`;
    } else if (num < 0) {
        return `<span class="negative">${num.toFixed(2)}%</span>`;
    } else {
        return `0.00%`;
    }
}

// 获取业务板块颜色
function getSegmentColor(index) {
    const colors = [
        '#3b82f6', // 蓝色
        '#10b981', // 绿色
        '#f59e0b', // 橙色
        '#ef4444', // 红色
        '#8b5cf6', // 紫色
        '#06b6d4', // 青色
        '#f97316', // 橙红色
        '#84cc16'  // 浅绿色
    ];
    return colors[index % colors.length];
}

function jumpToXueqiu(code) {
    window.open(getXueqiuStockUrl(code), '_blank');
}

function getTodayDate() {
    const d = new Date();
    const year = d.getFullYear();
    const month = String(d.getMonth() + 1).padStart(2, '0');
    const day = String(d.getDate()).padStart(2, '0');
    return `${year}-${month}-${day}`;
  }