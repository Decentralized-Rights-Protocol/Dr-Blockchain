package cli

import (
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/client/tx"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/spf13/cobra"

	"github.com/decentralized-rights-protocol/drp/chain/x/post/types"
)

// GetTxCmd returns the PoST transaction subcommands.
func GetTxCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:                        types.ModuleName,
		Short:                      "Proof-of-Status transactions",
		DisableFlagParsing:         true,
		SuggestionsMinimumDistance: 2,
		RunE:                       client.ValidateCmd,
	}
	cmd.AddCommand(NewIssueTrustStatusCmd(), NewRevokeTrustStatusCmd())
	return cmd
}

// NewIssueTrustStatusCmd issues a non-transferable trust status record.
// Pass "-" for basis-cid when no evidence anchor applies.
func NewIssueTrustStatusCmd() *cobra.Command {
	return newTxCmd(
		"issue [issuer] [subject] [status-level] [basis-cid]",
		"Issue a non-transferable trust status record",
		4,
		func(args []string) sdk.Msg {
			basisCID := args[3]
			if basisCID == "-" {
				basisCID = ""
			}
			return types.NewMsgIssueTrustStatus(args[0], args[1], args[2], basisCID)
		},
	)
}

// NewRevokeTrustStatusCmd revokes a status record. Only the original issuer
// or a governance-authorised account may revoke.
func NewRevokeTrustStatusCmd() *cobra.Command {
	return newTxCmd(
		"revoke [authority] [record-id] [reason]",
		"Revoke a trust status record",
		3,
		func(args []string) sdk.Msg {
			return types.NewMsgRevokeTrustStatus(args[0], args[1], args[2])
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
