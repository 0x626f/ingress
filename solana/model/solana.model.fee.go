package model

// FeeForMessage is the result of getFeeForMessage.
type FeeForMessage = ContextResult[*uint64]

// StakeMinimumDelegation is the result of getStakeMinimumDelegation.
type StakeMinimumDelegation = ContextResult[Lamports]
