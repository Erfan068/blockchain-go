package main

import (
	"fmt"
	"math/rand"
	"math/big" //big numbers
	"crypto/sha256" //sha256 hash algorithm
	"encoding/hex" //converting data to hexadecimal
	"strconv" //converting data to string
	"time"
)

type Transaction struct {
    Sender string
	Receiver string
	Amount int
	TimeStamp string
	Signature string
}

type Block struct {
	Index int
	Timestamp string
	Transactions []Transaction
	PrevHash string
	Hash string
	Nonce int
	Difficulty int
} 

type Blockchain struct {
    Blocks []Block
}

func calculateHash(block Block) string {
	data:= strconv.Itoa(block.Index) + block.Timestamp + fmt.Sprintf("%v" , block.Transactions) + block.PrevHash + strconv.Itoa(block.Nonce)
	hash:= sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:]) //this means that we are returning the hash in hexadecimal
}

func validateTransaction(tx Transaction , balance map[string]float64) bool {
	if balance[tx.Sender] >= float64(tx.Amount) {
	    balance[tx.Sender] -= float64(tx.Amount)
		balance[tx.Receiver] += float64(tx.Amount)
		return true
	}else {
		return false
	}
}

func mineBlock(prevBlock Block , transactions []Transaction , difficulty int , balance map[string]float64) Block {
    var newBlock Block
	newBlock.Index = prevBlock.Index + 1
	newBlock.Timestamp = time.Now().String()
	newBlock.Transactions = transactions
	newBlock.PrevHash = prevBlock.Hash
	newBlock.Difficulty = difficulty
	for _,tx:= range transactions {
		if !validateTransaction(tx , balance) {
			fmt.Println("invalid transaction")
			return Block{}
		}
	}
	fmt.Println("mining started")

	if newBlock.Index %5 ==0{
		newBlock.Difficulty++
	}

	 target:= big.NewInt(1)
	 target.Lsh(target , uint(256 - newBlock.Difficulty))

	 for{
		newBlock.Nonce = rand.Intn(1000000)
		newBlock.Hash = calculateHash(newBlock)
		hashint:= new(big.Int)
		hashint.SetString(newBlock.Hash , 16)

		if hashint.Cmp(target) == -1 {
			fmt.Println("block minded" , newBlock.Hash)
			break
		}
	 }
	 return newBlock
}

func generateGenesisBlock() Block {
    return Block{
		Index: 0,
		Timestamp: time.Now().String(),
		Transactions: []Transaction{{Sender: "abc" , Receiver:"def" , Amount:0 , TimeStamp: time.Now().String()}},
		PrevHash: "0",
		Difficulty: 4,
		Nonce: 0,
		Hash: "",
	}
}

type BlockchainNetwork struct {
    Nodes []Blockchain
}

func (network *BlockchainNetwork) CeateNode() Blockchain {
	genesisBlock := generateGenesisBlock()
	genesisBlock.Hash = calculateHash(genesisBlock)
	newNode:= Blockchain{Blocks: []Block{genesisBlock}}
	newNode.Blocks = append(newNode.Blocks, genesisBlock)
	network.Nodes = append(network.Nodes, newNode)
	fmt.Println("new node created in Blockchain network")
	return newNode
}

func (network *BlockchainNetwork) SyncBlock(){
	if len(network.Nodes) > 1 {
	    latestBlock := make(map[int]Block)
		for i:= range network.Nodes {
		    latestBlock[i] = network.Nodes[i].Blocks[len(network.Nodes[i].Blocks)-1]
		}
		for i:= range network.Nodes {
		    network.Nodes[i].Blocks = append(network.Nodes[i].Blocks, latestBlock[i])
		}
	}
}

func (network *BlockchainNetwork) BroadcastBlock(newBlock Block) {
    for i:= 0 ; i < len (network.Nodes) ; i++ {
        network.Nodes[i].Blocks = append(network.Nodes[i].Blocks, newBlock)
    }
}

func main() {
	balance := map[string] float64{
		"client1" : 1000,
		"client2" : 500,
	}
	// create a new blockchain network
	network := BlockchainNetwork{}
	network.CeateNode()
	network.CeateNode()
	network.CeateNode()
	network.CeateNode()
	network.CeateNode()

	var transactions []Transaction
	for i := 1; i <= 7; i++ {
		transactions = append(transactions, Transaction{
			Sender:    "client1",
			Receiver:  "client2",
			Amount:    rand.Intn(100),
			TimeStamp: time.Now().String(),
		})
	}

	if len(network.Nodes[0].Blocks) > 0 {
		newBlock := mineBlock(network.Nodes[0].Blocks[len(network.Nodes[0].Blocks)-1], transactions , 4 , balance)
		if newBlock.Hash!= " "{
			network.BroadcastBlock(newBlock)
			fmt.Printf("Block %d has been mined\n" , newBlock.Index)
		}
	}

	network.SyncBlock()

	for i,node:= range network.Nodes {
		fmt.Printf("Node %d has %d blockchain\n", i+1, len(node.Blocks))
		for _,block:= range node.Blocks {
		    fmt.Printf("Block %d : Hash %s\n" , block.Index, block.Hash)
		}
	}

}