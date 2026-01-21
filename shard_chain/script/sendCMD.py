def generate_nodes(shards=2, nodes_per_shard=4,
                   rpc_http_start=8549, rpc_ws_start=8550, p2p_start=30305,
                   host="127.0.0.1"):
    lines = []
    rpc_ws_ports = []
    for s in range(1, shards + 1):
        lines.append(f"# shard{s}")
        for n in range(1, nodes_per_shard + 1):
            name = f"node{s}_{n}"
            datadir = f"./8shard/{name}"

            rpc_http_port = rpc_http_start + (s - 1) * nodes_per_shard * 2 + (n - 1) * 2
            rpc_ws_port   = rpc_ws_start   + (s - 1) * nodes_per_shard * 2 + (n - 1) * 2
            p2p_port      = p2p_start      + (s - 1) * nodes_per_shard + (n - 1)

            line = f"run_node {name} {datadir} {rpc_http_port} {rpc_ws_port} {p2p_port} {host}"
            lines.append(line)
            if n == 1:
                rpc_ws_ports.append(rpc_ws_port)
    return "\n".join(lines),rpc_ws_ports

if __name__ == "__main__":
    script,wss = generate_nodes(shards=8, nodes_per_shard=4)
    print(script)
    s = "("
    for i in wss:
        s += f"{i} "
    s+=")"
    print(s)