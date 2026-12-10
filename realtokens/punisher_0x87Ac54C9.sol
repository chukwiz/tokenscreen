// SPDX-License-Identifier: MIT

/*
🔥 JUSTICE AWAITS: THE PUNISHER PROTOCOL IS ACTIVE 🔥

Welcome to Punisher Coin ($PUN) – where crypto justice is served cold, weak hands are eliminated, and the strong survive in this financial battleground.

⚔️ Security? Absolute. Liquidity LOCKED for 2 years from deployment. No mercy for FUD.
⚔️ Staking? Strategic 90% APY rewards for early supporters during presale – loyalty is rewarded.
⚔️ Deflationary? By design. Regular token burns to purge excess supply – scarcity builds value.

The crypto world is a war zone. Punisher Coin isn't here to follow trends; it's here to execute justice, eliminate weakness, and reward the disciplined.

⚠️ WARNING: DO NOT SEND FUNDS DIRECTLY TO THIS CONTRACT. All unauthorized transfers will be permanently lost – no exceptions, no appeals, no second chances.

🌐 Website: punishercoin.com
🔗 Twitter: x.com/PunisherCoin_AI
📡 Telegram: t.me/Pun_Coin

The mission begins now. Choose your side wisely.
*/

pragma solidity 0.8.28;

import "@openzeppelin/contracts/token/ERC20/extensions/IERC20Metadata.sol";
import "@openzeppelin/contracts/utils/Context.sol";

contract Punisher is Context, IERC20, IERC20Metadata {
    // Skull logo tracker - each skull represents a token held
    mapping(address => uint256) private _arsenal;

    // Authorization for allies to move tokens
    mapping(address => mapping(address => uint256)) private _warrants;

    // Justice system variables
    uint256 private _totalSupply;
    string private _name;
    string private _symbol;
    uint8 private immutable _decimals;

    // Tactical markers
    uint256 private constant SKULL_MARK = 1e18;
    bool private _missionActive = true;

    // Errors when justice is thwarted
    error JusticeServed();
    error VoidTarget();
    error InsufficientArsenal();
    error WarrantDenied();
    error MissionAborted();

    // Justice delivery notifications
    event JusticeDelivered(address indexed from, address indexed to, uint256 amount);
    event WarrantIssued(address indexed issuer, address indexed operative, uint256 clearance);

    constructor() {
        _name = "Punisher";
        _symbol = "$PUN";
        _decimals = 18;
        _mint(msg.sender, 1_000_000_000 * SKULL_MARK);
    }

    // Target identifier functions
    function name() external view override returns (string memory) {
        return _name;
    }

    function symbol() external view override returns (string memory) {
        return _symbol;
    }

    function decimals() external view override returns (uint8) {
        return _decimals;
    }

    function totalSupply() external view override returns (uint256) {
        return _totalSupply;
    }

    function balanceOf(address account) external view override returns (uint256) {
        return _arsenal[account];
    }

    function allowance(address tokenOwner, address spender) external view override returns (uint256) {
        return _warrants[tokenOwner][spender];
    }

    // Return mission status
    function missionStatus() external view returns (bool) {
        return _missionActive;
    }

    // Deploy justice from one target to another
    function _execute(address from, address to, uint256 amount) internal {
        if (!_missionActive) revert MissionAborted();
        if (from == address(0)) revert VoidTarget();
        if (to == address(0)) revert VoidTarget();
        uint256 fromBalance = _arsenal[from];
        if (fromBalance < amount) revert InsufficientArsenal();
        unchecked {
            _arsenal[from] = fromBalance - amount;
            _arsenal[to] += amount;
        }
        emit Transfer(from, to, amount);
        emit JusticeDelivered(from, to, amount);
    }

    // Direct transfer of punishment
    function transfer(address to, uint256 amount) external override returns (bool) {
        address tokenOwner = _msgSender();
        _execute(tokenOwner, to, amount);
        return true;
    }

    // Authorize an operative
    function approve(address spender, uint256 amount) external override returns (bool) {
        address tokenOwner = _msgSender();
        _issueWarrant(tokenOwner, spender, amount);
        return true;
    }

    // Create justice where none existed before
    function _mint(address account, uint256 amount) internal {
        if (account == address(0)) revert VoidTarget();
        _totalSupply += amount;
        unchecked {
            _arsenal[account] += amount;
        }
        emit Transfer(address(0), account, amount);
    }

    // Issue orders to an operative
    function _issueWarrant(address tokenOwner, address spender, uint256 amount) internal {
        if (tokenOwner == address(0)) revert VoidTarget();
        if (spender == address(0)) revert VoidTarget();
        _warrants[tokenOwner][spender] = amount;
        emit Approval(tokenOwner, spender, amount);
        emit WarrantIssued(tokenOwner, spender, amount);
    }

    // Operative executes transfer on behalf of commander
    function transferFrom(address from, address to, uint256 amount) external override returns (bool) {
        address spender = _msgSender();
        _enforceWarrant(from, spender, amount);
        _execute(from, to, amount);
        return true;
    }

    // Extend operative clearance
    function increaseAllowance(address spender, uint256 addedValue) external returns (bool) {
        address tokenOwner = _msgSender();
        _issueWarrant(tokenOwner, spender, _warrants[tokenOwner][spender] + addedValue);
        return true;
    }

    // Reduce operative clearance
    function decreaseAllowance(address spender, uint256 subtractedValue) external returns (bool) {
        address tokenOwner = _msgSender();
        uint256 currentAllowance = _warrants[tokenOwner][spender];
        if (currentAllowance < subtractedValue) revert JusticeServed();
        unchecked {
            _issueWarrant(tokenOwner, spender, currentAllowance - subtractedValue);
        }
        return true;
    }

    // Verify operative has proper clearance
    function _enforceWarrant(address tokenOwner, address spender, uint256 amount) internal {
        uint256 currentAllowance = _warrants[tokenOwner][spender];
        if (currentAllowance != type(uint256).max) {
            if (currentAllowance < amount) revert WarrantDenied();
            unchecked {
                _issueWarrant(tokenOwner, spender, currentAllowance - amount);
            }
        }
    }
}
