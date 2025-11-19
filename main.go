package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	// 引入子模块，前缀是 go.mod 中定义的 module 名
	"consensus-lab/dpos"
	"consensus-lab/pos"
	"consensus-lab/pow"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=== 区块链共识机制实验平台 ===")
		fmt.Println("1. 运行 PoW (工作量证明)")
		fmt.Println("2. 运行 PoS (权益证明)")
		fmt.Println("3. 运行 DPoS (委托权益证明)")
		fmt.Println("q. 退出")
		fmt.Print("请输入选项: ")

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		switch input {
		case "1":
			pow.Run()
		case "2":
			pos.Run()
		case "3":
			dpos.Run()
		case "q", "exit":
			fmt.Println("退出程序")
			return
		default:
			fmt.Println("无效选项，请重新输入")
		}
	}
}
