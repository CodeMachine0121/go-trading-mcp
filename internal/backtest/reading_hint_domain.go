package backtest

import (
	"encoding/json"
)

// How each kind of finished backtest is to be read. What a figure means belongs here and
// not in an ability's description: a description is paid for in every conversation, and
// this only when a result is actually read.
const (
	ordinaryBacktestReadingHint = "先看交易筆數（幾乎沒交易不等於很穩）與 stopLossExitCount；每筆交易的 exitReason 說它怎麼出場，期末未平倉不計入。筆數與勝率讀 summary，不要數明細。填了成本時 totalTransactionCost 是總成本，profit 與勝率都是扣成本後的淨額。\n" +
		"**判斷好壞先看 excessReturn**（totalReturnRate−buyAndHoldTotalReturnRate，-0.05 即落後 5 個百分點），再與兩邊的最大回撤一起讀。買進持有是同標的同期間全押做多抱到最後，付同樣的進場成本與滑點；合約為一倍做多、不計資金費率、不會強平。有 inSample 與 validation 時，只拿 inSample 調參數，只拿 validation 判斷好壞。\n" +
		"sharpeRatio／sortinoRatio／calmarRatio 以完整資金曲線的每日報酬年化（台股 252 天、加密貨幣與合約 365 天，無風險利率 0），不要用精簡後的 equityCurve 自己估，期間很短時不可靠。profitFactor 一筆都沒虧時是 null，costToGrossProfitRatio 價差沒賺時是 null。\n" +
		"**null 是不適用，不是 0**；整個欄位不存在表示當時還沒算，要比較就重跑。"

	// contractBacktestReadingHint follows the ordinary one, never stands alone.
	contractBacktestReadingHint = "\n" +
		"合約必看 liquidationExitCount、totalFundingFee（負為淨收入）、longTradeCount／longWinRate、shortTradeCount／shortWinRate 與 blockedOpeningCount（被交易規格擋下的開倉）。conflictedCandleCount 是買賣條件同時成立的格數。成本照名目收；同一格先算資金費率，再算止損與強平（離進場價近的先到），最後止盈與收盤信號。maintenanceMarginBasis 說明維持保證金的來源與時間。"

	smartDCAReadingHint = "**回覆先講 twr、xirr 與 dcaBaselineComparison**。twr 是扣掉入金影響的報酬率（summary.totalReturnRate 等於它），xirr 是把每筆入金的日期算進去的年化報酬率。**入金不是獲利，不要拿 finalEquity 除以 totalDepositedCapital**。這些比率都是小數，0.02 即 2%；**null 是算不出來，不是 0**。\n" +
		"dcaBaselineComparison 拿「每期第一個交易日就全額買進」來比：costReductionPct 是平均成本便宜多少（負數即較貴），excessShares 是多買到幾股（負數即較少）。excessReturn 是 twr 減買進持有的報酬率。\n" +
		"monthlyStats 只列完整的月份，monthlyWinRate 是其中報酬為正的比例。只買不賣，所以 closedTrades 是空的、winRate 是 null；買進明細在 orders，reason 為 forceDeployAtPeriodEnd 的是期末強制買進。每週入金時 currentMonthRemainingBudget 是當週的預算。"

	// portfolioReadingHint follows the one for how each symbol was traded, never stands alone.
	portfolioReadingHint = "\n" +
		"投資組合的 summary 與 equityCurve 是全部標的合計，買進持有也照權重合計；各標的成績在 symbolResults，totalTradeCount 是全部標的的開倉或買進次數。correlationMatrix 的列與欄照 portfolio.symbols 的順序，越接近 1 越同漲同跌，null 是算不出來。"

	// portfolioSmartDCAReadingHint is for what only a portfolio of Smart DCA leaves empty.
	portfolioSmartDCAReadingHint = "\n" +
		"合計的 dcaBaselineComparison 一定是 null，因為不同標的的股數不能相加：請逐標的讀 symbolResults 裡的那一份。"

	adjustedPriceReadingHint = "\n" +
		"台股的股票分割已還原，**現金股利沒有還原**：除息的跌幅留在每個數字裡，買進持有也一樣。"

	parameterSweepReadingHint = "segments 裡每種數字一張表：列是第一軸取值、欄是第二軸取值，只有一軸時就一列。null 是失敗格，參數值與原因見 failedCells。有 inSample 與 validation 兩組時，**只拿調參段挑參數、只拿驗證段判斷好壞**。系統只交矩陣，不挑最佳一組、不標高原：請描述哪一片附近的數字都還好、哪裡只有單一格突出。矩陣沒有交易明細，要看完整成績單就用那組值單獨回測。缺少買進持有對照三格表示當時還沒算，不是 0。"

	walkForwardValidationReadingHint = "每窗格一列：在調參段挑中的值，與它在緊接的驗證段的表現。**回覆先講 walkForwardEfficiency 與 combinedValidationReturnRate**；「無法計算」照實說，不是 0。"
)

// BacktestReadingHintDomain is one finished backtest result as it is about to be handed on,
// and the choice of how it is to be read.
//
// It is recognised by the shape it has after being laid out, so a matrix or a set of
// windows this connector could not lay out gets no guide describing tables that are not
// there. A new kind of report is one more case in Hint.
type BacktestReadingHintDomain struct {
	content []byte
}

func NewBacktestReadingHintDomain(content []byte) BacktestReadingHintDomain {
	return BacktestReadingHintDomain{content: content}
}

// Hint is how this result is to be read; false means it is not a kind of result this
// connector recognises, and the caller passes it on without a guide.
func (backtestReadingHintDomain BacktestReadingHintDomain) Hint() (string, bool) {
	result := struct {
		WindowCount *int                       `json:"windowCount"`
		Segments    map[string]json.RawMessage `json:"segments"`
		// Only an accumulating backtest reports a time-weighted return, and only a portfolio one result per symbol.
		TimeWeightedReturn json.RawMessage            `json:"twr"`
		SymbolResults      json.RawMessage            `json:"symbolResults"`
		Summary            map[string]json.RawMessage `json:"summary"`
	}{}
	if json.Unmarshal(backtestReadingHintDomain.content, &result) != nil {
		return "", false
	}

	isSmartDCA, isPortfolio := result.TimeWeightedReturn != nil, result.SymbolResults != nil
	switch {
	case result.WindowCount != nil:
		return walkForwardValidationReadingHint, true
	case result.Segments != nil:
		return parameterSweepReadingHint, true
	case isSmartDCA && isPortfolio:
		return smartDCAReadingHint + portfolioReadingHint + portfolioSmartDCAReadingHint + adjustedPriceReadingHint, true
	case isSmartDCA:
		return smartDCAReadingHint + adjustedPriceReadingHint, true
	case isPortfolio:
		return ordinaryBacktestReadingHint + portfolioReadingHint + adjustedPriceReadingHint, true
	case result.Summary == nil:
		return "", false
	}

	// Only a contract account can be liquidated, so only its report card counts it.
	if _, isContract := result.Summary["liquidationExitCount"]; isContract {
		return ordinaryBacktestReadingHint + contractBacktestReadingHint, true
	}

	return ordinaryBacktestReadingHint, true
}
