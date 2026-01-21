package crossshard

import (
	"context"
	"encoding/json"
	_ "encoding/json"
	"fmt"
	"github.com/streadway/amqp"
	"log"
	"os"
	"strings"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

const (
	contractAddr = "0xCdB2466aEBcCB2f83B94639908f2d5a952EA7f39" // 替换为你的智能合约地址
)

// EventMessage 结构体用于传递事件数据
type EventMessage struct {
	Sender common.Address `abi:"from"`
	To     common.Address `abi:"to"`
}

type TransferEvent struct {
	Sender string
	To     string
	Data   string
}

func loadABI(filePath string) (abi.ABI, error) {
	// 读取文件内容
	abiBytes, err := os.ReadFile(filePath)
	if err != nil {
		return abi.ABI{}, fmt.Errorf("failed to read ABI file: %v", err)
	}

	// 解析 ABI
	abiJSON, err := abi.JSON(strings.NewReader(string(abiBytes)))
	if err != nil {
		return abi.ABI{}, fmt.Errorf("failed to parse ABI: %v", err)
	}

	return abiJSON, nil
}

func ListenEvents(client *ethclient.Client, ch *amqp.Channel) {
	// 解析 ABI

	//parsedABI, err := loadABI("./Router_abi.json")
	parsedABI, err := loadABI("./Proxy.json")
	if err != nil {
		log.Fatal("Failed to parse contract ABI:", err)
	}

	// 过滤查询（监听特定合约地址）
	query := ethereum.FilterQuery{
		Addresses: []common.Address{common.HexToAddress(contractAddr)},
	}

	// 创建事件日志通道
	logs := make(chan types.Log)

	// 订阅合约事件
	_, err = client.SubscribeFilterLogs(context.Background(), query, logs)
	if err != nil {
		log.Fatal("Failed to subscribe to logs:", err)
	}
	//fmt.Println("Listening for PaymentReceived events...")
	fmt.Println("Listening for Transfer events...")
	// 监听日志
	for logEntry := range logs {
		// 解析事件
		var event EventMessage

		//err := parsedABI.UnpackIntoInterface(&event, "PaymentReceived", logEntry.Data)
		err := parsedABI.UnpackIntoInterface(&event, "Transfer", logEntry.Data)
		if err != nil {
			log.Println("Failed to unpack event:", err)
			continue
		}

		//fmt.Printf("🔔 Event: PaymentReceived -> From: %s, To: %s \n",
		fmt.Printf("🔔 Event: Transfer-> From: %s, To: %s \n",
			event.Sender.Hex(),
			event.To.Hex(),
		)

		// 获取交易call data
		txHash := common.HexToHash(logEntry.TxHash.Hex())
		fmt.Println(txHash)
		tx, _, err := client.TransactionByHash(context.Background(), txHash)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("input data: 0x%x\n", tx.Data())
		// 构建事件消息
		message := TransferEvent{
			Sender: event.Sender.Hex(),
			To:     event.To.Hex(),
			Data:   fmt.Sprintf("%x", tx.Data()), // 或 base64 编码
		}

		// 将事件消息发送到 RabbitMQ
		err = sendToRabbitMQ(ch, message)
		if err != nil {
			log.Printf("Failed to send message to RabbitMQ: %s", err)
		} else {
			log.Printf("send Event to RabbitMQ: %s ", message)
		}

	}
}

// 发送事件消息到 RabbitMQ
func sendToRabbitMQ(ch *amqp.Channel, message TransferEvent) error {
	// 将事件消息编码为 JSON 格式
	body, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %v", err)
	}

	// 发布消息到 RabbitMQ 队列
	err = ch.Publish(
		"cs_exchange",
		"input", // 队列key
		false,   // 是否持久化
		false,   // 是否强制发布
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
	if err != nil {
		return fmt.Errorf("failed to publish a message: %v", err)
	}

	fmt.Println("Message sent to RabbitMQ")
	return nil
}
