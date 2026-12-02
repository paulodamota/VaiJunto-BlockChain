// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package bindings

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

// VaiJuntoTokenMetaData contains all meta data concerning the VaiJuntoToken contract.
var VaiJuntoTokenMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"_emissores\",\"type\":\"address[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"emissor\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"destino\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"valor\",\"type\":\"uint256\"}],\"name\":\"CreditosEmitidos\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"escrow\",\"type\":\"address\"}],\"name\":\"EscrowVinculado\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"gastador\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"valor\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"passageiro\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"valor\",\"type\":\"uint256\"}],\"name\":\"bloquearNoEscrow\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"deployer\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"emissoresAutorizados\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"escrowContract\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"destino\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"valor\",\"type\":\"uint256\"}],\"name\":\"mint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"para\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"valor\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"de\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"para\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"valor\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_escrow\",\"type\":\"address\"}],\"name\":\"vincularEscrow\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	Bin: "0x60a06040523480156200001157600080fd5b5060405162000dc038038062000dc0833981016040819052620000349162000140565b3360808190526000908152600360205260408120805460ff191660011790555b8151811015620001055760006001600160a01b03168282815181106200007e576200007e62000212565b60200260200101516001600160a01b031614620000f057600160036000848481518110620000b057620000b062000212565b60200260200101516001600160a01b03166001600160a01b0316815260200190815260200160002060006101000a81548160ff0219169083151502179055505b80620000fc8162000228565b91505062000054565b505062000250565b634e487b7160e01b600052604160045260246000fd5b80516001600160a01b03811681146200013b57600080fd5b919050565b600060208083850312156200015457600080fd5b82516001600160401b03808211156200016c57600080fd5b818501915085601f8301126200018157600080fd5b8151818111156200019657620001966200010d565b8060051b604051601f19603f83011681018181108582111715620001be57620001be6200010d565b604052918252848201925083810185019188831115620001dd57600080fd5b938501935b828510156200020657620001f68562000123565b84529385019392850192620001e2565b98975050505050505050565b634e487b7160e01b600052603260045260246000fd5b6000600182016200024957634e487b7160e01b600052601160045260246000fd5b5060010190565b608051610b4d620002736000396000818161024901526106c70152610b4d6000f3fe608060405234801561001057600080fd5b50600436106100f55760003560e01c80638284cd7011610097578063d5f3948811610066578063d5f3948814610244578063dd62ed3e14610283578063e42a96e7146102ae578063ed05ee5e146102c157600080fd5b80638284cd70146101d957806395d89b41146101fc578063a9059cbb1461021e578063bc6004211461023157600080fd5b806323b872dd116100d357806323b872dd14610177578063313ce5671461018a57806340c10f19146101a457806370a08231146101b957600080fd5b806306fdde03146100fa578063095ea7b31461013d57806318160ddd14610160575b600080fd5b6101276040518060400160405280600e81526020016d2b30b4a53ab73a37902a37b5b2b760911b81525081565b60405161013491906109bd565b60405180910390f35b61015061014b366004610a27565b6102d4565b6040519015158152602001610134565b61016960005481565b604051908152602001610134565b610150610185366004610a51565b61038f565b610192600281565b60405160ff9091168152602001610134565b6101b76101b2366004610a27565b610445565b005b6101696101c7366004610a8d565b60016020526000908152604090205481565b6101506101e7366004610a8d565b60036020526000908152604090205460ff1681565b6101276040518060400160405280600381526020016215929560ea1b81525081565b61015061022c366004610a27565b610621565b61015061023f366004610a27565b610635565b61026b7f000000000000000000000000000000000000000000000000000000000000000081565b6040516001600160a01b039091168152602001610134565b610169610291366004610aa8565b600260209081526000928352604080842090915290825290205481565b60045461026b906001600160a01b031681565b6101b76102cf366004610a8d565b6106bc565b60006001600160a01b03831661032a5760405162461bcd60e51b8152602060048201526016602482015275564a543a206761737461646f7220696e76616c69646f60501b60448201526064015b60405180910390fd5b3360008181526002602090815260408083206001600160a01b03881680855290835292819020869055518581529192917f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925910160405180910390a35060015b92915050565b6001600160a01b0383166000908152600260209081526040808320338452909152812054828110156104035760405162461bcd60e51b815260206004820152601b60248201527f564a543a207065726d697373616f20696e737566696369656e746500000000006044820152606401610321565b61040d8382610af1565b6001600160a01b038616600090815260026020908152604080832033845290915290205561043c85858561083f565b95945050505050565b3360009081526003602052604090205460ff166104bb5760405162461bcd60e51b815260206004820152602e60248201527f564a543a206170656e617320656d6973736f726573206175746f72697a61646f60448201526d7320646f20636f6e736f7263696f60901b6064820152608401610321565b6001600160a01b0382166105095760405162461bcd60e51b8152602060048201526015602482015274564a543a2064657374696e6f20696e76616c69646f60581b6044820152606401610321565b600081116105595760405162461bcd60e51b815260206004820152601c60248201527f564a543a2076616c6f7220646576652073657220706f73697469766f000000006044820152606401610321565b8060008082825461056a9190610b04565b90915550506001600160a01b03821660009081526001602052604081208054839290610597908490610b04565b90915550506040518181526001600160a01b0383169033907f770c73e1b159bd3410039638396b0bed4b7338e607618518523d4c9eaec6c6cb9060200160405180910390a36040518181526001600160a01b038316906000907fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef9060200160405180910390a35050565b600061062e33848461083f565b9392505050565b6004546000906001600160a01b031633146106a45760405162461bcd60e51b815260206004820152602960248201527f564a543a206170656e617320636f6e747261746f20457363726f7720706f646560448201526810313637b8bab2b0b960b91b6064820152608401610321565b60045461062e9084906001600160a01b03168461083f565b336001600160a01b037f000000000000000000000000000000000000000000000000000000000000000016146107465760405162461bcd60e51b815260206004820152602960248201527f564a543a206170656e6173206465706c6f79657220706f64652076696e63756c604482015268617220657363726f7760b81b6064820152608401610321565b6004546001600160a01b03161561079f5760405162461bcd60e51b815260206004820152601860248201527f564a543a20657363726f77206a612076696e63756c61646f00000000000000006044820152606401610321565b6001600160a01b0381166107f55760405162461bcd60e51b815260206004820152601d60248201527f564a543a20656e64657265636f20657363726f7720696e76616c69646f0000006044820152606401610321565b600480546001600160a01b0319166001600160a01b0383169081179091556040517fe3c9ae2f6b86a6886aff34884819236ee4c7a03b618823c18f5b2763ad19a77a90600090a250565b60006001600160a01b0384161580159061086157506001600160a01b03831615155b6108a25760405162461bcd60e51b8152602060048201526012602482015271564a543a20656e64657265636f207a65726f60701b6044820152606401610321565b6001600160a01b03841660009081526001602052604090205482111561090a5760405162461bcd60e51b815260206004820152601760248201527f564a543a2073616c646f20696e737566696369656e74650000000000000000006044820152606401610321565b6001600160a01b03841660009081526001602052604081208054849290610932908490610af1565b90915550506001600160a01b0383166000908152600160205260408120805484929061095f908490610b04565b92505081905550826001600160a01b0316846001600160a01b03167fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef846040516109ab91815260200190565b60405180910390a35060019392505050565b600060208083528351808285015260005b818110156109ea578581018301518582016040015282016109ce565b506000604082860101526040601f19601f8301168501019250505092915050565b80356001600160a01b0381168114610a2257600080fd5b919050565b60008060408385031215610a3a57600080fd5b610a4383610a0b565b946020939093013593505050565b600080600060608486031215610a6657600080fd5b610a6f84610a0b565b9250610a7d60208501610a0b565b9150604084013590509250925092565b600060208284031215610a9f57600080fd5b61062e82610a0b565b60008060408385031215610abb57600080fd5b610ac483610a0b565b9150610ad260208401610a0b565b90509250929050565b634e487b7160e01b600052601160045260246000fd5b8181038181111561038957610389610adb565b8082018082111561038957610389610adb56fea2646970667358221220b8868ad6afd0c04dd184b8f3f1148cce6e76d015a16484f18bb3dcf241ff9e4964736f6c63430008140033",
}

// VaiJuntoTokenABI is the input ABI used to generate the binding from.
// Deprecated: Use VaiJuntoTokenMetaData.ABI instead.
var VaiJuntoTokenABI = VaiJuntoTokenMetaData.ABI

// VaiJuntoTokenBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use VaiJuntoTokenMetaData.Bin instead.
var VaiJuntoTokenBin = VaiJuntoTokenMetaData.Bin

// DeployVaiJuntoToken deploys a new Ethereum contract, binding an instance of VaiJuntoToken to it.
func DeployVaiJuntoToken(auth *bind.TransactOpts, backend bind.ContractBackend, _emissores []common.Address) (common.Address, *types.Transaction, *VaiJuntoToken, error) {
	parsed, err := VaiJuntoTokenMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(VaiJuntoTokenBin), backend, _emissores)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &VaiJuntoToken{VaiJuntoTokenCaller: VaiJuntoTokenCaller{contract: contract}, VaiJuntoTokenTransactor: VaiJuntoTokenTransactor{contract: contract}, VaiJuntoTokenFilterer: VaiJuntoTokenFilterer{contract: contract}}, nil
}

// VaiJuntoToken is an auto generated Go binding around an Ethereum contract.
type VaiJuntoToken struct {
	VaiJuntoTokenCaller     // Read-only binding to the contract
	VaiJuntoTokenTransactor // Write-only binding to the contract
	VaiJuntoTokenFilterer   // Log filterer for contract events
}

// VaiJuntoTokenCaller is an auto generated read-only Go binding around an Ethereum contract.
type VaiJuntoTokenCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VaiJuntoTokenTransactor is an auto generated write-only Go binding around an Ethereum contract.
type VaiJuntoTokenTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VaiJuntoTokenFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type VaiJuntoTokenFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VaiJuntoTokenSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type VaiJuntoTokenSession struct {
	Contract     *VaiJuntoToken    // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// VaiJuntoTokenCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type VaiJuntoTokenCallerSession struct {
	Contract *VaiJuntoTokenCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts        // Call options to use throughout this session
}

// VaiJuntoTokenTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type VaiJuntoTokenTransactorSession struct {
	Contract     *VaiJuntoTokenTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts        // Transaction auth options to use throughout this session
}

// VaiJuntoTokenRaw is an auto generated low-level Go binding around an Ethereum contract.
type VaiJuntoTokenRaw struct {
	Contract *VaiJuntoToken // Generic contract binding to access the raw methods on
}

// VaiJuntoTokenCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type VaiJuntoTokenCallerRaw struct {
	Contract *VaiJuntoTokenCaller // Generic read-only contract binding to access the raw methods on
}

// VaiJuntoTokenTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type VaiJuntoTokenTransactorRaw struct {
	Contract *VaiJuntoTokenTransactor // Generic write-only contract binding to access the raw methods on
}

// NewVaiJuntoToken creates a new instance of VaiJuntoToken, bound to a specific deployed contract.
func NewVaiJuntoToken(address common.Address, backend bind.ContractBackend) (*VaiJuntoToken, error) {
	contract, err := bindVaiJuntoToken(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoToken{VaiJuntoTokenCaller: VaiJuntoTokenCaller{contract: contract}, VaiJuntoTokenTransactor: VaiJuntoTokenTransactor{contract: contract}, VaiJuntoTokenFilterer: VaiJuntoTokenFilterer{contract: contract}}, nil
}

// NewVaiJuntoTokenCaller creates a new read-only instance of VaiJuntoToken, bound to a specific deployed contract.
func NewVaiJuntoTokenCaller(address common.Address, caller bind.ContractCaller) (*VaiJuntoTokenCaller, error) {
	contract, err := bindVaiJuntoToken(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoTokenCaller{contract: contract}, nil
}

// NewVaiJuntoTokenTransactor creates a new write-only instance of VaiJuntoToken, bound to a specific deployed contract.
func NewVaiJuntoTokenTransactor(address common.Address, transactor bind.ContractTransactor) (*VaiJuntoTokenTransactor, error) {
	contract, err := bindVaiJuntoToken(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoTokenTransactor{contract: contract}, nil
}

// NewVaiJuntoTokenFilterer creates a new log filterer instance of VaiJuntoToken, bound to a specific deployed contract.
func NewVaiJuntoTokenFilterer(address common.Address, filterer bind.ContractFilterer) (*VaiJuntoTokenFilterer, error) {
	contract, err := bindVaiJuntoToken(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoTokenFilterer{contract: contract}, nil
}

// bindVaiJuntoToken binds a generic wrapper to an already deployed contract.
func bindVaiJuntoToken(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := VaiJuntoTokenMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VaiJuntoToken *VaiJuntoTokenRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VaiJuntoToken.Contract.VaiJuntoTokenCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VaiJuntoToken *VaiJuntoTokenRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VaiJuntoToken.Contract.VaiJuntoTokenTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VaiJuntoToken *VaiJuntoTokenRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VaiJuntoToken.Contract.VaiJuntoTokenTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VaiJuntoToken *VaiJuntoTokenCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VaiJuntoToken.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VaiJuntoToken *VaiJuntoTokenTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VaiJuntoToken.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VaiJuntoToken *VaiJuntoTokenTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VaiJuntoToken.Contract.contract.Transact(opts, method, params...)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address , address ) view returns(uint256)
func (_VaiJuntoToken *VaiJuntoTokenCaller) Allowance(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _VaiJuntoToken.contract.Call(opts, &out, "allowance", arg0, arg1)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address , address ) view returns(uint256)
func (_VaiJuntoToken *VaiJuntoTokenSession) Allowance(arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	return _VaiJuntoToken.Contract.Allowance(&_VaiJuntoToken.CallOpts, arg0, arg1)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address , address ) view returns(uint256)
func (_VaiJuntoToken *VaiJuntoTokenCallerSession) Allowance(arg0 common.Address, arg1 common.Address) (*big.Int, error) {
	return _VaiJuntoToken.Contract.Allowance(&_VaiJuntoToken.CallOpts, arg0, arg1)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (_VaiJuntoToken *VaiJuntoTokenCaller) BalanceOf(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _VaiJuntoToken.contract.Call(opts, &out, "balanceOf", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (_VaiJuntoToken *VaiJuntoTokenSession) BalanceOf(arg0 common.Address) (*big.Int, error) {
	return _VaiJuntoToken.Contract.BalanceOf(&_VaiJuntoToken.CallOpts, arg0)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address ) view returns(uint256)
func (_VaiJuntoToken *VaiJuntoTokenCallerSession) BalanceOf(arg0 common.Address) (*big.Int, error) {
	return _VaiJuntoToken.Contract.BalanceOf(&_VaiJuntoToken.CallOpts, arg0)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_VaiJuntoToken *VaiJuntoTokenCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _VaiJuntoToken.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_VaiJuntoToken *VaiJuntoTokenSession) Decimals() (uint8, error) {
	return _VaiJuntoToken.Contract.Decimals(&_VaiJuntoToken.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_VaiJuntoToken *VaiJuntoTokenCallerSession) Decimals() (uint8, error) {
	return _VaiJuntoToken.Contract.Decimals(&_VaiJuntoToken.CallOpts)
}

// Deployer is a free data retrieval call binding the contract method 0xd5f39488.
//
// Solidity: function deployer() view returns(address)
func (_VaiJuntoToken *VaiJuntoTokenCaller) Deployer(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VaiJuntoToken.contract.Call(opts, &out, "deployer")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Deployer is a free data retrieval call binding the contract method 0xd5f39488.
//
// Solidity: function deployer() view returns(address)
func (_VaiJuntoToken *VaiJuntoTokenSession) Deployer() (common.Address, error) {
	return _VaiJuntoToken.Contract.Deployer(&_VaiJuntoToken.CallOpts)
}

// Deployer is a free data retrieval call binding the contract method 0xd5f39488.
//
// Solidity: function deployer() view returns(address)
func (_VaiJuntoToken *VaiJuntoTokenCallerSession) Deployer() (common.Address, error) {
	return _VaiJuntoToken.Contract.Deployer(&_VaiJuntoToken.CallOpts)
}

// EmissoresAutorizados is a free data retrieval call binding the contract method 0x8284cd70.
//
// Solidity: function emissoresAutorizados(address ) view returns(bool)
func (_VaiJuntoToken *VaiJuntoTokenCaller) EmissoresAutorizados(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _VaiJuntoToken.contract.Call(opts, &out, "emissoresAutorizados", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// EmissoresAutorizados is a free data retrieval call binding the contract method 0x8284cd70.
//
// Solidity: function emissoresAutorizados(address ) view returns(bool)
func (_VaiJuntoToken *VaiJuntoTokenSession) EmissoresAutorizados(arg0 common.Address) (bool, error) {
	return _VaiJuntoToken.Contract.EmissoresAutorizados(&_VaiJuntoToken.CallOpts, arg0)
}

// EmissoresAutorizados is a free data retrieval call binding the contract method 0x8284cd70.
//
// Solidity: function emissoresAutorizados(address ) view returns(bool)
func (_VaiJuntoToken *VaiJuntoTokenCallerSession) EmissoresAutorizados(arg0 common.Address) (bool, error) {
	return _VaiJuntoToken.Contract.EmissoresAutorizados(&_VaiJuntoToken.CallOpts, arg0)
}

// EscrowContract is a free data retrieval call binding the contract method 0xe42a96e7.
//
// Solidity: function escrowContract() view returns(address)
func (_VaiJuntoToken *VaiJuntoTokenCaller) EscrowContract(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VaiJuntoToken.contract.Call(opts, &out, "escrowContract")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// EscrowContract is a free data retrieval call binding the contract method 0xe42a96e7.
//
// Solidity: function escrowContract() view returns(address)
func (_VaiJuntoToken *VaiJuntoTokenSession) EscrowContract() (common.Address, error) {
	return _VaiJuntoToken.Contract.EscrowContract(&_VaiJuntoToken.CallOpts)
}

// EscrowContract is a free data retrieval call binding the contract method 0xe42a96e7.
//
// Solidity: function escrowContract() view returns(address)
func (_VaiJuntoToken *VaiJuntoTokenCallerSession) EscrowContract() (common.Address, error) {
	return _VaiJuntoToken.Contract.EscrowContract(&_VaiJuntoToken.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_VaiJuntoToken *VaiJuntoTokenCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _VaiJuntoToken.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_VaiJuntoToken *VaiJuntoTokenSession) Name() (string, error) {
	return _VaiJuntoToken.Contract.Name(&_VaiJuntoToken.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_VaiJuntoToken *VaiJuntoTokenCallerSession) Name() (string, error) {
	return _VaiJuntoToken.Contract.Name(&_VaiJuntoToken.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_VaiJuntoToken *VaiJuntoTokenCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _VaiJuntoToken.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_VaiJuntoToken *VaiJuntoTokenSession) Symbol() (string, error) {
	return _VaiJuntoToken.Contract.Symbol(&_VaiJuntoToken.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_VaiJuntoToken *VaiJuntoTokenCallerSession) Symbol() (string, error) {
	return _VaiJuntoToken.Contract.Symbol(&_VaiJuntoToken.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_VaiJuntoToken *VaiJuntoTokenCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VaiJuntoToken.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_VaiJuntoToken *VaiJuntoTokenSession) TotalSupply() (*big.Int, error) {
	return _VaiJuntoToken.Contract.TotalSupply(&_VaiJuntoToken.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_VaiJuntoToken *VaiJuntoTokenCallerSession) TotalSupply() (*big.Int, error) {
	return _VaiJuntoToken.Contract.TotalSupply(&_VaiJuntoToken.CallOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address gastador, uint256 valor) returns(bool)
func (_VaiJuntoToken *VaiJuntoTokenTransactor) Approve(opts *bind.TransactOpts, gastador common.Address, valor *big.Int) (*types.Transaction, error) {
	return _VaiJuntoToken.contract.Transact(opts, "approve", gastador, valor)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address gastador, uint256 valor) returns(bool)
func (_VaiJuntoToken *VaiJuntoTokenSession) Approve(gastador common.Address, valor *big.Int) (*types.Transaction, error) {
	return _VaiJuntoToken.Contract.Approve(&_VaiJuntoToken.TransactOpts, gastador, valor)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address gastador, uint256 valor) returns(bool)
func (_VaiJuntoToken *VaiJuntoTokenTransactorSession) Approve(gastador common.Address, valor *big.Int) (*types.Transaction, error) {
	return _VaiJuntoToken.Contract.Approve(&_VaiJuntoToken.TransactOpts, gastador, valor)
}

// BloquearNoEscrow is a paid mutator transaction binding the contract method 0xbc600421.
//
// Solidity: function bloquearNoEscrow(address passageiro, uint256 valor) returns(bool)
func (_VaiJuntoToken *VaiJuntoTokenTransactor) BloquearNoEscrow(opts *bind.TransactOpts, passageiro common.Address, valor *big.Int) (*types.Transaction, error) {
	return _VaiJuntoToken.contract.Transact(opts, "bloquearNoEscrow", passageiro, valor)
}

// BloquearNoEscrow is a paid mutator transaction binding the contract method 0xbc600421.
//
// Solidity: function bloquearNoEscrow(address passageiro, uint256 valor) returns(bool)
func (_VaiJuntoToken *VaiJuntoTokenSession) BloquearNoEscrow(passageiro common.Address, valor *big.Int) (*types.Transaction, error) {
	return _VaiJuntoToken.Contract.BloquearNoEscrow(&_VaiJuntoToken.TransactOpts, passageiro, valor)
}

// BloquearNoEscrow is a paid mutator transaction binding the contract method 0xbc600421.
//
// Solidity: function bloquearNoEscrow(address passageiro, uint256 valor) returns(bool)
func (_VaiJuntoToken *VaiJuntoTokenTransactorSession) BloquearNoEscrow(passageiro common.Address, valor *big.Int) (*types.Transaction, error) {
	return _VaiJuntoToken.Contract.BloquearNoEscrow(&_VaiJuntoToken.TransactOpts, passageiro, valor)
}

// Mint is a paid mutator transaction binding the contract method 0x40c10f19.
//
// Solidity: function mint(address destino, uint256 valor) returns()
func (_VaiJuntoToken *VaiJuntoTokenTransactor) Mint(opts *bind.TransactOpts, destino common.Address, valor *big.Int) (*types.Transaction, error) {
	return _VaiJuntoToken.contract.Transact(opts, "mint", destino, valor)
}

// Mint is a paid mutator transaction binding the contract method 0x40c10f19.
//
// Solidity: function mint(address destino, uint256 valor) returns()
func (_VaiJuntoToken *VaiJuntoTokenSession) Mint(destino common.Address, valor *big.Int) (*types.Transaction, error) {
	return _VaiJuntoToken.Contract.Mint(&_VaiJuntoToken.TransactOpts, destino, valor)
}

// Mint is a paid mutator transaction binding the contract method 0x40c10f19.
//
// Solidity: function mint(address destino, uint256 valor) returns()
func (_VaiJuntoToken *VaiJuntoTokenTransactorSession) Mint(destino common.Address, valor *big.Int) (*types.Transaction, error) {
	return _VaiJuntoToken.Contract.Mint(&_VaiJuntoToken.TransactOpts, destino, valor)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address para, uint256 valor) returns(bool)
func (_VaiJuntoToken *VaiJuntoTokenTransactor) Transfer(opts *bind.TransactOpts, para common.Address, valor *big.Int) (*types.Transaction, error) {
	return _VaiJuntoToken.contract.Transact(opts, "transfer", para, valor)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address para, uint256 valor) returns(bool)
func (_VaiJuntoToken *VaiJuntoTokenSession) Transfer(para common.Address, valor *big.Int) (*types.Transaction, error) {
	return _VaiJuntoToken.Contract.Transfer(&_VaiJuntoToken.TransactOpts, para, valor)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address para, uint256 valor) returns(bool)
func (_VaiJuntoToken *VaiJuntoTokenTransactorSession) Transfer(para common.Address, valor *big.Int) (*types.Transaction, error) {
	return _VaiJuntoToken.Contract.Transfer(&_VaiJuntoToken.TransactOpts, para, valor)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address de, address para, uint256 valor) returns(bool)
func (_VaiJuntoToken *VaiJuntoTokenTransactor) TransferFrom(opts *bind.TransactOpts, de common.Address, para common.Address, valor *big.Int) (*types.Transaction, error) {
	return _VaiJuntoToken.contract.Transact(opts, "transferFrom", de, para, valor)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address de, address para, uint256 valor) returns(bool)
func (_VaiJuntoToken *VaiJuntoTokenSession) TransferFrom(de common.Address, para common.Address, valor *big.Int) (*types.Transaction, error) {
	return _VaiJuntoToken.Contract.TransferFrom(&_VaiJuntoToken.TransactOpts, de, para, valor)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address de, address para, uint256 valor) returns(bool)
func (_VaiJuntoToken *VaiJuntoTokenTransactorSession) TransferFrom(de common.Address, para common.Address, valor *big.Int) (*types.Transaction, error) {
	return _VaiJuntoToken.Contract.TransferFrom(&_VaiJuntoToken.TransactOpts, de, para, valor)
}

// VincularEscrow is a paid mutator transaction binding the contract method 0xed05ee5e.
//
// Solidity: function vincularEscrow(address _escrow) returns()
func (_VaiJuntoToken *VaiJuntoTokenTransactor) VincularEscrow(opts *bind.TransactOpts, _escrow common.Address) (*types.Transaction, error) {
	return _VaiJuntoToken.contract.Transact(opts, "vincularEscrow", _escrow)
}

// VincularEscrow is a paid mutator transaction binding the contract method 0xed05ee5e.
//
// Solidity: function vincularEscrow(address _escrow) returns()
func (_VaiJuntoToken *VaiJuntoTokenSession) VincularEscrow(_escrow common.Address) (*types.Transaction, error) {
	return _VaiJuntoToken.Contract.VincularEscrow(&_VaiJuntoToken.TransactOpts, _escrow)
}

// VincularEscrow is a paid mutator transaction binding the contract method 0xed05ee5e.
//
// Solidity: function vincularEscrow(address _escrow) returns()
func (_VaiJuntoToken *VaiJuntoTokenTransactorSession) VincularEscrow(_escrow common.Address) (*types.Transaction, error) {
	return _VaiJuntoToken.Contract.VincularEscrow(&_VaiJuntoToken.TransactOpts, _escrow)
}

// VaiJuntoTokenApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the VaiJuntoToken contract.
type VaiJuntoTokenApprovalIterator struct {
	Event *VaiJuntoTokenApproval // Event containing the contract specifics and raw log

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
func (it *VaiJuntoTokenApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VaiJuntoTokenApproval)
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
		it.Event = new(VaiJuntoTokenApproval)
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
func (it *VaiJuntoTokenApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VaiJuntoTokenApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VaiJuntoTokenApproval represents a Approval event raised by the VaiJuntoToken contract.
type VaiJuntoTokenApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_VaiJuntoToken *VaiJuntoTokenFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*VaiJuntoTokenApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _VaiJuntoToken.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoTokenApprovalIterator{contract: _VaiJuntoToken.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_VaiJuntoToken *VaiJuntoTokenFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *VaiJuntoTokenApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _VaiJuntoToken.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VaiJuntoTokenApproval)
				if err := _VaiJuntoToken.contract.UnpackLog(event, "Approval", log); err != nil {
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
func (_VaiJuntoToken *VaiJuntoTokenFilterer) ParseApproval(log types.Log) (*VaiJuntoTokenApproval, error) {
	event := new(VaiJuntoTokenApproval)
	if err := _VaiJuntoToken.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VaiJuntoTokenCreditosEmitidosIterator is returned from FilterCreditosEmitidos and is used to iterate over the raw logs and unpacked data for CreditosEmitidos events raised by the VaiJuntoToken contract.
type VaiJuntoTokenCreditosEmitidosIterator struct {
	Event *VaiJuntoTokenCreditosEmitidos // Event containing the contract specifics and raw log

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
func (it *VaiJuntoTokenCreditosEmitidosIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VaiJuntoTokenCreditosEmitidos)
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
		it.Event = new(VaiJuntoTokenCreditosEmitidos)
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
func (it *VaiJuntoTokenCreditosEmitidosIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VaiJuntoTokenCreditosEmitidosIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VaiJuntoTokenCreditosEmitidos represents a CreditosEmitidos event raised by the VaiJuntoToken contract.
type VaiJuntoTokenCreditosEmitidos struct {
	Emissor common.Address
	Destino common.Address
	Valor   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterCreditosEmitidos is a free log retrieval operation binding the contract event 0x770c73e1b159bd3410039638396b0bed4b7338e607618518523d4c9eaec6c6cb.
//
// Solidity: event CreditosEmitidos(address indexed emissor, address indexed destino, uint256 valor)
func (_VaiJuntoToken *VaiJuntoTokenFilterer) FilterCreditosEmitidos(opts *bind.FilterOpts, emissor []common.Address, destino []common.Address) (*VaiJuntoTokenCreditosEmitidosIterator, error) {

	var emissorRule []interface{}
	for _, emissorItem := range emissor {
		emissorRule = append(emissorRule, emissorItem)
	}
	var destinoRule []interface{}
	for _, destinoItem := range destino {
		destinoRule = append(destinoRule, destinoItem)
	}

	logs, sub, err := _VaiJuntoToken.contract.FilterLogs(opts, "CreditosEmitidos", emissorRule, destinoRule)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoTokenCreditosEmitidosIterator{contract: _VaiJuntoToken.contract, event: "CreditosEmitidos", logs: logs, sub: sub}, nil
}

// WatchCreditosEmitidos is a free log subscription operation binding the contract event 0x770c73e1b159bd3410039638396b0bed4b7338e607618518523d4c9eaec6c6cb.
//
// Solidity: event CreditosEmitidos(address indexed emissor, address indexed destino, uint256 valor)
func (_VaiJuntoToken *VaiJuntoTokenFilterer) WatchCreditosEmitidos(opts *bind.WatchOpts, sink chan<- *VaiJuntoTokenCreditosEmitidos, emissor []common.Address, destino []common.Address) (event.Subscription, error) {

	var emissorRule []interface{}
	for _, emissorItem := range emissor {
		emissorRule = append(emissorRule, emissorItem)
	}
	var destinoRule []interface{}
	for _, destinoItem := range destino {
		destinoRule = append(destinoRule, destinoItem)
	}

	logs, sub, err := _VaiJuntoToken.contract.WatchLogs(opts, "CreditosEmitidos", emissorRule, destinoRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VaiJuntoTokenCreditosEmitidos)
				if err := _VaiJuntoToken.contract.UnpackLog(event, "CreditosEmitidos", log); err != nil {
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

// ParseCreditosEmitidos is a log parse operation binding the contract event 0x770c73e1b159bd3410039638396b0bed4b7338e607618518523d4c9eaec6c6cb.
//
// Solidity: event CreditosEmitidos(address indexed emissor, address indexed destino, uint256 valor)
func (_VaiJuntoToken *VaiJuntoTokenFilterer) ParseCreditosEmitidos(log types.Log) (*VaiJuntoTokenCreditosEmitidos, error) {
	event := new(VaiJuntoTokenCreditosEmitidos)
	if err := _VaiJuntoToken.contract.UnpackLog(event, "CreditosEmitidos", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VaiJuntoTokenEscrowVinculadoIterator is returned from FilterEscrowVinculado and is used to iterate over the raw logs and unpacked data for EscrowVinculado events raised by the VaiJuntoToken contract.
type VaiJuntoTokenEscrowVinculadoIterator struct {
	Event *VaiJuntoTokenEscrowVinculado // Event containing the contract specifics and raw log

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
func (it *VaiJuntoTokenEscrowVinculadoIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VaiJuntoTokenEscrowVinculado)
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
		it.Event = new(VaiJuntoTokenEscrowVinculado)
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
func (it *VaiJuntoTokenEscrowVinculadoIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VaiJuntoTokenEscrowVinculadoIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VaiJuntoTokenEscrowVinculado represents a EscrowVinculado event raised by the VaiJuntoToken contract.
type VaiJuntoTokenEscrowVinculado struct {
	Escrow common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterEscrowVinculado is a free log retrieval operation binding the contract event 0xe3c9ae2f6b86a6886aff34884819236ee4c7a03b618823c18f5b2763ad19a77a.
//
// Solidity: event EscrowVinculado(address indexed escrow)
func (_VaiJuntoToken *VaiJuntoTokenFilterer) FilterEscrowVinculado(opts *bind.FilterOpts, escrow []common.Address) (*VaiJuntoTokenEscrowVinculadoIterator, error) {

	var escrowRule []interface{}
	for _, escrowItem := range escrow {
		escrowRule = append(escrowRule, escrowItem)
	}

	logs, sub, err := _VaiJuntoToken.contract.FilterLogs(opts, "EscrowVinculado", escrowRule)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoTokenEscrowVinculadoIterator{contract: _VaiJuntoToken.contract, event: "EscrowVinculado", logs: logs, sub: sub}, nil
}

// WatchEscrowVinculado is a free log subscription operation binding the contract event 0xe3c9ae2f6b86a6886aff34884819236ee4c7a03b618823c18f5b2763ad19a77a.
//
// Solidity: event EscrowVinculado(address indexed escrow)
func (_VaiJuntoToken *VaiJuntoTokenFilterer) WatchEscrowVinculado(opts *bind.WatchOpts, sink chan<- *VaiJuntoTokenEscrowVinculado, escrow []common.Address) (event.Subscription, error) {

	var escrowRule []interface{}
	for _, escrowItem := range escrow {
		escrowRule = append(escrowRule, escrowItem)
	}

	logs, sub, err := _VaiJuntoToken.contract.WatchLogs(opts, "EscrowVinculado", escrowRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VaiJuntoTokenEscrowVinculado)
				if err := _VaiJuntoToken.contract.UnpackLog(event, "EscrowVinculado", log); err != nil {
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

// ParseEscrowVinculado is a log parse operation binding the contract event 0xe3c9ae2f6b86a6886aff34884819236ee4c7a03b618823c18f5b2763ad19a77a.
//
// Solidity: event EscrowVinculado(address indexed escrow)
func (_VaiJuntoToken *VaiJuntoTokenFilterer) ParseEscrowVinculado(log types.Log) (*VaiJuntoTokenEscrowVinculado, error) {
	event := new(VaiJuntoTokenEscrowVinculado)
	if err := _VaiJuntoToken.contract.UnpackLog(event, "EscrowVinculado", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VaiJuntoTokenTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the VaiJuntoToken contract.
type VaiJuntoTokenTransferIterator struct {
	Event *VaiJuntoTokenTransfer // Event containing the contract specifics and raw log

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
func (it *VaiJuntoTokenTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VaiJuntoTokenTransfer)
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
		it.Event = new(VaiJuntoTokenTransfer)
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
func (it *VaiJuntoTokenTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VaiJuntoTokenTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VaiJuntoTokenTransfer represents a Transfer event raised by the VaiJuntoToken contract.
type VaiJuntoTokenTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_VaiJuntoToken *VaiJuntoTokenFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*VaiJuntoTokenTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VaiJuntoToken.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoTokenTransferIterator{contract: _VaiJuntoToken.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_VaiJuntoToken *VaiJuntoTokenFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *VaiJuntoTokenTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VaiJuntoToken.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VaiJuntoTokenTransfer)
				if err := _VaiJuntoToken.contract.UnpackLog(event, "Transfer", log); err != nil {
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
func (_VaiJuntoToken *VaiJuntoTokenFilterer) ParseTransfer(log types.Log) (*VaiJuntoTokenTransfer, error) {
	event := new(VaiJuntoTokenTransfer)
	if err := _VaiJuntoToken.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
