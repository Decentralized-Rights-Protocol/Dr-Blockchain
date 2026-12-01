// Package keeper implements the DRP evidence module state management.
//
// Key design decisions:
//  1. Only EvidenceCommitment structs (CID + hashes + status) are stored.
//  2. No reference to IPFS node is held here; off-chain services use
//     the DRP_IPFS_API_URL env var to interact with IPFS.
//  3. The keeper exposes a clear "anchor / confirm / revoke" lifecycle.
//  4. Governance-authorized revocation is granted to the governance module
//     account, so revocation is executable through standard governance
//     proposals (the gov module signs executed messages with its own address).
package keeper

import (
	"encoding/json"
	"fmt"

	"github.com/cosmos/cosmos-sdk/codec"
	"github.com/cosmos/cosmos-sdk/store/prefix"
	storetypes "github.com/cosmos/cosmos-sdk/store/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/query"

	"github.com/decentralized-rights-protocol/drp/chain/x/evidence/types"
)

// Keeper manages the DRP evidence module KV store.
type Keeper struct {
	cdc          codec.Codec
	storeKey     storetypes.StoreKey
	transientKey storetypes.StoreKey
	authority    string
}

// NewKeeper creates the evidence keeper. authority is the governance module
// account address and must be set for revocation checks to be meaningful.
func NewKeeper(cdc codec.Codec, storeKey, transientKey storetypes.StoreKey, authority string) Keeper {
	return Keeper{cdc: cdc, storeKey: storeKey, transientKey: transientKey, authority: authority}
}

// GetAuthority returns the address authorized to perform governance actions.
func (k Keeper) GetAuthority() string { return k.authority }

// ── Params ───────────────────────────────────────────────────────────────────

// SetParams persists module parameters.
func (k Keeper) SetParams(ctx sdk.Context, p types.Params) error {
	if p.MaxCommitmentsPerBlock == 0 {
		return types.ErrBlockLimitExceeded.Wrap("max_commitments_per_block must be positive")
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
		panic(fmt.Sprintf("evidence keeper: corrupt params: %v", err))
	}
	return p
}

// ── Commitment lifecycle ─────────────────────────────────────────────────────

// HasCommitment reports whether a commitment with this ID exists.
func (k Keeper) HasCommitment(ctx sdk.Context, id string) bool {
	return ctx.KVStore(k.storeKey).Has(types.CommitmentKey(id))
}

// HasCommitmentByCID reports whether any commitment references the CID.
// Revoked commitments keep their CID, so a revoked CID cannot be re-anchored;
// that is deliberate — revocation disputes the referenced content.
func (k Keeper) HasCommitmentByCID(ctx sdk.Context, cid string) bool {
	store := ctx.KVStore(k.storeKey)
	prefix := types.CommitmentByCIDKey(cid, "")
	it := store.Iterator(prefix, sdk.PrefixEndBytes(prefix))
	defer it.Close()
	return it.Valid()
}

// AnchorCommitment stores a new evidence commitment and maintains the
// subject and CID indexes. Callers must verify the commitment does not
// already exist (HasCommitment / HasCommitmentByCID) before anchoring.
func (k Keeper) AnchorCommitment(ctx sdk.Context, c types.EvidenceCommitment) {
	store := ctx.KVStore(k.storeKey)
	bz, err := json.Marshal(c)
	if err != nil {
		panic(fmt.Sprintf("evidence keeper: marshal error: %v", err))
	}
	store.Set(types.CommitmentKey(c.ID), bz)
	store.Set(types.CommitmentBySubjectKey(c.Submitter, c.ID), []byte{})
	store.Set(types.CommitmentByCIDKey(c.CID, c.ID), []byte{})
}

// GetCommitment retrieves a commitment by ID.
func (k Keeper) GetCommitment(ctx sdk.Context, id string) (types.EvidenceCommitment, bool) {
	store := ctx.KVStore(k.storeKey)
	bz := store.Get(types.CommitmentKey(id))
	if bz == nil {
		return types.EvidenceCommitment{}, false
	}
	var c types.EvidenceCommitment
	if err := json.Unmarshal(bz, &c); err != nil {
		panic(fmt.Sprintf("evidence keeper: unmarshal error: %v", err))
	}
	return c, true
}

// UpdateCommitmentStatus updates the status field of an existing commitment.
func (k Keeper) UpdateCommitmentStatus(ctx sdk.Context, id string, status types.CommitmentStatus) error {
	c, ok := k.GetCommitment(ctx, id)
	if !ok {
		return types.ErrCommitmentNotFound
	}
	c.Status = status
	k.AnchorCommitment(ctx, c)
	return nil
}

// CountCommitmentsInBlock increments and returns the number of commitments
// anchored in the current block. The counter lives in the transient store
// and is discarded at commit; a failed DeliverTx rolls back its increment.
func (k Keeper) CountCommitmentsInBlock(ctx sdk.Context) uint64 {
	store := ctx.KVStore(k.transientKey)
	bz := store.Get(types.BlockCountKey())
	var count uint64
	if bz != nil {
		if err := json.Unmarshal(bz, &count); err != nil {
			panic(fmt.Sprintf("evidence keeper: corrupt block counter: %v", err))
		}
	}
	count++
	updated, err := json.Marshal(count)
	if err != nil {
		panic(fmt.Sprintf("evidence keeper: marshal error: %v", err))
	}
	store.Set(types.BlockCountKey(), updated)
	return count
}

// GetAllCommitments returns all commitments for genesis export.
func (k Keeper) GetAllCommitments(ctx sdk.Context) []types.EvidenceCommitment {
	store := ctx.KVStore(k.storeKey)
	it := sdk.KVStorePrefixIterator(store, types.KeyPrefixCommitment)
	defer it.Close()
	var commitments []types.EvidenceCommitment
	for ; it.Valid(); it.Next() {
		var c types.EvidenceCommitment
		if err := json.Unmarshal(it.Value(), &c); err != nil {
			panic(fmt.Sprintf("evidence keeper: corrupt store: %v", err))
		}
		commitments = append(commitments, c)
	}
	return commitments
}

// ListCommitments returns one page of evidence commitments. With an empty
// subject the primary prefix store is paginated directly; with a subject the
// subject index is iterated and paginated in memory, offset-based only.
func (k Keeper) ListCommitments(ctx sdk.Context, subject string, pageRequest *query.PageRequest) ([]types.EvidenceCommitment, *query.PageResponse, error) {
	if subject == "" {
		store := prefix.NewStore(ctx.KVStore(k.storeKey), types.KeyPrefixCommitment)
		var commitments []types.EvidenceCommitment
		pageResp, err := query.Paginate(store, pageRequest, func(_ []byte, value []byte) error {
			var c types.EvidenceCommitment
			if err := json.Unmarshal(value, &c); err != nil {
				panic(fmt.Sprintf("evidence keeper: corrupt store: %v", err))
			}
			commitments = append(commitments, c)
			return nil
		})
		if err != nil {
			return nil, nil, err
		}
		return commitments, pageResp, nil
	}
	return paginateRecords(k.GetCommitmentsBySubmitter(ctx, subject), pageRequest)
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

// GetCommitmentsBySubmitter returns all commitments anchored by an address,
// ordered by commitment ID.
func (k Keeper) GetCommitmentsBySubmitter(ctx sdk.Context, subject string) []types.EvidenceCommitment {
	return k.getCommitmentsByIndex(ctx, types.CommitmentBySubjectKey(subject, ""))
}

// GetCommitmentsByCID returns all commitments referencing a CID.
func (k Keeper) GetCommitmentsByCID(ctx sdk.Context, cid string) []types.EvidenceCommitment {
	return k.getCommitmentsByIndex(ctx, types.CommitmentByCIDKey(cid, ""))
}

func (k Keeper) getCommitmentsByIndex(ctx sdk.Context, prefix []byte) []types.EvidenceCommitment {
	store := ctx.KVStore(k.storeKey)
	it := store.Iterator(prefix, sdk.PrefixEndBytes(prefix))
	defer it.Close()
	var commitments []types.EvidenceCommitment
	for ; it.Valid(); it.Next() {
		id := string(it.Key()[len(prefix):])
		if c, found := k.GetCommitment(ctx, id); found {
			commitments = append(commitments, c)
		}
	}
	return commitments
}

// ── Genesis ──────────────────────────────────────────────────────────────────

func (k Keeper) InitGenesis(ctx sdk.Context, gs types.GenesisState) {
	params := gs.Params
	if params.MaxCommitmentsPerBlock == 0 {
		params = types.DefaultParams()
	}
	if err := k.SetParams(ctx, params); err != nil {
		panic(err)
	}
	for _, c := range gs.Commitments {
		if k.HasCommitment(ctx, c.ID) {
			panic(fmt.Sprintf("evidence keeper: duplicate commitment ID %s in genesis", c.ID))
		}
		if k.HasCommitmentByCID(ctx, c.CID) {
			panic(fmt.Sprintf("evidence keeper: duplicate CID %s in genesis", c.CID))
		}
		k.AnchorCommitment(ctx, c)
	}
}

func (k Keeper) ExportGenesis(ctx sdk.Context) *types.GenesisState {
	return &types.GenesisState{
		Params:      k.GetParams(ctx),
		Commitments: k.GetAllCommitments(ctx),
	}
}
