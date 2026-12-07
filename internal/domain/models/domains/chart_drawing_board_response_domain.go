package domains

import (
	"bytes"
	"encoding/json"
	"strconv"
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
	fields := map[string]json.RawMessage{}
	if decodeError := json.Unmarshal([]byte(chartDrawingBoardResponseDomain.content), &fields); decodeError != nil || fields == nil {
		return chartDrawingBoardResponseDomain.content
	}

	rawDrawings, hasDrawings := fields["drawings"]
	if !hasDrawings {
		return chartDrawingBoardResponseDomain.content
	}

	drawings := []json.RawMessage{}
	if decodeError := json.Unmarshal(rawDrawings, &drawings); decodeError != nil {
		return chartDrawingBoardResponseDomain.content
	}

	isShortened := false
	for drawingIndex, rawDrawing := range drawings {
		drawingFields := map[string]json.RawMessage{}
		if decodeError := json.Unmarshal(rawDrawing, &drawingFields); decodeError != nil || drawingFields == nil {
			continue
		}

		kind := ""
		if decodeError := json.Unmarshal(drawingFields["kind"], &kind); decodeError != nil || kind != "brush" {
			continue
		}

		anchors := []json.RawMessage{}
		if decodeError := json.Unmarshal(drawingFields["anchors"], &anchors); decodeError != nil ||
			len(anchors) <= condensedBrushAnchorLimit {
			continue
		}

		sampledAnchors := make([]json.RawMessage, 0, condensedBrushAnchorLimit)
		lastIndex := len(anchors) - 1
		for sampleIndex := range condensedBrushAnchorLimit {
			sampledAnchors = append(sampledAnchors,
				anchors[sampleIndex*lastIndex/(condensedBrushAnchorLimit-1)])
		}

		estimatedAnchorListSize := len(sampledAnchors) + 1
		for _, anchor := range sampledAnchors {
			estimatedAnchorListSize += len(anchor)
		}
		joinedAnchors := bytes.Buffer{}
		joinedAnchors.Grow(estimatedAnchorListSize)
		joinedAnchors.WriteByte('[')
		for anchorIndex, anchor := range sampledAnchors {
			if anchorIndex > 0 {
				joinedAnchors.WriteByte(',')
			}
			joinedAnchors.Write(anchor)
		}
		joinedAnchors.WriteByte(']')

		drawingFields["anchors"] = joinedAnchors.Bytes()
		drawingFields["anchorTotalCount"] = json.RawMessage(strconv.Itoa(len(anchors)))

		drawingBuffer := bytes.Buffer{}
		drawingBuffer.Grow(estimatedAnchorListSize + 128)
		drawingEncoder := json.NewEncoder(&drawingBuffer)
		drawingEncoder.SetEscapeHTML(false)
		_ = drawingEncoder.Encode(drawingFields)

		drawings[drawingIndex] = bytes.TrimSuffix(drawingBuffer.Bytes(), []byte{'\n'})
		isShortened = true
	}

	if !isShortened {
		return chartDrawingBoardResponseDomain.content
	}

	estimatedDrawingsSize := len(drawings) + 1
	for _, drawing := range drawings {
		estimatedDrawingsSize += len(drawing)
	}
	joinedDrawings := bytes.Buffer{}
	joinedDrawings.Grow(estimatedDrawingsSize)
	joinedDrawings.WriteByte('[')
	for drawingIndex, drawing := range drawings {
		if drawingIndex > 0 {
			joinedDrawings.WriteByte(',')
		}
		joinedDrawings.Write(drawing)
	}
	joinedDrawings.WriteByte(']')

	fields["drawings"] = joinedDrawings.Bytes()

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
