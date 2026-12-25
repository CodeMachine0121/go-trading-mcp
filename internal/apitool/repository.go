package apitool

import "context"

//go:generate go tool mockgen -source=repository.go -destination=repository_mock.go -package=apitool -mock_names=IToolRequestProxy=MockToolRequestProxy

// IToolRequestProxy is the one way out for a tool that was called.
//
// How the trading service is spoken to lives behind it, including the tool that stays on the line for a live update
// instead of asking once: that is a wait limit on the request, so the engine has no branch for it.
type IToolRequestProxy interface {
	// Send carries out one request. The error means the trading service gave no answer that can be handed on; a refusal
	// is an answer and comes back as one.
	Send(ctx context.Context, request TradingServiceRequestVo, accessToken string) (TradingServiceResponseVo, error)
}
