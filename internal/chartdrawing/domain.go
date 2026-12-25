package chartdrawing

import (
	"encoding/json"

	"github.com/CodeMachine0121/go-trading-mcp/internal/utilities/rawjson"
)

const (
	// condensedBrushAnchorLimit is how many anchor points a freehand brush stroke is
	// sampled down to before handing a chart drawing board to the assistant.
	condensedBrushAnchorLimit = 20
)

// ChartDrawingBoardResponseDomain is one chart drawing board answer as the trading
// service returned it (`{"market":...,"symbol":...,"revision":...,"drawings":[...]}`).
// Any freehand "brush" drawing with more than 20 anchors is evenly sampled down to 20
// raw anchors keeping both ends and records "anchorTotalCount" on that drawing; every
// other drawing kind and all metadata pass through untouched.
type ChartDrawingBoardResponseDomain struct {
	content string
}

func NewChartDrawingBoardResponseDomain(content string) ChartDrawingBoardResponseDomain {
	return ChartDrawingBoardResponseDomain{content: content}
}

// ToCondensedContent returns the chart drawing board with oversized brush strokes
// sampled to 20 anchors, or the original content untouched when no brush exceeds the
// limit or the payload is not the expected object shape.
func (chartDrawingBoardResponseDomain ChartDrawingBoardResponseDomain) ToCondensedContent() string {
	board, isObject := rawjson.ParseObject([]byte(chartDrawingBoardResponseDomain.content))
	if !isObject {
		return chartDrawingBoardResponseDomain.content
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
		return chartDrawingBoardResponseDomain.content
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
