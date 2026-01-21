package main

import (
	"context"
	"crypto/ecdsa"
	"log"
	"math/big"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"golang.org/x/sync/errgroup"
)

func sendTx(client *ethclient.Client) {
	ctx := context.Background()
	privKey, _, _ := loadKeystoreAccount("../account/keystore/6797f8cc2281b49576a514f2dbe93afe1d440b80", "") // Replace with your real private key
	chainID := big.NewInt(1337)

	auth, err := bind.NewKeyedTransactorWithChainID(privKey, chainID)
	if err != nil {
		log.Fatal(err)
	}

	tokenAddr := common.HexToAddress("0x6cC1dDaebD504bC789E51193fA2Bdb56Cf5c8a5f")
	token, err := NewTOKEN(tokenAddr, client)
	if err != nil {
		log.Fatal(err)
	}

	decimals, err := token.Decimals(&bind.CallOpts{Context: ctx})
	if err != nil {
		log.Fatal(err)
	}
	amount := new(big.Int).Mul(
		big.NewInt(1),
		new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil),
	)

	to := common.HexToAddress("0x91a60386718a10ac51de0115b312ab97aaaa5b46")
	tx, err := token.Transfer(auth, to, amount)
	if err != nil {
		log.Fatal("transfer failed:", err)
	}
	log.Println("tx sent:", tx.Hash().Hex())

	rcpt, err := bind.WaitMined(ctx, client, tx)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("status=%d, block=%d\n", rcpt.Status, rcpt.BlockNumber.Uint64())
}

func sendTxs(client *ethclient.Client, number int) {
	ctx := context.Background()
	priv, err := crypto.HexToECDSA("4f312cd5dbdae2836ed8d02f0554100740ef671a906d0962293bf5e72a7b555a")
	if err != nil {
		panic(err)
	}
	chainID := big.NewInt(1337)
	from := crypto.PubkeyToAddress(priv.PublicKey)

	tokenAddr := common.HexToAddress("0x732d88a7d230bF5c7E58CFd8118e288d3D17d59a")
	token, err := NewTOKEN(tokenAddr, client)
	if err != nil {
		log.Fatal(err)
	}

	dec, _ := token.Decimals(&bind.CallOpts{Context: ctx})
	amount := new(big.Int).Exp(big.NewInt(1), big.NewInt(int64(dec)), nil) // 10^dec

	to := common.HexToAddress("0xc3f8f4116ed5d1445297492cf65fa1b209766dd9")

	base, _ := client.PendingNonceAt(ctx, from)

	var sendWG sync.WaitGroup
	txs := make([]*types.Transaction, 0, number)
	txsMu := sync.Mutex{}

	startSubmit := time.Now()

	for i := 0; i < number; i++ {
		nonce := base + uint64(i)
		sendWG.Add(1)
		go func(nonce uint64) {
			defer sendWG.Done()

			auth, err := bind.NewKeyedTransactorWithChainID(priv, chainID)
			if err != nil {
				log.Println("auth:", err)
				return
			}
			auth.Nonce = new(big.Int).SetUint64(nonce)

			auth.GasLimit = 100_000
			auth.GasPrice = big.NewInt(10_000)
			tx, err := token.Transfer(auth, to, amount)
			if err != nil {
				log.Printf("send err nonce=%d: %v", nonce, err)
				return
			}
			txsMu.Lock()
			txs = append(txs, tx)
			txsMu.Unlock()
		}(nonce)
	}
	sendWG.Wait()
	elapsedSubmit := time.Since(startSubmit)
	log.Printf("submitted %d/%d txs in %s", len(txs), number, elapsedSubmit)

	type minedInfo struct {
		Hash     common.Hash
		BlockNum uint64
		Ts       uint64
	}
	mined := make([]minedInfo, 0, len(txs))
	mu := sync.Mutex{}

	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(32)

	startMined := time.Now()
	for _, tx := range txs {
		tx := tx
		g.Go(func() error {

			receipt, err := bind.WaitMined(ctx, client, tx)
			if err != nil {
				log.Printf("wait mined err tx=%s: %v", tx.Hash().Hex(), err)
				return nil
			}
			if receipt == nil || receipt.BlockNumber == nil {
				return nil
			}

			header, err := client.HeaderByNumber(ctx, receipt.BlockNumber)
			if err != nil {
				log.Printf("header err block=%s: %v", receipt.BlockNumber.String(), err)
				return nil
			}

			info := minedInfo{
				Hash:     tx.Hash(),
				BlockNum: receipt.BlockNumber.Uint64(),
				Ts:       header.Time,
			}
			mu.Lock()
			mined = append(mined, info)
			mu.Unlock()
			return nil
		})
	}
	_ = g.Wait()
	elapsedMined := time.Since(startMined)

	if len(mined) == 0 {
		log.Println("no receipts mined; cannot compute first/last block")
		return
	}

	sort.Slice(mined, func(i, j int) bool {
		if mined[i].BlockNum == mined[j].BlockNum {
			return mined[i].Ts < mined[j].Ts
		}
		return mined[i].BlockNum < mined[j].BlockNum
	})
	first := mined[0]
	last := mined[len(mined)-1]

	firstTime := time.Unix(int64(first.Ts), 0)
	lastTime := time.Unix(int64(last.Ts), 0)

	spanSec := lastTime.Sub(firstTime).Seconds()
	tps := 0.0
	if spanSec > 0 {
		tps = float64(len(mined)) / spanSec
	}

	log.Printf("MINED: ok=%d/%d, wait=%s", len(mined), len(txs), elapsedMined)
	log.Printf("FIRST  block=%d  time=%s  tx=%s", first.BlockNum, firstTime.Format(time.RFC3339), first.Hash.Hex())
	log.Printf("LAST   block=%d  time=%s  tx=%s", last.BlockNum, lastTime.Format(time.RFC3339), last.Hash.Hex())
	log.Printf("TPS ≈ %.2f (ok/Δt by block timestamps)", tps)
}

func sendBenchTxs(client *ethclient.Client, number int, addr string) {
	ctx := context.Background()
	priv, err := crypto.HexToECDSA("4f312cd5dbdae2836ed8d02f0554100740ef671a906d0962293bf5e72a7b555a")
	if err != nil {
		panic(err)
	}
	chainID := big.NewInt(1337)
	from := crypto.PubkeyToAddress(priv.PublicKey)

	tokenAddr := common.HexToAddress(addr)
	token, err := NewTOKEN(tokenAddr, client)
	if err != nil {
		log.Fatal(err)
	}

	dec, _ := token.Decimals(&bind.CallOpts{Context: ctx})
	amount := new(big.Int).Exp(big.NewInt(1), big.NewInt(int64(dec)), nil) // 10^dec

	to := common.HexToAddress("0xc3f8f4116ed5d1445297492cf65fa1b209766dd9")

	base, _ := client.PendingNonceAt(ctx, from)
	rest := number % 90000
	turn := number / 90000
	var sendWG sync.WaitGroup
	txs := make([]*types.Transaction, 0, number)
	txsMu := sync.Mutex{}

	startSubmit := time.Now()
	for j := 0; j < turn; j++ {
		for i := 0; i < 90000; i++ {
			nonce := base + uint64(i+90000*j)
			sendWG.Add(1)
			go func(nonce uint64) {
				defer sendWG.Done()

				auth, err := bind.NewKeyedTransactorWithChainID(priv, chainID)
				if err != nil {
					log.Println("auth:", err)
					return
				}
				auth.Nonce = new(big.Int).SetUint64(nonce)

				auth.GasLimit = 100_000
				auth.GasPrice = big.NewInt(10_000)
				tx, err := token.Transfer(auth, to, amount)
				if err != nil {
					log.Printf("send err nonce=%d: %v", nonce, err)
					return
				}
				txsMu.Lock()
				txs = append(txs, tx)
				txsMu.Unlock()
			}(nonce)
		}
		time.Sleep(40 * time.Second)
	}

	for i := 0; i < rest; i++ {
		nonce := base + uint64(i+90000*turn)
		sendWG.Add(1)
		go func(nonce uint64) {
			defer sendWG.Done()

			auth, err := bind.NewKeyedTransactorWithChainID(priv, chainID)
			if err != nil {
				log.Println("auth:", err)
				return
			}
			auth.Nonce = new(big.Int).SetUint64(nonce)

			auth.GasLimit = 100_000
			auth.GasPrice = big.NewInt(10_000)
			tx, err := token.Transfer(auth, to, amount)
			if err != nil {
				log.Printf("send err nonce=%d: %v", nonce, err)
				return
			}
			txsMu.Lock()
			txs = append(txs, tx)
			txsMu.Unlock()
		}(nonce)
	}
	sendWG.Wait()

	type minedInfo struct {
		Hash     common.Hash
		BlockNum uint64
		Ts       uint64
	}
	mined := make([]minedInfo, 0, len(txs))
	mu := sync.Mutex{}

	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(32)

	//startMined := time.Now()
	for _, tx := range txs {
		tx := tx
		g.Go(func() error {

			receipt, err := bind.WaitMined(ctx, client, tx)
			if err != nil {

				log.Printf("wait mined err tx=%s: %v", tx.Hash().Hex(), err)
				return nil
			}
			if receipt == nil || receipt.BlockNumber == nil {
				return nil
			}

			header, err := client.HeaderByNumber(ctx, receipt.BlockNumber)
			if err != nil {
				log.Printf("header err block=%s: %v", receipt.BlockNumber.String(), err)
				return nil
			}

			info := minedInfo{
				Hash:     tx.Hash(),
				BlockNum: receipt.BlockNumber.Uint64(),
				Ts:       header.Time,
			}
			mu.Lock()
			mined = append(mined, info)
			mu.Unlock()
			return nil
		})
	}
	_ = g.Wait()

	if len(mined) == 0 {
		log.Println("no receipts mined; cannot compute first/last block")
		return
	}

	sort.Slice(mined, func(i, j int) bool {
		if mined[i].BlockNum == mined[j].BlockNum {
			return mined[i].Ts < mined[j].Ts
		}
		return mined[i].BlockNum < mined[j].BlockNum
	})
	first := mined[0]
	last := mined[len(mined)-1]

	firstTime := time.Unix(int64(first.Ts), 0)
	lastTime := time.Unix(int64(last.Ts), 0)

	spanSec := lastTime.Sub(firstTime).Seconds()
	tps := 0.0
	if spanSec > 0 {
		tps = float64(len(mined)) / spanSec
	}

	log.Printf("MINED: ok=%d/%d, wait=%s", len(mined), len(txs), time.Since(startSubmit))
	log.Printf("FIRST  block=%d  time=%s  tx=%s", first.BlockNum, firstTime.Format(time.RFC3339), first.Hash.Hex())
	log.Printf("LAST   block=%d  time=%s  tx=%s", last.BlockNum, lastTime.Format(time.RFC3339), last.Hash.Hex())
	log.Printf("TPS ≈ %.2f (ok/Δt by block timestamps)", tps)
}

func sendMBenchTxs(clients [4]*ethclient.Client, keys [4]string, number int, addrs [4]string) {
	bench := 1000
	ctx := context.Background()
	chainID := big.NewInt(1337)
	var tokens [4]*TOKEN
	var bases [4]uint64
	var privs [4]*ecdsa.PrivateKey
	var tos [4]common.Address
	var amount *big.Int
	for s := 0; s < 4; s++ {
		priv, err := crypto.HexToECDSA(keys[s])
		if err != nil {
			panic(err)
		}
		privs[s] = priv
		from := crypto.PubkeyToAddress(priv.PublicKey)
		priv2, err := crypto.HexToECDSA(keys[(s+1)%4])
		if err != nil {
			panic(err)
		}
		to := crypto.PubkeyToAddress(priv2.PublicKey)
		tos[s] = to
		tokenAddr := common.HexToAddress(addrs[s])
		token, err := NewTOKEN(tokenAddr, clients[s])
		if err != nil {
			log.Fatal(err)
		}
		tokens[s] = token
		dec, _ := token.Decimals(&bind.CallOpts{Context: ctx})
		amount = new(big.Int).Exp(big.NewInt(1), big.NewInt(int64(dec)), nil) // 10^dec
		base, _ := clients[s].PendingNonceAt(ctx, from)
		bases[s] = base
	}

	rest := number % bench
	turn := number / bench
	var sendWG sync.WaitGroup
	txs := make([]*types.Transaction, 0, number)
	txsMu := sync.Mutex{}

	startSubmit := time.Now()
	for j := 0; j < turn; j++ {
		for i := 0; i < bench; i++ {
			nonce := bases[j%4] + uint64(i+bench*(j/4))
			sendWG.Add(1)
			go func(nonce uint64) {
				defer sendWG.Done()

				auth, err := bind.NewKeyedTransactorWithChainID(privs[j%4], chainID)
				if err != nil {
					log.Println("auth:", err)
					return
				}
				auth.Nonce = new(big.Int).SetUint64(nonce)
				auth.GasLimit = 100_000
				auth.GasPrice = big.NewInt(10_000)
				tx, err := tokens[j%4].Transfer(auth, tos[j%4], amount)
				if err != nil {
					log.Printf("send err nonce=%d: %v", nonce, err)
					return
				}
				txsMu.Lock()
				txs = append(txs, tx)
				txsMu.Unlock()
			}(nonce)
		}
		time.Sleep(1000 * time.Millisecond)
	}

	for i := 0; i < rest; i++ {
		nonce := bases[(turn+1)%4] + uint64(i+bench*turn)
		sendWG.Add(1)
		go func(nonce uint64) {
			defer sendWG.Done()

			auth, err := bind.NewKeyedTransactorWithChainID(privs[turn%4], chainID)
			if err != nil {
				log.Println("auth:", err)
				return
			}
			auth.Nonce = new(big.Int).SetUint64(nonce)
			auth.GasLimit = 100_000
			auth.GasPrice = big.NewInt(10_000)
			tx, err := tokens[turn%4].Transfer(auth, tos[turn%4], amount)
			if err != nil {
				log.Printf("send err nonce=%d: %v", nonce, err)
				return
			}
			txsMu.Lock()
			txs = append(txs, tx)
			txsMu.Unlock()
		}(nonce)
	}
	sendWG.Wait()

	type minedInfo struct {
		Hash     common.Hash
		BlockNum uint64
		Ts       uint64
	}
	mined := make([]minedInfo, 0, len(txs))
	mu := sync.Mutex{}

	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(32)

	for _, tx := range txs {
		tx := tx
		g.Go(func() error {
			receipt, err := bind.WaitMined(ctx, clients[0], tx)
			if err != nil {
				log.Printf("wait mined err tx=%s: %v", tx.Hash().Hex(), err)
				return nil
			}
			if receipt == nil || receipt.BlockNumber == nil {
				return nil
			}

			header, err := clients[0].HeaderByNumber(ctx, receipt.BlockNumber)
			if err != nil {
				log.Printf("header err block=%s: %v", receipt.BlockNumber.String(), err)
				return nil
			}

			info := minedInfo{
				Hash:     tx.Hash(),
				BlockNum: receipt.BlockNumber.Uint64(),
				Ts:       header.Time,
			}
			mu.Lock()
			mined = append(mined, info)
			mu.Unlock()
			return nil
		})
	}
	_ = g.Wait()

	if len(mined) == 0 {
		log.Println("no receipts mined; cannot compute first/last block")
		return
	}

	sort.Slice(mined, func(i, j int) bool {
		if mined[i].BlockNum == mined[j].BlockNum {
			return mined[i].Ts < mined[j].Ts
		}
		return mined[i].BlockNum < mined[j].BlockNum
	})
	first := mined[0]
	last := mined[len(mined)-1]

	firstTime := time.Unix(int64(first.Ts), 0)
	lastTime := time.Unix(int64(last.Ts), 0)

	spanSec := lastTime.Sub(firstTime).Seconds()
	tps := 0.0
	if spanSec > 0 {
		tps = float64(len(txs)) / spanSec
	}

	log.Printf("MINED: ok=%d/%d, wait=%s", len(mined), len(txs), time.Since(startSubmit))
	log.Printf("FIRST  block=%d  time=%s  tx=%s", first.BlockNum, firstTime.Format(time.RFC3339), first.Hash.Hex())
	log.Printf("LAST   block=%d  time=%s  tx=%s", last.BlockNum, lastTime.Format(time.RFC3339), last.Hash.Hex())
	log.Printf("TPS ≈ %.2f (ok/Δt by block timestamps)", tps)
}

func sendCurBenchTxs(clients [4]*ethclient.Client, keys [4]string, number int, addrs [4]string) {
	bench := 1000
	ctx := context.Background()
	chainID := big.NewInt(1337)
	var tokens [4]*TOKEN
	var bases [4]uint64
	var privs [4]*ecdsa.PrivateKey
	var tos [4]common.Address
	var amount *big.Int
	for s := 0; s < 4; s++ {
		priv, err := crypto.HexToECDSA(keys[s])
		if err != nil {
			panic(err)
		}
		privs[s] = priv
		from := crypto.PubkeyToAddress(priv.PublicKey)
		priv2, err := crypto.HexToECDSA(keys[(s+1)%4])
		if err != nil {
			panic(err)
		}
		to := crypto.PubkeyToAddress(priv2.PublicKey)
		tos[s] = to
		tokenAddr := common.HexToAddress(addrs[s])
		token, err := NewTOKEN(tokenAddr, clients[s])
		if err != nil {
			log.Fatal(err)
		}
		tokens[s] = token
		dec, _ := token.Decimals(&bind.CallOpts{Context: ctx})
		amount = new(big.Int).Exp(big.NewInt(1), big.NewInt(int64(dec)), nil) // 10^dec
		base, _ := clients[s].PendingNonceAt(ctx, from)
		bases[s] = base
	}

	rest := number % bench
	turn := number / bench
	var sendWG sync.WaitGroup
	txs := make([]*types.Transaction, 0, number)
	txsMu := sync.Mutex{}

	for j := 0; j < turn; j++ {
		for i := 0; i < bench; i++ {
			nonce := bases[j%4] + uint64(i+bench*(j/4))
			sendWG.Add(1)
			go func(nonce uint64) {
				defer sendWG.Done()

				auth, err := bind.NewKeyedTransactorWithChainID(privs[j%4], chainID)
				if err != nil {
					log.Println("auth:", err)
					return
				}
				auth.Nonce = new(big.Int).SetUint64(nonce)

				auth.GasLimit = 100_000
				auth.GasPrice = big.NewInt(10_000)
				tx, err := tokens[j%4].Transfer(auth, tos[j%4], amount)
				if err != nil {
					log.Printf("send err nonce=%d: %v", nonce, err)
					return
				}
				txsMu.Lock()
				txs = append(txs, tx)
				txsMu.Unlock()
			}(nonce)
		}
		time.Sleep(1000 * time.Millisecond)
	}

	for i := 0; i < rest; i++ {
		nonce := bases[(turn+1)%4] + uint64(i+bench*turn)
		sendWG.Add(1)
		go func(nonce uint64) {
			defer sendWG.Done()

			auth, err := bind.NewKeyedTransactorWithChainID(privs[turn%4], chainID)
			if err != nil {
				log.Println("auth:", err)
				return
			}
			auth.Nonce = new(big.Int).SetUint64(nonce)

			auth.GasLimit = 100_000
			auth.GasPrice = big.NewInt(10_000)
			tx, err := tokens[turn%4].Transfer(auth, tos[turn%4], amount)
			if err != nil {
				log.Printf("send err nonce=%d: %v", nonce, err)
				return
			}
			txsMu.Lock()
			txs = append(txs, tx)
			txsMu.Unlock()
		}(nonce)
	}
	sendWG.Wait()

	type minedInfo struct {
		Hash     common.Hash
		BlockNum uint64
		Ts       uint64
	}
	mined := make([]minedInfo, 0, len(txs))
	mu := sync.Mutex{}

	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(32)

	for i := 0; i < 2; i++ {
		tx := txs[0]
		if i == 1 {
			tx = txs[len(txs)-1]
		}
		g.Go(func() error {

			receipt, err := bind.WaitMined(ctx, clients[0], tx)
			if err != nil {
				log.Printf("wait mined err tx=%s: %v", tx.Hash().Hex(), err)
				return nil
			}
			if receipt == nil || receipt.BlockNumber == nil {
				return nil
			}
			header, err := clients[0].HeaderByNumber(ctx, receipt.BlockNumber)
			if err != nil {
				log.Printf("header err block=%s: %v", receipt.BlockNumber.String(), err)
				return nil
			}

			info := minedInfo{
				Hash:     tx.Hash(),
				BlockNum: receipt.BlockNumber.Uint64(),
				Ts:       header.Time, // 秒
			}
			mu.Lock()
			mined = append(mined, info)
			mu.Unlock()
			return nil
		})
	}
	_ = g.Wait()

	if len(mined) == 0 {
		log.Println("no receipts mined; cannot compute first/last block")
		return
	}

	sort.Slice(mined, func(i, j int) bool {
		if mined[i].BlockNum == mined[j].BlockNum {
			return mined[i].Ts < mined[j].Ts
		}
		return mined[i].BlockNum < mined[j].BlockNum
	})
	first := mined[0]
	last := mined[len(mined)-1]

	firstTime := time.Unix(int64(first.Ts), 0)
	lastTime := time.Unix(int64(last.Ts), 0)

	spanSec := lastTime.Sub(firstTime).Seconds()
	tps := 0.0
	if spanSec > 0 {
		tps = float64(len(txs)) / spanSec
	}

	log.Printf("FIRST  block=%d  time=%s  tx=%s", first.BlockNum, firstTime.Format(time.RFC3339), first.Hash.Hex())
	log.Printf("LAST   block=%d  time=%s  tx=%s", last.BlockNum, lastTime.Format(time.RFC3339), last.Hash.Hex())
	log.Printf("TPS ≈ %.2f (ok/Δt by block timestamps)", tps)
}

func sendBroadBenchTxs(clients [4]*ethclient.Client, keys [4]string, number int, addr string) {
	ctx := context.Background()
	chainID := big.NewInt(1337)
	priv, err := crypto.HexToECDSA(keys[0])
	if err != nil {
		panic(err)
	}
	var tokens [4]*TOKEN
	var amount *big.Int
	from := crypto.PubkeyToAddress(priv.PublicKey)
	priv2, err := crypto.HexToECDSA(keys[1])
	if err != nil {
		panic(err)
	}
	to := crypto.PubkeyToAddress(priv2.PublicKey)
	tokenAddr := common.HexToAddress(addr)
	base, _ := clients[0].PendingNonceAt(ctx, from)
	for s := 0; s < 4; s++ {
		token, err := NewTOKEN(tokenAddr, clients[s])
		if err != nil {
			log.Fatal(err)
		}
		tokens[s] = token
		dec, _ := token.Decimals(&bind.CallOpts{Context: ctx})
		amount = new(big.Int).Exp(big.NewInt(1), big.NewInt(int64(dec)), nil)
	}

	rest := number % 300
	turn := number / 300
	var sendWG sync.WaitGroup
	txs := make([]*types.Transaction, 0, number)
	txsMu := sync.Mutex{}

	startSubmit := time.Now()
	for j := 0; j < turn; j++ {
		for i := 0; i < 300; i++ {
			nonce := base + uint64(i+300*(j))
			sendWG.Add(1)
			go func(nonce uint64) {
				defer sendWG.Done()

				auth, err := bind.NewKeyedTransactorWithChainID(priv, chainID)
				if err != nil {
					log.Println("auth:", err)
					return
				}
				auth.Nonce = new(big.Int).SetUint64(nonce)

				auth.GasLimit = 100_000
				auth.GasPrice = big.NewInt(10_000)
				for s := 0; s < 4; s++ {
					tx, err := tokens[s].Transfer(auth, to, amount)
					if err != nil {
						if strings.Contains(err.Error(), "Known transaction") {
							continue
						}
						log.Printf("send err nonce=%d: %v", nonce, err)
						return
					}
					txsMu.Lock()
					txs = append(txs, tx)
					txsMu.Unlock()
				}
			}(nonce)
		}
		time.Sleep(40000 * time.Millisecond)
	}

	for i := 0; i < rest; i++ {
		nonce := base + uint64(i+100*turn)
		sendWG.Add(1)
		go func(nonce uint64) {
			defer sendWG.Done()

			auth, err := bind.NewKeyedTransactorWithChainID(priv, chainID)
			if err != nil {
				log.Println("auth:", err)
				return
			}
			auth.Nonce = new(big.Int).SetUint64(nonce)

			auth.GasLimit = 100_000
			auth.GasPrice = big.NewInt(10_000)
			for s := 0; s < 4; s++ {
				tx, err := tokens[s].Transfer(auth, to, amount)
				if err != nil {
					if strings.Contains(err.Error(), "Known transaction") {
						continue
					}
					log.Printf("send err nonce=%d: %v", nonce, err)
					return
				}
				txsMu.Lock()
				txs = append(txs, tx)
				txsMu.Unlock()
			}
		}(nonce)
	}
	sendWG.Wait()

	type minedInfo struct {
		Hash     common.Hash
		BlockNum uint64
		Ts       uint64
	}
	mined := make([]minedInfo, 0, len(txs))
	mu := sync.Mutex{}

	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(32)

	uniqueTxs := make(map[common.Hash]*types.Transaction)
	for _, tx := range txs {
		uniqueTxs[tx.Hash()] = tx
	}
	for _, tx := range uniqueTxs {
		tx := tx
		g.Go(func() error {

			receipt, err := bind.WaitMined(ctx, clients[0], tx)
			if err != nil {
				log.Printf("wait mined err tx=%s: %v", tx.Hash().Hex(), err)
				return nil
			}
			if receipt == nil || receipt.BlockNumber == nil {
				return nil
			}

			header, err := clients[0].HeaderByNumber(ctx, receipt.BlockNumber)
			if err != nil {
				log.Printf("header err block=%s: %v", receipt.BlockNumber.String(), err)
				return nil
			}

			info := minedInfo{
				Hash:     tx.Hash(),
				BlockNum: receipt.BlockNumber.Uint64(),
				Ts:       header.Time,
			}
			mu.Lock()
			mined = append(mined, info)
			mu.Unlock()
			return nil
		})
	}
	_ = g.Wait()

	if len(mined) == 0 {
		log.Println("no receipts mined; cannot compute first/last block")
		return
	}

	sort.Slice(mined, func(i, j int) bool {
		if mined[i].BlockNum == mined[j].BlockNum {
			return mined[i].Ts < mined[j].Ts
		}
		return mined[i].BlockNum < mined[j].BlockNum
	})
	first := mined[0]
	last := mined[len(mined)-1]

	firstTime := time.Unix(int64(first.Ts), 0)
	lastTime := time.Unix(int64(last.Ts), 0)

	spanSec := lastTime.Sub(firstTime).Seconds()
	tps := 0.0
	if spanSec > 0 {
		tps = float64(len(mined)) / spanSec
	}

	log.Printf("MINED: ok=%d/%d, wait=%s", len(mined), len(txs), time.Since(startSubmit))
	log.Printf("FIRST  block=%d  time=%s  tx=%s", first.BlockNum, firstTime.Format(time.RFC3339), first.Hash.Hex())
	log.Printf("LAST   block=%d  time=%s  tx=%s", last.BlockNum, lastTime.Format(time.RFC3339), last.Hash.Hex())
	log.Printf("TPS ≈ %.2f (ok/Δt by block timestamps)", tps)
}
