package contractkcandle

import (
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"

	"github.com/CodeMachine0121/go-trading-mcp/internal/apitool"
)

func TestRegister_NeedsTheRuleForALongSeries(t *testing.T) {
	tests := []struct {
		name      string
		condense  func(content string) string
		isRefused bool
	}{
		{name: "without the rule nothing is offered", condense: nil, isRefused: true},
		{name: "with the rule the tools are offered", condense: func(content string) string { return content }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			register := func() {
				Register(mcp.NewServer(&mcp.Implementation{Name: "connector", Version: "test"}, nil), Deps{
					ToolHandler:           apitool.NewHandler(apitool.NewApiToolUseCase(nil, apitool.WaitLimitsVo{})),
					CondenseKCandleSeries: tt.condense,
				})
			}

			if tt.isRefused {
				assert.PanicsWithValue(t, "contractkcandle: Deps.CondenseKCandleSeries is missing", register)
				return
			}
			assert.NotPanics(t, register)
		})
	}
}
