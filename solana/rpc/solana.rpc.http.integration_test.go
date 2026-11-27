package rpc

import (
	"context"
	"testing"

	"github.com/0x626f/ingress/jsonrpc"
	"github.com/0x626f/ingress/solana/model"
)

func TestPublicRPC_HealthAndVersion(t *testing.T) {
	client := newPublicHTTPClient(t)

	health := requireRawCall(t, "GetHealth", func() (model.RawResult, error) { return client.GetHealth(context.Background()) })
	if string(health) != `"ok"` {
		t.Fatalf("unexpected health result: %s", health)
	}

	versionRaw := requireRawCall(t, "GetVersion", func() (model.RawResult, error) { return client.GetVersion(context.Background()) })
	var version model.Version
	if err := jsonrpc.Unmarshal(versionRaw, &version); err != nil {
		t.Fatalf("unmarshal version: %v", err)
	}
	if version.SolanaCore == "" {
		t.Fatalf("missing solana-core in version: %s", versionRaw)
	}

	identityRaw := requireRawCall(t, "GetIdentity", func() (model.RawResult, error) { return client.GetIdentity(context.Background()) })
	var identity model.Identity
	if err := jsonrpc.Unmarshal(identityRaw, &identity); err != nil {
		t.Fatalf("unmarshal identity: %v", err)
	}
	if identity.Identity == "" {
		t.Fatalf("missing identity: %s", identityRaw)
	}
}

func TestPublicRPC_SlotAndEpochMethods(t *testing.T) {
	client := newPublicHTTPClient(t)

	slot := requirePublicSlotCall(t, "GetSlot", func() (model.Slot, error) {
		return client.GetSlot(context.Background(), GetSlotQuery{Commitment: model.ConfirmedCommitment})
	})

	blockHeight := requireRawCall(t, "GetBlockHeight", func() (model.RawResult, error) {
		return client.GetBlockHeight(context.Background(), GetBlockHeightQuery{Commitment: model.ConfirmedCommitment})
	})
	var height uint64
	if err := jsonrpc.Unmarshal(blockHeight, &height); err != nil {
		t.Fatalf("unmarshal block height: %v", err)
	}
	if height == 0 {
		t.Fatal("GetBlockHeight returned zero")
	}

	epochRaw := requireRawCall(t, "GetEpochInfo", func() (model.RawResult, error) {
		return client.GetEpochInfo(context.Background(), GetEpochInfoQuery{Commitment: model.ConfirmedCommitment})
	})
	var epoch model.EpochInfo
	if err := jsonrpc.Unmarshal(epochRaw, &epoch); err != nil {
		t.Fatalf("unmarshal epoch info: %v", err)
	}
	if epoch.SlotsInEpoch == 0 {
		t.Fatalf("invalid epoch info: %s", epochRaw)
	}

	leaders := requirePublicSlotLeadersCall(t, "GetSlotLeaders", func() (model.SlotLeaders, error) {
		return client.GetSlotLeaders(context.Background(), GetSlotLeadersQuery{From: slot, Limit: 2})
	})
	if len(leaders) != 2 {
		t.Fatalf("expected 2 slot leaders, got %d", len(leaders))
	}

	requireRawCall(t, "GetSlotLeader", func() (model.RawResult, error) {
		return client.GetSlotLeader(context.Background(), GetSlotLeaderQuery{Commitment: model.ConfirmedCommitment})
	})
	requireRawCall(t, "GetEpochSchedule", func() (model.RawResult, error) { return client.GetEpochSchedule(context.Background()) })
}

func TestPublicRPC_BlockAndLedgerMethods(t *testing.T) {
	client := newPublicHTTPClient(t)

	slot := requirePublicSlotCall(t, "GetSlot", func() (model.Slot, error) {
		return client.GetSlot(context.Background(), GetSlotQuery{Commitment: model.ConfirmedCommitment})
	})
	if slot < 10 {
		t.Fatalf("unexpected small slot: %d", slot)
	}

	requireRawCall(t, "GetFirstAvailableBlock", func() (model.RawResult, error) { return client.GetFirstAvailableBlock(context.Background()) })
	requireRawCall(t, "MinimumLedgerSlot", func() (model.RawResult, error) { return client.MinimumLedgerSlot(context.Background()) })
	requireRawCall(t, "GetMaxRetransmitSlot", func() (model.RawResult, error) { return client.GetMaxRetransmitSlot(context.Background()) })
	requireRawCall(t, "GetMaxShredInsertSlot", func() (model.RawResult, error) { return client.GetMaxShredInsertSlot(context.Background()) })
	requireRawCall(t, "GetRecentPerformanceSamples", func() (model.RawResult, error) {
		return client.GetRecentPerformanceSamples(context.Background(), GetRecentPerformanceSamplesQuery{Limit: 1})
	})

	blocksRaw := requireRawCall(t, "GetBlocksWithLimit", func() (model.RawResult, error) {
		return client.GetBlocksWithLimit(context.Background(), GetBlocksWithLimitQuery{StartSlot: slot - 10, Limit: 2, Commitment: model.ConfirmedCommitment})
	})
	var blocks []model.Slot
	if err := jsonrpc.Unmarshal(blocksRaw, &blocks); err != nil {
		t.Fatalf("unmarshal blocks: %v", err)
	}
	if len(blocks) == 0 {
		t.Fatalf("GetBlocksWithLimit returned no blocks near slot %d", slot)
	}

	confirmed := requirePublicConfirmedSlotsCall(t, "GetConfirmedSlots", func() (model.ConfirmedSlots, error) {
		return client.GetConfirmedSlots(context.Background(), GetConfirmedSlotsQuery{From: slot - 10, To: slot, Commitment: model.ConfirmedCommitment})
	})

	requireRawCall(t, "GetBlockCommitment", func() (model.RawResult, error) {
		return client.GetBlockCommitment(context.Background(), SlotQuery{Slot: confirmed[len(confirmed)-1]})
	})
	requireRawCall(t, "GetBlockTime", func() (model.RawResult, error) {
		return client.GetBlockTime(context.Background(), SlotQuery{Slot: confirmed[len(confirmed)-1]})
	})
}

func TestPublicRPC_AccountMethods(t *testing.T) {
	client := newPublicHTTPClient(t)

	balanceRaw := requireRawCall(t, "GetBalance", func() (model.RawResult, error) {
		return client.GetBalance(context.Background(), GetBalanceQuery{Pubkey: systemProgramID, Commitment: model.ConfirmedCommitment})
	})
	var balance model.Balance
	if err := jsonrpc.Unmarshal(balanceRaw, &balance); err != nil {
		t.Fatalf("unmarshal balance: %v", err)
	}

	accountRaw := requireRawCall(t, "GetAccountInfo", func() (model.RawResult, error) {
		return client.GetAccountInfo(context.Background(), GetAccountInfoQuery{Pubkey: systemProgramID, Encoding: EncodingBase64, Commitment: model.ConfirmedCommitment})
	})
	var account model.AccountInfo
	if err := jsonrpc.Unmarshal(accountRaw, &account); err != nil {
		t.Fatalf("unmarshal account info: %v", err)
	}
	if account.Value == nil {
		t.Fatalf("system program account not found: %s", accountRaw)
	}

	multipleRaw := requireRawCall(t, "GetMultipleAccounts", func() (model.RawResult, error) {
		return client.GetMultipleAccounts(context.Background(), GetMultipleAccountsQuery{Pubkeys: []string{systemProgramID}, Encoding: EncodingBase64, Commitment: model.ConfirmedCommitment})
	})
	var multiple model.MultipleAccounts
	if err := jsonrpc.Unmarshal(multipleRaw, &multiple); err != nil {
		t.Fatalf("unmarshal multiple accounts: %v", err)
	}
	if len(multiple.Value) != 1 || multiple.Value[0] == nil {
		t.Fatalf("unexpected multiple account result: %s", multipleRaw)
	}

	requirePublicRawCall(t, "GetLargestAccounts", func() (model.RawResult, error) {
		return client.GetLargestAccounts(context.Background(), GetLargestAccountsQuery{Commitment: model.ConfirmedCommitment})
	})
	requireRawCall(t, "GetMinimumBalanceForRentExemption", func() (model.RawResult, error) {
		return client.GetMinimumBalanceForRentExemption(context.Background(), GetMinimumBalanceForRentExemptionQuery{DataSize: 0, Commitment: model.ConfirmedCommitment})
	})
}

func TestPublicRPC_TokenAndSupplyMethods(t *testing.T) {
	client := newPublicHTTPClient(t)

	supplyRaw := requireRawCall(t, "GetSupply", func() (model.RawResult, error) {
		return client.GetSupply(context.Background(), GetSupplyQuery{
			Commitment:                        model.ConfirmedCommitment,
			ExcludeNonCirculatingAccountsList: true,
		})
	})
	var supply model.Supply
	if err := jsonrpc.Unmarshal(supplyRaw, &supply); err != nil {
		t.Fatalf("unmarshal supply: %v", err)
	}
	if supply.Value.Total == 0 {
		t.Fatalf("invalid supply: %s", supplyRaw)
	}

	tokenSupplyRaw := requireRawCall(t, "GetTokenSupply", func() (model.RawResult, error) {
		return client.GetTokenSupply(context.Background(), GetTokenSupplyQuery{Mint: wrappedSOLMint, Commitment: model.ConfirmedCommitment})
	})
	var tokenSupply model.TokenSupply
	if err := jsonrpc.Unmarshal(tokenSupplyRaw, &tokenSupply); err != nil {
		t.Fatalf("unmarshal token supply: %v", err)
	}
	if tokenSupply.Value.Amount == "" {
		t.Fatalf("missing token supply amount: %s", tokenSupplyRaw)
	}

	requirePublicRawCall(t, "GetTokenLargestAccounts", func() (model.RawResult, error) {
		return client.GetTokenLargestAccounts(context.Background(), GetTokenLargestAccountsQuery{Mint: wrappedSOLMint, Commitment: model.ConfirmedCommitment})
	})
	requireRawCall(t, "GetStakeMinimumDelegation", func() (model.RawResult, error) {
		return client.GetStakeMinimumDelegation(context.Background(), GetStakeMinimumDelegationQuery{Commitment: model.ConfirmedCommitment})
	})
}

func TestPublicRPC_BlockhashAndTransactionLookupMethods(t *testing.T) {
	client := newPublicHTTPClient(t)

	blockhashRaw := requireRawCall(t, "GetLatestBlockhash", func() (model.RawResult, error) {
		return client.GetLatestBlockhash(context.Background(), GetLatestBlockhashQuery{Commitment: model.ConfirmedCommitment})
	})
	var blockhash model.LatestBlockhash
	if err := jsonrpc.Unmarshal(blockhashRaw, &blockhash); err != nil {
		t.Fatalf("unmarshal latest blockhash: %v", err)
	}
	if blockhash.Value.Blockhash == "" {
		t.Fatalf("missing blockhash: %s", blockhashRaw)
	}

	validRaw := requireRawCall(t, "IsBlockhashValid", func() (model.RawResult, error) {
		return client.IsBlockhashValid(context.Background(), IsBlockhashValidQuery{Blockhash: blockhash.Value.Blockhash, Commitment: model.ConfirmedCommitment})
	})
	var valid model.BlockhashValid
	if err := jsonrpc.Unmarshal(validRaw, &valid); err != nil {
		t.Fatalf("unmarshal blockhash validity: %v", err)
	}
	if !valid.Value {
		t.Fatalf("fresh blockhash reported invalid: %s", validRaw)
	}

	requireRawCall(t, "GetRecentPrioritizationFees", func() (model.RawResult, error) {
		return client.GetRecentPrioritizationFees(context.Background(), GetRecentPrioritizationFeesQuery{})
	})
	requireRawCall(t, "GetTransactionCount", func() (model.RawResult, error) {
		return client.GetTransactionCount(context.Background(), GetTransactionCountQuery{Commitment: model.ConfirmedCommitment})
	})
	requireRawCall(t, "GetSignaturesForAddress", func() (model.RawResult, error) {
		return client.GetSignaturesForAddress(context.Background(), GetSignaturesForAddressQuery{Address: systemProgramID, Limit: 1, Commitment: model.ConfirmedCommitment})
	})
}

func TestPublicRPC_ClusterAndValidatorMethods(t *testing.T) {
	client := newPublicHTTPClient(t)

	nodesRaw := requireRawCall(t, "GetClusterNodes", func() (model.RawResult, error) { return client.GetClusterNodes(context.Background()) })
	var nodes model.ClusterNodes
	if err := jsonrpc.Unmarshal(nodesRaw, &nodes); err != nil {
		t.Fatalf("unmarshal cluster nodes: %v", err)
	}
	if len(nodes) == 0 {
		t.Fatalf("GetClusterNodes returned no nodes")
	}

	voteRaw := requireRawCall(t, "GetVoteAccounts", func() (model.RawResult, error) { return client.GetVoteAccounts(context.Background()) })
	var voteAccounts model.VoteAccounts
	if err := jsonrpc.Unmarshal(voteRaw, &voteAccounts); err != nil {
		t.Fatalf("unmarshal vote accounts: %v", err)
	}
	if len(voteAccounts.Current) == 0 {
		t.Fatalf("GetVoteAccounts returned no current accounts")
	}

	requireRawCall(t, "GetInflationGovernor", func() (model.RawResult, error) {
		return client.GetInflationGovernor(context.Background(), GetInflationGovernorQuery{Commitment: model.ConfirmedCommitment})
	})
	requireRawCall(t, "GetInflationRate", func() (model.RawResult, error) { return client.GetInflationRate(context.Background()) })
	requireRawCall(t, "GetLeaderSchedule", func() (model.RawResult, error) {
		return client.GetLeaderSchedule(context.Background(), GetLeaderScheduleQuery{Commitment: model.ConfirmedCommitment})
	})
}
