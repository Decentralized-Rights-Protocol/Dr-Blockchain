package cli

import (
	"strconv"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/client/tx"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/spf13/cobra"

	"github.com/decentralized-rights-protocol/drp/chain/x/trust/types"
)

// GetTxCmd returns the trust transaction subcommands.
func GetTxCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:                        types.ModuleName,
		Short:                      "Trust state transactions",
		DisableFlagParsing:         true,
		SuggestionsMinimumDistance: 2,
		RunE:                       client.ValidateCmd,
	}
	cmd.AddCommand(NewUpdateTrustStateCmd())
	return cmd
}

// NewUpdateTrustStateCmd updates a participant's trust state. Only the
// governance module account is authorized; pass "-" for activity-ref when
// the score change carries no activity reference.
func NewUpdateTrustStateCmd() *cobra.Command {
	return newTxCmd(
		"update [authority] [address] [score-delta] [activity-ref]",
		"Update a participant's trust state (governance authority only)",
		4,
		func(args []string) sdk.Msg {
			delta, err := strconv.ParseInt(args[2], 10, 64)
			if err != nil {
				return types.NewMsgUpdateTrustState(args[0], args[1], 0, "invalid-delta")
			}
			activityRef := args[3]
			if activityRef == "-" {
				activityRef = ""
			}
			return types.NewMsgUpdateTrustState(args[0], args[1], delta, activityRef)
		},
	)
}

func newTxCmd(use, short string, count int, makeMsg func([]string) sdk.Msg) *cobra.Command {
	cmd := &cobra.Command{
		Use:   use,
		Short: short,
		Args:  cobra.ExactArgs(count),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			msg := makeMsg(args)
			if err := msg.ValidateBasic(); err != nil {
				return err
			}
			return tx.GenerateOrBroadcastTxCLI(clientCtx, cmd.Flags(), msg)
		},
	}
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}
