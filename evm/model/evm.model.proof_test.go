package model

import "testing"

func TestDecodeAccountProofPreservesStorageProofs(t *testing.T) {
	proof, err := DecodeAccountProof([]byte(`{"address":"0xa","balance":"0x1","accountProof":["0xaa"],"storageProof":[{"key":"0x0","value":"0x2","proof":["0xbb"]}]}`))
	if err != nil || proof.Address != "0xa" || proof.StorageProof[0].Value != "0x2" || proof.StorageProof[0].Proof[0] != "0xbb" {
		t.Fatalf("proof=%+v, error=%v", proof, err)
	}
	if _, err := DecodeAccountProof([]byte(`[]`)); err == nil {
		t.Fatal("array accepted as proof")
	}
}
