package domainerror

import "errors"

// ErrTradingServiceUnreachable is what a trading service that did not answer at all
// gets said about it.
//
// It is kept apart from every refusal on purpose. A refusal means change what you
// sent; this means what you sent never arrived, so sending something different will
// not help and sending the same thing later will. Told as one sentence, an assistant
// spends its retries rewriting a request that was fine.
var ErrTradingServiceUnreachable = errors.New("連不到交易服務")

// ErrTradingServiceAnswerTooLarge is what an answer over the most this connector reads
// gets said about it. Cut short it would be broken JSON that reads as a success.
//
// The trading service has already done what was asked, so this must not read as an
// invitation to send the same thing again.
var ErrTradingServiceAnswerTooLarge = errors.New("交易服務的回答太大，外掛沒有轉交。交易服務已經處理了這次請求，請勿直接原樣重送；請縮小範圍後再決定下一步")

// ErrTradingServiceTimedOut is what an ask that waited past its limit without a
// finished answer gets said about it.
//
// It is kept apart from ErrTradingServiceUnreachable on purpose: unreachable means
// the request never arrived, whereas timed out means the trading service received it
// and may still be running or have already mutated state, so resending verbatim risks
// duplicate work or retry storms.
var ErrTradingServiceTimedOut = errors.New("等待交易服務回覆逾時。交易服務可能仍在處理中，請勿直接原樣重送；請先確認目前狀態或縮小範圍後再決定下一步")
