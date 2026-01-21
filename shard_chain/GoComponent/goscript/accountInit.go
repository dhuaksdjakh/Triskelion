package main

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"log"
	"math/big"
	"os"

	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

func loadKeystoreAccount(path string, password string) (*ecdsa.PrivateKey, common.Address, error) {
	keyJson, err := os.ReadFile(path)
	if err != nil {
		return nil, common.Address{}, err
	}
	key, err := keystore.DecryptKey(keyJson, password)
	if err != nil {
		return nil, common.Address{}, err
	}
	return key.PrivateKey, key.Address, nil
}

func sendEther(client *ethclient.Client, from common.Address, priv *ecdsa.PrivateKey, to common.Address) error {
	nonce, err := client.PendingNonceAt(context.Background(), from)
	if err != nil {
		return err
	}
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		return err
	}
	tx := types.NewTx(&types.LegacyTx{
		Nonce:    nonce,
		To:       &to,
		Value:    big.NewInt(0).Mul(big.NewInt(100), big.NewInt(1e18)), // 100 ETH
		Gas:      21000,
		GasPrice: gasPrice,
	})

	chainID, _ := client.NetworkID(context.Background())
	signedTx, err := types.SignTx(tx, types.LatestSignerForChainID(chainID), priv)
	if err != nil {
		return err
	}
	err = client.SendTransaction(context.Background(), signedTx)
	if err != nil {
		return err
	}
	fmt.Println("tx send:", signedTx.Hash().Hex())
	return nil
}

func initSend(client *ethclient.Client) error {

	password := ""
	_, acc1Addr, _ := loadKeystoreAccount("../account/keystore/91a60386718a10ac51de0115b312ab97aaaa5b46", password)
	_, acc2Addr, _ := loadKeystoreAccount("../account/keystore/71562b71999873db5b286df957af199ec94617f7", password)

	fromPrivKey, fromAddr, _ := loadKeystoreAccount("../account/keystore/6797f8cc2281b49576a514f2dbe93afe1d440b80", password)

	err := sendEther(client, fromAddr, fromPrivKey, acc1Addr)
	if err != nil {
		log.Println("send to acc1 fail:", err)
	}

	for i := 0; i < 10; i++ {
		err = sendEther(client, fromAddr, fromPrivKey, acc2Addr)
		if err != nil {
			log.Println("send to acc2 fail:", err)
		}
	}

	return nil
}
