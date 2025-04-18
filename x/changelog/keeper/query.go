package keeper

import (
	"github.com/chaoschain/chaos-exec/x/changelog/types"
)

var _ types.QueryServer = Keeper{}
