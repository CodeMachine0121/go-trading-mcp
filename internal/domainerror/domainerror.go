package domainerror

import "errors"

// ErrTradingServiceUnreachable means the trading service gave no answer that can be used. It is kept apart from a
// refusal, because sending the same thing again later helps and changing it does not.
var ErrTradingServiceUnreachable = errors.New("連不到交易服務")

// ErrTradingServiceAnswerTooLarge means the answer is larger than this connector reads. Cut short, it would be broken
// JSON that reads as a success. The trading service has already done its work, so the text must not invite the
// assistant to send the request again.
var ErrTradingServiceAnswerTooLarge = errors.New("交易服務的回答太大，外掛沒有轉交。交易服務已經處理了這次請求，請勿直接原樣重送；請縮小範圍後再決定下一步")

// ErrTradingServiceTimedOut means no finished answer came within the wait limit. It is kept apart from
// ErrTradingServiceUnreachable, because the trading service may still be working on the request or have changed
// something: sending it again could do the work twice.
var ErrTradingServiceTimedOut = errors.New("等待交易服務回覆逾時。交易服務可能仍在處理中，請勿直接原樣重送；請先確認目前狀態或縮小範圍後再決定下一步")
