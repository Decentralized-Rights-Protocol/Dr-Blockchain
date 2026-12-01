// Package keeper implements the PoST module state management.
package keeper

import (
	"encoding/json"
	"fmt"

	"github.com/cosmos/cosmos-sdk/codec"
	"github.com/cosmos/cosmos-sdk/store/prefix"
	storetypes "github.com/cosmos/cosmos-sdk/store/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/query"

	"github.com/decentralized-rights-protocol/drp/chain/x/post/types"
)

// Keeper manages the PoST module KV store.
type Keeper struct {
	cdc       codec.BinaryCodec
	storeKey  storetypes.StoreKey
	authority string
}

// NewKeeper creates a new PoST keeper. authority is the governance module
// account address used as the default issuer and revocation authority.
func NewKeeper(cdc codec.BinaryCodec, storeKey storetypes.StoreKey, authority string) Keeper {
	return Keeper{cdc: cdc, storeKey: storeKey, authority: authority}
}

// GetAuthority returns the governance module account address.
func (k Keeper) GetAuthority() string { return k.authority }

// ─── Params ──────────────────────────────────────────────────────────────────

// SetParams persists module parameters.
func (k Keeper) SetParams(ctx sdk.Context, p types.Params) error {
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
		panic(fmt.Sprintf("post keeper: corrupt params: %v", err))
	}
	return p
}

// IsAuthorizedIssuer reports whether the address may issue status records:
// any address in the params allow-list, or the governance module account
// when no allow-list is configured.
func (k Keeper) IsAuthorizedIssuer(ctx sdk.Context, issuer string) bool {
	params := k.GetParams(ctx)
	if len(params.AllowedIssuers) == 0 {
		return issuer == k.authority
	}
	return params.IsIssuerAllowed(issuer)
}

// ─── Status Record CRUD ──────────────────────────────────────────────────────

// SetStatusRecord stores a status record and maintains the subject index.
func (k Keeper) SetStatusRecord(ctx sdk.Context, record types.StatusRecord) {
	store := ctx.KVStore(k.storeKey)
	bz, err := json.Marshal(record)
	if err != nil {
		panic(fmt.Sprintf("post keeper: marshal error: %v", err))
	}
	store.Set(types.StatusRecordKey(record.ID), bz)
	store.Set(types.StatusRecordBySubjectKey(record.Subject, record.ID), []byte{})
}

// GetStatusRecord retrieves a status record by ID.
func (k Keeper) GetStatusRecord(ctx sdk.Context, id string) (types.StatusRecord, bool) {
	store := ctx.KVStore(k.storeKey)
	bz := store.Get(types.StatusRecordKey(id))
	if bz == nil {
		return types.StatusRecord{}, false
	}
	var r types.StatusRecord
	if err := json.Unmarshal(bz, &r); err != nil {
		panic(fmt.Sprintf("post keeper: unmarshal error: %v", err))
	}
	return r, true
}

// HasStatusRecord reports whether a record with this ID exists.
func (k Keeper) HasStatusRecord(ctx sdk.Context, id string) bool {
	return ctx.KVStore(k.storeKey).Has(types.StatusRecordKey(id))
}

// GetRecordsBySubject returns all status records issued for a subject,
// ordered by record ID.
func (k Keeper) GetRecordsBySubject(ctx sdk.Context, subject string) []types.StatusRecord {
	store := ctx.KVStore(k.storeKey)
	prefix := types.StatusRecordBySubjectKey(subject, "")
	it := store.Iterator(prefix, sdk.PrefixEndBytes(prefix))
	defer it.Close()

	var records []types.StatusRecord
	for ; it.Valid(); it.Next() {
		recordID := string(it.Key()[len(prefix):])
		if record, found := k.GetStatusRecord(ctx, recordID); found {
			records = append(records, record)
		}
	}
	return records
}

// GetAllRecords returns all status records for genesis export.
func (k Keeper) GetAllRecords(ctx sdk.Context) []types.StatusRecord {
	store := ctx.KVStore(k.storeKey)
	it := sdk.KVStorePrefixIterator(store, types.KeyPrefixStatus)
	defer it.Close()
	var records []types.StatusRecord
	for ; it.Valid(); it.Next() {
		var r types.StatusRecord
		if err := json.Unmarshal(it.Value(), &r); err != nil {
			panic(fmt.Sprintf("post keeper: corrupt store: %v", err))
		}
		records = append(records, r)
	}
	return records
}

// ListStatusRecords returns one page of status records. With an empty
// subject the primary prefix store is paginated directly; with a subject the
// subject index is iterated and paginated in memory, offset-based only.
func (k Keeper) ListStatusRecords(ctx sdk.Context, subject string, pageRequest *query.PageRequest) ([]types.StatusRecord, *query.PageResponse, error) {
	if subject == "" {
		store := prefix.NewStore(ctx.KVStore(k.storeKey), types.KeyPrefixStatus)
		var records []types.StatusRecord
		pageResp, err := query.Paginate(store, pageRequest, func(_ []byte, value []byte) error {
			var record types.StatusRecord
			if err := json.Unmarshal(value, &record); err != nil {
				panic(fmt.Sprintf("post keeper: corrupt store: %v", err))
			}
			records = append(records, record)
			return nil
		})
		if err != nil {
			return nil, nil, err
		}
		return records, pageResp, nil
	}
	return paginateRecords(k.GetRecordsBySubject(ctx, subject), pageRequest)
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

// ─── Genesis support ─────────────────────────────────────────────────────────

// InitGenesis loads the module state from a genesis state. Inconsistent
// genesis data (duplicate record IDs) aborts initialization.
func (k Keeper) InitGenesis(ctx sdk.Context, gs types.GenesisState) {
	if err := k.SetParams(ctx, gs.Params); err != nil {
		panic(err)
	}
	for _, r := range gs.Records {
		if k.HasStatusRecord(ctx, r.ID) {
			panic(fmt.Sprintf("post keeper: duplicate record ID %s in genesis", r.ID))
		}
		k.SetStatusRecord(ctx, r)
	}
}

// ExportGenesis exports the module state for genesis serialisation.
func (k Keeper) ExportGenesis(ctx sdk.Context) *types.GenesisState {
	return &types.GenesisState{
		Params:  k.GetParams(ctx),
		Records: k.GetAllRecords(ctx),
	}
}
