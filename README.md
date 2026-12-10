# tokenscreen: proof of concept (rules R1 and R2)

Static screening of Solidity token contracts for issuer-controlled manipulation.

- R1 `HiddenMintDetector`: privileged function that creates tokens with no supply cap (SEC criterion: Supply)
- R2 `MutableFeeDetector`: privileged function that sets a transfer fee with no upper bound (SEC criterion: Fees)

## Run

    python3 gen_testdata.py testdata      # writes the 25 labelled test contracts + labels.json
    go build -o tokenscreen .
    ./tokenscreen -dir testdata -labels testdata/labels.json -out results.json

To screen a real token, save its verified source from Etherscan or BscScan as a .sol file
in a folder, add a label entry to a labels.json, and run with -dir pointing at that folder.

## Not yet built

R5 honeypot simulation (needs Anvil and an RPC endpoint), R3, R4, R6 to R8, and
explorer fetching. The parser is lexical; the final project should move to the
solc AST or Slither's IR (see paper section 4.4).
