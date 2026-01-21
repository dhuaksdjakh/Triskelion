#!/bin/bash

SIF=./besu.sif
GENESIS=./genesis.json

function run_node() {
  NAME=$1
  DATADIR=$2
  RPC_HTTP_PORT=$3
  RPC_WS_PORT=$4
  P2P_PORT=$5
  P2P_HOST=$6
  BOOTNODE=$7

  mkdir -p $DATADIR

  singularity exec --cleanenv \
    --bind $GENESIS:/config/genesis.json:ro \
    --bind $DATADIR:/data \
    $SIF \
    besu \
      --data-path=/data \
      --genesis-file=/config/genesis.json \
      --node-private-key-file=/data/key \
      --rpc-http-enabled \
      --rpc-http-api=ETH,NET,IBFT,WEB3,TXPOOL \
      --rpc-http-port=$RPC_HTTP_PORT \
      --rpc-http-host=0.0.0.0 \
      --rpc-ws-enabled \
      --rpc-ws-port=$RPC_WS_PORT \
      --rpc-ws-host=0.0.0.0 \
      --p2p-port=$P2P_PORT \
      --p2p-host=$P2P_HOST \
      --host-allowlist="*" \
      --rpc-http-cors-origins="*" \
      --tx-pool-layer-max-capacity=50000000 \
      --tx-pool-max-future-by-sender=200000 \
      --discovery-enabled=false \
      --tx-pool=layered \
      --tx-pool-no-local-priority=true \
      > ${NAME}.log 2>&1 &
}

# start with 4 nodes
run_node node1_1 ./data/node1_1 8545 8546 30303 127.0.0.1 
run_node node1_2 ./data/node1_2 8547 8548 30304 127.0.0.1 
run_node node1_3 ./data/node1_3 8549 8550 30305 127.0.0.1 
run_node node1_4 ./data/node1_4 8551 8552 30306 127.0.0.1 
echo "All 4 Besu nodes started (logs: node1_*.log)"
