package app

import (
	"testing"
	"time"

	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	"github.com/cosmos/cosmos-sdk/baseapp"
	sdk "github.com/cosmos/cosmos-sdk/types"
	govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"

	derikeeper "github.com/decentralized-rights-protocol/drp/chain/x/deri/keeper"
	deritypes "github.com/decentralized-rights-protocol/drp/chain/x/deri/types"
)

// TestDeriGovernanceMintLifecycle proves that $DeRi minting executes only
// through the governance proposal cycle and that balances, total supply, and
// audit history persist through the real application.
func TestDeriGovernanceMintLifecycle(t *testing.T) {
	app, addr, priv, enc, bondDenom := setupEvidenceApp(t)
	govModAddr := app.DeriKeeper.GetAuthority()

	beginBlockAt(app, 1, time.Unix(2, 0).UTC())

	directMint := deritypes.NewMsgMint(addr.String(), "1000000", "self reward", addr.String())
	res := signAndDeliver(t, app, enc, []sdk.Msg{directMint}, priv, addr)
	requireTxFailure(t, res, "direct non-governance mint")
	app.EndBlock(abciEndBlock(1))
	app.Commit()

	mintMsg := deritypes.NewMsgMint(addr.String(), "1000000", "contribution reward", govModAddr)
	if err := mintMsg.ValidateBasic(); err != nil {
		t.Fatal(err)
	}

	ctx := app.NewUncachedContext(false, cmtproto.Header{ChainID: evidenceChainID, Height: 1})
	proposal, err := app.GovKeeper.SubmitProposal(ctx, []sdk.Msg{mintMsg}, "", "Mint DeRi rewards", "Mint contribution rewards", addr)
	if err != nil {
		t.Fatalf("submit proposal: %v", err)
	}
	if _, err := app.GovKeeper.AddDeposit(ctx, proposal.Id, addr, sdk.NewCoins(sdk.NewInt64Coin(bondDenom, 1))); err != nil {
		t.Fatalf("add deposit: %v", err)
	}
	app.GovKeeper.ActivateVotingPeriod(ctx, proposal)
	if err := app.GovKeeper.AddVote(ctx, proposal.Id, addr, govv1.NewNonSplitVoteOption(govv1.OptionYes), ""); err != nil {
		t.Fatalf("add vote: %v", err)
	}

	beginBlockAt(app, 2, time.Unix(10, 0).UTC())
	app.EndBlock(abciEndBlock(2))
	app.Commit()

	ctx = app.NewUncachedContext(false, cmtproto.Header{ChainID: evidenceChainID, Height: 2})
	balance := app.DeriKeeper.GetBalance(ctx, addr)
	if !balance.Equal(sdk.NewInt(1000000)) {
		t.Fatalf("unexpected balance after governance mint: %s", balance)
	}
	if supply := app.DeriKeeper.GetTotalSupply(ctx); !supply.Equal(sdk.NewInt(1000000)) {
		t.Fatalf("unexpected total supply after governance mint: %s", supply)
	}

	beginBlockAt(app, 3, time.Unix(11, 0).UTC())
	burnMsg := deritypes.NewMsgBurn(addr.String(), "400000", "convert to rights credits")
	if err := burnMsg.ValidateBasic(); err != nil {
		t.Fatal(err)
	}
	res = signAndDeliver(t, app, enc, []sdk.Msg{burnMsg}, priv, addr)
	requireTxSuccess(t, res, "self burn")
	app.EndBlock(abciEndBlock(3))
	app.Commit()

	ctx = app.NewUncachedContext(false, cmtproto.Header{ChainID: evidenceChainID, Height: 3})
	if balance := app.DeriKeeper.GetBalance(ctx, addr); !balance.Equal(sdk.NewInt(600000)) {
		t.Fatalf("unexpected balance after burn: %s", balance)
	}
	if supply := app.DeriKeeper.GetTotalSupply(ctx); !supply.Equal(sdk.NewInt(600000)) {
		t.Fatalf("unexpected total supply after burn: %s", supply)
	}

	burnCount := 0
	app.DeriKeeper.IterateBurnHistory(ctx, func(record deritypes.BurnRecord) bool {
		burnCount++
		return false
	})
	if burnCount != 1 {
		t.Fatalf("expected 1 persisted burn record, got %d", burnCount)
	}
}

// TestDeriQueryEndpoints verifies the gRPC query services are reachable with
// real store-backed responses.
func TestDeriQueryEndpoints(t *testing.T) {
	app, addr, priv, enc, _ := setupEvidenceApp(t)

	beginBlockAt(app, 1, time.Unix(2, 0).UTC())
	msg := deritypes.NewMsgBurn(addr.String(), "1", "bootstrap")
	res := signAndDeliver(t, app, enc, []sdk.Msg{msg}, priv, addr)
	requireTxFailure(t, res, "burn without balance")
	app.EndBlock(abciEndBlock(1))
	app.Commit()

	ctx := app.NewUncachedContext(false, cmtproto.Header{ChainID: evidenceChainID, Height: 1})
	_ = app.DeriKeeper.SetBalance(ctx, addr, sdk.NewInt(42))
	_ = app.DeriKeeper.SetTotalSupply(ctx, sdk.NewInt(42))

	queryHelper := baseapp.NewQueryServerTestHelper(ctx, app.interfaceRegistry)
	deritypes.RegisterQueryServer(queryHelper, derikeeper.NewQueryServerImpl(app.DeriKeeper))
	q := deritypes.NewQueryClient(queryHelper)
	balanceRes, err := q.Balance(sdk.WrapSDKContext(ctx), &deritypes.QueryBalanceRequest{Address: addr.String()})
	if err != nil {
		t.Fatalf("balance query: %v", err)
	}
	if balanceRes.Balance != "42" {
		t.Fatalf("unexpected queried balance: %s", balanceRes.Balance)
	}
	supplyRes, err := q.TotalSupply(sdk.WrapSDKContext(ctx), &deritypes.QueryTotalSupplyRequest{})
	if err != nil {
		t.Fatalf("total supply query: %v", err)
	}
	if supplyRes.TotalSupply != "42" {
		t.Fatalf("unexpected queried total supply: %s", supplyRes.TotalSupply)
	}
	paramsRes, err := q.Params(sdk.WrapSDKContext(ctx), &deritypes.QueryParamsRequest{})
	if err != nil {
		t.Fatalf("params query: %v", err)
	}
	if paramsRes.Params.Denom != deritypes.DeRiDenom {
		t.Fatalf("unexpected queried denom: %s", paramsRes.Params.Denom)
	}
}
