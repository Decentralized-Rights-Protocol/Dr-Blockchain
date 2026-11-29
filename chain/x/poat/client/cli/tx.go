package cli

import (
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/client/tx"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/spf13/cobra"

	"github.com/decentralized-rights-protocol/drp/chain/x/poat/types"
)

// GetTxCmd returns the PoAT transaction subcommands.
func GetTxCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:                        types.ModuleName,
		Short:                      "Proof-of-Activity transactions",
		DisableFlagParsing:         true,
		SuggestionsMinimumDistance: 2,
		RunE:                       client.ValidateCmd,
	}
	cmd.AddCommand(NewSubmitActivityProofCmd(), NewRevokeActivityProofCmd())
	return cmd
}

// NewSubmitActivityProofCmd anchors an activity proof commitment on-chain.
// Raw activity data must already be pinned off-chain; only the CID and the
// metadata hash are submitted.
func NewSubmitActivityProofCmd() *cobra.Command {
	return newTxCmd(
		"submit [submitter] [commitment-cid] [proof-type] [metadata-hash]",
		"Submit an activity proof commitment (CIDv1 + SHA-256 metadata hash)",
		4,
		func(args []string) sdk.Msg {
			return types.NewMsgSubmitActivityProof(args[0], args[1], args[2], args[3])
		},
	)
}

// NewRevokeActivityProofCmd revokes an activity proof. Only the original
// submitter or a governance-authorised account may revoke.
func NewRevokeActivityProofCmd() *cobra.Command {
	return newTxCmd(
		"revoke [authority] [proof-id] [reason]",
		"Revoke an activity proof",
		3,
		func(args []string) sdk.Msg {
			return types.NewMsgRevokeActivityProof(args[0], args[1], args[2])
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
