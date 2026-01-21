package crossshard

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/streadway/amqp"
	"log"
	"math/big"
)

func HandleEvents(qname string, client *ethclient.Client, ch *amqp.Channel) {
	// 接收消息并处理
	messages, err := ch.Consume(
		qname, // 队列名
		"",    // 消费者标签
		true,  // 自动确认
		false, // 不独占
		false, // 不等待
		false, // 不阻塞
		nil,   // 参数
	)
	if err != nil {
		log.Fatalf("Failed to register a consumer: %v", err)
	}

	for msg := range messages {
		fmt.Printf("Received a cross-shard message: %s\n", msg.Body)
		executeCSE(client, msg)
	}
}

func executeCSE(client *ethclient.Client, msg amqp.Delivery) {
	var event TransferEvent
	err := json.Unmarshal(msg.Body, &event)
	if err != nil {
		log.Println("消息解析失败:", err)
	}
	toAddr := common.HexToAddress(event.To)
	rawData, _ := hex.DecodeString(event.Data)
	//privateKey, fromAddress := decryptKeystore(keystoreFile, passphrase)
	fromAddress := common.HexToAddress(from)
	keyBytes, err := hex.DecodeString(private)
	privateKey, err := crypto.ToECDSA(keyBytes)
	// 获取 nonce
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Fatal("❌ 获取 nonce 失败:", err)
	}

	// 获取 gas 价格
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal("❌ 获取 Gas 价格失败:", err)
	}

	// 设置交易参数
	gasLimit := uint64(3000000)

	// 创建交易
	tx := types.NewTx(&types.LegacyTx{
		Nonce:    nonce,
		To:       &toAddr,
		Value:    big.NewInt(0),
		Gas:      gasLimit,
		GasPrice: gasPrice,
		Data:     rawData,
	})

	// 获取链 ID（EIP-155 需要）
	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		log.Fatal("❌ 获取链 ID 失败:", err)
	}

	// 用私钥签名交易
	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
	if err != nil {
		log.Fatal("❌ 交易签名失败:", err)
	}

	// 发送交易
	err = client.SendTransaction(context.Background(), signedTx)
	if err != nil {
		log.Fatal("❌ 发送交易失败:", err)
	}

	fmt.Println("🚀 交易已发送，交易哈希:", signedTx.Hash().Hex())
}
