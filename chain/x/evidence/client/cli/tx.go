package cli

import (
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/client/tx"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/spf13/cobra"

	"github.com/decentralized-rights-protocol/drp/chain/x/evidence/types"
)

// GetTxCmd returns the evidence transaction subcommands.
func GetTxCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:                        types.ModuleName,
		Short:                      "Evidence commitment transactions",
		DisableFlagParsing:         true,
		SuggestionsMinimumDistance: 2,
		RunE:                       client.ValidateCmd,
	}
	cmd.AddCommand(NewAnchorEvidenceCmd(), NewRevokeEvidenceCmd())
	return cmd
}

// NewAnchorEvidenceCmd anchors an IPFS CID commitment on-chain.
// Raw evidence must already be pinned off-chain; only the CID and hashes
// are submitted.
func NewAnchorEvidenceCmd() *cobra.Command {
	return newTxCmd(
		"anchor [submitter] [cid] [content-hash] [metadata-hash] [evidence-type]",
		"Anchor an evidence commitment (CIDv1 + SHA-256 hashes)",
		5,
		func(args []string) sdk.Msg {
			return types.NewMsgAnchorEvidence(args[0], args[1], args[2], args[3], args[4])
		},
	)
}

// NewRevokeEvidenceCmd revokes an anchored commitment. Only the original
// submitter or a governance-authorised account may revoke.
func NewRevokeEvidenceCmd() *cobra.Command {
	return newTxCmd(
		"revoke [authority] [commitment-id] [reason]",
		"Revoke an evidence commitment",
		3,
		func(args []string) sdk.Msg {
			return types.NewMsgRevokeEvidence(args[0], args[1], args[2])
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
