package keeper

import (
	"fmt"

	"github.com/cometbft/cometbft/libs/log"
	"github.com/cosmos/cosmos-sdk/codec"
	"github.com/cosmos/cosmos-sdk/store/prefix"
	storetypes "github.com/cosmos/cosmos-sdk/store/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/query"

	"github.com/decentralized-rights-protocol/drp/chain/x/deri/types"
)

// Keeper defines the keeper for the deri module
type Keeper struct {
	cdc          codec.BinaryCodec
	storeKey     storetypes.StoreKey
	transientKey storetypes.StoreKey
	authority    string
}

// NewKeeper creates a new Keeper instance
func NewKeeper(cdc codec.BinaryCodec, storeKey, transientKey storetypes.StoreKey, authority string) Keeper {
	return Keeper{cdc: cdc, storeKey: storeKey, transientKey: transientKey, authority: authority}
}

// GetAuthority returns the governance authority address permitted to mint.
func (k Keeper) GetAuthority() string {
	return k.authority
}

// IsAuthorizedMinter authorizes minting exclusively through governance: the
// signer must be the governance module account, which only executes messages
// approved through the v1 proposal cycle. An unset authority fails closed.
func (k Keeper) IsAuthorizedMinter(_ sdk.Context, signer sdk.AccAddress) bool {
	if k.authority == "" || signer.Empty() {
		return false
	}
	return signer.String() == k.authority
}

// Logger returns a module-specific logger
func (k Keeper) Logger(ctx sdk.Context) log.Logger {
	return ctx.Logger().With("module", fmt.Sprintf("x/%s", types.ModuleName))
}

// GetParams returns the current parameters from the store
func (k Keeper) GetParams(ctx sdk.Context) (params types.Params, err error) {
	store := ctx.KVStore(k.storeKey)
	bz := store.Get(types.GetParamsKey())
	if bz == nil {
		return types.DefaultParams(), nil
	}

	if err := k.cdc.Unmarshal(bz, &params); err != nil {
		return params, err
	}
	return params, nil
}

// SetParams sets the parameters in the store
func (k Keeper) SetParams(ctx sdk.Context, params types.Params) error {
	if err := params.Validate(); err != nil {
		return err
	}
	store := ctx.KVStore(k.storeKey)
	bz, err := k.cdc.Marshal(&params)
	if err != nil {
		return err
	}
	store.Set(types.GetParamsKey(), bz)
	return nil
}

// GetBalance returns the $DeRi balance of an account
func (k Keeper) GetBalance(ctx sdk.Context, address sdk.AccAddress) sdk.Int {
	store := ctx.KVStore(k.storeKey)
	bz := store.Get(types.GetBalanceKey(address))
	if bz == nil {
		return sdk.ZeroInt()
	}

	var balance sdk.Int
	if err := balance.Unmarshal(bz); err != nil {
		k.Logger(ctx).Error("failed to unmarshal balance", "error", err)
		return sdk.ZeroInt()
	}
	return balance
}

// SetBalance sets the $DeRi balance of an account
func (k Keeper) SetBalance(ctx sdk.Context, address sdk.AccAddress, amount sdk.Int) error {
	if amount.IsNil() || amount.IsNegative() {
		return fmt.Errorf("balance must be nonnegative")
	}
	store := ctx.KVStore(k.storeKey)
	bz, err := amount.Marshal()
	if err != nil {
		return err
	}
	store.Set(types.GetBalanceKey(address), bz)
	return nil
}

// AddBalance adds to the $DeRi balance of an account
func (k Keeper) AddBalance(ctx sdk.Context, address sdk.AccAddress, amount sdk.Int) error {
	if amount.IsNil() || amount.IsNegative() {
		return fmt.Errorf("amount must be nonnegative")
	}
	balance := k.GetBalance(ctx, address)
	newBalance := balance.Add(amount)
	return k.SetBalance(ctx, address, newBalance)
}

// SubtractBalance subtracts from the $DeRi balance of an account
func (k Keeper) SubtractBalance(ctx sdk.Context, address sdk.AccAddress, amount sdk.Int) error {
	if amount.IsNil() || amount.IsNegative() {
		return fmt.Errorf("amount must be nonnegative")
	}
	balance := k.GetBalance(ctx, address)
	if balance.LT(amount) {
		return fmt.Errorf("insufficient balance: %s < %s", balance, amount)
	}
	newBalance := balance.Sub(amount)
	return k.SetBalance(ctx, address, newBalance)
}

// GetTotalSupply returns the total supply of $DeRi
func (k Keeper) GetTotalSupply(ctx sdk.Context) sdk.Int {
	store := ctx.KVStore(k.storeKey)
	bz := store.Get(types.GetTotalSupplyKey())
	if bz == nil {
		return sdk.ZeroInt()
	}

	var totalSupply sdk.Int
	if err := totalSupply.Unmarshal(bz); err != nil {
		k.Logger(ctx).Error("failed to unmarshal total supply", "error", err)
		return sdk.ZeroInt()
	}
	return totalSupply
}

// SetTotalSupply sets the total supply of $DeRi
func (k Keeper) SetTotalSupply(ctx sdk.Context, amount sdk.Int) error {
	if amount.IsNil() || amount.IsNegative() {
		return fmt.Errorf("supply must be nonnegative")
	}
	store := ctx.KVStore(k.storeKey)
	bz, err := amount.Marshal()
	if err != nil {
		return err
	}
	store.Set(types.GetTotalSupplyKey(), bz)
	return nil
}

// BalanceEntry is the paginated view of one account balance returned by the
// Balances query.
type BalanceEntry struct {
	Address string `json:"address"`
	Amount  string `json:"amount"`
}

// ListBalances returns one page of account balances ordered by address.
func (k Keeper) ListBalances(ctx sdk.Context, pageRequest *query.PageRequest) ([]BalanceEntry, *query.PageResponse, error) {
	store := prefix.NewStore(ctx.KVStore(k.storeKey), types.KeyPrefixBalance)
	var entries []BalanceEntry
	pageResp, err := query.Paginate(store, pageRequest, func(key, value []byte) error {
		var amount sdk.Int
		if err := amount.Unmarshal(value); err != nil {
			panic(fmt.Sprintf("deri keeper: corrupt balance entry: %v", err))
		}
		entries = append(entries, BalanceEntry{
			Address: sdk.AccAddress(key).String(),
			Amount:  amount.String(),
		})
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return entries, pageResp, nil
}

// Mint mints new $DeRi tokens to an account
// This is a controlled operation that respects emission limits
func (k Keeper) Mint(ctx sdk.Context, to sdk.AccAddress, amount sdk.Int, reason string) error {
	if amount.IsNil() || !amount.IsPositive() {
		return fmt.Errorf("mint amount must be positive")
	}
	params, err := k.GetParams(ctx)
	if err != nil {
		return err
	}

	// Check emission limit for the individual mint
	if amount.GT(sdk.NewInt(params.MaxPerBlock)) {
		return types.ErrBlockLimitExceeded
	}
	if err := k.addMintedThisBlock(ctx, amount, params.MaxPerBlock); err != nil {
		return err
	}

	// Add to account balance
	if err := k.AddBalance(ctx, to, amount); err != nil {
		return err
	}

	// Update total supply
	totalSupply := k.GetTotalSupply(ctx)
	newTotalSupply := totalSupply.Add(amount)
	if err := k.SetTotalSupply(ctx, newTotalSupply); err != nil {
		return err
	}

	// Record mint history
	height := ctx.BlockHeight()
	mintRecord := types.MintRecord{
		Height:    height,
		To:        to.String(),
		Amount:    amount.String(),
		Reason:    reason,
		Timestamp: ctx.BlockTime().Unix(),
	}
	k.setMintRecord(ctx, height, to, mintRecord)

	k.Logger(ctx).Info("minted tokens", "to", to, "amount", amount, "reason", reason)
	return nil
}

// Burn burns $DeRi tokens from an account
func (k Keeper) Burn(ctx sdk.Context, from sdk.AccAddress, amount sdk.Int, reason string) error {
	if amount.IsNil() || !amount.IsPositive() {
		return fmt.Errorf("burn amount must be positive")
	}
	if k.GetTotalSupply(ctx).LT(amount) {
		return types.ErrBurnExceedsSupply
	}
	// Subtract from account balance
	if err := k.SubtractBalance(ctx, from, amount); err != nil {
		return err
	}

	// Update total supply
	totalSupply := k.GetTotalSupply(ctx)
	newTotalSupply := totalSupply.Sub(amount)
	if err := k.SetTotalSupply(ctx, newTotalSupply); err != nil {
		return err
	}

	// Record burn history
	height := ctx.BlockHeight()
	burnRecord := types.BurnRecord{
		Height:    height,
		From:      from.String(),
		Amount:    amount.String(),
		Reason:    reason,
		Timestamp: ctx.BlockTime().Unix(),
	}
	k.setBurnRecord(ctx, height, from, burnRecord)

	k.Logger(ctx).Info("burned tokens", "from", from, "amount", amount, "reason", reason)
	return nil
}

// Transfer transfers $DeRi tokens from one account to another
func (k Keeper) Transfer(ctx sdk.Context, from, to sdk.AccAddress, amount sdk.Int) error {
	if amount.IsNil() || !amount.IsPositive() {
		return fmt.Errorf("transfer amount must be positive")
	}
	// Subtract from sender
	if err := k.SubtractBalance(ctx, from, amount); err != nil {
		return err
	}

	// Add to recipient
	if err := k.AddBalance(ctx, to, amount); err != nil {
		return err
	}

	k.Logger(ctx).Info("transferred tokens", "from", from, "to", to, "amount", amount)
	return nil
}

// setMintRecord stores a mint record
func (k Keeper) setMintRecord(ctx sdk.Context, height int64, to sdk.AccAddress, record types.MintRecord) {
	store := ctx.KVStore(k.storeKey)
	bz, err := k.cdc.Marshal(&record)
	if err != nil {
		k.Logger(ctx).Error("failed to marshal mint record", "error", err)
		return
	}
	store.Set(types.GetMintHistoryKey(height, to), bz)
}

// setBurnRecord stores a burn record
func (k Keeper) setBurnRecord(ctx sdk.Context, height int64, from sdk.AccAddress, record types.BurnRecord) {
	store := ctx.KVStore(k.storeKey)
	bz, err := k.cdc.Marshal(&record)
	if err != nil {
		k.Logger(ctx).Error("failed to marshal burn record", "error", err)
		return
	}
	store.Set(types.GetBurnHistoryKey(height, from), bz)
}

// getMintedThisBlock reads the per-block minted amount from the transient store.
func (k Keeper) getMintedThisBlock(ctx sdk.Context) sdk.Int {
	store := ctx.KVStore(k.transientKey)
	bz := store.Get(types.GetBlockMintCountKey())
	if bz == nil {
		return sdk.ZeroInt()
	}
	var total sdk.Int
	if err := total.Unmarshal(bz); err != nil {
		k.Logger(ctx).Error("failed to unmarshal block mint count", "error", err)
		return sdk.ZeroInt()
	}
	return total
}

// addMintedThisBlock accumulates the minted amount for the current block and
// enforces MaxPerBlock across all mints in the block, not just per message.
// The counter lives in the transient store, so a failed DeliverTx rolls it
// back and it resets on every block.
func (k Keeper) addMintedThisBlock(ctx sdk.Context, amount sdk.Int, maxPerBlock int64) error {
	minted := k.getMintedThisBlock(ctx)
	if minted.Add(amount).GT(sdk.NewInt(maxPerBlock)) {
		return types.ErrBlockLimitExceeded
	}
	store := ctx.KVStore(k.transientKey)
	bz, err := minted.Add(amount).Marshal()
	if err != nil {
		return err
	}
	store.Set(types.GetBlockMintCountKey(), bz)
	return nil
}

// CalculateReward calculates a reward using the deterministic formula
func (k Keeper) CalculateReward(
	ctx sdk.Context,
	baseReward, activityScore, verificationConf, reputationMult, networkFactor int64,
) (int64, error) {
	// Use the deterministic calculation from types
	reward := types.CalculateReward(baseReward, activityScore, verificationConf, reputationMult, networkFactor)

	// Validate the reward
	if err := types.ValidateReward(reward); err != nil {
		return 0, err
	}

	// Check against emission limits
	params, err := k.GetParams(ctx)
	if err != nil {
		return 0, err
	}

	if reward > params.MaxPerActivity {
		return params.MaxPerActivity, nil
	}

	return reward, nil
}
