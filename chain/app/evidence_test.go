package app

import (
	"encoding/json"
	"testing"
	"time"

	dbm "github.com/cometbft/cometbft-db"
	abci "github.com/cometbft/cometbft/abci/types"
	"github.com/cometbft/cometbft/libs/log"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	cmttypes "github.com/cometbft/cometbft/types"
	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/crypto/keys/ed25519"
	secp256k1 "github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	cryptotypes "github.com/cosmos/cosmos-sdk/crypto/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/tx/signing"
	authsigning "github.com/cosmos/cosmos-sdk/x/auth/signing"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
	govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"

	evidencetypes "github.com/decentralized-rights-protocol/drp/chain/x/evidence/types"
)

const evidenceChainID = "evidence-app-test"

func setupEvidenceApp(t *testing.T) (*DRPApp, sdk.AccAddress, cryptotypes.PrivKey, EncodingConfig, string) {
	t.Helper()
	priv := secp256k1.GenPrivKey()
	addr := sdk.AccAddress(priv.PubKey().Address())

	app := NewDRPApp(log.NewNopLogger(), dbm.NewMemDB(), nil, true, nil, baseapp.SetChainID(evidenceChainID))
	enc := MakeEncodingConfig()

	genesis := app.DefaultGenesis()
	tokens := sdk.DefaultPowerReduction
	validator, err := stakingtypes.NewValidator(sdk.ValAddress(addr), ed25519.GenPrivKey().PubKey(), stakingtypes.Description{Moniker: "evidence-test"})
	if err != nil {
		t.Fatal(err)
	}
	validator.Tokens = tokens
	validator.DelegatorShares = sdk.NewDecFromInt(tokens)
	stakingGenesis := stakingtypes.DefaultGenesisState()
	stakingGenesis.Validators = []stakingtypes.Validator{validator}
	stakingGenesis.Delegations = []stakingtypes.Delegation{stakingtypes.NewDelegation(addr, sdk.ValAddress(addr), validator.DelegatorShares)}
	genesis[stakingtypes.ModuleName] = enc.Marshaler.MustMarshalJSON(stakingGenesis)
	bondDenom := stakingGenesis.Params.BondDenom

	funds := sdk.NewCoins(sdk.NewInt64Coin(bondDenom, 1_000_000))
	bankGenesis := banktypes.DefaultGenesisState()
	bankGenesis.Balances = []banktypes.Balance{
		{Address: addr.String(), Coins: funds},
		{Address: authtypes.NewModuleAddress(stakingtypes.NotBondedPoolName).String(), Coins: sdk.NewCoins(sdk.NewCoin(bondDenom, tokens))},
	}
	bankGenesis.Supply = sdk.NewCoins(sdk.NewCoin(bondDenom, tokens.Add(sdk.NewInt(1_000_000))))
	genesis[banktypes.ModuleName] = enc.Marshaler.MustMarshalJSON(bankGenesis)

	authGenesis := authtypes.DefaultGenesisState()
	account := authtypes.NewBaseAccount(addr, priv.PubKey(), 0, 0)
	accounts, err := authtypes.PackAccounts(authtypes.GenesisAccounts{account})
	if err != nil {
		t.Fatal(err)
	}
	authGenesis.Accounts = accounts
	genesis[authtypes.ModuleName] = enc.Marshaler.MustMarshalJSON(authGenesis)

	govGenesis := govv1.DefaultGenesisState()
	govGenesis.Params = &govv1.Params{
		MinDeposit:             sdk.NewCoins(sdk.NewInt64Coin(bondDenom, 1)),
		MaxDepositPeriod:       durationPtr(time.Second),
		VotingPeriod:           durationPtr(time.Second),
		Quorum:                 "0.000000000000000001",
		Threshold:              "0.000000000000000001",
		VetoThreshold:          "0.334",
		MinInitialDepositRatio: "0",
	}
	genesis[govtypes.ModuleName] = enc.Marshaler.MustMarshalJSON(govGenesis)

	if err := ModuleBasics.ValidateGenesis(enc.Marshaler, enc.TxConfig, genesis); err != nil {
		t.Fatal(err)
	}
	state, err := json.Marshal(genesis)
	if err != nil {
		t.Fatal(err)
	}
	params := cmttypes.DefaultConsensusParams().ToProto()
	app.InitChain(abci.RequestInitChain{
		ChainId: evidenceChainID, InitialHeight: 1, Time: time.Unix(1, 0).UTC(),
		ConsensusParams: &params, AppStateBytes: state,
	})
	return app, addr, priv, enc, bondDenom
}

func signAndDeliver(t *testing.T, app *DRPApp, enc EncodingConfig, msgs []sdk.Msg, priv cryptotypes.PrivKey, addr sdk.AccAddress) abci.ResponseDeliverTx {
	t.Helper()
	ctx := app.NewContext(false, cmtproto.Header{ChainID: evidenceChainID, Height: app.LastBlockHeight() + 1})
	account := app.AccountKeeper.GetAccount(ctx, addr)
	if account == nil {
		t.Fatal("fee payer account not found")
	}

	builder := enc.TxConfig.NewTxBuilder()
	if err := builder.SetMsgs(msgs...); err != nil {
		t.Fatal(err)
	}
	builder.SetGasLimit(300_000)
	builder.SetFeeAmount(sdk.NewCoins(sdk.NewInt64Coin(sdk.DefaultBondDenom, 100)))
	if builder.GetTx().GetFee().AmountOf(sdk.DefaultBondDenom).IsZero() {
		t.Fatal("fee missing")
	}
	signerData := authsigning.SignerData{
		ChainID:       evidenceChainID,
		AccountNumber: account.GetAccountNumber(),
		Sequence:      account.GetSequence(),
	}
	sigData := &signing.SingleSignatureData{SignMode: signing.SignMode_SIGN_MODE_DIRECT}
	builder.SetSignatures(signing.SignatureV2{PubKey: priv.PubKey(), Data: sigData, Sequence: account.GetSequence()})
	signBytes, err := enc.TxConfig.SignModeHandler().GetSignBytes(signing.SignMode_SIGN_MODE_DIRECT, signerData, builder.GetTx())
	if err != nil {
		t.Fatal(err)
	}
	signature, err := priv.Sign(signBytes)
	if err != nil {
		t.Fatal(err)
	}
	sigData.Signature = signature
	builder.SetSignatures(signing.SignatureV2{PubKey: priv.PubKey(), Data: sigData, Sequence: account.GetSequence()})

	encoded, err := enc.TxConfig.TxEncoder()(builder.GetTx())
	if err != nil {
		t.Fatal(err)
	}
	return app.DeliverTx(abci.RequestDeliverTx{Tx: encoded})
}

func evidenceAnchorMsg(t *testing.T, submitter, cid string) sdk.Msg {
	t.Helper()
	msg := evidencetypes.NewMsgAnchorEvidence(submitter, cid,
		"b37f2d4fc68b519925916eb219e6d6646614e5f0ba180e72fbbc260f74fc77fd",
		"b37f2d4fc68b519925916eb219e6d6646614e5f0ba180e72fbbc260f74fc77fd",
		"activity")
	if err := msg.ValidateBasic(); err != nil {
		t.Fatal(err)
	}
	return msg
}

func durationPtr(d time.Duration) *time.Duration { return &d }
