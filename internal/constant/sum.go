package constant

// customMode
const(
	Market = iota + 1
	Trade
	CCY
	Earnings
)

/*
const(
	// WSBusinessURL

	candle1D             = "candle1D"
	candle1H             = "candle1H"
	candle30m            = "candle30m"
	candle1m             = "candle1m"
	mark_price_candle1D  = "mark-price-candle1D"
	index_candle30m      = "index-candle30m"
	sprd_candle1D        = "sprd-candle1D"

	// WSPublicURL

	// 行情/Ticker
	tickers              = "tickers"
	index_tickers        = "index-tickers"
	block_tickers        = "block-tickers"
	sprd_tickers         = "sprd-tickers"

	// 成交
	trades               = "trades"
	trades_all           = "trades-all"
	block_trades         = "block-trades"
	public_struc_block_trades = "public-struc-block-trades"
	sprd_public_trades   = "sprd-public-trades"

	// 盘口/订单簿
	books                = "books"
	books5               = "books5"
	bbo_tbt              = "bbo-tbt"
	sprd_books5          = "sprd-books5"
	sprd_books_l2_tbt    = "sprd-books-l2-tbt"

	// 期权/衍生品
	opt_summary          = "opt-summary"
	estimated_price      = "estimated-price"
	mark_price           = "mark-price"
	price_limit          = "price-limit"
	open_interest        = "open-interest"
	funding_rate         = "funding-rate"

	// 其他
	status               = "status"
	liquidation_orders   = "liquidation-orders"
	economic_calendar    = "economic-calendar"
	call_auction_details = "call-auction-details"
	instruments          = "instruments"

	// WSPrivateURL

	// 账户/仓位
	account              = "account"
	positions            = "positions"
	balance_and_position = "balance_and_position"
	account_greeks       = "account-greeks"

	// 订单/成交
	orders               = "orders"
	orders_algo          = "orders-algo"
	algo_advance         = "algo-advance"
	fills                = "fills"
	algo_recurring_buy   = "algo-recurring-buy"

	// 风险/预警
	liquidation_warning  = "liquidation-warning"
	adl_warning          = "adl-warning"

	// 大宗/价差/RFQ
	rfqs                 = "rfqs"
	quotes               = "quotes"
	sprd_orders          = "sprd-orders"
	sprd_trades          = "sprd-trades"

	// 资金
	deposit_info         = "deposit-info"
	withdrawal_info      = "withdrawal-info"

	// 网格
	grid_orders_spot     = "grid-orders-spot"
	grid_orders_contract = "grid-orders-contract"
	grid_positions       = "grid-positions"
	grid_sub_orders      = "grid-sub-orders"

	// 跟单
	copytrading_lead_notification = "copytrading-lead-notification"
)
*/

// Path
type Business struct {
	candle1D            string
	candle1H            string
	candle30m           string
	candle1m            string
	mark_price_candle1D string
	index_candle30m     string
	sprd_candle1D       string
}

type Public struct {
	// 行情/Ticker
	tickers                   string
	index_tickers             string
	block_tickers             string
	sprd_tickers              string

	// 成交
	trades                    string
	trades_all                string
	block_trades              string
	public_struc_block_trades string
	sprd_public_trades        string

	// 盘口/订单簿
	books                     string
	books5                    string
	bbo_tbt                   string
	sprd_books5               string
	sprd_books_l2_tbt         string

	// 期权/衍生品
	opt_summary               string
	estimated_price           string
	mark_price                string
	price_limit               string
	open_interest             string
	funding_rate              string

	// 其他
	status                    string
	liquidation_orders        string
	economic_calendar         string
	call_auction_details      string
	instruments               string
}

type Private struct {
	// 账户/仓位
	account                      string
	positions                    string
	balance_and_position         string
	account_greeks               string

	// 订单/成交
	orders                       string
	orders_algo                  string
	algo_advance                 string
	fills                        string
	algo_recurring_buy           string

	// 风险/预警
	liquidation_warning          string
	adl_warning                  string

	// 大宗/价差/RFQ
	rfqs                         string
	quotes                       string
	sprd_orders                  string
	sprd_trades                  string

	// 资金
	deposit_info                 string
	withdrawal_info              string

	// 网格
	grid_orders_spot             string
	grid_orders_contract         string
	grid_positions               string
	grid_sub_orders              string

	// 跟单
	copytrading_lead_notification string
}

var channelSet = struct{
	Business
	Public
	Private
}{
	Business{
		candle1D:            "candle1D",
		candle1H:            "candle1H",
		candle30m:           "candle30m",
		candle1m:            "candle1m",
		mark_price_candle1D: "mark-price-candle1D",
		index_candle30m:     "index-candle30m",
		sprd_candle1D:       "sprd-candle1D",
	},
	Public{
		tickers:                   "tickers",
		index_tickers:             "index-tickers",
		block_tickers:             "block-tickers",
		sprd_tickers:              "sprd-tickers",
		trades:                    "trades",
		trades_all:                "trades-all",
		block_trades:              "block-trades",
		public_struc_block_trades: "public-struc-block-trades",
		sprd_public_trades:        "sprd-public-trades",
		books:                     "books",
		books5:                    "books5",
		bbo_tbt:                   "bbo-tbt",
		sprd_books5:               "sprd-books5",
		sprd_books_l2_tbt:         "sprd-books-l2-tbt",
		opt_summary:               "opt-summary",
		estimated_price:           "estimated-price",
		mark_price:                "mark-price",
		price_limit:               "price-limit",
		open_interest:             "open-interest",
		funding_rate:              "funding-rate",
		status:                    "status",
		liquidation_orders:        "liquidation-orders",
		economic_calendar:         "economic-calendar",
		call_auction_details:      "call-auction-details",
		instruments:               "instruments",
	},
	Private{
		account:                      "account",
		positions:                    "positions",
		balance_and_position:         "balance_and_position",
		account_greeks:               "account-greeks",
		orders:                       "orders",
		orders_algo:                  "orders-algo",
		algo_advance:                 "algo-advance",
		fills:                        "fills",
		algo_recurring_buy:           "algo-recurring-buy",
		liquidation_warning:          "liquidation-warning",
		adl_warning:                  "adl-warning",
		rfqs:                         "rfqs",
		quotes:                       "quotes",
		sprd_orders:                  "sprd-orders",
		sprd_trades:                  "sprd-trades",
		deposit_info:                 "deposit-info",
		withdrawal_info:              "withdrawal-info",
		grid_orders_spot:             "grid-orders-spot",
		grid_orders_contract:         "grid-orders-contract",
		grid_positions:               "grid-positions",
		grid_sub_orders:              "grid-sub-orders",
		copytrading_lead_notification: "copytrading-lead-notification",
	},
}
