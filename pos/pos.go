package pos

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/rand"
	"strconv"
	"time"
)

type Block struct {
	Prehash   string
	Hash      string
	Timestamp string
	Data      string
	Height    int
	Address   string
}

type Node struct {
	Tokens  int
	Days    int
	Address string
}

// 将全局变量放在包级别
var mineNodesPool []Node
var probabilityNodesPool []Node

func initData() {
	mineNodesPool = []Node{} // 清空防止重复运行
	probabilityNodesPool = []Node{}

	rand.Seed(time.Now().UnixNano())
	mineNodesPool = append(mineNodesPool, Node{Tokens: 1000, Days: 1, Address: "0xNodeA"})
	mineNodesPool = append(mineNodesPool, Node{Tokens: 100, Days: 3, Address: "0xNodeB"})

	// 根据质押的代币数和质押天数计算权重，构建概率节点池
	for _, v := range mineNodesPool {
		weight := v.Tokens * v.Days
		for i := 0; i < weight; i++ {
			probabilityNodesPool = append(probabilityNodesPool, v)
		}
	}
}

func getMineNodeAddress() string {
	if len(probabilityNodesPool) == 0 {
		return ""
	}
	index := rand.Intn(len(probabilityNodesPool))
	return probabilityNodesPool[index].Address
}

func generateNewBlock(lastBlock Block, data string) Block {
	var newBlock Block
	newBlock.Prehash = lastBlock.Hash
	newBlock.Timestamp = time.Now().Format("2006-01-02 15:04:05")
	newBlock.Data = data
	newBlock.Height = lastBlock.Height + 1
	newBlock.Address = getMineNodeAddress()

	record := strconv.Itoa(newBlock.Height) + newBlock.Prehash + newBlock.Data + newBlock.Timestamp + newBlock.Address
	h := sha256.New()
	h.Write([]byte(record))
	newBlock.Hash = hex.EncodeToString(h.Sum(nil))
	return newBlock
}

func Run() {
	fmt.Println("---------- 启动 PoS 演示 ----------")
	initData() // 手动初始化数据

	var blockchain []Block
	genesisBlock := Block{
		Prehash:   "0000000000000000000000000000000000000000000000000000000000000000",
		Timestamp: time.Now().Format("2006-01-02 15:04:05"),
		Height:    1,
		Data:      "Genesis",
	}
	h := sha256.New()
	h.Write([]byte("genesis"))
	genesisBlock.Hash = hex.EncodeToString(h.Sum(nil))
	blockchain = append(blockchain, genesisBlock)

	for i := 0; i < 10; i++ {
		time.Sleep(500 * time.Millisecond)
		newBlock := generateNewBlock(blockchain[len(blockchain)-1], "数据 "+strconv.Itoa(i))
		blockchain = append(blockchain, newBlock)
		fmt.Printf("[PoS] 区块 #%d 生成: 记账人=%s\n", newBlock.Height, newBlock.Address)
	}
	fmt.Println("-----------------------------------")
}
