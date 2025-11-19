package pow

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Block struct {
	LastHash  string
	Hash      string
	Data      string
	Timestamp string
	Height    int
	DiffNum   uint  // 挖矿难度
	Nonce     int64 // 挖矿随机数
}

func (b *Block) getHash() string {
	// ... (保持原代码逻辑不变) ...
	record := strconv.Itoa(b.Height) + b.LastHash + b.Data + b.Timestamp + strconv.Itoa(int(b.DiffNum)) + strconv.FormatInt(b.Nonce, 10)
	h := sha256.New()
	h.Write([]byte(record))
	return hex.EncodeToString(h.Sum(nil))
}

func mine(data string, lastBlock Block) Block {
	// ... (保持原代码逻辑不变) ...
	var newBlock Block
	newBlock.LastHash = lastBlock.Hash
	newBlock.Data = data
	newBlock.Timestamp = time.Now().Format("2006-01-02 15:04:05")
	newBlock.Height = lastBlock.Height + 1
	newBlock.DiffNum = 4 // 设置挖矿难度为4个前导0
	newBlock.Nonce = 0
	targetPrefix := strings.Repeat("0", int(newBlock.DiffNum)) // 目标哈希前缀
	fmt.Printf("[PoW] 开始挖矿区块 %d ...\n", newBlock.Height)
	for {
		hash := newBlock.getHash()
		if strings.HasPrefix(hash, targetPrefix) { // 找到符合难度要求的哈希，以四个0开头
			newBlock.Hash = hash
			fmt.Printf("[PoW] 挖矿成功! Nonce: %d, Hash: %s\n", newBlock.Nonce, hash)
			break
		}
		newBlock.Nonce++
	}
	return newBlock
}

func Run() {
	fmt.Println("---------- 启动 PoW 演示 ----------")
	var blockchain []Block
	genesisBlock := Block{
		LastHash:  "0000000000000000000000000000000000000000000000000000000000000000",
		Data:      "我是创世区块!",
		Timestamp: time.Now().Format("2006-01-02 15:04:05"),
		Height:    1,
		DiffNum:   0,
		Nonce:     0,
	}
	genesisBlock.Hash = genesisBlock.getHash()
	blockchain = append(blockchain, genesisBlock)

	for i := 0; i < 10; i++ {
		lastBlock := blockchain[len(blockchain)-1]
		newBlock := mine("数据 "+strconv.Itoa(i), lastBlock)
		blockchain = append(blockchain, newBlock)
		time.Sleep(500 * time.Millisecond)
	}
	fmt.Println("-----------------------------------")
}
