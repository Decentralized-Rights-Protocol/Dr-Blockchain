// Package keeper implements the rights module state management.
package keeper

import (
	"encoding/binary"
	"encoding/json"
	"fmt"

	"github.com/cosmos/cosmos-sdk/codec"
	"github.com/cosmos/cosmos-sdk/store/prefix"
	storetypes "github.com/cosmos/cosmos-sdk/store/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/query"

	"github.com/decentralized-rights-protocol/drp/chain/x/rights/types"
)

var nextIDKey = []byte("nextProposalID")

type Keeper struct {
	cdc      codec.BinaryCodec
	storeKey storetypes.StoreKey
}

func NewKeeper(cdc codec.BinaryCodec, storeKey storetypes.StoreKey) Keeper {
	return Keeper{cdc: cdc, storeKey: storeKey}
}

// ─── Params ──────────────────────────────────────────────────────────────────

// SetParams persists module parameters.
func (k Keeper) SetParams(ctx sdk.Context, p types.Params) error {
	if p.VotingPeriodSeconds <= 0 {
		return fmt.Errorf("rights: voting_period_seconds must be positive")
	}
	if p.MinDeposit == 0 {
		return fmt.Errorf("rights: min_deposit must be positive")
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
		panic(fmt.Sprintf("rights keeper: corrupt params: %v", err))
	}
	return p
}

// ─── Genesis support ─────────────────────────────────────────────────────────

func (k Keeper) SetProposal(ctx sdk.Context, p types.RightsProposal) {
	store := ctx.KVStore(k.storeKey)
	bz, err := json.Marshal(p)
	if err != nil {
		panic(fmt.Sprintf("rights keeper: marshal error: %v", err))
	}
	store.Set(types.ProposalKey(p.ID), bz)
}

func (k Keeper) GetProposal(ctx sdk.Context, id uint64) (types.RightsProposal, bool) {
	store := ctx.KVStore(k.storeKey)
	bz := store.Get(types.ProposalKey(id))
	if bz == nil {
		return types.RightsProposal{}, false
	}
	var p types.RightsProposal
	if err := json.Unmarshal(bz, &p); err != nil {
		panic(fmt.Sprintf("rights keeper: unmarshal error: %v", err))
	}
	return p, true
}

func (k Keeper) NextProposalID(ctx sdk.Context) uint64 {
	store := ctx.KVStore(k.storeKey)
	bz := store.Get(nextIDKey)
	if bz == nil {
		return 1
	}
	return binary.BigEndian.Uint64(bz)
}

func (k Keeper) SetNextProposalID(ctx sdk.Context, id uint64) {
	store := ctx.KVStore(k.storeKey)
	bz := make([]byte, 8)
	binary.BigEndian.PutUint64(bz, id)
	store.Set(nextIDKey, bz)
}

func (k Keeper) GetAllProposals(ctx sdk.Context) []types.RightsProposal {
	store := ctx.KVStore(k.storeKey)
	it := sdk.KVStorePrefixIterator(store, types.KeyPrefixProposal)
	defer it.Close()
	var proposals []types.RightsProposal
	for ; it.Valid(); it.Next() {
		var p types.RightsProposal
		if err := json.Unmarshal(it.Value(), &p); err != nil {
			panic(fmt.Sprintf("rights keeper: corrupt store: %v", err))
		}
		proposals = append(proposals, p)
	}
	return proposals
}

// ListProposals returns one page of rights proposals ordered by proposal ID.
func (k Keeper) ListProposals(ctx sdk.Context, pageRequest *query.PageRequest) ([]types.RightsProposal, *query.PageResponse, error) {
	store := prefix.NewStore(ctx.KVStore(k.storeKey), types.KeyPrefixProposal)
	var proposals []types.RightsProposal
	pageResp, err := query.Paginate(store, pageRequest, func(_ []byte, value []byte) error {
		var p types.RightsProposal
		if err := json.Unmarshal(value, &p); err != nil {
			panic(fmt.Sprintf("rights keeper: corrupt store: %v", err))
		}
		proposals = append(proposals, p)
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return proposals, pageResp, nil
}

// InitGenesis loads the module state from a genesis state.
func (k Keeper) InitGenesis(ctx sdk.Context, gs types.GenesisState) {
	if err := k.SetParams(ctx, gs.Params); err != nil {
		panic(err)
	}
	k.SetNextProposalID(ctx, gs.NextID)
	for _, p := range gs.Proposals {
		k.SetProposal(ctx, p)
	}
}

// ExportGenesis exports the module state for genesis serialisation.
func (k Keeper) ExportGenesis(ctx sdk.Context) *types.GenesisState {
	return &types.GenesisState{
		Params:    k.GetParams(ctx),
		Proposals: k.GetAllProposals(ctx),
		NextID:    k.NextProposalID(ctx),
	}
}
