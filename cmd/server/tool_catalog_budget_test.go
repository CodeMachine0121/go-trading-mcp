package main

import (
	"context"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The budget every conversation pays before it starts. When something does not fit, move
// it as the README's 「說明要寫在哪裡」 says; do not raise a limit.
const (
	maximumRawToolsListBytes     = 96 * 1024
	maximumGzipToolsListBytes    = 24 * 1024
	maximumSingleToolBytes       = 5 * 1024
	maximumInstructionCharacters = 2048
	maximumReadingHintCharacters = 1000

	// A sentence this long on more than two abilities belongs in the instructions.
	longSentenceCharacters          = 30
	maximumAbilitiesPerLongSentence = 2
)

// listedTools is the catalogue exactly as a connected assistant receives it.
func listedTools(t *testing.T) *mcp.ListToolsResult {
	t.Helper()

	server := buildMcpServer(ApplicationConfig{
		LiveUpdateWaitLimit:              10 * time.Second,
		TradingServiceLongRequestTimeout: 210 * time.Second,
		TradingServiceReplayTimeout:      300 * time.Second,
	}, nil)

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	serverSession, connectServerError := server.Connect(context.Background(), serverTransport, nil)
	require.NoError(t, connectServerError)
	t.Cleanup(func() { _ = serverSession.Close() })

	clientSession, connectClientError := mcp.NewClient(
		&mcp.Implementation{Name: "budget-check", Version: "test"}, nil).
		Connect(context.Background(), clientTransport, nil)
	require.NoError(t, connectClientError)
	t.Cleanup(func() { _ = clientSession.Close() })

	listed, listError := clientSession.ListTools(context.Background(), nil)
	require.NoError(t, listError)

	return listed
}

// approximateTokensOf counts one for each Chinese or full-width character and one for
// every four others. Only good for comparing one catalogue with another.
func approximateTokensOf(text string) int {
	wideCharacters := 0
	for _, character := range text {
		if character >= 0x2E80 {
			wideCharacters++
		}
	}

	return wideCharacters + (utf8.RuneCountInString(text)-wideCharacters)/4
}

func TestNoLongSentenceIsRepeatedAcrossAbilities(t *testing.T) {
	abilityNamesBySentence := map[string][]string{}
	for _, definition := range everyDefinition() {
		sentences := map[string]bool{}
		for _, sentence := range strings.FieldsFunc(definition.Description, func(character rune) bool {
			return strings.ContainsRune("。；\n", character)
		}) {
			sentences[strings.TrimSpace(sentence)] = true
		}
		for sentence := range sentences {
			abilityNamesBySentence[sentence] = append(abilityNamesBySentence[sentence], definition.Name)
		}
	}

	for sentence, abilityNames := range abilityNamesBySentence {
		if utf8.RuneCountInString(sentence) < longSentenceCharacters {
			continue
		}
		assert.LessOrEqualf(t, len(abilityNames), maximumAbilitiesPerLongSentence,
			"這一句寫在太多能力上，搬進系統說明：「%s」 %v", sentence, abilityNames)
	}
}
