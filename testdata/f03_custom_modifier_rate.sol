// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

contract F03 {
    mapping(address => uint256) internal _balances;
    uint256 internal _totalSupply;
    address internal _owner;
    uint256 private _taxRate = 3;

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

    function _transfer(address from, address to, uint256 amt) internal {
        require(_balances[from] >= amt, "balance");
        uint256 fee = amt * _taxRate / 100;
        _balances[from] -= amt;
        _balances[to] += amt - fee;
        _balances[_owner] += fee;
    }

    constructor() {
        _owner = msg.sender;
        _mint(msg.sender, 1000000 * 1e18);
    }

    address private ops;
    modifier onlyOps() {
        require(msg.sender == ops, "o");
        _;
    }
    function updateRate(uint256 r) external onlyOps {
        _taxRate = r;
    }
}
