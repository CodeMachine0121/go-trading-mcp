package strategyscript

import (
	"encoding/json"

	"github.com/CodeMachine0121/go-trading-mcp/internal/utilities/rawjson"
)

const strategyScriptSourceHint = "清單已省略策略腳本原始碼，閱讀或修改完整算式請用 trading_get_strategy_script 依 id 讀取"

// StrategyScriptListResponseDomain is the strategy scripts of one user, their own and the adopted ones, as the trading
// service answered them. The source of each script is left out in favour of its length, and the answer says which tool
// gives the source.
type StrategyScriptListResponseDomain struct {
	content string
}

// NewStrategyScriptListResponseDomain takes any successful answer; Condense finds out whether it lists scripts.
func NewStrategyScriptListResponseDomain(content string) StrategyScriptListResponseDomain {
	return StrategyScriptListResponseDomain{content: content}
}

// Condense hands on an answer without any source in it, and anything that is not such a list, as it arrived.
func (s StrategyScriptListResponseDomain) Condense() string {
	lists, isObject := rawjson.ParseObject([]byte(s.content))
	if !isObject {
		return s.content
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
		return s.content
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
