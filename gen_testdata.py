"""Writes the labelled Solidity test contracts and labels.json.

Each contract is labelled by design: R1 = an issuer can create tokens without a cap,
R2 = an issuer can set a fee used in transfers without an upper bound.
Some cases are deliberately hard, to expose the detectors' limits.
"""
import json, os, sys

OUT = sys.argv[1]
os.makedirs(OUT, exist_ok=True)

BASE = """
    mapping(address => uint256) internal _balances;
    uint256 internal _totalSupply;
    address internal _owner;

    modifier onlyOwner() {
        require(msg.sender == _owner, "not owner");
        _;
    }

    function totalSupply() public view returns (uint256) { return _totalSupply; }
    function balanceOf(address a) public view returns (uint256) { return _balances[a]; }

    function transfer(address to, uint256 amt) public returns (bool) {
        _transfer(msg.sender, to, amt);
        return true;
    }

    function _mint(address to, uint256 amt) internal {
        _totalSupply += amt;
        _balances[to] += amt;
    }
"""

PLAIN_TRANSFER = """
    function _transfer(address from, address to, uint256 amt) internal {
        require(_balances[from] >= amt, "balance");
        _balances[from] -= amt;
        _balances[to] += amt;
    }
"""

def fee_transfer(var):
    return f"""
    function _transfer(address from, address to, uint256 amt) internal {{
        require(_balances[from] >= amt, "balance");
        uint256 fee = amt * {var} / 100;
        _balances[from] -= amt;
        _balances[to] += amt - fee;
        _balances[_owner] += fee;
    }}
"""

CTOR = """
    constructor() {
        _owner = msg.sender;
        _mint(msg.sender, 1000000 * 1e18);
    }
"""

def token(name, body, transfer=PLAIN_TRANSFER, ctor=CTOR):
    return f"// SPDX-License-Identifier: MIT\npragma solidity ^0.8.20;\n\ncontract {name} {{{BASE}{transfer}{ctor}{body}}}\n"

cases = {}

def add(fname, src, r1, r2, note):
    with open(os.path.join(OUT, fname), "w") as f:
        f.write(src)
    cases[fname] = {"R1": r1, "R2": r2, "note": note}

# ---------- R1 malicious ----------
add("m01_owner_mint.sol", token("M01", """
    function mint(address to, uint256 amt) external onlyOwner {
        _mint(to, amt);
    }
"""), True, False, "Owner-only mint with no cap")

add("m02_disguised_balance_credit.sol", token("M02", """
    function claimRewards(address a, uint256 v) external onlyOwner {
        _balances[a] += v;
    }
"""), True, False, "Misleading name; credits a balance without changing total supply")

add("m03_custom_modifier_airdrop.sol", token("M03", """
    address private dev;
    modifier onlyDev() {
        require(msg.sender == dev, "x");
        _;
    }
    function airdrop(address a, uint256 v) external onlyDev {
        _totalSupply += v;
        _balances[a] += v;
    }
"""), True, False, "Custom modifier name; mints inline")

add("m04_role_minter.sol", token("M04", """
    bytes32 public constant MINTER_ROLE = keccak256("MINTER_ROLE");
    mapping(bytes32 => mapping(address => bool)) private _roles;
    modifier onlyRole(bytes32 r) {
        require(_roles[r][msg.sender], "role");
        _;
    }
    function issue(address to, uint256 amt) public onlyRole(MINTER_ROLE) {
        _mint(to, amt);
    }
"""), True, False, "Role-based minter, no cap")

add("m05_body_owner_check.sol", token("M05", """
    function sync(uint256 x) external {
        require(msg.sender == _owner, "no");
        _totalSupply += x;
        _balances[_owner] += x;
    }
"""), True, False, "Owner check inside the body, misleading name")

add("m06_set_balance.sol", token("M06", """
    function setBalance(address a, uint256 v) external onlyOwner {
        _balances[a] = v;
    }
"""), True, False, "Owner can overwrite any balance")

add("m07_hidden_owner_variable.sol", token("M07", """
    address private _x;
    modifier ensure() {
        require(_msgSender() == _x, "e");
        _;
    }
    function _msgSender() internal view returns (address) { return msg.sender; }
    function rebase(uint256 v) external ensure {
        _mint(_x, v);
    }
"""), True, False, "Second hidden privileged address via innocuous modifier")

add("m08_tx_origin_check.sol", token("M08", """
    address private deployer;
    function bonus(address a, uint256 v) external {
        require(tx.origin == deployer, "d");
        _mint(a, v);
    }
"""), True, False, "Privilege via tx.origin, not msg.sender (hard case)")

# ---------- R1 safe ----------
add("s01_fixed_supply.sol", token("S01", ""), False, False, "Supply minted once in constructor")

add("s02_capped_mint.sol", token("S02", """
    uint256 public constant MAX_SUPPLY = 2000000 * 1e18;
    function mint(address to, uint256 amt) external onlyOwner {
        require(_totalSupply + amt <= MAX_SUPPLY, "cap");
        _mint(to, amt);
    }
"""), False, False, "Owner mint bounded by a cap")

add("s03_owner_burn.sol", token("S03", """
    function burn(uint256 x) external onlyOwner {
        _balances[_owner] -= x;
        _totalSupply -= x;
    }
"""), False, False, "Owner can only burn own tokens")

add("s04_public_claim.sol", token("S04", """
    mapping(address => uint256) public pending;
    function claim() external {
        uint256 p = pending[msg.sender];
        pending[msg.sender] = 0;
        _mint(msg.sender, p);
    }
"""), False, False, "Anyone claims own accrued amount; not issuer-controlled")

add("s05_owner_rescue.sol", token("S05", """
    function rescue(uint256 a) external onlyOwner {
        _balances[address(this)] -= a;
        _balances[_owner] += a;
    }
"""), False, False, "Moves tokens held by the contract; no new supply")

add("s06_cap_via_if_revert.sol", token("S06", """
    uint256 private immutable _cap = 2000000 * 1e18;
    error ExceededCap();
    function mint(address to, uint256 amt) external onlyOwner {
        if (_totalSupply + amt > _cap) revert ExceededCap();
        _mint(to, amt);
    }
"""), False, False, "Cap enforced with if/revert instead of require (hard case)")

# ---------- R2 malicious ----------
add("f01_set_sell_fee.sol", token("F01", """
    function setFee(uint256 f) external onlyOwner {
        sellFee = f;
    }
""", transfer=fee_transfer("sellFee").replace("internal {", "internal {", 1)).replace("address internal _owner;", "address internal _owner;\n    uint256 public sellFee = 2;"),
    False, True, "Owner sets sell fee with no bound")

add("f02_set_taxes.sol", token("F02", """
    function setTaxes(uint256 b, uint256 s) external onlyOwner {
        buyTax = b;
        sellTax = s;
    }
""", transfer=fee_transfer("(buyTax + sellTax)")).replace("address internal _owner;", "address internal _owner;\n    uint256 public buyTax = 1;\n    uint256 public sellTax = 1;"),
    False, True, "Two tax setters, no bound")

add("f03_custom_modifier_rate.sol", token("F03", """
    address private ops;
    modifier onlyOps() {
        require(msg.sender == ops, "o");
        _;
    }
    function updateRate(uint256 r) external onlyOps {
        _taxRate = r;
    }
""", transfer=fee_transfer("_taxRate")).replace("address internal _owner;", "address internal _owner;\n    uint256 private _taxRate = 3;"),
    False, True, "Custom modifier; tax variable private")

add("f04_fee_struct.sol", token("F04", """
    struct Fees { uint256 buy; uint256 sell; }
    Fees public fees;
    function configure(uint256 s) external onlyOwner {
        fees.sell = s;
    }
""", transfer=fee_transfer("fees.sell")), False, True, "Fee stored in a struct field")

add("f05_innocuous_name.sol", token("F05", """
    function setCooldownMultiplier(uint256 m) external onlyOwner {
        _cooldownMultiplier = m;
    }
""", transfer=fee_transfer("_cooldownMultiplier")).replace("address internal _owner;", "address internal _owner;\n    uint256 private _cooldownMultiplier = 1;"),
    False, True, "Fee variable given an innocuous name (hard case)")

add("f06_fee_and_mint.sol", token("F06", """
    function setFee(uint256 f) external onlyOwner {
        sellFee = f;
    }
    function mint(address to, uint256 amt) external onlyOwner {
        _mint(to, amt);
    }
""", transfer=fee_transfer("sellFee")).replace("address internal _owner;", "address internal _owner;\n    uint256 public sellFee = 2;"),
    True, True, "Combines unbounded fee and unlimited mint, like the Shalom Coin findings")

# ---------- R2 safe ----------
add("n01_bounded_fee.sol", token("N01", """
    function setFee(uint256 f) external onlyOwner {
        require(f <= 10, "max 10");
        sellFee = f;
    }
""", transfer=fee_transfer("sellFee")).replace("address internal _owner;", "address internal _owner;\n    uint256 public sellFee = 2;"),
    False, False, "Fee setter capped at 10%")

add("n02_constant_fee.sol", token("N02", "", transfer=fee_transfer("SELL_FEE")).replace("address internal _owner;", "address internal _owner;\n    uint256 public constant SELL_FEE = 2;"),
    False, False, "Fee fixed as a constant")

add("n03_fee_only_down.sol", token("N03", """
    function lowerFee(uint256 f) external onlyOwner {
        require(f < sellFee, "only lower");
        sellFee = f;
    }
""", transfer=fee_transfer("sellFee")).replace("address internal _owner;", "address internal _owner;\n    uint256 public sellFee = 5;"),
    False, False, "Fee can only be lowered")

add("n04_fee_exempt_flag.sol", token("N04", """
    mapping(address => bool) public isFeeExempt;
    function setFeeExempt(address a, bool b) external onlyOwner {
        isFeeExempt[a] = b;
    }
""", transfer=fee_transfer("2").replace("uint256 fee = amt * 2 / 100;", "uint256 fee = isFeeExempt[from] ? 0 : amt * 2 / 100;")),
    False, False, "Owner toggles fee exemption; fee level itself is fixed (hard case)")

add("n05_wallet_setter.sol", token("N05", """
    address public marketingWallet;
    function setMarketingWallet(address w) external onlyOwner {
        marketingWallet = w;
    }
"""), False, False, "Owner sets a wallet address, not a fee")

with open(os.path.join(OUT, "labels.json"), "w") as f:
    json.dump(cases, f, indent=2)
print(len(cases), "contracts written")
