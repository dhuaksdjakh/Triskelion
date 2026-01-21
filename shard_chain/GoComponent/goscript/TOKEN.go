// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package main

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// TOKENMetaData contains all meta data concerning the TOKEN contract.
var TOKENMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"payable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_maxTxAmount\",\"type\":\"uint256\"}],\"name\":\"MaxTxAmountUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"_maxTaxSwap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_maxTxAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_maxWalletSize\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_taxSwapThreshold\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"bots_\",\"type\":\"address[]\"}],\"name\":\"addBots\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"notbot\",\"type\":\"address[]\"}],\"name\":\"delBots\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"a\",\"type\":\"address\"}],\"name\":\"isBot\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"manualSwap\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"openTrading\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_newFee\",\"type\":\"uint256\"}],\"name\":\"reduceFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"removeLimits\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
}

// TOKENABI is the input ABI used to generate the binding from.
// Deprecated: Use TOKENMetaData.ABI instead.
var TOKENABI = TOKENMetaData.ABI

// TOKEN is an auto generated Go binding around an Ethereum contract.
type TOKEN struct {
	TOKENCaller     // Read-only binding to the contract
	TOKENTransactor // Write-only binding to the contract
	TOKENFilterer   // Log filterer for contract events
}

// TOKENCaller is an auto generated read-only Go binding around an Ethereum contract.
type TOKENCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TOKENTransactor is an auto generated write-only Go binding around an Ethereum contract.
type TOKENTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TOKENFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type TOKENFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TOKENSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type TOKENSession struct {
	Contract     *TOKEN            // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// TOKENCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type TOKENCallerSession struct {
	Contract *TOKENCaller  // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// TOKENTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type TOKENTransactorSession struct {
	Contract     *TOKENTransactor  // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// TOKENRaw is an auto generated low-level Go binding around an Ethereum contract.
type TOKENRaw struct {
	Contract *TOKEN // Generic contract binding to access the raw methods on
}

// TOKENCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type TOKENCallerRaw struct {
	Contract *TOKENCaller // Generic read-only contract binding to access the raw methods on
}

// TOKENTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type TOKENTransactorRaw struct {
	Contract *TOKENTransactor // Generic write-only contract binding to access the raw methods on
}

// NewTOKEN creates a new instance of TOKEN, bound to a specific deployed contract.
func NewTOKEN(address common.Address, backend bind.ContractBackend) (*TOKEN, error) {
	contract, err := bindTOKEN(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &TOKEN{TOKENCaller: TOKENCaller{contract: contract}, TOKENTransactor: TOKENTransactor{contract: contract}, TOKENFilterer: TOKENFilterer{contract: contract}}, nil
}

// NewTOKENCaller creates a new read-only instance of TOKEN, bound to a specific deployed contract.
func NewTOKENCaller(address common.Address, caller bind.ContractCaller) (*TOKENCaller, error) {
	contract, err := bindTOKEN(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &TOKENCaller{contract: contract}, nil
}

// NewTOKENTransactor creates a new write-only instance of TOKEN, bound to a specific deployed contract.
func NewTOKENTransactor(address common.Address, transactor bind.ContractTransactor) (*TOKENTransactor, error) {
	contract, err := bindTOKEN(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &TOKENTransactor{contract: contract}, nil
}

// NewTOKENFilterer creates a new log filterer instance of TOKEN, bound to a specific deployed contract.
func NewTOKENFilterer(address common.Address, filterer bind.ContractFilterer) (*TOKENFilterer, error) {
	contract, err := bindTOKEN(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &TOKENFilterer{contract: contract}, nil
}

// bindTOKEN binds a generic wrapper to an already deployed contract.
func bindTOKEN(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := TOKENMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_TOKEN *TOKENRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _TOKEN.Contract.TOKENCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_TOKEN *TOKENRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TOKEN.Contract.TOKENTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_TOKEN *TOKENRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _TOKEN.Contract.TOKENTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_TOKEN *TOKENCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _TOKEN.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_TOKEN *TOKENTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TOKEN.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_TOKEN *TOKENTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _TOKEN.Contract.contract.Transact(opts, method, params...)
}

// MaxTaxSwap is a free data retrieval call binding the contract method 0x0faee56f.
//
// Solidity: function _maxTaxSwap() view returns(uint256)
func (_TOKEN *TOKENCaller) MaxTaxSwap(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _TOKEN.contract.Call(opts, &out, "_maxTaxSwap")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MaxTaxSwap is a free data retrieval call binding the contract method 0x0faee56f.
//
// Solidity: function _maxTaxSwap() view returns(uint256)
func (_TOKEN *TOKENSession) MaxTaxSwap() (*big.Int, error) {
	return _TOKEN.Contract.MaxTaxSwap(&_TOKEN.CallOpts)
}

// MaxTaxSwap is a free data retrieval call binding the contract method 0x0faee56f.
//
// Solidity: function _maxTaxSwap() view returns(uint256)
func (_TOKEN *TOKENCallerSession) MaxTaxSwap() (*big.Int, error) {
	return _TOKEN.Contract.MaxTaxSwap(&_TOKEN.CallOpts)
}

// MaxTxAmount is a free data retrieval call binding the contract method 0x7d1db4a5.
//
// Solidity: function _maxTxAmount() view returns(uint256)
func (_TOKEN *TOKENCaller) MaxTxAmount(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _TOKEN.contract.Call(opts, &out, "_maxTxAmount")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MaxTxAmount is a free data retrieval call binding the contract method 0x7d1db4a5.
//
// Solidity: function _maxTxAmount() view returns(uint256)
func (_TOKEN *TOKENSession) MaxTxAmount() (*big.Int, error) {
	return _TOKEN.Contract.MaxTxAmount(&_TOKEN.CallOpts)
}

// MaxTxAmount is a free data retrieval call binding the contract method 0x7d1db4a5.
//
// Solidity: function _maxTxAmount() view returns(uint256)
func (_TOKEN *TOKENCallerSession) MaxTxAmount() (*big.Int, error) {
	return _TOKEN.Contract.MaxTxAmount(&_TOKEN.CallOpts)
}

// MaxWalletSize is a free data retrieval call binding the contract method 0x8f9a55c0.
//
// Solidity: function _maxWalletSize() view returns(uint256)
func (_TOKEN *TOKENCaller) MaxWalletSize(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _TOKEN.contract.Call(opts, &out, "_maxWalletSize")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MaxWalletSize is a free data retrieval call binding the contract method 0x8f9a55c0.
//
// Solidity: function _maxWalletSize() view returns(uint256)
func (_TOKEN *TOKENSession) MaxWalletSize() (*big.Int, error) {
	return _TOKEN.Contract.MaxWalletSize(&_TOKEN.CallOpts)
}

// MaxWalletSize is a free data retrieval call binding the contract method 0x8f9a55c0.
//
// Solidity: function _maxWalletSize() view returns(uint256)
func (_TOKEN *TOKENCallerSession) MaxWalletSize() (*big.Int, error) {
	return _TOKEN.Contract.MaxWalletSize(&_TOKEN.CallOpts)
}

// TaxSwapThreshold is a free data retrieval call binding the contract method 0xbf474bed.
//
// Solidity: function _taxSwapThreshold() view returns(uint256)
func (_TOKEN *TOKENCaller) TaxSwapThreshold(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _TOKEN.contract.Call(opts, &out, "_taxSwapThreshold")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TaxSwapThreshold is a free data retrieval call binding the contract method 0xbf474bed.
//
// Solidity: function _taxSwapThreshold() view returns(uint256)
func (_TOKEN *TOKENSession) TaxSwapThreshold() (*big.Int, error) {
	return _TOKEN.Contract.TaxSwapThreshold(&_TOKEN.CallOpts)
}

// TaxSwapThreshold is a free data retrieval call binding the contract method 0xbf474bed.
//
// Solidity: function _taxSwapThreshold() view returns(uint256)
func (_TOKEN *TOKENCallerSession) TaxSwapThreshold() (*big.Int, error) {
	return _TOKEN.Contract.TaxSwapThreshold(&_TOKEN.CallOpts)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_TOKEN *TOKENCaller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _TOKEN.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_TOKEN *TOKENSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _TOKEN.Contract.Allowance(&_TOKEN.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_TOKEN *TOKENCallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _TOKEN.Contract.Allowance(&_TOKEN.CallOpts, owner, spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_TOKEN *TOKENCaller) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _TOKEN.contract.Call(opts, &out, "balanceOf", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_TOKEN *TOKENSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _TOKEN.Contract.BalanceOf(&_TOKEN.CallOpts, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_TOKEN *TOKENCallerSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _TOKEN.Contract.BalanceOf(&_TOKEN.CallOpts, account)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() pure returns(uint8)
func (_TOKEN *TOKENCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _TOKEN.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() pure returns(uint8)
func (_TOKEN *TOKENSession) Decimals() (uint8, error) {
	return _TOKEN.Contract.Decimals(&_TOKEN.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() pure returns(uint8)
func (_TOKEN *TOKENCallerSession) Decimals() (uint8, error) {
	return _TOKEN.Contract.Decimals(&_TOKEN.CallOpts)
}

// IsBot is a free data retrieval call binding the contract method 0x3bbac579.
//
// Solidity: function isBot(address a) view returns(bool)
func (_TOKEN *TOKENCaller) IsBot(opts *bind.CallOpts, a common.Address) (bool, error) {
	var out []interface{}
	err := _TOKEN.contract.Call(opts, &out, "isBot", a)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsBot is a free data retrieval call binding the contract method 0x3bbac579.
//
// Solidity: function isBot(address a) view returns(bool)
func (_TOKEN *TOKENSession) IsBot(a common.Address) (bool, error) {
	return _TOKEN.Contract.IsBot(&_TOKEN.CallOpts, a)
}

// IsBot is a free data retrieval call binding the contract method 0x3bbac579.
//
// Solidity: function isBot(address a) view returns(bool)
func (_TOKEN *TOKENCallerSession) IsBot(a common.Address) (bool, error) {
	return _TOKEN.Contract.IsBot(&_TOKEN.CallOpts, a)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() pure returns(string)
func (_TOKEN *TOKENCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _TOKEN.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() pure returns(string)
func (_TOKEN *TOKENSession) Name() (string, error) {
	return _TOKEN.Contract.Name(&_TOKEN.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() pure returns(string)
func (_TOKEN *TOKENCallerSession) Name() (string, error) {
	return _TOKEN.Contract.Name(&_TOKEN.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_TOKEN *TOKENCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _TOKEN.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_TOKEN *TOKENSession) Owner() (common.Address, error) {
	return _TOKEN.Contract.Owner(&_TOKEN.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_TOKEN *TOKENCallerSession) Owner() (common.Address, error) {
	return _TOKEN.Contract.Owner(&_TOKEN.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() pure returns(string)
func (_TOKEN *TOKENCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _TOKEN.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() pure returns(string)
func (_TOKEN *TOKENSession) Symbol() (string, error) {
	return _TOKEN.Contract.Symbol(&_TOKEN.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() pure returns(string)
func (_TOKEN *TOKENCallerSession) Symbol() (string, error) {
	return _TOKEN.Contract.Symbol(&_TOKEN.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() pure returns(uint256)
func (_TOKEN *TOKENCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _TOKEN.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() pure returns(uint256)
func (_TOKEN *TOKENSession) TotalSupply() (*big.Int, error) {
	return _TOKEN.Contract.TotalSupply(&_TOKEN.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() pure returns(uint256)
func (_TOKEN *TOKENCallerSession) TotalSupply() (*big.Int, error) {
	return _TOKEN.Contract.TotalSupply(&_TOKEN.CallOpts)
}

// AddBots is a paid mutator transaction binding the contract method 0xd34628cc.
//
// Solidity: function addBots(address[] bots_) returns()
func (_TOKEN *TOKENTransactor) AddBots(opts *bind.TransactOpts, bots_ []common.Address) (*types.Transaction, error) {
	return _TOKEN.contract.Transact(opts, "addBots", bots_)
}

// AddBots is a paid mutator transaction binding the contract method 0xd34628cc.
//
// Solidity: function addBots(address[] bots_) returns()
func (_TOKEN *TOKENSession) AddBots(bots_ []common.Address) (*types.Transaction, error) {
	return _TOKEN.Contract.AddBots(&_TOKEN.TransactOpts, bots_)
}

// AddBots is a paid mutator transaction binding the contract method 0xd34628cc.
//
// Solidity: function addBots(address[] bots_) returns()
func (_TOKEN *TOKENTransactorSession) AddBots(bots_ []common.Address) (*types.Transaction, error) {
	return _TOKEN.Contract.AddBots(&_TOKEN.TransactOpts, bots_)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_TOKEN *TOKENTransactor) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _TOKEN.contract.Transact(opts, "approve", spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_TOKEN *TOKENSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _TOKEN.Contract.Approve(&_TOKEN.TransactOpts, spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_TOKEN *TOKENTransactorSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _TOKEN.Contract.Approve(&_TOKEN.TransactOpts, spender, amount)
}

// DelBots is a paid mutator transaction binding the contract method 0x31c2d847.
//
// Solidity: function delBots(address[] notbot) returns()
func (_TOKEN *TOKENTransactor) DelBots(opts *bind.TransactOpts, notbot []common.Address) (*types.Transaction, error) {
	return _TOKEN.contract.Transact(opts, "delBots", notbot)
}

// DelBots is a paid mutator transaction binding the contract method 0x31c2d847.
//
// Solidity: function delBots(address[] notbot) returns()
func (_TOKEN *TOKENSession) DelBots(notbot []common.Address) (*types.Transaction, error) {
	return _TOKEN.Contract.DelBots(&_TOKEN.TransactOpts, notbot)
}

// DelBots is a paid mutator transaction binding the contract method 0x31c2d847.
//
// Solidity: function delBots(address[] notbot) returns()
func (_TOKEN *TOKENTransactorSession) DelBots(notbot []common.Address) (*types.Transaction, error) {
	return _TOKEN.Contract.DelBots(&_TOKEN.TransactOpts, notbot)
}

// ManualSwap is a paid mutator transaction binding the contract method 0x51bc3c85.
//
// Solidity: function manualSwap() returns()
func (_TOKEN *TOKENTransactor) ManualSwap(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TOKEN.contract.Transact(opts, "manualSwap")
}

// ManualSwap is a paid mutator transaction binding the contract method 0x51bc3c85.
//
// Solidity: function manualSwap() returns()
func (_TOKEN *TOKENSession) ManualSwap() (*types.Transaction, error) {
	return _TOKEN.Contract.ManualSwap(&_TOKEN.TransactOpts)
}

// ManualSwap is a paid mutator transaction binding the contract method 0x51bc3c85.
//
// Solidity: function manualSwap() returns()
func (_TOKEN *TOKENTransactorSession) ManualSwap() (*types.Transaction, error) {
	return _TOKEN.Contract.ManualSwap(&_TOKEN.TransactOpts)
}

// OpenTrading is a paid mutator transaction binding the contract method 0xc9567bf9.
//
// Solidity: function openTrading() returns()
func (_TOKEN *TOKENTransactor) OpenTrading(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TOKEN.contract.Transact(opts, "openTrading")
}

// OpenTrading is a paid mutator transaction binding the contract method 0xc9567bf9.
//
// Solidity: function openTrading() returns()
func (_TOKEN *TOKENSession) OpenTrading() (*types.Transaction, error) {
	return _TOKEN.Contract.OpenTrading(&_TOKEN.TransactOpts)
}

// OpenTrading is a paid mutator transaction binding the contract method 0xc9567bf9.
//
// Solidity: function openTrading() returns()
func (_TOKEN *TOKENTransactorSession) OpenTrading() (*types.Transaction, error) {
	return _TOKEN.Contract.OpenTrading(&_TOKEN.TransactOpts)
}

// ReduceFee is a paid mutator transaction binding the contract method 0xec1f3f63.
//
// Solidity: function reduceFee(uint256 _newFee) returns()
func (_TOKEN *TOKENTransactor) ReduceFee(opts *bind.TransactOpts, _newFee *big.Int) (*types.Transaction, error) {
	return _TOKEN.contract.Transact(opts, "reduceFee", _newFee)
}

// ReduceFee is a paid mutator transaction binding the contract method 0xec1f3f63.
//
// Solidity: function reduceFee(uint256 _newFee) returns()
func (_TOKEN *TOKENSession) ReduceFee(_newFee *big.Int) (*types.Transaction, error) {
	return _TOKEN.Contract.ReduceFee(&_TOKEN.TransactOpts, _newFee)
}

// ReduceFee is a paid mutator transaction binding the contract method 0xec1f3f63.
//
// Solidity: function reduceFee(uint256 _newFee) returns()
func (_TOKEN *TOKENTransactorSession) ReduceFee(_newFee *big.Int) (*types.Transaction, error) {
	return _TOKEN.Contract.ReduceFee(&_TOKEN.TransactOpts, _newFee)
}

// RemoveLimits is a paid mutator transaction binding the contract method 0x751039fc.
//
// Solidity: function removeLimits() returns()
func (_TOKEN *TOKENTransactor) RemoveLimits(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TOKEN.contract.Transact(opts, "removeLimits")
}

// RemoveLimits is a paid mutator transaction binding the contract method 0x751039fc.
//
// Solidity: function removeLimits() returns()
func (_TOKEN *TOKENSession) RemoveLimits() (*types.Transaction, error) {
	return _TOKEN.Contract.RemoveLimits(&_TOKEN.TransactOpts)
}

// RemoveLimits is a paid mutator transaction binding the contract method 0x751039fc.
//
// Solidity: function removeLimits() returns()
func (_TOKEN *TOKENTransactorSession) RemoveLimits() (*types.Transaction, error) {
	return _TOKEN.Contract.RemoveLimits(&_TOKEN.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_TOKEN *TOKENTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TOKEN.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_TOKEN *TOKENSession) RenounceOwnership() (*types.Transaction, error) {
	return _TOKEN.Contract.RenounceOwnership(&_TOKEN.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_TOKEN *TOKENTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _TOKEN.Contract.RenounceOwnership(&_TOKEN.TransactOpts)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (_TOKEN *TOKENTransactor) Transfer(opts *bind.TransactOpts, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _TOKEN.contract.Transact(opts, "transfer", recipient, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (_TOKEN *TOKENSession) Transfer(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _TOKEN.Contract.Transfer(&_TOKEN.TransactOpts, recipient, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (_TOKEN *TOKENTransactorSession) Transfer(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _TOKEN.Contract.Transfer(&_TOKEN.TransactOpts, recipient, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (_TOKEN *TOKENTransactor) TransferFrom(opts *bind.TransactOpts, sender common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _TOKEN.contract.Transact(opts, "transferFrom", sender, recipient, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (_TOKEN *TOKENSession) TransferFrom(sender common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _TOKEN.Contract.TransferFrom(&_TOKEN.TransactOpts, sender, recipient, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (_TOKEN *TOKENTransactorSession) TransferFrom(sender common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _TOKEN.Contract.TransferFrom(&_TOKEN.TransactOpts, sender, recipient, amount)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_TOKEN *TOKENTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TOKEN.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_TOKEN *TOKENSession) Receive() (*types.Transaction, error) {
	return _TOKEN.Contract.Receive(&_TOKEN.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_TOKEN *TOKENTransactorSession) Receive() (*types.Transaction, error) {
	return _TOKEN.Contract.Receive(&_TOKEN.TransactOpts)
}

// TOKENApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the TOKEN contract.
type TOKENApprovalIterator struct {
	Event *TOKENApproval // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *TOKENApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TOKENApproval)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(TOKENApproval)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *TOKENApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TOKENApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TOKENApproval represents a Approval event raised by the TOKEN contract.
type TOKENApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_TOKEN *TOKENFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*TOKENApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _TOKEN.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &TOKENApprovalIterator{contract: _TOKEN.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_TOKEN *TOKENFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *TOKENApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _TOKEN.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TOKENApproval)
				if err := _TOKEN.contract.UnpackLog(event, "Approval", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseApproval is a log parse operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_TOKEN *TOKENFilterer) ParseApproval(log types.Log) (*TOKENApproval, error) {
	event := new(TOKENApproval)
	if err := _TOKEN.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TOKENMaxTxAmountUpdatedIterator is returned from FilterMaxTxAmountUpdated and is used to iterate over the raw logs and unpacked data for MaxTxAmountUpdated events raised by the TOKEN contract.
type TOKENMaxTxAmountUpdatedIterator struct {
	Event *TOKENMaxTxAmountUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *TOKENMaxTxAmountUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TOKENMaxTxAmountUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(TOKENMaxTxAmountUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *TOKENMaxTxAmountUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TOKENMaxTxAmountUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TOKENMaxTxAmountUpdated represents a MaxTxAmountUpdated event raised by the TOKEN contract.
type TOKENMaxTxAmountUpdated struct {
	MaxTxAmount *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterMaxTxAmountUpdated is a free log retrieval operation binding the contract event 0x947f344d56e1e8c70dc492fb94c4ddddd490c016aab685f5e7e47b2e85cb44cf.
//
// Solidity: event MaxTxAmountUpdated(uint256 _maxTxAmount)
func (_TOKEN *TOKENFilterer) FilterMaxTxAmountUpdated(opts *bind.FilterOpts) (*TOKENMaxTxAmountUpdatedIterator, error) {

	logs, sub, err := _TOKEN.contract.FilterLogs(opts, "MaxTxAmountUpdated")
	if err != nil {
		return nil, err
	}
	return &TOKENMaxTxAmountUpdatedIterator{contract: _TOKEN.contract, event: "MaxTxAmountUpdated", logs: logs, sub: sub}, nil
}

// WatchMaxTxAmountUpdated is a free log subscription operation binding the contract event 0x947f344d56e1e8c70dc492fb94c4ddddd490c016aab685f5e7e47b2e85cb44cf.
//
// Solidity: event MaxTxAmountUpdated(uint256 _maxTxAmount)
func (_TOKEN *TOKENFilterer) WatchMaxTxAmountUpdated(opts *bind.WatchOpts, sink chan<- *TOKENMaxTxAmountUpdated) (event.Subscription, error) {

	logs, sub, err := _TOKEN.contract.WatchLogs(opts, "MaxTxAmountUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TOKENMaxTxAmountUpdated)
				if err := _TOKEN.contract.UnpackLog(event, "MaxTxAmountUpdated", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseMaxTxAmountUpdated is a log parse operation binding the contract event 0x947f344d56e1e8c70dc492fb94c4ddddd490c016aab685f5e7e47b2e85cb44cf.
//
// Solidity: event MaxTxAmountUpdated(uint256 _maxTxAmount)
func (_TOKEN *TOKENFilterer) ParseMaxTxAmountUpdated(log types.Log) (*TOKENMaxTxAmountUpdated, error) {
	event := new(TOKENMaxTxAmountUpdated)
	if err := _TOKEN.contract.UnpackLog(event, "MaxTxAmountUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TOKENOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the TOKEN contract.
type TOKENOwnershipTransferredIterator struct {
	Event *TOKENOwnershipTransferred // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *TOKENOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TOKENOwnershipTransferred)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(TOKENOwnershipTransferred)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *TOKENOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TOKENOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TOKENOwnershipTransferred represents a OwnershipTransferred event raised by the TOKEN contract.
type TOKENOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_TOKEN *TOKENFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*TOKENOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _TOKEN.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &TOKENOwnershipTransferredIterator{contract: _TOKEN.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_TOKEN *TOKENFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *TOKENOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _TOKEN.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TOKENOwnershipTransferred)
				if err := _TOKEN.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOwnershipTransferred is a log parse operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_TOKEN *TOKENFilterer) ParseOwnershipTransferred(log types.Log) (*TOKENOwnershipTransferred, error) {
	event := new(TOKENOwnershipTransferred)
	if err := _TOKEN.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TOKENTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the TOKEN contract.
type TOKENTransferIterator struct {
	Event *TOKENTransfer // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *TOKENTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TOKENTransfer)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(TOKENTransfer)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *TOKENTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TOKENTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TOKENTransfer represents a Transfer event raised by the TOKEN contract.
type TOKENTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_TOKEN *TOKENFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*TOKENTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _TOKEN.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &TOKENTransferIterator{contract: _TOKEN.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_TOKEN *TOKENFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *TOKENTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _TOKEN.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TOKENTransfer)
				if err := _TOKEN.contract.UnpackLog(event, "Transfer", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseTransfer is a log parse operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_TOKEN *TOKENFilterer) ParseTransfer(log types.Log) (*TOKENTransfer, error) {
	event := new(TOKENTransfer)
	if err := _TOKEN.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
