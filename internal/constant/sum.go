package constant

// customMode
const(
	CCY = iota + 1
	Market
	Trade
)

// Path
type Business struct {
	// WSBusinessURL
	Candle1D            string
	Candle1H            string
	Candle30m           string
	Candle1m            string
	Mark_price_candle1D string
	Index_candle30m     string
	Sprd_candle1D       string
}

type Public struct {
	// WSPublicURL
	// 行情/Ticker
	Tickers                   string
	Index_tickers             string
	Block_tickers             string
	Sprd_tickers              string

	// 成交
	Trades                    string
	Trades_all                string
	Block_trades              string
	Public_struc_block_trades string
	Sprd_public_trades        string

	// 盘口/订单簿
	Books                     string
	Books5                    string
	Bbo_tbt                   string
	Sprd_books5               string
	Sprd_books_l2_tbt         string

	// 期权/衍生品
	Opt_summary               string
	Estimated_price           string
	Mark_price                string
	Price_limit               string
	Open_interest             string
	Funding_rate              string

	// 其他
	Status                    string
	Liquidation_orders        string
	Economic_calendar         string
	Call_auction_details      string
	Instruments               string
}

type Private struct {
	// WSPrivateURL
	// 账户/仓位
	Account                      string
	Positions                    string
	Balance_and_position         string
	Account_greeks               string

	// 订单/成交
	Orders                       string
	Orders_algo                  string
	Algo_advance                 string
	Fills                        string
	Algo_recurring_buy           string

	// 风险/预警
	Liquidation_warning          string
	Adl_warning                  string

	// 大宗/价差/RFQ
	Rfqs                         string
	Quotes                       string
	Sprd_orders                  string
	Sprd_trades                  string

	// 资金
	Deposit_info                 string
	Withdrawal_info              string

	// 网格
	Grid_orders_spot             string
	Grid_orders_contract         string
	Grid_positions               string
	Grid_sub_orders              string

	// 跟单
	Copytrading_lead_notification string
}

var channelSet = struct{
	Business
	Public
	Private
}{
	Business{
		Candle1D:            "candle1D",
		Candle1H:            "candle1H",
		Candle30m:           "candle30m",
		Candle1m:            "candle1m",
		Mark_price_candle1D: "mark-price-candle1D",
		Index_candle30m:     "index-candle30m",
		Sprd_candle1D:       "sprd-candle1D",
	},
	Public{
		Tickers:                   "tickers",
		Index_tickers:             "index-tickers",
		Block_tickers:             "block-tickers",
		Sprd_tickers:              "sprd-tickers",
		Trades:                    "trades",
		Trades_all:                "trades-all",
		Block_trades:              "block-trades",
		Public_struc_block_trades: "public-struc-block-trades",
		Sprd_public_trades:        "sprd-public-trades",
		Books:                     "books",
		Books5:                    "books5",
		Bbo_tbt:                   "bbo-tbt",
		Sprd_books5:               "sprd-books5",
		Sprd_books_l2_tbt:         "sprd-books-l2-tbt",
		Opt_summary:               "opt-summary",
		Estimated_price:           "estimated-price",
		Mark_price:                "mark-price",
		Price_limit:               "price-limit",
		Open_interest:             "open-interest",
		Funding_rate:              "funding-rate",
		Status:                    "status",
		Liquidation_orders:        "liquidation-orders",
		Economic_calendar:         "economic-calendar",
		Call_auction_details:      "call-auction-details",
		Instruments:               "instruments",
	},
	Private{
		Account:                      "account",
		Positions:                    "positions",
		Balance_and_position:         "balance_and_position",
		Account_greeks:               "account-greeks",
		Orders:                       "orders",
		Orders_algo:                  "orders-algo",
		Algo_advance:                 "algo-advance",
		Fills:                        "fills",
		Algo_recurring_buy:           "algo-recurring-buy",
		Liquidation_warning:          "liquidation-warning",
		Adl_warning:                  "adl-warning",
		Rfqs:                         "rfqs",
		Quotes:                       "quotes",
		Sprd_orders:                  "sprd-orders",
		Sprd_trades:                  "sprd-trades",
		Deposit_info:                 "deposit-info",
		Withdrawal_info:              "withdrawal-info",
		Grid_orders_spot:             "grid-orders-spot",
		Grid_orders_contract:         "grid-orders-contract",
		Grid_positions:               "grid-positions",
		Grid_sub_orders:              "grid-sub-orders",
		Copytrading_lead_notification: "copytrading-lead-notification",
	},
}

var bak = channelSet

func Channel() *struct{Business;Public;Private} {
	// Backup if modify
	bak := channelSet
	return &bak
}
