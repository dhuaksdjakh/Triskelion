#!/usr/bin/env python3
# -*- coding: utf-8 -*-

import sys, json, time
from pathlib import Path
from web3 import Web3
from eth_account import Account
try:
    # web3.py v6
    from web3.middleware.geth_poa import geth_poa_middleware
except Exception:
    # web3.py v5
    from web3.middleware import geth_poa_middleware
from web3.exceptions import TransactionNotFound
import time

def wait_receipt(w3, tx_hash, timeout=120):
    deadline = time.time() + timeout
    while time.time() < deadline:
        try:
            rcpt = w3.eth.get_transaction_receipt(tx_hash)
            if rcpt is not None:
                return rcpt
        except TransactionNotFound:
            pass
        time.sleep(1)
    raise TimeoutError(f"Timed out waiting for receipt: {tx_hash.hex() if hasattr(tx_hash,'hex') else tx_hash}")

RPC_HOST = "127.0.0.1"
PRIV_KEY = "0x4f312cd5dbdae2836ed8d02f0554100740ef671a906d0962293bf5e72a7b555a"  # 你的私钥
CHAIN_ID = 1337           
GAS_LIMIT = 3_000_000    
WAIT_SEC = 60           

def main():
    if len(sys.argv) != 4:
        print(f"usage: {sys.argv[0]} <port> <bin> <abi>")
        sys.exit(1)

    port, bin_path, abi_path = sys.argv[1], Path(sys.argv[2]), Path(sys.argv[3])
    rpc_url = f"http://{RPC_HOST}:{port}"
    w3 = Web3(Web3.HTTPProvider(rpc_url))
    w3.middleware_onion.inject(geth_poa_middleware, layer=0)
    if not w3.is_connected():
        print(f"❌ cont connect {rpc_url}")
        sys.exit(2)

    acct = Account.from_key(PRIV_KEY)
    print(f"🔑 use account: {acct.address}")

    bytecode = bin_path.read_text().strip()
    if not bytecode.startswith("0x"):
        bytecode = "0x" + bytecode
    abi = json.loads(abi_path.read_text())
    Contract = w3.eth.contract(abi=abi, bytecode=bytecode)
    nonce = w3.eth.get_transaction_count(acct.address, "pending")
    tx = Contract.constructor().build_transaction({
        "from": acct.address,
        "nonce": nonce,
        "chainId": CHAIN_ID,
        "gas": GAS_LIMIT,
        "gasPrice": 1001  
    })

    signed = w3.eth.account.sign_transaction(tx, acct.key)
    tx_hash = w3.eth.send_raw_transaction(signed.rawTransaction)
    print(f"📤 tx sent,hash: {tx_hash.hex()}")
    rcpt = wait_receipt(w3, tx_hash, timeout=120)
    print("✅ receipt status:", rcpt["status"], " address:", rcpt.get("contractAddress"))
    print(rcpt["gasUsed"])

if __name__ == "__main__":
    main()
