# CLAUDE.md

本檔做兩件事：**告訴你什麼情境該讀 `.claude/rules/` 的哪份規範**，以及**定義 feature 的 SDD agent 團隊流程**。

產品知識不寫在這裡：

- 專案介紹、環境變數、各能力的行為與大小上限：[README.md](README.md)
- 領域詞彙：[.sdd/UL-MAP.md](.sdd/UL-MAP.md)
- 每個 feature 的規格與設計：`.sdd/{yyyy-MM-dd}-{feature-slug}/`
- 審查政策與敏感路徑：[.sdd/REVIEW.md](.sdd/REVIEW.md)

> **程式碼正在從分層搬到 Package-by-Feature，引擎先搬，其他 feature 還沒搬。** 規則寫的是目標。動手前先看架構檔的
> [「遷移狀態」](.claude/rules/architecture/go-package-by-feature.md#遷移狀態)：檔案在舊的資料夾裡，就照那一節的「未搬」欄放檔案、取後綴、寫測試。

## 動工前必讀

任何時候要寫或改程式碼，先讀這三份：

- [.claude/rules/architecture/go-package-by-feature.md](.claude/rules/architecture/go-package-by-feature.md) — 本專案採用的架構與遷移狀態（共用原則見 [architecture.md](.claude/rules/architecture.md)）
- [.claude/rules/naming.md](.claude/rules/naming.md) — 東西該叫什麼名字
- [.claude/rules/code-style.md](.claude/rules/code-style.md) — 程式碼、註解與給人看的文字怎麼寫

整理或搬移既有程式碼時，再讀 [.claude/rules/refactoring.md](.claude/rules/refactoring.md)。

**架構檔對共用規則的覆寫以架構檔為準**（見架構檔的「與共用規則的差異」表）。

## 情境對照表

| 我正在做的事 | 去讀 |
| :--- | :--- |
| 加或改一個能力（名稱、參數、說明、回答） | 架構檔（「加或改一個能力」）；大小上限見 [README.md](README.md) |
| golden 測試失敗 | [testing/go-package-by-feature.md](.claude/rules/testing/go-package-by-feature.md)（「Golden」：重構改到就是程式錯了；有意要改才 `-update`） |
| 交易服務改了 DTO、controller 或 JSON tag | [testing/go-package-by-feature.md](.claude/rules/testing/go-package-by-feature.md)（`tools/backendanswers -check`） |
| 決定一段程式碼要放哪個 feature / 資料夾，或它搬了沒 | [architecture/go-package-by-feature.md](.claude/rules/architecture/go-package-by-feature.md)（遷移狀態、目錄結構） |
| 新增 domain model、DTO、VO | 架構檔、[naming.md](.claude/rules/naming.md) |
| 精簡一種回答，或附上怎麼讀的說明 | 架構檔（規則放該 feature 的 Domain Model；數字以原文轉交） |
| 出現 `private` helper 或只被一處使用的 method | [architecture.md](.claude/rules/architecture.md)（三步搬家 / inline 門檻） |
| function 太長、參數太多、兩處程式碼相同 | [architecture.md](.claude/rules/architecture.md)（最多五件事、相同的程式碼放哪裡） |
| 替 function、是非值取名 | [naming.md](.claude/rules/naming.md)（動詞、名詞與是非值） |
| 想在 model 上開工廠或 `fromXxx` 轉換 | [architecture.md](.claude/rules/architecture.md)（轉換寫在來源的 `ToXxx()`；Go 的 `NewXxx` 是建構子） |
| 想用 `interface` 描述一份資料 | [naming.md](.claude/rules/naming.md)（介面只抽象行為；資料一律 struct） |
| UseCase / Service 要收一組參數 | [naming.md](.claude/rules/naming.md)（封裝成 DTO） |
| 想開 `XxxHelper`、`XxxUtils`、`XxxManager` | [code-style.md](.claude/rules/code-style.md)（原則禁止；不得已才放 `utilities/`） |
| 呼叫交易服務或別的外部服務 | [naming.md](.claude/rules/naming.md)（一律 `Proxy`，介面以能力命名；一個外部資源一個 Proxy） |
| 定義介面 | 架構檔（已搬：消費它的 feature 的 `repository.go`；未搬：`internal/domain/interface/`，一介面一檔） |
| 一個 feature 要用另一個 feature 的能力 | [naming.md](.claude/rules/naming.md)（跨 feature 的消費端介面）；引擎 `*apitool.Handler` 可以直接收 |
| 寫單元測試、需要 mock | [testing.md](.claude/rules/testing.md) → [testing/go-package-by-feature.md](.claude/rules/testing/go-package-by-feature.md)（gomock，`make mock`） |
| 寫驗收測試 | [testing/go-package-by-feature.md](.claude/rules/testing/go-package-by-feature.md)（從外部驅動編譯好的程式） |
| 選型別、宣告變數、包錯誤 | [code-style.md](.claude/rules/code-style.md) |
| 寫註解、錯誤訊息、能力的說明文字 | [code-style.md](.claude/rules/code-style.md) + 架構檔差異表（給人看的用繁體中文，其餘英文） |
| 重構、搬行為、改名字 | [refactoring.md](.claude/rules/refactoring.md)（行為不變、先搬再改名、對外名稱不改） |

完整索引見 [.claude/rules/README.md](.claude/rules/README.md)。

## 不可妥協的幾條

只有架構檔在「與共用規則的差異」表或「遷移狀態」裡**明確寫出**的才可以例外：

1. **依賴方向永遠指向業務核心**，核心不認識 HTTP / MCP / 任何 SDK。
2. **業務行為放 Domain Model**（`Domain` 後綴），資料物件保持乾淨。
3. **行為住在它操作的資料旁邊**——沒有 static helper。
4. **model 內沒有 static 式工廠或轉換**：`a.ToB()`，不是 `NewBFromA(a)`。
5. **`interface` 只抽象行為，不抽象資料**；UseCase 的參數用 DTO。
6. **介面以「能力」命名，不以「供應商」命名。**
7. **外掛不改業務規則，也不改數字**：不計算金額，數字以原文轉交，不經過 `float64`。
8. **測試只驗業務行為**，mock 只用 mocking 套件對介面產生（Phase 7 之前用 gomock），內部邏輯用真實實例。
9. **一個 function 最多五件事，不留只用一次的 `private` method**；行為搬給擁有資料的物件，不是切碎。
10. **重構不改行為**：golden 一個位元組都不變，也不為了通過而改測試的預期值。

規則跟專案現實衝突時，**改規則、進 commit**，不要讓程式碼跟文件漂移。

---

## Feature workflow (SDD agent team)

Work runs as **Cajex agents**: a lead agent spawns its team with `cajex_spawn_agent` and hands off through files and
`cajex_send_message`. Pass a path, never paste a document.

**Every push to `main` deploys to production** (`.github/workflows/ci.yml` builds the image and points the deployment
repository at it). A merge is a release: one pull request at a time, and the deployment is checked before the next one.

### Process tiers

| Tier | When | Process |
|---|---|---|
| **1** | Bug fix or small change: < ~400 changed lines, no Sensitive path (`.sdd/REVIEW.md`), no change to what the assistant sees, no new feature | **One agent**: change + tests, update every SDD doc the change makes wrong, `/review` on the diff, pull request. No new feature folder. |
| **2** | Cross-module feature, security boundary, new or changed tool (name, parameters, description, answer) | **Full SDD** in `.sdd/{yyyy-MM-dd}-{feature-slug}/`: BRIEF → PRD → ARCH, independent AC tests, `/contract` + `/review` by a different model than the author, `/pr-prep`. |

When in doubt, it is Tier 2. A refactor has no new behaviour, so it has no PRD: `BRIEF.md`, and `DESIGN.md` when the plan
needs one, followed by the same independent review.

### Roles (Tier 2)

| Agent | Spawned as | Skills | Owns (writes) | Must not touch |
|---|---|---|---|---|
| main-agent | `new_worktree` from `main` | `/clarify` → `/prd` → `/architecture`, later `/pr-prep` | `BRIEF.md`, `PRD.md`, `ARCH.md`, `PR.md` | source code |
| imple-agent | `role: coder`, `shared_worktree` with main-agent | `/implement` (code-first) → `/improve-codebase`, `/commit` | production code, unit tests, mocks | `test/acceptance/`, SDD docs |
| ac-agent | `role: tester`, `new_worktree` on `<feature branch>-ac` | `/ac-prep` (PREPARE), later `/ac-prep verify` | `test/acceptance/`, `AC-PLAN.md`, `AC-REPORT.md` | production code, unit tests |
| review-agent | `role: reviewer`, shared worktree, `model` ≠ the author's | `/contract` → `/review` | `CONTRACT.md`, `REVIEW-REPORT.md` | any code (read-only) |

The review must run on a **different model from the author** so it is not anchored on the author's reasoning: spawn
review-agent with another `program` and/or `model` (`cajex_list_programs` shows the choices). When neither is possible, the
reviewer runs `/contract` and `/review` in a fresh sub-session with an explicit model override.

### Flow (Tier 2)

1. **main-agent** — `/clarify` → `BRIEF.md`, `/prd` → `PRD.md` (Gherkin AC), `/architecture` → `ARCH.md`.
   **Gate:** the owner approves `PRD.md` and `ARCH.md`; when the owner is away (autonomous run), main-agent approves
   them itself and records every judgement call under **Assumptions** in `BRIEF.md`.
2. **In parallel**, once the gate passes:
   - **imple-agent** — `/implement` in code-first mode, then `/improve-codebase` to refactor the slice. Unit tests stay green; commit per `/commit`.
   - **ac-agent** — `/ac-prep` in PREPARE mode: plans every AC scenario from `PRD.md` in `AC-PLAN.md` and writes acceptance tests against the tools named in `ARCH.md`. It writes from the spec only and does not read the implementation (black-box). PREPARE ends when every test is red because the feature is missing, or its green is explained; none is broken.
3. Once both report done, main-agent brings the tests onto the feature branch and **ac-agent** runs `/ac-prep verify` there: the tests were not bent since PREPARE, and all are green. It writes `AC-REPORT.md` (scenario → pass/fail).
4. **review-agent** — `/contract` first (uses `PRD.md` and `AC-REPORT.md` as evidence), then `/review` (bug + security pass) in a fresh context.
5. **Fix loop** — any Important finding, contract violation, or failing AC goes back to imple-agent as a pointer to the report file. After the fix: ac-agent runs `/ac-prep verify` again, review-agent re-reviews only what changed. **Max 3 rounds**; still failing → stop and report `BLOCKED`.
6. **main-agent** — `/pr-prep` once contract, review and AC are all green on the same HEAD, then rebase on `origin/main`,
   open the pull request with `gh pr create` and wait for green CI.
7. **The lead merges**, after review PASS and green CI, **keeping every commit** (never squash, never force-push `main`).
   No agent runs `gh pr merge`.

This connector reads the API of `go-trading` as it is today. A change it needs there is agreed with that repository first,
and a pull request there that touches a DTO, a controller or a JSON tag is checked with `tools/backendanswers -check`
before it merges.

### Waiting and hand-off

An agent that waits for a teammate **ends its turn** when `cajex_list_agents` shows its own `wake` as `woken`: a request, a
reply to its request or a result report begins its next turn. Otherwise it checks its inbox from time to time. A reply to a
reply wakes nobody: send new work as a request. Every agent ends with `cajex_report_result`: what it did, the file paths,
and anything the lead must decide.

### Escalation rules

- A failing AC test is a code bug by default. If imple-agent believes the **test or the spec** is wrong, it does not edit the test: it raises it to main-agent, who either fixes `PRD.md` (and ac-agent updates the test) or confirms the test.
- Any spec ambiguity found mid-implementation goes to main-agent, not guessed in code. A new business term goes into `.sdd/UL-MAP.md` first, then into code.

### Commits

English Conventional Commits per `/commit`: small, one thing each, every one green.

### Test commands

```bash
go build ./... && go vet ./...     # always
golangci-lint run                  # make lint; formatting and import groups included
go run ./tools/singleuse           # make singleuse; exceptions.go needs the owner, baseline.go may only shrink
make mock                          # after an interface changed; commit the result (CI fails on stale mocks)
make test                          # go test -race ./...
make acceptance                    # builds the connector, starts it and calls it over HTTP; needs only Go
```

CI runs all of these and `govulncheck` on Linux. `tools/backendanswers -check` needs Docker and a checkout of `go-trading`,
so it runs by hand.
