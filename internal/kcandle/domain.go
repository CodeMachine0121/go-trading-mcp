package kcandle

import (
	"github.com/CodeMachine0121/go-trading-mcp/internal/utilities/rawjson"
)

const (
	// condensedKCandleLimit is how many of the latest K candles of one series are kept.
	condensedKCandleLimit = 200
	condensedKCandleHint  = "K 線序列超過 200 根，僅保留最新 200 根；需要更早區間請縮小 startTime／endTime 或改用較粗的 interval"
)

// KCandleSeriesResponseDomain is one series of K candles as the trading service answered it, earliest first, of spot or
// of a contract. A long one keeps its latest candles as they were written, and says how many there were.
type KCandleSeriesResponseDomain struct {
	content string
}

// NewKCandleSeriesResponseDomain takes any successful answer; Condense finds out whether it is a series.
func NewKCandleSeriesResponseDomain(content string) KCandleSeriesResponseDomain {
	return KCandleSeriesResponseDomain{content: content}
}

// Condense hands on a short series, and anything that is not a series, as it arrived.
func (k KCandleSeriesResponseDomain) Condense() string {
	series, isObject := rawjson.ParseObject([]byte(k.content))
	if !isObject {
		return k.content
	}

	candles, isList := rawjson.ParseList(series["kCandles"])
	if !isList || len(candles) <= condensedKCandleLimit {
		return k.content
	}

	series["kCandles"] = candles.Last(condensedKCandleLimit).Encode()
	series["kCandleTotalCount"] = rawjson.Count(len(candles))
	series["kCandleReturnedCount"] = rawjson.Count(condensedKCandleLimit)
	series["kCandlesTruncated"] = rawjson.Encode(true)
	series["hint"] = rawjson.Text(condensedKCandleHint)

	return string(series.Encode())
}
