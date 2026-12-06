package domains

import (
	"bytes"
	"encoding/json"
	"strconv"
)

const (
	// condensedKCandleLimit is how many of the latest contiguous K candles an
	// assistant is handed at most for one series query.
	condensedKCandleLimit    = 200
	condensedKCandleHintJson = `"K 線序列超過 200 根，僅保留最新 200 根；需要更早區間請縮小 startTime／endTime 或改用較粗的 interval"`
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
	fields := map[string]json.RawMessage{}
	if decodeError := json.Unmarshal([]byte(kCandleSeriesResponseDomain.content), &fields); decodeError != nil || fields == nil {
		return kCandleSeriesResponseDomain.content
	}

	rawCandles, hasCandles := fields["kCandles"]
	if !hasCandles {
		return kCandleSeriesResponseDomain.content
	}

	candles := []json.RawMessage{}
	if decodeError := json.Unmarshal(rawCandles, &candles); decodeError != nil ||
		len(candles) <= condensedKCandleLimit {
		return kCandleSeriesResponseDomain.content
	}

	keptCandles := candles[len(candles)-condensedKCandleLimit:]
	estimatedListSize := len(keptCandles) + 1
	for _, candle := range keptCandles {
		estimatedListSize += len(candle)
	}
	joined := bytes.Buffer{}
	joined.Grow(estimatedListSize)
	joined.WriteByte('[')
	for candleIndex, candle := range keptCandles {
		if candleIndex > 0 {
			joined.WriteByte(',')
		}
		joined.Write(candle)
	}
	joined.WriteByte(']')

	fields["kCandles"] = joined.Bytes()
	fields["kCandleTotalCount"] = json.RawMessage(strconv.Itoa(len(candles)))
	fields["kCandleReturnedCount"] = json.RawMessage(strconv.Itoa(condensedKCandleLimit))
	fields["kCandlesTruncated"] = json.RawMessage("true")
	fields["hint"] = json.RawMessage(condensedKCandleHintJson)

	estimatedObjectSize := 2
	for fieldName, fieldValue := range fields {
		estimatedObjectSize += len(fieldName) + len(fieldValue) + 4
	}
	buffer := bytes.Buffer{}
	buffer.Grow(estimatedObjectSize)
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(fields)

	return string(bytes.TrimSuffix(buffer.Bytes(), []byte{'\n'}))
}
