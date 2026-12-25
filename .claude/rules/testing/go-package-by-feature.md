# Testing — Go Package-by-Feature

> 先讀 [../testing.md](../testing.md) 的共用原則。本檔只寫這個架構特有的部分。
> 架構本身見 [../architecture/go-package-by-feature.md](../architecture/go-package-by-feature.md)。

> **程式碼還沒搬。** 未搬的資料夾裡，測試仍放該層的 `tests/`、用外部 `<pkg>_test` package，mock 仍在
> `internal/domain/interface/mocks/`。本檔的檔案擺放只適用於已搬的 feature；其餘規則兩邊都適用。
> 怎麼分辨見架構檔的「遷移狀態」。

## 測試重心

- **重兵部署在 `UseCase` 層**：正常流程（happy path）與邊界錯誤（edge cases）都要測。未搬的資料夾裡，對應的是
  Application 的測試。
- **Domain Model（`domain.go`）直接單元測試**：不需要 mock，給輸入、驗結果。
- 顆粒度是**元件級（component-level）**：
  - 對外依賴（`Repository` / `Proxy`）→ **mock**，模擬各種回應與錯誤。
  - 內部無狀態業務元件 → **真實實例**直接注入。
- 只宣告能力的 feature 測它宣告了什麼：名稱、參數、送出的請求、說明的長度。

## 工具

- 斷言：`github.com/stretchr/testify` 的 `assert` / `require`。
- Mock：`go.uber.org/mock`（gomock），由 `mockgen` 產生，不手改；介面改了就跑 `make mock` 並一起 commit，CI 會檢查。
  **Phase 7 才一次改成 `testify/mock`**，在那之前不要在同一個 repo 混用兩套，也不要在搬移的 PR 裡順手改。
- 寫法：**Table-Driven Tests** + `t.Run()` 子測試。每個子測試自己 new 一份 mock。

## 檔案擺放（已搬的 feature）

| 檔案 | 位置 | 說明 |
| :--- | :--- | :--- |
| 單元測試 `*_test.go` | 同 feature 資料夾，**同一個 package** | 例：`internal/backtest/domain_test.go` |
| Mock `*_mock.go` | 同 feature 資料夾 | 例：`internal/apitool/repository_mock.go`。獨立成檔，給多個測試共用 |
| 整份能力清單的測試 | `cmd/server/*_test.go` | 用真的組裝根：總大小、說明長度、怎麼讀的說明 |
| 驗收測試 | `test/acceptance/`，檔首 `//go:build acceptance` | 從外部驅動編譯好的程式 |

## 兩套測試分開跑

```bash
make test         # 單元測試（含 -race，不含 acceptance tag）
make acceptance   # 驗收測試：編譯外掛、啟動它、透過 HTTP 呼叫；只需要 Go
```

- **開發中只跑相關的測試**；全部的一輪在交出去之前跑一次，CI 會再跑一次。
- 搬移前後用 `go test -list . ./...` 比對測試數量：一個不少才算搬完。

驗收測試的規則：

- **從外部驅動**：`TestMain` 編譯 `./cmd/server` 一次，每個測試啟動自己的一份，透過 HTTP 呼叫，不 import `internal/`。
- 啟動的程式只拿得到測試給的環境變數，工作資料夾是空的，所以開發者的 `.env` 不會混進來。
- **交易服務是外部服務，用 `httptest` 的 server 代替**（`backendStandIn`）。不 mock 自家程式碼。
- 啟動的程式一律在 `t.Cleanup` 收掉，不留殘留程序。

## Golden：助理看到的每一個位元組

`test/acceptance/testdata/` 有四種檔案：

| 資料夾 | 內容 | 怎麼來 |
| :--- | :--- | :--- |
| `golden/catalogue/` | `tools/list`、`initialize` 的本文，以及每個能力送出的請求 | `-update` 寫出 |
| `golden/condenser/` | 每一種回答交給助理時的文字 | `-update` 寫出 |
| `backend/` | 真的交易服務的回答，原始位元組，附 `manifest.json` | `tools/backendanswers` 錄下，**不手改** |
| `edge/` | 小的、手寫的回答，用來測上限與怪形狀 | 手寫 |

- 比對用 `assertGolden`，一個位元組不同就失敗。不解碼、不排版、不補換行。
- **重構的 commit 不會改到 golden。** 改到了，就是程式錯了。
- 沒有測試用到的檔案會讓整套失敗：刪掉一個案例，就把它的檔案一起刪掉。

有意要改時：

1. `go test -tags acceptance ./test/acceptance -run Golden -update`（有設 `CI` 時會被拒絕）。
2. 逐檔看過差異。
3. golden 跟造成它改變的程式放同一個 commit，訊息寫清楚助理現在看到的有什麼不同。

**交易服務的回答變了沒**，fixture 自己看不出來，要對著新的 commit 比：

```bash
go run ./tools/backendanswers -backend ../go-trading -commit <commit> -check   # 只比對
go run ./tools/backendanswers -backend ../go-trading -commit <commit>          # 重新錄
```

它需要 Docker，會自己開一個丟棄式的 PostgreSQL，結束就收掉；交易服務的資料夾只會被讀。交易服務的 PR 只要動到 DTO、controller 或
JSON tag，合併之前就先跑 `-check`。它只在錄製時的 `GOARCH` 上比對，因為不同架構的比率最後幾位可能不同。

## 與共用規則的差異（本架構覆寫）

| 共用規則 | 本架構改成 |
| :--- | :--- |
| 整合 / E2E 測試放 `test/` | 放 `test/acceptance/` 並用 build tag 隔離，與單元測試分開執行 |
| 測試用外部 `<pkg>_test` package（黑箱） | 已搬的 feature：測試與原始碼**同一個 package**，方便直接取用同目錄的 mock。未搬的資料夾維持外部 package |
| mock 用 testify/mock | Phase 7 之前用 gomock，由 `mockgen` 產生。之後改 testify/mock，手動建立的必須嵌入 `mock.Mock`、方法內只呼叫 `m.Called(...)` |

同 package 只是為了方便取用，**仍然只呼叫公開 method、只驗業務結果**，不碰私有欄位。

## 範本

以「精簡機器人的執行紀錄」為例。這是**搬完之後的樣子**，該資料夾現在還不存在。

### `internal/strategybot/domain_test.go`

```go
package strategybot

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStrategyBotRunsDomain_Condense(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{
			name:    "Success: a short list is handed on as it arrived",
			content: `[{"runNumber":1}]`,
			want:    `[{"runNumber":1}]`,
		},
		{
			name:    "Success: an answer that is not a list is handed on as it arrived",
			content: `not a list`,
			want:    `not a list`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, NewStrategyBotRunsDomain(tt.content).Condense())
		})
	}
}
```
