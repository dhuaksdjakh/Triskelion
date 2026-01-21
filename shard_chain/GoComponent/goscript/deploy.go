package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

type DeployResult struct {
	ContractName string `json:"contract"`
	Address      string `json:"address"`
	TxHash       string `json:"tx"`
}

func compileSolidity(file string) (json.RawMessage, string, error) {
	cmd := exec.Command("solc", "--combined-json", "abi,bin", file)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return nil, "", err
	}
	var result struct {
		Contracts map[string]struct {
			ABI json.RawMessage `json:"abi"`
			Bin string          `json:"bin"`
		} `json:"contracts"`
	}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		return nil, "", err
	}
	for _, c := range result.Contracts {
		return c.ABI, c.Bin, nil
	}
	return nil, "", fmt.Errorf("no contracts found")
}

func deploy(client *ethclient.Client, priv *ecdsa.PrivateKey, binHex string) (common.Address, common.Hash, error) {
	from := crypto.PubkeyToAddress(priv.PublicKey)
	nonce, _ := client.PendingNonceAt(context.Background(), from)
	gasPrice, _ := client.SuggestGasPrice(context.Background())
	chainID := big.NewInt(1337)
	auth, _ := bind.NewKeyedTransactorWithChainID(priv, chainID)
	auth.Nonce = big.NewInt(int64(nonce))
	auth.GasLimit = uint64(3000000)
	auth.GasPrice = gasPrice

	bytecode := common.FromHex("0x" + binHex)

	tx := types.NewTx(&types.LegacyTx{
		Nonce:    nonce,
		To:       nil,
		Value:    big.NewInt(0),
		Gas:      auth.GasLimit,
		GasPrice: gasPrice,
		Data:     bytecode,
	})
	signedTx, _ := types.SignTx(tx, types.LatestSignerForChainID(chainID), priv)
	if err := client.SendTransaction(context.Background(), signedTx); err != nil {
		return common.Address{}, signedTx.Hash(), err
	}

	receipt, err := bind.WaitDeployed(context.Background(), client, signedTx)
	if err != nil {
		return common.Address{}, signedTx.Hash(), err
	}

	return receipt, signedTx.Hash(), nil
}

func loadBinHex(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	s := strings.TrimSpace(string(b))
	if len(s)%2 != 0 {
		return "", fmt.Errorf("hex length is odd, file may be truncated")
	}
	if _, err := hex.DecodeString(s); err != nil {
		return "", fmt.Errorf("invalid hex in %s: %w", path, err)
	}
	return s, nil
}

func contractDeploy(path string, client *ethclient.Client) {
	password := ""
	priv, _, _ := loadKeystoreAccount("../account/keystore/6797f8cc2281b49576a514f2dbe93afe1d440b80", password) // Replace with your real private key
	binHex, _ := loadBinHex(path)
	results := []DeployResult{}

	_ = filepath.Walk("./script/contracts", func(path string, info os.FileInfo, err error) error {
		if err != nil || !strings.HasSuffix(path, ".sol") {
			return nil
		}
		name := filepath.Base(path)
		if err != nil {
			return fmt.Errorf("compile failed for %s: %v", name, err)
		}
		for i := 0; i < 10; i++ {
			addr, txHash, err := deploy(client, priv, binHex)
			if err != nil {
				return fmt.Errorf("deploy failed for %s: %v", name, err)
			}
			results = append(results, DeployResult{ContractName: name, Address: addr.Hex(), TxHash: txHash.Hex()})
			fmt.Printf("✅ Deployed %s to %s (tx: %s)\n", name, addr.Hex(), txHash.Hex())
		}

		return nil
	})

	f, _ := os.Create("addresses.json")
	defer f.Close()
	json.NewEncoder(f).Encode(results)
}

func contractDeploy2SH(client *ethclient.Client, path string, name string) (error, string) {
	priv, err := crypto.HexToECDSA("4f312cd5dbdae2836ed8d02f0554100740ef671a906d0962293bf5e72a7b555a")
	if err != nil {
		panic(err)
	}
	binHex, _ := loadBinHex(path)
	results := []DeployResult{}
	addr, txHash, err := deploy(client, priv, binHex)
	if err != nil {
		return fmt.Errorf("deploy failed for %s: %v", name, err), ""
	}
	results = append(results, DeployResult{ContractName: name, Address: addr.Hex(), TxHash: txHash.Hex()})
	fmt.Printf("shard%d ✅ Deployed %s to %s (tx: %s)\n", 1, name, addr.Hex(), txHash.Hex())

	return nil, addr.Hex()
}

func contDeploy2SH(clients [4]*ethclient.Client, keys [4]string, path string, name string) ([4]string, error) {
	binHex, _ := loadBinHex(path)
	var addrs [4]string
	for i := 0; i < 4; i++ {
		priv, err := crypto.HexToECDSA(keys[i])
		if err != nil {
			panic(err)
		}
		addr, txHash, err := deploy(clients[i], priv, binHex)
		if err != nil {
			return addrs, fmt.Errorf("deploy failed for %s: %v", name, err)
		}
		addrs[i] = addr.Hex()
		fmt.Printf("shard%d ✅ Deployed %s to %s (tx: %s)\n", 1, name, addr.Hex(), txHash.Hex())
	}
	return addrs, nil
}
