package block

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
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

func GenerateBlock(prevBlock *Block, newData string) Block {
	var newB Block
	if prevBlock == nil {
		newB = Block {
			Index: 1,
			Data: newData,
			Timestamp: time.Now(),
			PreviousHash: nil,
		}
	} else {
		newB = Block {
			Index: prevBlock.Index + 1,
			Data: newData,
			Timestamp: time.Now(),
			PreviousHash: prevBlock.Hash,
		}
	}
	newB.Hash = newB.CalculateHash()
	return newB
}

func (b *Block) ToString() string {
	bStr := fmt.Sprintf("Index: %d\nData: %s\nTimestamp: %s\nPreviousHash: %x\nHash: %x\n", b.Index, b.Data, b.Timestamp.String(), b.PreviousHash, b.Hash)
	return bStr
}

func ValidateBlockChain(blocks []Block) (bool,error) {
	for i, v := range blocks {
		if i != len(blocks) - 1 {
			nextB := blocks[i+1]
			if v.Index + 1 != nextB.Index || string(nextB.PreviousHash) != string(v.Hash) {
				errStr := fmt.Sprintf("Incorrect index or mismatch previous hash for block:\n------------\n%s", v.ToString())
				return false, errors.New(errStr)
			}
		}
		if string(v.CalculateHash()) != string(v.Hash) {
			errStr := fmt.Sprintf("Calculated hash doesn't match assigned hash for block:\n------------\n%s", v.ToString())
			return false, errors.New(errStr)
		}
	}
	return true, nil
}

func IsValidNewBlock(newBlock Block, blockChain []Block) bool {
	latestBlock := blockChain[len(blockChain)-1]
	if newBlock.Index != latestBlock.Index + 1 || string(newBlock.PreviousHash) != string(latestBlock.Hash) || string(newBlock.CalculateHash()) != string(newBlock.Hash) {
		return false
	}
	return true
}
