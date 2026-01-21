package crossshard

import (
	"context"
	"crypto/ecdsa"
	"encoding/hex"
	"fmt"
	"github.com/ethereum/go-ethereum/crypto"
	"log"
	"math/big"
	"os"

	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

const (
	keystoreFile = "./start.key" // keystore 文件路径
	passphrase   = ""
	toAddress    = "0xc3f8f4116ed5d1445297492cf65fa1b209766dd9" // eth.accounts[0]
	from         = "0x4a63e0981392659a415df8704455bd1e47fce000" // 目标账户
	private      = "4f312cd5dbdae2836ed8d02f0554100740ef671a906d0962293bf5e72a7b555a"
)

func decryptKeystore(keystorePath, password string) (*ecdsa.PrivateKey, common.Address) {
	// 读取 keystore 文件
	keystoreBytes, err := os.ReadFile(keystorePath)
	if err != nil {
		log.Fatal("❌ 读取 keystore 失败:", err)
	}

	// 解密 keystore
	key, err := keystore.DecryptKey(keystoreBytes, password)
	if err != nil {
		log.Fatal("❌ 解密 keystore 失败: 请检查密码", err)
	}

	fmt.Println("🔓 Keystore 解密成功！账户地址:", key.Address.Hex())

	return key.PrivateKey, key.Address
}

// **创建并发送交易**
func SendTransaction(client *ethclient.Client) {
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
	value := big.NewInt(1000000000000000000) // 1 ETH
	gasLimit := uint64(21000)                // 普通转账 gas 限制
	to := common.HexToAddress(toAddress)

	// 创建交易
	tx := types.NewTx(&types.LegacyTx{
		Nonce:    nonce,
		To:       &to,
		Value:    value,
		Gas:      gasLimit,
		GasPrice: gasPrice,
		Data:     nil,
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
