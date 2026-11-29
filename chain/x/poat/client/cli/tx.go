package cli

import (
	"fmt"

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
	cmd.AddCommand(NewSubmitActivityProofCmd(), NewRevokeActivityProofCmd(), NewVerifyActivityProofCmd())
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
		func(args []string) (sdk.Msg, error) {
			return types.NewMsgSubmitActivityProof(args[0], args[1], args[2], args[3]), nil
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
		func(args []string) (sdk.Msg, error) {
			return types.NewMsgRevokeActivityProof(args[0], args[1], args[2]), nil
		},
	)
}

// NewVerifyActivityProofCmd accepts or rejects a pending activity proof.
// Only the governance authority or governance-approved verifiers may verify.
func NewVerifyActivityProofCmd() *cobra.Command {
	return newTxCmd(
		"verify [verifier] [proof-id] [accept|reject] [reason]",
		"Accept or reject a pending activity proof",
		4,
		func(args []string) (sdk.Msg, error) {
			var accept bool
			switch args[2] {
			case "accept":
				accept = true
			case "reject":
				accept = false
			default:
				return nil, fmt.Errorf("decision must be accept or reject, got %q", args[2])
			}
			return types.NewMsgVerifyActivityProof(args[0], args[1], accept, args[3]), nil
		},
	)
}

func newTxCmd(use, short string, count int, makeMsg func([]string) (sdk.Msg, error)) *cobra.Command {
	cmd := &cobra.Command{
		Use:   use,
		Short: short,
		Args:  cobra.ExactArgs(count),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			msg, err := makeMsg(args)
			if err != nil {
				return err
			}
			if err := msg.ValidateBasic(); err != nil {
				return err
			}
			return tx.GenerateOrBroadcastTxCLI(clientCtx, cmd.Flags(), msg)
		},
	}
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}
