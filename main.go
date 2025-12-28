package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"time"
)

type Block struct {
	Index uint64
	Data string
	Timestamp time.Time
	PreviousHash []byte
	Hash []byte
}

func GenerateBlock(prevBlock *Block, newData string) Block {
	newB := Block {
		Index: prevBlock.Index + 1,
		Data: newData,
		Timestamp: time.Now(),
		PreviousHash: prevBlock.Hash,
	}
	newB.Hash = newB.CalculateHash()
	return newB
}

func (b *Block) PrintBlock() {
	fmt.Println("----------------")
	fmt.Printf("Index: %d\nData: %s\nTimestamp: %s\nPreviousHash: %x\nHash: %x\n", b.Index, b.Data, b.Timestamp.String(), b.PreviousHash, b.Hash)
}

func (b *Block) CalculateHash() []byte {
	sh := sha256.New()

	// make necessary clock conversions
	unixT := b.Timestamp.Unix()
	nanoT := b.Timestamp.Nanosecond()

	// hash data
	binary.Write(sh, binary.LittleEndian, b.Index)
	sh.Write([]byte(b.Data))
	binary.Write(sh, binary.LittleEndian, unixT)
	binary.Write(sh, binary.LittleEndian, nanoT)
	sh.Write(b.PreviousHash)

	return sh.Sum(nil)
}

func main() {
	var blockChain []Block = []Block{}

	genesisBlock := Block { Index: 1, Data: "FirstBlock", Timestamp: time.Now(), PreviousHash: nil, Hash: nil }
	genesisBlock.Hash = genesisBlock.CalculateHash()

	blockChain = append(blockChain, genesisBlock)
	blockChain = append(blockChain, GenerateBlock(&genesisBlock, "SecondBlock"))

	for _, b :=  range blockChain {
		b.PrintBlock()
	}
}
