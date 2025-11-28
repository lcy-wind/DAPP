// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

contract Counter {

    uint256 public count;

    constructor(){
        count = 1 ;
    }

    function countAdd() external {
        count++;
    }

    function getCount() external view returns (uint256){
        return count;
    }

}