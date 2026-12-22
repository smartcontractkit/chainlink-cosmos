package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestChainSetDefaultsDoesNotAliasGlobalDefaults(t *testing.T) {
	var c1, c2 Chain
	c1.SetDefaults()

	*c1.Bech32Prefix = "mutated"
	*c1.BlocksUntilTxTimeout = 999
	*c1.GasToken = "umutated"
	*c1.MaxMsgsPerBatch = 777

	c2.SetDefaults()
	assert.Equal(t, "wasm", *c2.Bech32Prefix)
	assert.Equal(t, int64(30), *c2.BlocksUntilTxTimeout)
	assert.Equal(t, "ucosm", *c2.GasToken)
	assert.Equal(t, int64(100), *c2.MaxMsgsPerBatch)
}
