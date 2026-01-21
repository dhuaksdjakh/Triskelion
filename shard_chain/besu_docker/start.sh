#!/bin/bash

CHAIN=$1

./clean_cache.sh

if [ -z "$CHAIN" ]; then
  echo "❌ err: input (shard1 / shard2 / shard3 / all)"
  exit 1
fi


case $CHAIN in
  shard1)
    echo "🚀 start shard1 ..."
    docker-compose up node1_1 node1_2 node1_3 node1_4 rabbitmq
    ;;
  shard2)
    echo "🚀 start shard2 ..."
    docker-compose up node2_1 node2_2 node2_3 node2_4 rabbitmq
    ;;
  shard3)
    echo "🚀 start shard3 ..."
    docker-compose up node3_1 node3_2 node3_3 node3_4 rabbitmq
    ;;
  all)
    echo "🚀 start all nodes..."
    docker-compose up
    ;;
  down)
    echo "stop all nodes..."
    docker-compose down
    ;;
  *)
    echo "❌ wrong args: $CHAIN"
    echo "example: ./start.sh shard1  or  ./start.sh all"
    exit 1
    ;;
esac