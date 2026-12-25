package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// baselineCeiling is lowered in every commit that removes entries, and never raised.
const baselineCeiling = 16

func TestBaselineExceptions_OnlyGetFewer(t *testing.T) {
	assert.LessOrEqual(t, len(baselineExceptions), baselineCeiling)
}
