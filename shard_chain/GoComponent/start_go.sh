#!/bin/bash

# # start beacon_chain/main.go
# echo "Starting beacon_chain..."
# # go run ./beacon_chain/main.go > beacon.log 2>&1 &
# go run ./beacon_chain/main.go

# start shard_node/main.go，shard1 8545
echo "Starting shard1 relayer"
# go run ./shard_node/main.go shard1 8545 > shard1.log 2>&1 &
go run main.go shard1 8546
echo "Starting shard2 relayer"
go run main.go shard2 8554
echo "Starting shard3 relayer"
go run main.go shard3 8562
