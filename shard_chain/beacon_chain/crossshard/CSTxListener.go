package crossshard

import (
	"context"
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"log"
	"math/big"
)

// SubscribePendingTxs 监听 pending 交易
func SubscribeNewBlocks(client *ethclient.Client, targetAddress string) {
	// 2️⃣ 监听新区块
	headers := make(chan *types.Header)
	sub, err := client.SubscribeNewHead(context.Background(), headers)
	if err != nil {
		log.Fatal("❌ 监听新区块失败:", err)
	}
	defer sub.Unsubscribe()

	fmt.Println("📡 监听新区块中...")

	// 3️⃣ 遍历新区块的交易
	for header := range headers {
		fmt.Println("🔷 发现新区块:", header.Number.String())
		block, err := client.BlockByNumber(context.Background(), header.Number)
		if err != nil {
			log.Fatal("❌ 获取区块失败:", err)
		}

		for _, tx := range block.Transactions() {
			to := tx.To()
			value := tx.Value()

			// 过滤目标地址的交易
			if to != nil && to.Hex() == common.HexToAddress(targetAddress).Hex() {
				ethValue := new(big.Float).Quo(new(big.Float).SetInt(value), big.NewFloat(1e18))
				fmt.Printf("📌 交易哈希: %s\n", tx.Hash().Hex())
				fmt.Printf("💰 交易金额: %s ETH\n", ethValue.Text('f', 6))
			}
		}
	}
}
