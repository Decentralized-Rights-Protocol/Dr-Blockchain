// Package keeper implements the PoAT module state management.
//
// The keeper only ever stores commitment metadata (CID, hash, status).
// Raw evidence data is stored off-chain in IPFS and referenced by CID.
package keeper

import (
	"encoding/json"
	"fmt"

	"github.com/cosmos/cosmos-sdk/codec"
	"github.com/cosmos/cosmos-sdk/store/prefix"
	storetypes "github.com/cosmos/cosmos-sdk/store/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/query"

	"github.com/decentralized-rights-protocol/drp/chain/x/poat/types"
)

// Keeper manages the PoAT module KV store.
type Keeper struct {
	cdc          codec.BinaryCodec
	storeKey     storetypes.StoreKey
	transientKey storetypes.StoreKey
	authority    string
}

// NewKeeper creates a new PoAT keeper. authority is the governance module
// account address used for governance-authorized revocation.
func NewKeeper(cdc codec.BinaryCodec, storeKey, transientKey storetypes.StoreKey, authority string) Keeper {
	return Keeper{cdc: cdc, storeKey: storeKey, transientKey: transientKey, authority: authority}
}

// GetAuthority returns the address authorized to perform governance actions.
func (k Keeper) GetAuthority() string { return k.authority }

// ─── Params ──────────────────────────────────────────────────────────────────

// SetParams persists module parameters.
func (k Keeper) SetParams(ctx sdk.Context, p types.Params) error {
	if p.MaxProofsPerBlock == 0 {
		return types.ErrBlockLimitExceeded.Wrap("max_proofs_per_block must be positive")
	}
	for _, verifier := range p.AllowedVerifiers {
		if _, err := sdk.AccAddressFromBech32(verifier); err != nil {
			return types.ErrUnauthorized.Wrapf("invalid allowed_verifiers entry %q: %v", verifier, err)
		}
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
		panic(fmt.Sprintf("poat keeper: corrupt params: %v", err))
	}
	return p
}

// ─── Activity Proof CRUD ─────────────────────────────────────────────────────

// SetActivityProof stores an activity proof record and maintains the
// submitter index.
func (k Keeper) SetActivityProof(ctx sdk.Context, proof types.ActivityProof) {
	store := ctx.KVStore(k.storeKey)
	key := types.ActivityProofKey(proof.ID)
	bz, err := json.Marshal(proof)
	if err != nil {
		panic(fmt.Sprintf("poat keeper: failed to marshal proof %s: %v", proof.ID, err))
	}
	store.Set(key, bz)
	store.Set(types.ActivityProofBySubmitterKey(proof.Submitter, proof.ID), []byte{})
}

// GetActivityProof retrieves an activity proof by ID.
// Returns (proof, true) if found, (zero, false) otherwise.
func (k Keeper) GetActivityProof(ctx sdk.Context, proofID string) (types.ActivityProof, bool) {
	store := ctx.KVStore(k.storeKey)
	bz := store.Get(types.ActivityProofKey(proofID))
	if bz == nil {
		return types.ActivityProof{}, false
	}
	var proof types.ActivityProof
	if err := json.Unmarshal(bz, &proof); err != nil {
		panic(fmt.Sprintf("poat keeper: failed to unmarshal proof %s: %v", proofID, err))
	}
	return proof, true
}

// HasActivityProof reports whether a proof with this ID exists.
func (k Keeper) HasActivityProof(ctx sdk.Context, proofID string) bool {
	return ctx.KVStore(k.storeKey).Has(types.ActivityProofKey(proofID))
}

// DeleteActivityProof removes an activity proof record and its submitter
// index entry.
func (k Keeper) DeleteActivityProof(ctx sdk.Context, proofID string) {
	store := ctx.KVStore(k.storeKey)
	proof, found := k.GetActivityProof(ctx, proofID)
	if !found {
		return
	}
	store.Delete(types.ActivityProofKey(proofID))
	store.Delete(types.ActivityProofBySubmitterKey(proof.Submitter, proofID))
}

// GetProofsBySubmitter returns all proofs submitted by an address, ordered
// by proof ID.
func (k Keeper) GetProofsBySubmitter(ctx sdk.Context, submitter string) []types.ActivityProof {
	store := ctx.KVStore(k.storeKey)
	prefix := types.ActivityProofBySubmitterKey(submitter, "")
	it := store.Iterator(prefix, sdk.PrefixEndBytes(prefix))
	defer it.Close()

	var proofs []types.ActivityProof
	for ; it.Valid(); it.Next() {
		proofID := string(it.Key()[len(prefix):])
		if proof, found := k.GetActivityProof(ctx, proofID); found {
			proofs = append(proofs, proof)
		}
	}
	return proofs
}

// GetAllProofs returns all activity proofs for genesis export.
func (k Keeper) GetAllProofs(ctx sdk.Context) []types.ActivityProof {
	store := ctx.KVStore(k.storeKey)
	it := sdk.KVStorePrefixIterator(store, types.KeyPrefixProof)
	defer it.Close()

	var proofs []types.ActivityProof
	for ; it.Valid(); it.Next() {
		var proof types.ActivityProof
		if err := json.Unmarshal(it.Value(), &proof); err != nil {
			panic(fmt.Sprintf("poat keeper: corrupt store entry: %v", err))
		}
		proofs = append(proofs, proof)
	}
	return proofs
}

// ListActivityProofs returns one page of activity proofs. With an empty
// submitter the primary prefix store is paginated directly (offset and key
// pagination both supported); with a submitter the submitter index is
// iterated and paginated in memory, offset-based only.
func (k Keeper) ListActivityProofs(ctx sdk.Context, submitter string, pageRequest *query.PageRequest) ([]types.ActivityProof, *query.PageResponse, error) {
	if submitter == "" {
		store := prefix.NewStore(ctx.KVStore(k.storeKey), types.KeyPrefixProof)
		var proofs []types.ActivityProof
		pageResp, err := query.Paginate(store, pageRequest, func(_ []byte, value []byte) error {
			var proof types.ActivityProof
			if err := json.Unmarshal(value, &proof); err != nil {
				panic(fmt.Sprintf("poat keeper: corrupt store entry: %v", err))
			}
			proofs = append(proofs, proof)
			return nil
		})
		if err != nil {
			return nil, nil, err
		}
		return proofs, pageResp, nil
	}
	return paginateRecords(k.GetProofsBySubmitter(ctx, submitter), pageRequest)
}

// paginateRecords applies offset/limit pagination in memory. Index iteration
// yields no page-token ordering, so key-based requests are rejected and
// clients must page by offset.
func paginateRecords[T any](records []T, pageRequest *query.PageRequest) ([]T, *query.PageResponse, error) {
	if pageRequest == nil {
		pageRequest = &query.PageRequest{}
	}
	if pageRequest.Key != nil {
		return nil, nil, fmt.Errorf("key-based pagination is not supported for filtered queries; use offset pagination")
	}
	if pageRequest.Reverse {
		for i, j := 0, len(records)-1; i < j; i, j = i+1, j-1 {
			records[i], records[j] = records[j], records[i]
		}
	}
	limit := pageRequest.Limit
	if limit == 0 {
		limit = query.DefaultLimit
	}
	total := uint64(len(records))
	offset := pageRequest.Offset
	if offset > total {
		offset = total
	}
	end := offset + limit
	if end > total {
		end = total
	}
	pageResp := &query.PageResponse{}
	if pageRequest.CountTotal {
		pageResp.Total = total
	}
	return records[offset:end], pageResp, nil
}

// CountProofsInBlock increments and returns the number of proofs submitted
// in the current block. The counter lives in the transient store and is
// discarded at commit; a failed DeliverTx rolls back its increment.
func (k Keeper) CountProofsInBlock(ctx sdk.Context) uint64 {
	store := ctx.KVStore(k.transientKey)
	bz := store.Get(types.BlockCountKey())
	var count uint64
	if bz != nil {
		if err := json.Unmarshal(bz, &count); err != nil {
			panic(fmt.Sprintf("poat keeper: corrupt block counter: %v", err))
		}
	}
	count++
	updated, err := json.Marshal(count)
	if err != nil {
		panic(fmt.Sprintf("poat keeper: marshal error: %v", err))
	}
	store.Set(types.BlockCountKey(), updated)
	return count
}

// ─── Genesis support ─────────────────────────────────────────────────────────

// InitGenesis loads the module state from a genesis state. Inconsistent
// genesis data (duplicate proof IDs) aborts initialization.
func (k Keeper) InitGenesis(ctx sdk.Context, gs types.GenesisState) {
	if err := k.SetParams(ctx, gs.Params); err != nil {
		panic(err)
	}
	for _, proof := range gs.Proofs {
		if k.HasActivityProof(ctx, proof.ID) {
			panic(fmt.Sprintf("poat keeper: duplicate proof ID %s in genesis", proof.ID))
		}
		k.SetActivityProof(ctx, proof)
	}
}

// ExportGenesis exports the module state for genesis serialisation.
func (k Keeper) ExportGenesis(ctx sdk.Context) *types.GenesisState {
	return &types.GenesisState{
		Params: k.GetParams(ctx),
		Proofs: k.GetAllProofs(ctx),
	}
}
