package strategyscript

import (
	"encoding/json"

	"github.com/CodeMachine0121/go-trading-mcp/internal/utilities/rawjson"
)

const strategyScriptSourceHint = "清單已省略策略腳本原始碼，閱讀或修改完整算式請用 trading_get_strategy_script 依 id 讀取"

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
	lists, isObject := rawjson.ParseObject([]byte(strategyScriptListResponseDomain.content))
	if !isObject {
		return strategyScriptListResponseDomain.content
	}

	isShortened := false
	for _, listName := range []string{"mine", "adopted"} {
		// A list that is missing or not a list has no entries here, and stays as it is.
		entries, _ := rawjson.ParseList(lists[listName])
		isListShortened := false
		for index, entry := range entries {
			if withoutSource, hadSource := (scriptEntry{content: entry}).WithoutSource(); hadSource {
				entries[index] = withoutSource
				isListShortened = true
			}
		}
		if isListShortened {
			lists[listName] = entries.Encode()
			isShortened = true
		}
	}
	if !isShortened {
		return strategyScriptListResponseDomain.content
	}

	lists["scriptSourceHint"] = rawjson.Text(strategyScriptSourceHint)

	return string(lists.Encode())
}

// scriptEntry is one strategy script of a list, as the trading service wrote it.
type scriptEntry struct {
	content json.RawMessage
}

// WithoutSource is the entry with the length of its source in place of the source. False means there is no source in it
// to leave out.
func (e scriptEntry) WithoutSource() (json.RawMessage, bool) {
	entry, isObject := rawjson.ParseObject(e.content)
	if !isObject {
		return nil, false
	}

	source := ""
	if err := json.Unmarshal(entry["script"], &source); err != nil || source == "" {
		return nil, false
	}

	delete(entry, "script")
	entry["scriptOmitted"] = rawjson.Encode(true)
	entry["scriptByteLength"] = rawjson.Count(len(source))

	return entry.Encode(), true
}
