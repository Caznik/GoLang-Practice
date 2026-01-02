package main

import (
	"fmt"

	"github.com/Caznik/basic-blockchain/blockchain"
)

func main() {
	bc := blockchain.NewBlockChain()

	bc.AddBlock("Send 1 BTC to Carlos")
	bc.AddBlock("Send 2 more BTC to Carlos")

	for _, block := range bc.Blocks {
		fmt.Printf("Prev. hash: %x\n", block.PrevBlockHash)
		fmt.Printf("Data: %s\n", block.Data)
		fmt.Printf("Hash: %x\n", block.Hash)
		fmt.Println("===========")
	}
}
