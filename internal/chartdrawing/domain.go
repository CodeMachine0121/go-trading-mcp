package chartdrawing

import (
	"encoding/json"

	"github.com/CodeMachine0121/go-trading-mcp/internal/utilities/rawjson"
)

const (
	// condensedBrushAnchorLimit is how many anchors of one freehand brush stroke are kept.
	condensedBrushAnchorLimit = 20
)

// ChartDrawingBoardResponseDomain is one chart drawing board as the trading service answered it. A long brush stroke
// keeps anchors at even distances, always both ends, and says how many it had. Everything else stays as it is.
type ChartDrawingBoardResponseDomain struct {
	content string
}

// NewChartDrawingBoardResponseDomain takes any successful answer; Condense finds out whether it is a board.
func NewChartDrawingBoardResponseDomain(content string) ChartDrawingBoardResponseDomain {
	return ChartDrawingBoardResponseDomain{content: content}
}

// Condense hands on a board without a long brush stroke, and anything that is not a board, as it arrived.
func (c ChartDrawingBoardResponseDomain) Condense() string {
	board, isObject := rawjson.ParseObject([]byte(c.content))
	if !isObject {
		return c.content
	}

	// A board without a list of drawings has none here, and stays as it is.
	drawings, _ := rawjson.ParseList(board["drawings"])
	isShortened := false
	for index, drawing := range drawings {
		if sampled, isSampled := (boardDrawing{content: drawing}).Sampled(); isSampled {
			drawings[index] = sampled
			isShortened = true
		}
	}
	if !isShortened {
		return c.content
	}

	board["drawings"] = drawings.Encode()

	return string(board.Encode())
}

// boardDrawing is one drawing of a board, as the trading service wrote it.
type boardDrawing struct {
	content json.RawMessage
}

// Sampled is a brush stroke with fewer anchors and the number it had. False means the drawing stays as it is: it is of
// another kind, or short enough.
func (d boardDrawing) Sampled() (json.RawMessage, bool) {
	drawing, isObject := rawjson.ParseObject(d.content)
	if !isObject {
		return nil, false
	}

	kind := ""
	if err := json.Unmarshal(drawing["kind"], &kind); err != nil || kind != "brush" {
		return nil, false
	}

	anchors, isList := rawjson.ParseList(drawing["anchors"])
	if !isList || len(anchors) <= condensedBrushAnchorLimit {
		return nil, false
	}

	drawing["anchors"] = anchors.Sampled(condensedBrushAnchorLimit).Encode()
	drawing["anchorTotalCount"] = rawjson.Count(len(anchors))

	return drawing.Encode(), true
}
