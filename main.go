package main

import (
	"fmt"
	"naivecoinstake/block"
)


func main() {
	var blockChain []block.Block = []block.Block{}

	genesisBlock := block.GenerateBlock(nil, "FirstBlock")
	genesisBlock.Hash = genesisBlock.CalculateHash()

	blockChain = append(blockChain, genesisBlock)
	blockChain = append(blockChain, block.GenerateBlock(&genesisBlock, "SecondBlock"))

	testBlock := block.GenerateBlock(&genesisBlock, "BadBlock")
	if block.IsValidNewBlock(testBlock, blockChain) {
		blockChain = append(blockChain, testBlock)
		fmt.Println("Bad Block added incorrectly")
	} else {
		fmt.Println("Bad Block caught")
	}
	thirdBlock := block.GenerateBlock(&blockChain[1], "ThirdBlock")
	if block.IsValidNewBlock(thirdBlock, blockChain) {
		blockChain = append(blockChain, thirdBlock)
		fmt.Println("Third Block added correctly")
	} else {
		fmt.Println("Third Block failed to add")
	}

	for _, b :=  range blockChain {
		fmt.Printf("------------\n%s", b.ToString())
	}
	val, err := block.ValidateBlockChain(blockChain)
	if err != nil {
		fmt.Printf("\n%t\n%s", val, err.Error())
	} else {
		fmt.Println("\nBlockchain is valid")
	}
}
