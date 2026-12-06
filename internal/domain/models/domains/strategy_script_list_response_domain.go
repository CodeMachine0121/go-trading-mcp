package domains

import (
	"bytes"
	"encoding/json"
	"strconv"
)

const strategyScriptSourceHintJson = `"清單已省略策略腳本原始碼，閱讀或修改完整算式請用 trading_get_strategy_script 依 id 讀取"`

// StrategyScriptListResponseDomain is one strategy-script list answer as the trading
// service returned it (`{"mine":[...],"adopted":[...]}`), and condenses it by omitting
// inline script source code so listing many scripts does not flood the assistant's context.
//
// Every item whose "script" field is a non-empty string has that field removed and
// replaced with "scriptOmitted": true and "scriptByteLength", and the top-level object
// carries "scriptSourceHint" pointing at trading_get_strategy_script. All other fields
// pass through verbatim as raw JSON; anything unrecognized or with no non-empty script
// is handed on untouched.
type StrategyScriptListResponseDomain struct {
	content string
}

func NewStrategyScriptListResponseDomain(content string) StrategyScriptListResponseDomain {
	return StrategyScriptListResponseDomain{content: content}
}

// ToCondensedContent returns the strategy-script list with non-empty script bodies
// omitted, or the original content untouched when nothing was omitted or the payload
// is not the expected object shape.
func (strategyScriptListResponseDomain StrategyScriptListResponseDomain) ToCondensedContent() string {
	fields := map[string]json.RawMessage{}
	if decodeError := json.Unmarshal([]byte(strategyScriptListResponseDomain.content), &fields); decodeError != nil || fields == nil {
		return strategyScriptListResponseDomain.content
	}

	isShortened := false
	for _, listName := range []string{"mine", "adopted"} {
		rawItems, hasList := fields[listName]
		if !hasList {
			continue
		}

		items := []json.RawMessage{}
		if decodeError := json.Unmarshal(rawItems, &items); decodeError != nil {
			continue
		}

		listShortened := false
		for itemIndex, rawItem := range items {
			itemFields := map[string]json.RawMessage{}
			if decodeError := json.Unmarshal(rawItem, &itemFields); decodeError != nil || itemFields == nil {
				continue
			}

			rawScript, hasScript := itemFields["script"]
			if !hasScript {
				continue
			}

			scriptSource := ""
			if decodeError := json.Unmarshal(rawScript, &scriptSource); decodeError != nil || len(scriptSource) == 0 {
				continue
			}

			delete(itemFields, "script")
			itemFields["scriptOmitted"] = json.RawMessage("true")
			itemFields["scriptByteLength"] = json.RawMessage(strconv.Itoa(len(scriptSource)))

			itemBuffer := bytes.Buffer{}
			itemBuffer.Grow(len(rawItem))
			itemEncoder := json.NewEncoder(&itemBuffer)
			itemEncoder.SetEscapeHTML(false)
			_ = itemEncoder.Encode(itemFields)

			items[itemIndex] = bytes.TrimSuffix(itemBuffer.Bytes(), []byte{'\n'})
			listShortened = true
		}

		if !listShortened {
			continue
		}

		estimatedListSize := len(items) + 1
		for _, item := range items {
			estimatedListSize += len(item)
		}
		joined := bytes.Buffer{}
		joined.Grow(estimatedListSize)
		joined.WriteByte('[')
		for itemIndex, item := range items {
			if itemIndex > 0 {
				joined.WriteByte(',')
			}
			joined.Write(item)
		}
		joined.WriteByte(']')

		fields[listName] = joined.Bytes()
		isShortened = true
	}

	if !isShortened {
		return strategyScriptListResponseDomain.content
	}

	fields["scriptSourceHint"] = json.RawMessage(strategyScriptSourceHintJson)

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
