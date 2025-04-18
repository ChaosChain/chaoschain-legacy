package simulation

import (
	"math/rand"

	"github.com/chaoschain/chaos-exec/x/changelog/keeper"
	"github.com/chaoschain/chaos-exec/x/changelog/types"
	"github.com/cosmos/cosmos-sdk/baseapp"
	sdk "github.com/cosmos/cosmos-sdk/types"
	simtypes "github.com/cosmos/cosmos-sdk/types/simulation"
)

func SimulateMsgSendChaosTx(
	ak types.AccountKeeper,
	bk types.BankKeeper,
	k keeper.Keeper,
) simtypes.Operation {
	return func(r *rand.Rand, app *baseapp.BaseApp, ctx sdk.Context, accs []simtypes.Account, chainID string,
	) (simtypes.OperationMsg, []simtypes.FutureOperation, error) {
		simAccount, _ := simtypes.RandomAcc(r, accs)
		msg := &types.MsgSendChaosTx{
			Creator: simAccount.Address.String(),
		}

		// TODO: Handling the SendChaosTx simulation

		return simtypes.NoOpMsg(types.ModuleName, sdk.MsgTypeURL(msg), "SendChaosTx simulation not implemented"), nil, nil
	}
}
