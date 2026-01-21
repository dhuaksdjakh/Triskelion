from pathlib import Path
from slither.slither import Slither
from slither.core.declarations import Function
from slither.core.solidity_types import MappingType


class StateClassifier:
    def __init__(self, target_path: str, entry: str = "A.sol", solc: str | None = None):
        """
        target_path: can be either a .sol file path or a directory path
        entry: when target_path is a directory, specifies the entry Solidity file name (default: A.sol)
        solc: optional, specifies the solc binary path/name (e.g., /path/to/solc-0.8.20)    
        """
        p = Path(target_path)

        if p.is_dir():
            base_dir = p.resolve()
            entry_file = (base_dir / entry).resolve()
            if not entry_file.exists():
                raise FileNotFoundError(f"Entry solidity file not found: {entry_file}")

            solc_args = f"--base-path {base_dir} --include-path {base_dir} --allow-paths {base_dir}"
            kwargs = {"solc_args": solc_args}
            if solc is not None:
                kwargs["solc"] = solc
            self.slither = Slither(str(entry_file))
        else:
            sol_file = p.resolve()
            if not sol_file.exists():
                raise FileNotFoundError(f"Solidity file not found: {sol_file}")

            base_dir = sol_file.parent.resolve()
            solc_args = f"--base-path {base_dir} --include-path {base_dir} --allow-paths {base_dir}"
            self.slither = Slither(str(sol_file))

        # result: { var: "S" | "R" | "NSNR" }
        self.classification = {}

    def run(self):
        for contract in self.slither.contracts:
            self._classify_contract(contract)
        return self.classification

    def _classify_contract(self, contract):
        for var in contract.state_variables:
            if isinstance(var.type, MappingType):
                self.classification[var] = "S_CAND"
            else:
                self.classification[var] = "UNDEF"

        self._analyze_splittable(contract)
        self._analyze_replicable(contract)
        for var, cls in list(self.classification.items()):
            if cls in ("S_CAND", "UNDEF"):
                self.classification[var] = "S" if cls == "S_CAND" else "NSNR"

    def _analyze_splittable(self, contract):
        mapping_vars = [
            v for v in contract.state_variables
            if isinstance(v.type, MappingType)
        ]

        for func in contract.functions_and_modifiers:
            if func.is_constructor:
                continue
            reads = set(func.state_variables_read)
            writes = set(func.state_variables_written)
            touched = reads.union(writes)

            for mv in mapping_vars:
                if mv not in touched:
                    continue
                key_exprs = self._collect_mapping_key_exprs(func, mv)

                if len(key_exprs) > 1:
                    self.classification[mv] = "NSNR"
                elif self._has_loop_access(func, mv):
                    self.classification[mv] = "NSNR"

    def _collect_mapping_key_exprs(self, func: Function, mv):
        key_exprs = set()
        for node in func.nodes:
            for ir in node.irs:
                if getattr(ir, "state_variable", None) == mv:
                    index = getattr(ir, "index", None)
                    if index is not None:
                        key_exprs.add(str(index))
        return key_exprs

    def _has_loop_access(self, func: Function, mv):
        for node in func.nodes:
            if node.contains_loop:
                for ir in node.irs:
                    if getattr(ir, "state_variable", None) == mv:
                        return True
        return False

    def _analyze_replicable(self, contract):
        for var in contract.state_variables:
            if self.classification[var] == "S":
                continue

            if getattr(var, "is_constant", False) or getattr(var, "is_immutable", False):
                self.classification[var] = "R"
                continue

            writers = set()
            for func in contract.functions:
                if var in func.state_variables_written:
                    writers.add(func)

            only_ctor_writers = all(f.is_constructor for f in writers) if writers else False
            if only_ctor_writers:
                self.classification[var] = "R"
            else:
                if self.classification[var] == "UNDEF":
                    self.classification[var] = "NSNR"
