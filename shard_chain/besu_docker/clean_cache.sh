#!/bin/bash

# clean node data
for dir in ./data/node1_* ./data/node2_* ./data/node3_*; do
  if [ -d "$dir" ]; then
    find "$dir" -mindepth 1 -not -name 'key' -not -name 'key.pub' -not -name 'static-nodes.json' -exec rm -rf {} +
    echo "✅ clean all data in $dir expect key and key.pub"
  fi
done