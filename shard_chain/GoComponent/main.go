package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"shardGo/SC_clone"
	"shardGo/crossshard"
	"strings"

	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/streadway/amqp"
)

const (
	rabbitMQURL  = "amqp://guest:guest@localhost:5672/"
	exchangeName = "cross_shard_exchange"
	txAddress    = "0xC3f8F4116ed5D1445297492cf65fa1b209766dD9"
)

type BlockHeader struct {
	Number     string `json:"number"`
	Hash       string `json:"hash"`
	ParentHash string `json:"parentHash"`
}

func main() {
	shard_name := os.Args[1]
	wsEndpoint := "ws://localhost:" + os.Args[2]
	fmt.Println("Shard node started...")

	conn, err := amqp.Dial(rabbitMQURL)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open a channel: %v", err)
	}
	defer ch.Close()

	client, err := ethclient.Dial(wsEndpoint)
	if err != nil {
		log.Fatal("❌ connected to shard fail:", err)
	}
	fmt.Println("✅ connected to shard successfully")

	go crossshard.SubscribeNewBlocks(client, txAddress)
	crossshard.SendTransaction(client)
	go crossshard.ListenEvents(client, ch)
	go crossshard.HandleEvents(shard_name, client, ch)

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print(">>> (enter 'quit' to exit) ：")
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("读取失败：", err)
			continue
		}

		input = strings.TrimSpace(input)

		if input == "quit" {
			fmt.Println("👋 bye！程序退出。")
			break
		} else {
			fmt.Println("enter Tx hash:")
			input, _ = reader.ReadString('\n')
			input = strings.TrimSpace(input)
			creationCodes := SC_clone.GetInputFromTx(client, input)
			SC_clone.CloneCode(client, creationCodes)
		}

	}
}
