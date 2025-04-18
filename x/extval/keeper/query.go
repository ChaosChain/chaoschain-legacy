package keeper

import (
	"github.com/chaoschain/chaos-exec/x/extval/types"
)

var _ types.QueryServer = Keeper{}
