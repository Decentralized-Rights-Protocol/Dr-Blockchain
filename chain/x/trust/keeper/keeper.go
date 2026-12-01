// Package keeper implements the trust module state management.
package keeper

import (
	"encoding/json"
	"fmt"

	"github.com/cosmos/cosmos-sdk/codec"
	"github.com/cosmos/cosmos-sdk/store/prefix"
	storetypes "github.com/cosmos/cosmos-sdk/store/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/query"

	"github.com/decentralized-rights-protocol/drp/chain/x/trust/types"
)

type Keeper struct {
	cdc       codec.BinaryCodec
	storeKey  storetypes.StoreKey
	authority string
}

// NewKeeper creates a new trust keeper. authority is the governance module
// account address; only that account may update trust state.
func NewKeeper(cdc codec.BinaryCodec, storeKey storetypes.StoreKey, authority string) Keeper {
	return Keeper{cdc: cdc, storeKey: storeKey, authority: authority}
}

// GetAuthority returns the governance module account address.
func (k Keeper) GetAuthority() string { return k.authority }

// ─── Params ──────────────────────────────────────────────────────────────────

// SetParams persists module parameters.
func (k Keeper) SetParams(ctx sdk.Context, p types.Params) error {
	if p.MaxActivityRefs == 0 {
		return types.ErrActivityRefLimit.Wrap("max_activity_refs must be positive")
	}
	store := ctx.KVStore(k.storeKey)
	bz, err := json.Marshal(p)
	if err != nil {
		return err
	}
	store.Set(types.ParamsKey(), bz)
	return nil
}

// GetParams returns the persisted params, falling back to defaults when the
// module store has none (fresh chains, pre-params state).
func (k Keeper) GetParams(ctx sdk.Context) types.Params {
	store := ctx.KVStore(k.storeKey)
	bz := store.Get(types.ParamsKey())
	if bz == nil {
		return types.DefaultParams()
	}
	var p types.Params
	if err := json.Unmarshal(bz, &p); err != nil {
		panic(fmt.Sprintf("trust keeper: corrupt params: %v", err))
	}
	return p
}

func (k Keeper) SetTrustState(ctx sdk.Context, ts types.TrustState) {
	store := ctx.KVStore(k.storeKey)
	bz, err := json.Marshal(ts)
	if err != nil {
		panic(fmt.Sprintf("trust keeper: marshal error: %v", err))
	}
	store.Set(types.TrustStateKey(ts.Address), bz)
}

func (k Keeper) GetTrustState(ctx sdk.Context, address string) (types.TrustState, bool) {
	store := ctx.KVStore(k.storeKey)
	bz := store.Get(types.TrustStateKey(address))
	if bz == nil {
		return types.TrustState{}, false
	}
	var ts types.TrustState
	if err := json.Unmarshal(bz, &ts); err != nil {
		panic(fmt.Sprintf("trust keeper: unmarshal error: %v", err))
	}
	return ts, true
}

// HasTrustState reports whether a trust state exists for the address.
func (k Keeper) HasTrustState(ctx sdk.Context, address string) bool {
	return ctx.KVStore(k.storeKey).Has(types.TrustStateKey(address))
}

func (k Keeper) GetAllTrustStates(ctx sdk.Context) []types.TrustState {
	store := ctx.KVStore(k.storeKey)
	it := sdk.KVStorePrefixIterator(store, types.KeyPrefixTrustState)
	defer it.Close()
	var states []types.TrustState
	for ; it.Valid(); it.Next() {
		var ts types.TrustState
		if err := json.Unmarshal(it.Value(), &ts); err != nil {
			panic(fmt.Sprintf("trust keeper: corrupt store: %v", err))
		}
		states = append(states, ts)
	}
	return states
}

// ListTrustStates returns one page of trust states ordered by address.
func (k Keeper) ListTrustStates(ctx sdk.Context, pageRequest *query.PageRequest) ([]types.TrustState, *query.PageResponse, error) {
	store := prefix.NewStore(ctx.KVStore(k.storeKey), types.KeyPrefixTrustState)
	var states []types.TrustState
	pageResp, err := query.Paginate(store, pageRequest, func(_ []byte, value []byte) error {
		var ts types.TrustState
		if err := json.Unmarshal(value, &ts); err != nil {
			panic(fmt.Sprintf("trust keeper: corrupt store: %v", err))
		}
		states = append(states, ts)
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return states, pageResp, nil
}

// InitGenesis loads the module state from a genesis state. Inconsistent
// genesis data (duplicate addresses) aborts initialization.
func (k Keeper) InitGenesis(ctx sdk.Context, gs types.GenesisState) {
	if err := k.SetParams(ctx, gs.Params); err != nil {
		panic(err)
	}
	for _, ts := range gs.TrustStates {
		if k.HasTrustState(ctx, ts.Address) {
			panic(fmt.Sprintf("trust keeper: duplicate address %s in genesis", ts.Address))
		}
		k.SetTrustState(ctx, ts)
	}
}

// ExportGenesis exports the module state for genesis serialisation.
func (k Keeper) ExportGenesis(ctx sdk.Context) *types.GenesisState {
	return &types.GenesisState{
		Params:      k.GetParams(ctx),
		TrustStates: k.GetAllTrustStates(ctx),
	}
}
