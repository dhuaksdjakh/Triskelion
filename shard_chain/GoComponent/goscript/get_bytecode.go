package SC_clone

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"log"
	"math/big"
	"os"
	"time"

	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/ethereum/go-ethereum/core/types"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

const (
	keystoreFile = "./start.key"
	passphrase   = ""
)

func GetCode(client *ethclient.Client, address common.Address) []byte {

	bytecode, err := client.CodeAt(context.Background(), address, nil)
	if err != nil {
		log.Fatalf("获取合约字节码失败: %v", err)
	}

	if len(bytecode) == 0 {
		fmt.Println("该地址上没有部署合约")
	} else {
		fmt.Println("合约字节码已获取")
	}
	return bytecode
}

func GetInputFromTx(client *ethclient.Client, TxHash string) []byte {
	txHash := common.HexToHash(TxHash)
	tx, _, err := client.TransactionByHash(context.Background(), txHash)
	if err != nil {
		log.Fatal(err)
	}

	if len(tx.Data()) == 0 {
		fmt.Println("tx didnt deploy SC")
	} else {
		fmt.Println("get SC byte successful")
	}
	return tx.Data()
}

func decryptKeystore(keystorePath, password string) (*ecdsa.PrivateKey, common.Address) {
	keystoreBytes, err := os.ReadFile(keystorePath)
	if err != nil {
		log.Fatal("❌ read keystore fail:", err)
	}

	key, err := keystore.DecryptKey(keystoreBytes, password)
	if err != nil {
		log.Fatal("❌ fail: check password", err)
	}

	fmt.Println("🔓 successful! account:", key.Address.Hex())

	return key.PrivateKey, key.Address
}

func CloneCode(client *ethclient.Client, creationCode []byte) {
	privateKey, fromAddress := decryptKeystore(keystoreFile, passphrase)

	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Fatal("❌ get nonce fail:", err)
	}

	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal("❌ get Gas price fail:", err)
	}

	gasLimit := uint64(3000000)

	tx := types.NewTx(&types.LegacyTx{
		Nonce:    nonce,
		To:       nil,
		Value:    big.NewInt(0),
		Gas:      gasLimit,
		GasPrice: gasPrice,
		Data:     creationCode,
	})

	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		log.Fatal("❌ get chain ID fail:", err)
	}

	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
	if err != nil {
		log.Fatal("❌ sign tx fail:", err)
	}

	err = client.SendTransaction(context.Background(), signedTx)
	if err != nil {
		log.Fatal("❌ send tx fail:", err)
	}

	fmt.Println("🚀 success, tx hash:", signedTx.Hash().Hex())
	time.Sleep(5 * time.Second)
	receipt, err := client.TransactionReceipt(context.Background(), signedTx.Hash())
	if err != nil {
		log.Fatal("Error getting receipt:", err)
	}

	contractAddress := receipt.ContractAddress
	fmt.Println("📬 Contract deployed at:", contractAddress.Hex())
}
