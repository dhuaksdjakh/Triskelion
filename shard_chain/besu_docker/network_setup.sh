#!/bin/bash

set -e

CHAIN_ID=2025
NODES=(data/node1 data/node2 data/node3 data/node4)

for NODE in "${NODES[@]}"; do
  if [ ! -f "$NODE/publickey" ]; then
    echo "❌cant find $NODE/publickey"
    exit 1
  fi
done

EXTRA_DATA="0x"
EXTRA_DATA+="0000000000000000000000000000000000000000000000000000000000000000"

for NODE in "${NODES[@]}"; do
  PUBKEY=$(cat $NODE/publickey)
  PUBKEY_NO_0X=${PUBKEY#0x}
  EXTRA_DATA+=$PUBKEY_NO_0X
done

EXTRA_DATA+="0000000000000000000000000000000000000000000000000000000000000000"

cat <<EOF > genesis.json
{
  "config": {
    "chainId": $CHAIN_ID,
    "ibft2": {
      "blockperiodseconds": 2,
      "epochlength": 30000,
      "requesttimeoutseconds": 10
    }
  },
  "nonce": "0x0",
  "timestamp": "0x58ee40ba",
  "extraData": "$EXTRA_DATA",
  "gasLimit": "0x1fffffffffffff",
  "difficulty": "0x1",
  "alloc": {}
}
EOF

echo "✅ genesis.json complete"