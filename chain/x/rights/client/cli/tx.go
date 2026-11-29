package cli

import (
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/client/tx"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/spf13/cobra"

	"github.com/decentralized-rights-protocol/drp/chain/x/rights/types"
)

// GetTxCmd returns the rights transaction subcommands.
func GetTxCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:                        types.ModuleName,
		Short:                      "Rights proposal transactions",
		DisableFlagParsing:         true,
		SuggestionsMinimumDistance: 2,
		RunE:                       client.ValidateCmd,
	}
	cmd.AddCommand(NewSubmitRightsProposalCmd())
	return cmd
}

// NewSubmitRightsProposalCmd registers a rights-focused proposal. Pass "-"
// for evidence-cid and impact-statement when they do not apply.
func NewSubmitRightsProposalCmd() *cobra.Command {
	return newTxCmd(
		"propose [proposer] [title] [description] [rights-category] [evidence-cid] [impact-statement]",
		"Submit a rights proposal (title <= 140 chars, description <= 1000 chars)",
		6,
		func(args []string) sdk.Msg {
			optional := func(v string) string {
				if v == "-" {
					return ""
				}
				return v
			}
			return types.NewMsgSubmitRightsProposal(
				args[0], args[1], args[2], args[3], optional(args[4]), optional(args[5]),
			)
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
