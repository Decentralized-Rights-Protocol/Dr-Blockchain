package keeper

import (
	"strings"
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/decentralized-rights-protocol/drp/chain/x/post/types"
)

func TestIssueTrustStatusDefaultAuthority(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	server := NewMsgServerImpl(k)

	issued := types.NewMsgIssueTrustStatus(govAuthority, subjectA, "trusted", validCID)
	if _, err := server.IssueTrustStatus(sdk.WrapSDKContext(ctx), issued); err != nil {
		t.Fatalf("governance issuance: %v", err)
	}

	recordID := types.BuildRecordID(govAuthority, subjectA, "trusted", 1)
	record, found := k.GetStatusRecord(ctx, recordID)
	if !found {
		t.Fatal("status record not persisted")
	}
	if record.Subject != subjectA || record.StatusLevel != types.StatusLevelTrusted {
		t.Fatalf("unexpected record: %+v", record)
	}
	if len(k.GetRecordsBySubject(ctx, subjectA)) != 1 {
		t.Fatal("subject index missing")
	}

	if _, err := server.IssueTrustStatus(sdk.WrapSDKContext(ctx), issued); err == nil {
		t.Fatal("duplicate issuance accepted")
	}
}

func TestIssueTrustStatusUnauthorizedIssuer(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	server := NewMsgServerImpl(k)

	unauthorized := types.NewMsgIssueTrustStatus(issuerAddr, subjectA, "trusted", "")
	if _, err := server.IssueTrustStatus(sdk.WrapSDKContext(ctx), unauthorized); err == nil {
		t.Fatal("unauthorized issuer accepted")
	}

	params := k.GetParams(ctx)
	params.AllowedIssuers = []string{issuerAddr}
	if err := k.SetParams(ctx, params); err != nil {
		t.Fatal(err)
	}
	if _, err := server.IssueTrustStatus(sdk.WrapSDKContext(ctx), unauthorized); err != nil {
		t.Fatalf("allow-listed issuer rejected: %v", err)
	}
}

func TestIssueTrustStatusValidation(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	server := NewMsgServerImpl(k)

	badLevel := types.NewMsgIssueTrustStatus(govAuthority, subjectA, "supreme-leader", "")
	if _, err := server.IssueTrustStatus(sdk.WrapSDKContext(ctx), badLevel); err == nil {
		t.Fatal("unknown status level accepted")
	}

	badCID := types.NewMsgIssueTrustStatus(govAuthority, subjectA, "trusted", "QmNotACID")
	if _, err := server.IssueTrustStatus(sdk.WrapSDKContext(ctx), badCID); err == nil {
		t.Fatal("invalid basis CID accepted")
	}
}

func TestRevokeTrustStatusAuthorization(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	server := NewMsgServerImpl(k)

	issued := types.NewMsgIssueTrustStatus(govAuthority, subjectA, "trusted", validCID)
	if _, err := server.IssueTrustStatus(sdk.WrapSDKContext(ctx), issued); err != nil {
		t.Fatalf("issuance: %v", err)
	}
	recordID := types.BuildRecordID(govAuthority, subjectA, "trusted", 1)

	stranger := types.NewMsgRevokeTrustStatus(issuerAddr, recordID, "not mine")
	if _, err := server.RevokeTrustStatus(sdk.WrapSDKContext(ctx), stranger); err == nil {
		t.Fatal("stranger revocation accepted")
	} else if !strings.Contains(err.Error(), "original issuer or governance") {
		t.Fatalf("unexpected error: %v", err)
	}

	govRevoke := types.NewMsgRevokeTrustStatus(govAuthority, recordID, "dispute upheld")
	if _, err := server.RevokeTrustStatus(sdk.WrapSDKContext(ctx), govRevoke); err != nil {
		t.Fatalf("governance revocation: %v", err)
	}
	record, _ := k.GetStatusRecord(ctx, recordID)
	if !record.Revoked || record.RevocationReason != "dispute upheld" {
		t.Fatalf("unexpected record after revocation: %+v", record)
	}

	if _, err := server.RevokeTrustStatus(sdk.WrapSDKContext(ctx), govRevoke); err == nil {
		t.Fatal("double revocation accepted")
	}
}

func TestQueryServerParamsAndRecord(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	server := NewMsgServerImpl(k)

	if _, err := server.IssueTrustStatus(sdk.WrapSDKContext(ctx),
		types.NewMsgIssueTrustStatus(govAuthority, subjectA, "observer", "")); err != nil {
		t.Fatalf("issuance: %v", err)
	}

	queries := NewQueryServer(k)
	paramsRes, err := queries.Params(sdk.WrapSDKContext(ctx), &types.QueryParamsRequest{})
	if err != nil {
		t.Fatalf("query params: %v", err)
	}
	if len(paramsRes.ParamsJson) == 0 {
		t.Fatal("params json empty")
	}

	recordID := types.BuildRecordID(govAuthority, subjectA, "observer", 1)
	recRes, err := queries.StatusRecord(sdk.WrapSDKContext(ctx), &types.QueryStatusRecordRequest{RecordId: recordID})
	if err != nil {
		t.Fatalf("query record: %v", err)
	}
	if len(recRes.RecordJson) == 0 {
		t.Fatal("record json empty")
	}

	if _, err := queries.StatusRecord(sdk.WrapSDKContext(ctx), &types.QueryStatusRecordRequest{RecordId: "missing"}); err == nil {
		t.Fatal("unknown record query accepted")
	}
}
