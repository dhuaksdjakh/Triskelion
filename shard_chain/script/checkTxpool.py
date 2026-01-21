import requests
import json
import time

NODES = [
    "http://127.0.0.1:8545",
    "http://127.0.0.1:8547",
    "http://127.0.0.1:8549",
    "http://127.0.0.1:8551",
]

HEADERS = {"Content-Type": "application/json"}

def get_txpool_stats(node_url):
    payload = {
        "jsonrpc": "2.0",
        "method": "txpool_content",
        "params": [],
        "id": 1,
    }
    try:
        response = requests.post(node_url, headers=HEADERS, data=json.dumps(payload))
        result = response.json().get("result", {})
        pending_txs = sum(len(txs) for txs in result.get("pending", {}).values())
        queued_txs = sum(len(txs) for txs in result.get("queued", {}).values())
        return pending_txs, queued_txs
    except Exception as e:
        print(f"Error querying {node_url}: {e}")
        return None, None

if __name__ == "__main__":
    while True:
        print("=== TxPool stats ===")
        for node in NODES:
            pending, queued = get_txpool_stats(node)
            print(f"{node}: pending={pending}, queued={queued}")
        print("====================")
        time.sleep(2)