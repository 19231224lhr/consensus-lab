package dpos

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/rand"
	"sort"
	"strconv"
	"time"
)

type Node struct {
	Name  string
	Votes int
}

type Block struct {
	Height    int
	PreHash   string
	Hash      string
	Producer  string
	Timestamp string
}

// 生成候选节点
func initNodes(count int) []Node {
	var nodes []Node
	for i := 0; i < count; i++ {
		nodes = append(nodes, Node{Name: fmt.Sprintf("Node_%d", i), Votes: rand.Intn(10000)})
	}
	return nodes
}

// 选出见证人 (根据票数排序)
func selectWitnesses(nodes []Node, num int) []Node {
	sortedNodes := make([]Node, len(nodes))
	copy(sortedNodes, nodes)
	sort.Slice(sortedNodes, func(i, j int) bool { return sortedNodes[i].Votes > sortedNodes[j].Votes })
	if num > len(sortedNodes) {
		num = len(sortedNodes)
	}
	return sortedNodes[:num]
}

// 洗牌 (随机改变出块顺序)
func shuffle(witnesses []Node) {
	rand.Shuffle(len(witnesses), func(i, j int) { witnesses[i], witnesses[j] = witnesses[j], witnesses[i] })
}

// 计算区块哈希
func calculateHash(b Block) string {
	record := strconv.Itoa(b.Height) + b.PreHash + b.Producer + b.Timestamp
	h := sha256.New()
	h.Write([]byte(record))
	return hex.EncodeToString(h.Sum(nil))
}

func Run() {
	fmt.Println("---------- 启动 DPoS 演示 ----------")
	rand.Seed(time.Now().UnixNano())
	candidates := initNodes(20)
	witnesses := selectWitnesses(candidates, 10)

	fmt.Println("[DPoS] 选出的见证人:")
	for _, w := range witnesses {
		fmt.Printf("%s (%d票) ", w.Name, w.Votes)
	}
	fmt.Println()

	shuffle(witnesses)

	var blockchain []Block
	genesis := Block{Height: 1, PreHash: "00000", Producer: "Genesis", Timestamp: time.Now().String()}
	genesis.Hash = calculateHash(genesis)
	blockchain = append(blockchain, genesis)

	lastBlock := genesis
	for _, witness := range witnesses {
		time.Sleep(200 * time.Millisecond)
		newBlock := Block{
			Height:    lastBlock.Height + 1,
			PreHash:   lastBlock.Hash,
			Producer:  witness.Name,
			Timestamp: time.Now().Format("15:04:05"),
		}
		newBlock.Hash = calculateHash(newBlock)
		blockchain = append(blockchain, newBlock)
		lastBlock = newBlock
		fmt.Printf("[DPoS] 区块 #%d 由 [%s] 产出\n", newBlock.Height, newBlock.Producer)
	}
	fmt.Println("------------------------------------")
}
