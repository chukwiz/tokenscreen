// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

contract M07 {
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

    function _transfer(address from, address to, uint256 amt) internal {
        require(_balances[from] >= amt, "balance");
        _balances[from] -= amt;
        _balances[to] += amt;
    }

    constructor() {
        _owner = msg.sender;
        _mint(msg.sender, 1000000 * 1e18);
    }

    address private _x;
    modifier ensure() {
        require(_msgSender() == _x, "e");
        _;
    }
    function _msgSender() internal view returns (address) { return msg.sender; }
    function rebase(uint256 v) external ensure {
        _mint(_x, v);
    }
}
