package model

import "testing"

func TestDecodeBlockSupportsTransactionHashesAndObjects(t *testing.T) {
	block, err := DecodeBlock([]byte(`{"number":"0x1","transactions":["0xa","0xb"]}`))
	if err != nil {
		t.Fatal(err)
	}
	hashes, err := block.TxHashes()
	if err != nil || len(hashes) != 2 || hashes[1] != "0xb" {
		t.Fatalf("hashes=%v, error=%v", hashes, err)
	}
	if _, err := block.TxObjects(); err == nil {
		t.Fatal("hashes decoded as objects")
	}
	block, err = DecodeBlock([]byte(`{"transactions":[{"hash":"0xa"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	transactions, err := block.TxObjects()
	if err != nil || len(transactions) != 1 || transactions[0].Hash != "0xa" {
		t.Fatalf("transactions=%+v, error=%v", transactions, err)
	}
	if _, err := block.TxHashes(); err == nil {
		t.Fatal("objects decoded as hashes")
	}
	if _, err := DecodeBlock([]byte(`{`)); err == nil {
		t.Fatal("malformed block accepted")
	}
}
