package kcandle

import (
	"github.com/CodeMachine0121/go-trading-mcp/internal/utilities/rawjson"
)

const (
	// condensedKCandleLimit is how many of the latest contiguous K candles an
	// assistant is handed at most for one series query.
	condensedKCandleLimit = 200
	condensedKCandleHint  = "K 線序列超過 200 根，僅保留最新 200 根；需要更早區間請縮小 startTime／endTime 或改用較粗的 interval"
)

// KCandleSeriesResponseDomain is one K-candle series answer (`{"symbol":...,"interval":...,"kCandles":[...]}`)
// returned earliest-first by the trading service. When kCandles exceeds 200 entries, it
// keeps the latest contiguous 200 raw entries verbatim (preserving every decimal and null
// field on both spot and contract candles) and annotates total/returned counts and a hint.
type KCandleSeriesResponseDomain struct {
	content string
}

func NewKCandleSeriesResponseDomain(content string) KCandleSeriesResponseDomain {
	return KCandleSeriesResponseDomain{content: content}
}

// ToCondensedContent returns the series condensed to the latest 200 candles when over
// limit, or the original content untouched otherwise.
func (kCandleSeriesResponseDomain KCandleSeriesResponseDomain) ToCondensedContent() string {
	series, isObject := rawjson.ParseObject([]byte(kCandleSeriesResponseDomain.content))
	if !isObject {
		return kCandleSeriesResponseDomain.content
	}

	candles, isList := rawjson.ParseList(series["kCandles"])
	if !isList || len(candles) <= condensedKCandleLimit {
		return kCandleSeriesResponseDomain.content
	}

	series["kCandles"] = candles.Last(condensedKCandleLimit).Encode()
	series["kCandleTotalCount"] = rawjson.Count(len(candles))
	series["kCandleReturnedCount"] = rawjson.Count(condensedKCandleLimit)
	series["kCandlesTruncated"] = rawjson.Encode(true)
	series["hint"] = rawjson.Text(condensedKCandleHint)

	return string(series.Encode())
}
