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

// VaiJuntoEscrowTrechoOnChain is an auto generated low-level Go binding around an user-defined struct.
type VaiJuntoEscrowTrechoOnChain struct {
	Motorista      common.Address
	Valor          *big.Int
	EmpresaId      uint8
	HorarioPartida *big.Int
}

// VaiJuntoEscrowMetaData contains all meta data concerning the VaiJuntoEscrow contract.
var VaiJuntoEscrowMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_reputacao\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_janelaCancelamentoGratuito\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_percentualRetencaoTardia\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"itinerarioId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"motoristaRelator\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"passageiro\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"valorRepassado\",\"type\":\"uint256\"}],\"name\":\"NoShowRegistrado\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"itinerarioId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"solicitante\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"enumVaiJuntoEscrow.StatusItinerario\",\"name\":\"statusFinal\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"valorDevolvidoPassageiro\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"valorRetidoMotoristas\",\"type\":\"uint256\"}],\"name\":\"ReservaCancelada\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"itinerarioId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"passageiro\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"valorTotal\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"horarioPartidaGeral\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"qtdTrechos\",\"type\":\"uint256\"}],\"name\":\"ReservaCriada\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"itinerarioId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"confirmadoPor\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"valorDistribuido\",\"type\":\"uint256\"}],\"name\":\"ViagemConcluida\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"id\",\"type\":\"bytes32\"}],\"name\":\"cancelarPorMotorista\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"id\",\"type\":\"bytes32\"}],\"name\":\"cancelarPorPassageiro\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"id\",\"type\":\"bytes32\"}],\"name\":\"concluirViagem\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"id\",\"type\":\"bytes32\"},{\"internalType\":\"address[]\",\"name\":\"motoristas\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"valores\",\"type\":\"uint256[]\"},{\"internalType\":\"uint8[]\",\"name\":\"empresaIds\",\"type\":\"uint8[]\"},{\"internalType\":\"uint256[]\",\"name\":\"horariosPartida\",\"type\":\"uint256[]\"}],\"name\":\"criarReservaEscrow\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"name\":\"itinerarios\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"id\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"passageiro\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"valorTotal\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"horarioPartidaGeral\",\"type\":\"uint256\"},{\"internalType\":\"enumVaiJuntoEscrow.StatusItinerario\",\"name\":\"status\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"criadoEm\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"finalizadoEm\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"janelaCancelamentoGratuito\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"listaItinerarios\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"usuario\",\"type\":\"address\"}],\"name\":\"obterItinerariosDoUsuario\",\"outputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"id\",\"type\":\"bytes32\"}],\"name\":\"obterTrechos\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"motorista\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"valor\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"empresaId\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"horarioPartida\",\"type\":\"uint256\"}],\"internalType\":\"structVaiJuntoEscrow.TrechoOnChain[]\",\"name\":\"\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"percentualRetencaoTardia\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"id\",\"type\":\"bytes32\"}],\"name\":\"registrarNoShow\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"reputacao\",\"outputs\":[{\"internalType\":\"contractVaiJuntoReputacao\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"token\",\"outputs\":[{\"internalType\":\"contractVaiJuntoToken\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalItinerarios\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"id\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"avaliador\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"avaliado\",\"type\":\"address\"}],\"name\":\"verificarParAvaliacao\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"valido\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"concluido\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"id\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"usuario\",\"type\":\"address\"}],\"name\":\"verificarParticipacao\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"participou\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"concluido\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x6101006040523480156200001257600080fd5b50604051620024cb380380620024cb83398101604081905262000035916200013c565b6001600160a01b038416158015906200005657506001600160a01b03831615155b620000a85760405162461bcd60e51b815260206004820152601b60248201527f455343524f573a20636f6e747261746f7320696e76616c69646f73000000000060448201526064015b60405180910390fd5b6064811115620000fb5760405162461bcd60e51b815260206004820152601b60248201527f455343524f573a2070657263656e7475616c20696e76616c69646f000000000060448201526064016200009f565b6001600160a01b039384166080529190921660a05260c09190915260e05262000184565b80516001600160a01b03811681146200013757600080fd5b919050565b600080600080608085870312156200015357600080fd5b6200015e856200011f565b93506200016e602086016200011f565b6040860151606090960151949790965092505050565b60805160a05160c05160e0516122b9620002126000396000818161010a015261134b0152600081816102b501526111b401526000818161022c01528181610c5301528181610fe9015261160f0152600081816102fc015281816107c601528181610b7201528181610e6c01528181611213015281816113b80152818161152c01526117f901526122b96000f3fe608060405234801561001057600080fd5b50600436106101005760003560e01c8063809cf1fe11610097578063bd2aca3c11610066578063bd2aca3c146102b0578063f97494a8146102d7578063fc0c546a146102f7578063fdeb0e9d1461031e57600080fd5b8063809cf1fe1461021f57806396cbda4c14610227578063bb39c41e14610266578063bb7f9bf41461028657600080fd5b806369669ca5116100d357806369669ca5146101d35780636e6a1ea5146101e657806375241a43146101f95780637fef99161461020c57600080fd5b8063112e36031461010557806311a650011461013f5780631c3c0ac714610154578063647ed17214610167575b600080fd5b61012c7f000000000000000000000000000000000000000000000000000000000000000081565b6040519081526020015b60405180910390f35b61015261014d366004611cd2565b610331565b005b610152610162366004611da2565b610a75565b6101c0610175366004611da2565b600060208190529081526040902080546001820154600283015460038401546004850154600586015460069096015494956001600160a01b03909416949293919260ff909116919087565b6040516101369796959493929190611de5565b6101526101e1366004611da2565b610d11565b61012c6101f4366004611da2565b6110ab565b610152610207366004611da2565b6110cc565b61015261021a366004611da2565b6116cc565b60025461012c565b61024e7f000000000000000000000000000000000000000000000000000000000000000081565b6040516001600160a01b039091168152602001610136565b610279610274366004611da2565b6119ab565b6040516101369190611e2b565b610299610294366004611eb7565b611a4b565b604080519215158352901515602083015201610136565b61012c7f000000000000000000000000000000000000000000000000000000000000000081565b6102ea6102e5366004611ef3565b611b1b565b6040516101369190611f15565b61024e7f000000000000000000000000000000000000000000000000000000000000000081565b61029961032c366004611f59565b611b87565b60008981526020819052604081206004015460ff16600581111561035757610357611dbb565b146103a95760405162461bcd60e51b815260206004820152601c60248201527f455343524f573a206974696e65726172696f206a61206578697374650000000060448201526064015b60405180910390fd5b86806103f75760405162461bcd60e51b815260206004820152601e60248201527f455343524f573a206974696e65726172696f2073656d2074726563686f73000060448201526064016103a0565b858114801561040557508381145b801561041057508181145b61046d5760405162461bcd60e51b815260206004820152602860248201527f455343524f573a207665746f7265732064652074726563686f7320696e636f6d604482015267706174697665697360c01b60648201526084016103a0565b6000600019815b838110156107a95760008c8c8381811061049057610490611f85565b90506020020160208101906104a59190611ef3565b6001600160a01b0316036104fb5760405162461bcd60e51b815260206004820152601a60248201527f455343524f573a206d6f746f726973746120696e76616c69646f00000000000060448201526064016103a0565b338c8c8381811061050e5761050e611f85565b90506020020160208101906105239190611ef3565b6001600160a01b0316036105955760405162461bcd60e51b815260206004820152603360248201527f455343524f573a207061737361676569726f206e616f20706f646520736572206044820152726f2070726f7072696f206d6f746f726973746160681b60648201526084016103a0565b60008a8a838181106105a9576105a9611f85565b905060200201351161060f5760405162461bcd60e51b815260206004820152602960248201527f455343524f573a2076616c6f7220646f2074726563686f20646576652073657260448201526820706f73697469766f60b81b60648201526084016103a0565b89898281811061062157610621611f85565b90506020020135836106339190611fb1565b92508186868381811061064857610648611f85565b9050602002013510156106715785858281811061066757610667611f85565b9050602002013591505b600160008e815260200190815260200160002060405180608001604052808e8e858181106106a1576106a1611f85565b90506020020160208101906106b69190611ef3565b6001600160a01b031681526020018c8c858181106106d6576106d6611f85565b9050602002013581526020018a8a858181106106f4576106f4611f85565b90506020020160208101906107099190611fc4565b60ff16815260200188888581811061072357610723611f85565b60209081029290920135909252835460018082018655600095865294829020845160049092020180546001600160a01b0319166001600160a01b03909216919091178155908301519381019390935550604081015160028301805460ff191660ff90921691909117905560600151600390910155806107a181611fe7565b915050610474565b5060405163bc60042160e01b8152336004820152602481018390527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063bc600421906044016020604051808303816000875af1158015610817573d6000803e3d6000fd5b505050506040513d601f19601f8201168201806040525081019061083b9190612000565b6108925760405162461bcd60e51b815260206004820152602260248201527f455343524f573a2066616c686120616f20626c6f7175656172206372656469746044820152616f7360f01b60648201526084016103a0565b6040805160e0810182528d815233602082015290810183905260608101829052608081016001815242602080830191909152600060409283018190528f81528082528290208351815590830151600180830180546001600160a01b0319166001600160a01b039093169290921790915591830151600282015560608301516003820155608083015160048201805492939192909160ff199091169083600581111561093f5761093f611dbb565b021790555060a0820151600582015560c0909101516006909101556002805460018181019092557f405787fa12a823e0f2b7631cc41b3ba8828b3321ca811111fa75cd3aa3bb5ace018d9055336000908152600360209081526040822080549384018155825281209091018d90555b83811015610a2157600360008d8d848181106109cc576109cc611f85565b90506020020160208101906109e19190611ef3565b6001600160a01b0316815260208082019290925260400160009081208054600181018255908252919020018d905580610a1981611fe7565b9150506109ae565b50604080518381526020810183905290810184905233908d907f8a5880cf43faafbe18c0d9e513abed37303c6ebcb8c9613f2b13ad08e5eb15119060600160405180910390a3505050505050505050505050565b60008181526020819052604090206001600482015460ff166005811115610a9e57610a9e611dbb565b14610abb5760405162461bcd60e51b81526004016103a090612022565b610ac58233611c0f565b610b2d5760405162461bcd60e51b815260206004820152603360248201527f455343524f573a206170656e6173206d6f746f726973746120706172746963696044820152723830b73a32903837b2329031b0b731b2b630b960691b60648201526084016103a0565b6004818101805460ff1916821790554260068301556001820154600283015460405163a9059cbb60e01b81526001600160a01b039283169381019390935260248301527f0000000000000000000000000000000000000000000000000000000000000000169063a9059cbb906044016020604051808303816000875af1158015610bbb573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190610bdf9190612000565b610c3c5760405162461bcd60e51b815260206004820152602860248201527f455343524f573a2066616c6861206e61206465766f6c7563616f20616f207061604482015267737361676569726f60c01b60648201526084016103a0565b604051631f33666360e31b81526001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000169063f99b331890610c8f90859033908190600390600401612077565b600060405180830381600087803b158015610ca957600080fd5b505af1158015610cbd573d6000803e3d6000fd5b50505050336001600160a01b0316827fc1e96c7afc1e4889d2478bd69e860f06350aae368423087a0bbed9280eae7366600484600201546000604051610d05939291906120fb565b60405180910390a35050565b60008181526020819052604090206001600482015460ff166005811115610d3a57610d3a611dbb565b14610d575760405162461bcd60e51b81526004016103a090612022565b610d618233611c0f565b610dd35760405162461bcd60e51b815260206004820152603c60248201527f455343524f573a206170656e6173206d6f746f7269737461207061727469636960448201527f70616e746520706f646520726567697374726172206e6f2d73686f770000000060648201526084016103a0565b8060030154421015610e3c5760405162461bcd60e51b815260206004820152602c60248201527f455343524f573a2061696e6461206e616f206174696e67697520686f7261726960448201526b6f206465207061727469646160a01b60648201526084016103a0565b60048101805460ff191660051790554260068201556000828152600160205260408120905b8154811015610fcc577f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031663a9059cbb838381548110610eab57610eab611f85565b600091825260209091206004909102015484546001600160a01b0390911690859085908110610edc57610edc611f85565b9060005260206000209060040201600101546040518363ffffffff1660e01b8152600401610f1f9291906001600160a01b03929092168252602082015260400190565b6020604051808303816000875af1158015610f3e573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190610f629190612000565b610fba5760405162461bcd60e51b815260206004820152602360248201527f455343524f573a2066616c6861206e6f2072657061737365206465206e6f2d73604482015262686f7760e81b60648201526084016103a0565b80610fc481611fe7565b915050610e61565b506001820154604051631f33666360e31b81526001600160a01b037f000000000000000000000000000000000000000000000000000000000000000081169263f99b331892611027928892339291169060009060040161211a565b600060405180830381600087803b15801561104157600080fd5b505af1158015611055573d6000803e3d6000fd5b50505050600182015460028301546040519081526001600160a01b0390911690339085907f6b7fca162d5590f3ed2886573ab71a862d051cf9f9005a1a896e23c9261211cb9060200160405180910390a4505050565b600281815481106110bb57600080fd5b600091825260209091200154905081565b60008181526020819052604090206001600482015460ff1660058111156110f5576110f5611dbb565b146111125760405162461bcd60e51b81526004016103a090612022565b60018101546001600160a01b0316331461118d5760405162461bcd60e51b815260206004820152603660248201527f455343524f573a206170656e6173206f207061737361676569726f20706f64656044820152752063616e63656c61722065737461207265736572766160501b60648201526084016103a0565b60048101805460ff191660039081179091554260068301819055908201546000916111d9907f000000000000000000000000000000000000000000000000000000000000000090611fb1565b118015915061132b576001820154600283015460405163a9059cbb60e01b81526001600160a01b03928316600482015260248101919091527f00000000000000000000000000000000000000000000000000000000000000009091169063a9059cbb906044016020604051808303816000875af115801561125e573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906112829190612000565b6112da5760405162461bcd60e51b815260206004820152602360248201527f455343524f573a2066616c6861206e61206465766f6c7563616f20696e7465676044820152621c985b60ea1b60648201526084016103a0565b336001600160a01b0316837fc1e96c7afc1e4889d2478bd69e860f06350aae368423087a0bbed9280eae736660038560020154600060405161131e939291906120fb565b60405180910390a3505050565b600083815260016020526040812090805b82548110156114e657600060647f000000000000000000000000000000000000000000000000000000000000000085848154811061137c5761137c611f85565b906000526020600020906004020160010154611398919061219a565b6113a291906121b1565b905080156114d3576113b48184611fb1565b92507f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031663a9059cbb8584815481106113f7576113f7611f85565b600091825260209091206004918202015460405160e084901b6001600160e01b03191681526001600160a01b0390911691810191909152602481018490526044016020604051808303816000875af1158015611457573d6000803e3d6000fd5b505050506040513d601f19601f8201168201806040525081019061147b9190612000565b6114d35760405162461bcd60e51b8152602060048201526024808201527f455343524f573a2066616c6861206e6f207265706173736520646520726574656044820152636e63616f60e01b60648201526084016103a0565b50806114de81611fe7565b91505061133c565b5060008185600201546114f991906121d3565b905080156115f257600185015460405163a9059cbb60e01b81526001600160a01b039182166004820152602481018390527f00000000000000000000000000000000000000000000000000000000000000009091169063a9059cbb906044016020604051808303816000875af1158015611577573d6000803e3d6000fd5b505050506040513d601f19601f8201168201806040525081019061159b9190612000565b6115f25760405162461bcd60e51b815260206004820152602260248201527f455343524f573a2066616c6861206e61206465766f6c7563616f207061726369604482015261185b60f21b60648201526084016103a0565b600180860154604051631f33666360e31b81526001600160a01b037f000000000000000000000000000000000000000000000000000000000000000081169363f99b33189361164b938c933393921691906004016121e6565b600060405180830381600087803b15801561166557600080fd5b505af1158015611679573d6000803e3d6000fd5b50505050336001600160a01b0316867fc1e96c7afc1e4889d2478bd69e860f06350aae368423087a0bbed9280eae7366600384866040516116bc939291906120fb565b60405180910390a3505050505050565b60008181526020819052604090206001600482015460ff1660058111156116f5576116f5611dbb565b146117125760405162461bcd60e51b81526004016103a090612022565b60018101546001600160a01b03163390811490600090611733908590611c0f565b9050818061174d575080801561174d575082600301544210155b6117c95760405162461bcd60e51b815260206004820152604160248201527f455343524f573a206170656e6173207061737361676569726f206f75206d6f7460448201527f6f72697374612061706f73207061727469646120706f646520636f6e636c75696064820152603960f91b608482015260a4016103a0565b60048301805460ff191660021790554260068401556000848152600160205260408120905b815481101561195b577f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031663a9059cbb83838154811061183857611838611f85565b600091825260209091206004909102015484546001600160a01b039091169085908590811061186957611869611f85565b9060005260206000209060040201600101546040518363ffffffff1660e01b81526004016118ac9291906001600160a01b03929092168252602082015260400190565b6020604051808303816000875af11580156118cb573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906118ef9190612000565b6119495760405162461bcd60e51b815260206004820152602560248201527f455343524f573a2066616c6861206e6f207265706173736520616f206d6f746f604482015264726973746160d81b60648201526084016103a0565b8061195381611fe7565b9150506117ee565b50336001600160a01b0316857f429614981101b9c415dded278d6eb8bb59e2d368b16a2906c4c0efccf49bbbbd866002015460405161199c91815260200190565b60405180910390a35050505050565b606060016000838152602001908152602001600020805480602002602001604051908101604052809291908181526020016000905b82821015611a40576000848152602090819020604080516080810182526004860290920180546001600160a01b0316835260018082015484860152600282015460ff169284019290925260030154606083015290835290920191016119e0565b505050509050919050565b6000838152602081905260408120819081600482015460ff166005811115611a7557611a75611dbb565b03611a87576000809250925050611b13565b6002600482015460ff166005811115611aa257611aa2611dbb565b6001830154911492506001600160a01b038681169116148015611aca5750611aca8685611c0f565b15611ad9576001925050611b13565b611ae38686611c0f565b8015611afe575060018101546001600160a01b038581169116145b15611b0d576001925050611b13565b60009250505b935093915050565b6001600160a01b038116600090815260036020908152604091829020805483518184028101840190945280845260609392830182828015611b7b57602002820191906000526020600020905b815481526020019060010190808311611b67575b50505050509050919050565b6000828152602081905260408120819081600482015460ff166005811115611bb157611bb1611dbb565b03611bc3576000809250925050611c08565b60018101546001600160a01b0385811691161480611be65750611be68585611c0f565b92506002600482015460ff166005811115611c0357611c03611dbb565b149150505b9250929050565b6000828152600160205260408120815b8154811015611c8057836001600160a01b0316828281548110611c4457611c44611f85565b60009182526020909120600490910201546001600160a01b031603611c6e57600192505050611c87565b80611c7881611fe7565b915050611c1f565b5060009150505b92915050565b60008083601f840112611c9f57600080fd5b50813567ffffffffffffffff811115611cb757600080fd5b6020830191508360208260051b8501011115611c0857600080fd5b600080600080600080600080600060a08a8c031215611cf057600080fd5b8935985060208a013567ffffffffffffffff80821115611d0f57600080fd5b611d1b8d838e01611c8d565b909a50985060408c0135915080821115611d3457600080fd5b611d408d838e01611c8d565b909850965060608c0135915080821115611d5957600080fd5b611d658d838e01611c8d565b909650945060808c0135915080821115611d7e57600080fd5b50611d8b8c828d01611c8d565b915080935050809150509295985092959850929598565b600060208284031215611db457600080fd5b5035919050565b634e487b7160e01b600052602160045260246000fd5b60068110611de157611de1611dbb565b9052565b8781526001600160a01b0387166020820152604081018690526060810185905260e08101611e166080830186611dd1565b60a082019390935260c0015295945050505050565b602080825282518282018190526000919060409081850190868401855b82811015611e8e57815180516001600160a01b0316855286810151878601528581015160ff16868601526060908101519085015260809093019290850190600101611e48565b5091979650505050505050565b80356001600160a01b0381168114611eb257600080fd5b919050565b600080600060608486031215611ecc57600080fd5b83359250611edc60208501611e9b565b9150611eea60408501611e9b565b90509250925092565b600060208284031215611f0557600080fd5b611f0e82611e9b565b9392505050565b6020808252825182820181905260009190848201906040850190845b81811015611f4d57835183529284019291840191600101611f31565b50909695505050505050565b60008060408385031215611f6c57600080fd5b82359150611f7c60208401611e9b565b90509250929050565b634e487b7160e01b600052603260045260246000fd5b634e487b7160e01b600052601160045260246000fd5b80820180821115611c8757611c87611f9b565b600060208284031215611fd657600080fd5b813560ff81168114611f0e57600080fd5b600060018201611ff957611ff9611f9b565b5060010190565b60006020828403121561201257600080fd5b81518015158114611f0e57600080fd5b60208082526025908201527f455343524f573a206974696e65726172696f206e616f20657374612072657365604082015264727661646f60d81b606082015260800190565b60048110611de157611de1611dbb565b8481526001600160a01b0384811660208301528316604082015260006120a06060830184612067565b5060a0608082018190526030908201527f4d6f746f72697374612063616e63656c6f752076696167656d20636f6d20726560c08201526f736572766120636f6e6669726d61646160801b60e082015261010001949350505050565b606081016121098286611dd1565b602082019390935260400152919050565b8481526001600160a01b0384811660208301528316604082015260006121436060830184612067565b5060a060808201819052602c908201527f417573656e63696120646f207061737361676569726f206e6f20656d6261727160c08201526b756520286e6f2d73686f772960a01b60e082015261010001949350505050565b8082028115828204841417611c8757611c87611f9b565b6000826121ce57634e487b7160e01b600052601260045260246000fd5b500490565b81810381811115611c8757611c87611f9b565b8481526001600160a01b03848116602083015283166040820152600061220f6060830184612067565b5060a0608082018190526042908201527f43616e63656c616d656e746f2074617264696f207265616c697a61646f20666f60c08201527f7261206461206a616e656c6120677261747569746120646f20636f6e736f726360e082015261696f60f01b6101008201526101200194935050505056fea2646970667358221220a4ce0440a4cbb3c9424c84f8972c24c7013bacb4db8300c95a35d28b9cee288664736f6c63430008140033",
}

// VaiJuntoEscrowABI is the input ABI used to generate the binding from.
// Deprecated: Use VaiJuntoEscrowMetaData.ABI instead.
var VaiJuntoEscrowABI = VaiJuntoEscrowMetaData.ABI

// VaiJuntoEscrowBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use VaiJuntoEscrowMetaData.Bin instead.
var VaiJuntoEscrowBin = VaiJuntoEscrowMetaData.Bin

// DeployVaiJuntoEscrow deploys a new Ethereum contract, binding an instance of VaiJuntoEscrow to it.
func DeployVaiJuntoEscrow(auth *bind.TransactOpts, backend bind.ContractBackend, _token common.Address, _reputacao common.Address, _janelaCancelamentoGratuito *big.Int, _percentualRetencaoTardia *big.Int) (common.Address, *types.Transaction, *VaiJuntoEscrow, error) {
	parsed, err := VaiJuntoEscrowMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(VaiJuntoEscrowBin), backend, _token, _reputacao, _janelaCancelamentoGratuito, _percentualRetencaoTardia)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &VaiJuntoEscrow{VaiJuntoEscrowCaller: VaiJuntoEscrowCaller{contract: contract}, VaiJuntoEscrowTransactor: VaiJuntoEscrowTransactor{contract: contract}, VaiJuntoEscrowFilterer: VaiJuntoEscrowFilterer{contract: contract}}, nil
}

// VaiJuntoEscrow is an auto generated Go binding around an Ethereum contract.
type VaiJuntoEscrow struct {
	VaiJuntoEscrowCaller     // Read-only binding to the contract
	VaiJuntoEscrowTransactor // Write-only binding to the contract
	VaiJuntoEscrowFilterer   // Log filterer for contract events
}

// VaiJuntoEscrowCaller is an auto generated read-only Go binding around an Ethereum contract.
type VaiJuntoEscrowCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VaiJuntoEscrowTransactor is an auto generated write-only Go binding around an Ethereum contract.
type VaiJuntoEscrowTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VaiJuntoEscrowFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type VaiJuntoEscrowFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VaiJuntoEscrowSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type VaiJuntoEscrowSession struct {
	Contract     *VaiJuntoEscrow   // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// VaiJuntoEscrowCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type VaiJuntoEscrowCallerSession struct {
	Contract *VaiJuntoEscrowCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts         // Call options to use throughout this session
}

// VaiJuntoEscrowTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type VaiJuntoEscrowTransactorSession struct {
	Contract     *VaiJuntoEscrowTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// VaiJuntoEscrowRaw is an auto generated low-level Go binding around an Ethereum contract.
type VaiJuntoEscrowRaw struct {
	Contract *VaiJuntoEscrow // Generic contract binding to access the raw methods on
}

// VaiJuntoEscrowCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type VaiJuntoEscrowCallerRaw struct {
	Contract *VaiJuntoEscrowCaller // Generic read-only contract binding to access the raw methods on
}

// VaiJuntoEscrowTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type VaiJuntoEscrowTransactorRaw struct {
	Contract *VaiJuntoEscrowTransactor // Generic write-only contract binding to access the raw methods on
}

// NewVaiJuntoEscrow creates a new instance of VaiJuntoEscrow, bound to a specific deployed contract.
func NewVaiJuntoEscrow(address common.Address, backend bind.ContractBackend) (*VaiJuntoEscrow, error) {
	contract, err := bindVaiJuntoEscrow(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoEscrow{VaiJuntoEscrowCaller: VaiJuntoEscrowCaller{contract: contract}, VaiJuntoEscrowTransactor: VaiJuntoEscrowTransactor{contract: contract}, VaiJuntoEscrowFilterer: VaiJuntoEscrowFilterer{contract: contract}}, nil
}

// NewVaiJuntoEscrowCaller creates a new read-only instance of VaiJuntoEscrow, bound to a specific deployed contract.
func NewVaiJuntoEscrowCaller(address common.Address, caller bind.ContractCaller) (*VaiJuntoEscrowCaller, error) {
	contract, err := bindVaiJuntoEscrow(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoEscrowCaller{contract: contract}, nil
}

// NewVaiJuntoEscrowTransactor creates a new write-only instance of VaiJuntoEscrow, bound to a specific deployed contract.
func NewVaiJuntoEscrowTransactor(address common.Address, transactor bind.ContractTransactor) (*VaiJuntoEscrowTransactor, error) {
	contract, err := bindVaiJuntoEscrow(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoEscrowTransactor{contract: contract}, nil
}

// NewVaiJuntoEscrowFilterer creates a new log filterer instance of VaiJuntoEscrow, bound to a specific deployed contract.
func NewVaiJuntoEscrowFilterer(address common.Address, filterer bind.ContractFilterer) (*VaiJuntoEscrowFilterer, error) {
	contract, err := bindVaiJuntoEscrow(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoEscrowFilterer{contract: contract}, nil
}

// bindVaiJuntoEscrow binds a generic wrapper to an already deployed contract.
func bindVaiJuntoEscrow(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := VaiJuntoEscrowMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VaiJuntoEscrow *VaiJuntoEscrowRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VaiJuntoEscrow.Contract.VaiJuntoEscrowCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VaiJuntoEscrow *VaiJuntoEscrowRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VaiJuntoEscrow.Contract.VaiJuntoEscrowTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VaiJuntoEscrow *VaiJuntoEscrowRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VaiJuntoEscrow.Contract.VaiJuntoEscrowTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VaiJuntoEscrow *VaiJuntoEscrowCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VaiJuntoEscrow.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VaiJuntoEscrow *VaiJuntoEscrowTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VaiJuntoEscrow.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VaiJuntoEscrow *VaiJuntoEscrowTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VaiJuntoEscrow.Contract.contract.Transact(opts, method, params...)
}

// Itinerarios is a free data retrieval call binding the contract method 0x647ed172.
//
// Solidity: function itinerarios(bytes32 ) view returns(bytes32 id, address passageiro, uint256 valorTotal, uint256 horarioPartidaGeral, uint8 status, uint256 criadoEm, uint256 finalizadoEm)
func (_VaiJuntoEscrow *VaiJuntoEscrowCaller) Itinerarios(opts *bind.CallOpts, arg0 [32]byte) (struct {
	Id                  [32]byte
	Passageiro          common.Address
	ValorTotal          *big.Int
	HorarioPartidaGeral *big.Int
	Status              uint8
	CriadoEm            *big.Int
	FinalizadoEm        *big.Int
}, error) {
	var out []interface{}
	err := _VaiJuntoEscrow.contract.Call(opts, &out, "itinerarios", arg0)

	outstruct := new(struct {
		Id                  [32]byte
		Passageiro          common.Address
		ValorTotal          *big.Int
		HorarioPartidaGeral *big.Int
		Status              uint8
		CriadoEm            *big.Int
		FinalizadoEm        *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Id = *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	outstruct.Passageiro = *abi.ConvertType(out[1], new(common.Address)).(*common.Address)
	outstruct.ValorTotal = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.HorarioPartidaGeral = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.Status = *abi.ConvertType(out[4], new(uint8)).(*uint8)
	outstruct.CriadoEm = *abi.ConvertType(out[5], new(*big.Int)).(**big.Int)
	outstruct.FinalizadoEm = *abi.ConvertType(out[6], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// Itinerarios is a free data retrieval call binding the contract method 0x647ed172.
//
// Solidity: function itinerarios(bytes32 ) view returns(bytes32 id, address passageiro, uint256 valorTotal, uint256 horarioPartidaGeral, uint8 status, uint256 criadoEm, uint256 finalizadoEm)
func (_VaiJuntoEscrow *VaiJuntoEscrowSession) Itinerarios(arg0 [32]byte) (struct {
	Id                  [32]byte
	Passageiro          common.Address
	ValorTotal          *big.Int
	HorarioPartidaGeral *big.Int
	Status              uint8
	CriadoEm            *big.Int
	FinalizadoEm        *big.Int
}, error) {
	return _VaiJuntoEscrow.Contract.Itinerarios(&_VaiJuntoEscrow.CallOpts, arg0)
}

// Itinerarios is a free data retrieval call binding the contract method 0x647ed172.
//
// Solidity: function itinerarios(bytes32 ) view returns(bytes32 id, address passageiro, uint256 valorTotal, uint256 horarioPartidaGeral, uint8 status, uint256 criadoEm, uint256 finalizadoEm)
func (_VaiJuntoEscrow *VaiJuntoEscrowCallerSession) Itinerarios(arg0 [32]byte) (struct {
	Id                  [32]byte
	Passageiro          common.Address
	ValorTotal          *big.Int
	HorarioPartidaGeral *big.Int
	Status              uint8
	CriadoEm            *big.Int
	FinalizadoEm        *big.Int
}, error) {
	return _VaiJuntoEscrow.Contract.Itinerarios(&_VaiJuntoEscrow.CallOpts, arg0)
}

// JanelaCancelamentoGratuito is a free data retrieval call binding the contract method 0xbd2aca3c.
//
// Solidity: function janelaCancelamentoGratuito() view returns(uint256)
func (_VaiJuntoEscrow *VaiJuntoEscrowCaller) JanelaCancelamentoGratuito(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VaiJuntoEscrow.contract.Call(opts, &out, "janelaCancelamentoGratuito")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// JanelaCancelamentoGratuito is a free data retrieval call binding the contract method 0xbd2aca3c.
//
// Solidity: function janelaCancelamentoGratuito() view returns(uint256)
func (_VaiJuntoEscrow *VaiJuntoEscrowSession) JanelaCancelamentoGratuito() (*big.Int, error) {
	return _VaiJuntoEscrow.Contract.JanelaCancelamentoGratuito(&_VaiJuntoEscrow.CallOpts)
}

// JanelaCancelamentoGratuito is a free data retrieval call binding the contract method 0xbd2aca3c.
//
// Solidity: function janelaCancelamentoGratuito() view returns(uint256)
func (_VaiJuntoEscrow *VaiJuntoEscrowCallerSession) JanelaCancelamentoGratuito() (*big.Int, error) {
	return _VaiJuntoEscrow.Contract.JanelaCancelamentoGratuito(&_VaiJuntoEscrow.CallOpts)
}

// ListaItinerarios is a free data retrieval call binding the contract method 0x6e6a1ea5.
//
// Solidity: function listaItinerarios(uint256 ) view returns(bytes32)
func (_VaiJuntoEscrow *VaiJuntoEscrowCaller) ListaItinerarios(opts *bind.CallOpts, arg0 *big.Int) ([32]byte, error) {
	var out []interface{}
	err := _VaiJuntoEscrow.contract.Call(opts, &out, "listaItinerarios", arg0)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// ListaItinerarios is a free data retrieval call binding the contract method 0x6e6a1ea5.
//
// Solidity: function listaItinerarios(uint256 ) view returns(bytes32)
func (_VaiJuntoEscrow *VaiJuntoEscrowSession) ListaItinerarios(arg0 *big.Int) ([32]byte, error) {
	return _VaiJuntoEscrow.Contract.ListaItinerarios(&_VaiJuntoEscrow.CallOpts, arg0)
}

// ListaItinerarios is a free data retrieval call binding the contract method 0x6e6a1ea5.
//
// Solidity: function listaItinerarios(uint256 ) view returns(bytes32)
func (_VaiJuntoEscrow *VaiJuntoEscrowCallerSession) ListaItinerarios(arg0 *big.Int) ([32]byte, error) {
	return _VaiJuntoEscrow.Contract.ListaItinerarios(&_VaiJuntoEscrow.CallOpts, arg0)
}

// ObterItinerariosDoUsuario is a free data retrieval call binding the contract method 0xf97494a8.
//
// Solidity: function obterItinerariosDoUsuario(address usuario) view returns(bytes32[])
func (_VaiJuntoEscrow *VaiJuntoEscrowCaller) ObterItinerariosDoUsuario(opts *bind.CallOpts, usuario common.Address) ([][32]byte, error) {
	var out []interface{}
	err := _VaiJuntoEscrow.contract.Call(opts, &out, "obterItinerariosDoUsuario", usuario)

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// ObterItinerariosDoUsuario is a free data retrieval call binding the contract method 0xf97494a8.
//
// Solidity: function obterItinerariosDoUsuario(address usuario) view returns(bytes32[])
func (_VaiJuntoEscrow *VaiJuntoEscrowSession) ObterItinerariosDoUsuario(usuario common.Address) ([][32]byte, error) {
	return _VaiJuntoEscrow.Contract.ObterItinerariosDoUsuario(&_VaiJuntoEscrow.CallOpts, usuario)
}

// ObterItinerariosDoUsuario is a free data retrieval call binding the contract method 0xf97494a8.
//
// Solidity: function obterItinerariosDoUsuario(address usuario) view returns(bytes32[])
func (_VaiJuntoEscrow *VaiJuntoEscrowCallerSession) ObterItinerariosDoUsuario(usuario common.Address) ([][32]byte, error) {
	return _VaiJuntoEscrow.Contract.ObterItinerariosDoUsuario(&_VaiJuntoEscrow.CallOpts, usuario)
}

// ObterTrechos is a free data retrieval call binding the contract method 0xbb39c41e.
//
// Solidity: function obterTrechos(bytes32 id) view returns((address,uint256,uint8,uint256)[])
func (_VaiJuntoEscrow *VaiJuntoEscrowCaller) ObterTrechos(opts *bind.CallOpts, id [32]byte) ([]VaiJuntoEscrowTrechoOnChain, error) {
	var out []interface{}
	err := _VaiJuntoEscrow.contract.Call(opts, &out, "obterTrechos", id)

	if err != nil {
		return *new([]VaiJuntoEscrowTrechoOnChain), err
	}

	out0 := *abi.ConvertType(out[0], new([]VaiJuntoEscrowTrechoOnChain)).(*[]VaiJuntoEscrowTrechoOnChain)

	return out0, err

}

// ObterTrechos is a free data retrieval call binding the contract method 0xbb39c41e.
//
// Solidity: function obterTrechos(bytes32 id) view returns((address,uint256,uint8,uint256)[])
func (_VaiJuntoEscrow *VaiJuntoEscrowSession) ObterTrechos(id [32]byte) ([]VaiJuntoEscrowTrechoOnChain, error) {
	return _VaiJuntoEscrow.Contract.ObterTrechos(&_VaiJuntoEscrow.CallOpts, id)
}

// ObterTrechos is a free data retrieval call binding the contract method 0xbb39c41e.
//
// Solidity: function obterTrechos(bytes32 id) view returns((address,uint256,uint8,uint256)[])
func (_VaiJuntoEscrow *VaiJuntoEscrowCallerSession) ObterTrechos(id [32]byte) ([]VaiJuntoEscrowTrechoOnChain, error) {
	return _VaiJuntoEscrow.Contract.ObterTrechos(&_VaiJuntoEscrow.CallOpts, id)
}

// PercentualRetencaoTardia is a free data retrieval call binding the contract method 0x112e3603.
//
// Solidity: function percentualRetencaoTardia() view returns(uint256)
func (_VaiJuntoEscrow *VaiJuntoEscrowCaller) PercentualRetencaoTardia(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VaiJuntoEscrow.contract.Call(opts, &out, "percentualRetencaoTardia")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PercentualRetencaoTardia is a free data retrieval call binding the contract method 0x112e3603.
//
// Solidity: function percentualRetencaoTardia() view returns(uint256)
func (_VaiJuntoEscrow *VaiJuntoEscrowSession) PercentualRetencaoTardia() (*big.Int, error) {
	return _VaiJuntoEscrow.Contract.PercentualRetencaoTardia(&_VaiJuntoEscrow.CallOpts)
}

// PercentualRetencaoTardia is a free data retrieval call binding the contract method 0x112e3603.
//
// Solidity: function percentualRetencaoTardia() view returns(uint256)
func (_VaiJuntoEscrow *VaiJuntoEscrowCallerSession) PercentualRetencaoTardia() (*big.Int, error) {
	return _VaiJuntoEscrow.Contract.PercentualRetencaoTardia(&_VaiJuntoEscrow.CallOpts)
}

// Reputacao is a free data retrieval call binding the contract method 0x96cbda4c.
//
// Solidity: function reputacao() view returns(address)
func (_VaiJuntoEscrow *VaiJuntoEscrowCaller) Reputacao(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VaiJuntoEscrow.contract.Call(opts, &out, "reputacao")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Reputacao is a free data retrieval call binding the contract method 0x96cbda4c.
//
// Solidity: function reputacao() view returns(address)
func (_VaiJuntoEscrow *VaiJuntoEscrowSession) Reputacao() (common.Address, error) {
	return _VaiJuntoEscrow.Contract.Reputacao(&_VaiJuntoEscrow.CallOpts)
}

// Reputacao is a free data retrieval call binding the contract method 0x96cbda4c.
//
// Solidity: function reputacao() view returns(address)
func (_VaiJuntoEscrow *VaiJuntoEscrowCallerSession) Reputacao() (common.Address, error) {
	return _VaiJuntoEscrow.Contract.Reputacao(&_VaiJuntoEscrow.CallOpts)
}

// Token is a free data retrieval call binding the contract method 0xfc0c546a.
//
// Solidity: function token() view returns(address)
func (_VaiJuntoEscrow *VaiJuntoEscrowCaller) Token(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VaiJuntoEscrow.contract.Call(opts, &out, "token")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Token is a free data retrieval call binding the contract method 0xfc0c546a.
//
// Solidity: function token() view returns(address)
func (_VaiJuntoEscrow *VaiJuntoEscrowSession) Token() (common.Address, error) {
	return _VaiJuntoEscrow.Contract.Token(&_VaiJuntoEscrow.CallOpts)
}

// Token is a free data retrieval call binding the contract method 0xfc0c546a.
//
// Solidity: function token() view returns(address)
func (_VaiJuntoEscrow *VaiJuntoEscrowCallerSession) Token() (common.Address, error) {
	return _VaiJuntoEscrow.Contract.Token(&_VaiJuntoEscrow.CallOpts)
}

// TotalItinerarios is a free data retrieval call binding the contract method 0x809cf1fe.
//
// Solidity: function totalItinerarios() view returns(uint256)
func (_VaiJuntoEscrow *VaiJuntoEscrowCaller) TotalItinerarios(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VaiJuntoEscrow.contract.Call(opts, &out, "totalItinerarios")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalItinerarios is a free data retrieval call binding the contract method 0x809cf1fe.
//
// Solidity: function totalItinerarios() view returns(uint256)
func (_VaiJuntoEscrow *VaiJuntoEscrowSession) TotalItinerarios() (*big.Int, error) {
	return _VaiJuntoEscrow.Contract.TotalItinerarios(&_VaiJuntoEscrow.CallOpts)
}

// TotalItinerarios is a free data retrieval call binding the contract method 0x809cf1fe.
//
// Solidity: function totalItinerarios() view returns(uint256)
func (_VaiJuntoEscrow *VaiJuntoEscrowCallerSession) TotalItinerarios() (*big.Int, error) {
	return _VaiJuntoEscrow.Contract.TotalItinerarios(&_VaiJuntoEscrow.CallOpts)
}

// VerificarParAvaliacao is a free data retrieval call binding the contract method 0xbb7f9bf4.
//
// Solidity: function verificarParAvaliacao(bytes32 id, address avaliador, address avaliado) view returns(bool valido, bool concluido)
func (_VaiJuntoEscrow *VaiJuntoEscrowCaller) VerificarParAvaliacao(opts *bind.CallOpts, id [32]byte, avaliador common.Address, avaliado common.Address) (struct {
	Valido    bool
	Concluido bool
}, error) {
	var out []interface{}
	err := _VaiJuntoEscrow.contract.Call(opts, &out, "verificarParAvaliacao", id, avaliador, avaliado)

	outstruct := new(struct {
		Valido    bool
		Concluido bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Valido = *abi.ConvertType(out[0], new(bool)).(*bool)
	outstruct.Concluido = *abi.ConvertType(out[1], new(bool)).(*bool)

	return *outstruct, err

}

// VerificarParAvaliacao is a free data retrieval call binding the contract method 0xbb7f9bf4.
//
// Solidity: function verificarParAvaliacao(bytes32 id, address avaliador, address avaliado) view returns(bool valido, bool concluido)
func (_VaiJuntoEscrow *VaiJuntoEscrowSession) VerificarParAvaliacao(id [32]byte, avaliador common.Address, avaliado common.Address) (struct {
	Valido    bool
	Concluido bool
}, error) {
	return _VaiJuntoEscrow.Contract.VerificarParAvaliacao(&_VaiJuntoEscrow.CallOpts, id, avaliador, avaliado)
}

// VerificarParAvaliacao is a free data retrieval call binding the contract method 0xbb7f9bf4.
//
// Solidity: function verificarParAvaliacao(bytes32 id, address avaliador, address avaliado) view returns(bool valido, bool concluido)
func (_VaiJuntoEscrow *VaiJuntoEscrowCallerSession) VerificarParAvaliacao(id [32]byte, avaliador common.Address, avaliado common.Address) (struct {
	Valido    bool
	Concluido bool
}, error) {
	return _VaiJuntoEscrow.Contract.VerificarParAvaliacao(&_VaiJuntoEscrow.CallOpts, id, avaliador, avaliado)
}

// VerificarParticipacao is a free data retrieval call binding the contract method 0xfdeb0e9d.
//
// Solidity: function verificarParticipacao(bytes32 id, address usuario) view returns(bool participou, bool concluido)
func (_VaiJuntoEscrow *VaiJuntoEscrowCaller) VerificarParticipacao(opts *bind.CallOpts, id [32]byte, usuario common.Address) (struct {
	Participou bool
	Concluido  bool
}, error) {
	var out []interface{}
	err := _VaiJuntoEscrow.contract.Call(opts, &out, "verificarParticipacao", id, usuario)

	outstruct := new(struct {
		Participou bool
		Concluido  bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Participou = *abi.ConvertType(out[0], new(bool)).(*bool)
	outstruct.Concluido = *abi.ConvertType(out[1], new(bool)).(*bool)

	return *outstruct, err

}

// VerificarParticipacao is a free data retrieval call binding the contract method 0xfdeb0e9d.
//
// Solidity: function verificarParticipacao(bytes32 id, address usuario) view returns(bool participou, bool concluido)
func (_VaiJuntoEscrow *VaiJuntoEscrowSession) VerificarParticipacao(id [32]byte, usuario common.Address) (struct {
	Participou bool
	Concluido  bool
}, error) {
	return _VaiJuntoEscrow.Contract.VerificarParticipacao(&_VaiJuntoEscrow.CallOpts, id, usuario)
}

// VerificarParticipacao is a free data retrieval call binding the contract method 0xfdeb0e9d.
//
// Solidity: function verificarParticipacao(bytes32 id, address usuario) view returns(bool participou, bool concluido)
func (_VaiJuntoEscrow *VaiJuntoEscrowCallerSession) VerificarParticipacao(id [32]byte, usuario common.Address) (struct {
	Participou bool
	Concluido  bool
}, error) {
	return _VaiJuntoEscrow.Contract.VerificarParticipacao(&_VaiJuntoEscrow.CallOpts, id, usuario)
}

// CancelarPorMotorista is a paid mutator transaction binding the contract method 0x1c3c0ac7.
//
// Solidity: function cancelarPorMotorista(bytes32 id) returns()
func (_VaiJuntoEscrow *VaiJuntoEscrowTransactor) CancelarPorMotorista(opts *bind.TransactOpts, id [32]byte) (*types.Transaction, error) {
	return _VaiJuntoEscrow.contract.Transact(opts, "cancelarPorMotorista", id)
}

// CancelarPorMotorista is a paid mutator transaction binding the contract method 0x1c3c0ac7.
//
// Solidity: function cancelarPorMotorista(bytes32 id) returns()
func (_VaiJuntoEscrow *VaiJuntoEscrowSession) CancelarPorMotorista(id [32]byte) (*types.Transaction, error) {
	return _VaiJuntoEscrow.Contract.CancelarPorMotorista(&_VaiJuntoEscrow.TransactOpts, id)
}

// CancelarPorMotorista is a paid mutator transaction binding the contract method 0x1c3c0ac7.
//
// Solidity: function cancelarPorMotorista(bytes32 id) returns()
func (_VaiJuntoEscrow *VaiJuntoEscrowTransactorSession) CancelarPorMotorista(id [32]byte) (*types.Transaction, error) {
	return _VaiJuntoEscrow.Contract.CancelarPorMotorista(&_VaiJuntoEscrow.TransactOpts, id)
}

// CancelarPorPassageiro is a paid mutator transaction binding the contract method 0x75241a43.
//
// Solidity: function cancelarPorPassageiro(bytes32 id) returns()
func (_VaiJuntoEscrow *VaiJuntoEscrowTransactor) CancelarPorPassageiro(opts *bind.TransactOpts, id [32]byte) (*types.Transaction, error) {
	return _VaiJuntoEscrow.contract.Transact(opts, "cancelarPorPassageiro", id)
}

// CancelarPorPassageiro is a paid mutator transaction binding the contract method 0x75241a43.
//
// Solidity: function cancelarPorPassageiro(bytes32 id) returns()
func (_VaiJuntoEscrow *VaiJuntoEscrowSession) CancelarPorPassageiro(id [32]byte) (*types.Transaction, error) {
	return _VaiJuntoEscrow.Contract.CancelarPorPassageiro(&_VaiJuntoEscrow.TransactOpts, id)
}

// CancelarPorPassageiro is a paid mutator transaction binding the contract method 0x75241a43.
//
// Solidity: function cancelarPorPassageiro(bytes32 id) returns()
func (_VaiJuntoEscrow *VaiJuntoEscrowTransactorSession) CancelarPorPassageiro(id [32]byte) (*types.Transaction, error) {
	return _VaiJuntoEscrow.Contract.CancelarPorPassageiro(&_VaiJuntoEscrow.TransactOpts, id)
}

// ConcluirViagem is a paid mutator transaction binding the contract method 0x7fef9916.
//
// Solidity: function concluirViagem(bytes32 id) returns()
func (_VaiJuntoEscrow *VaiJuntoEscrowTransactor) ConcluirViagem(opts *bind.TransactOpts, id [32]byte) (*types.Transaction, error) {
	return _VaiJuntoEscrow.contract.Transact(opts, "concluirViagem", id)
}

// ConcluirViagem is a paid mutator transaction binding the contract method 0x7fef9916.
//
// Solidity: function concluirViagem(bytes32 id) returns()
func (_VaiJuntoEscrow *VaiJuntoEscrowSession) ConcluirViagem(id [32]byte) (*types.Transaction, error) {
	return _VaiJuntoEscrow.Contract.ConcluirViagem(&_VaiJuntoEscrow.TransactOpts, id)
}

// ConcluirViagem is a paid mutator transaction binding the contract method 0x7fef9916.
//
// Solidity: function concluirViagem(bytes32 id) returns()
func (_VaiJuntoEscrow *VaiJuntoEscrowTransactorSession) ConcluirViagem(id [32]byte) (*types.Transaction, error) {
	return _VaiJuntoEscrow.Contract.ConcluirViagem(&_VaiJuntoEscrow.TransactOpts, id)
}

// CriarReservaEscrow is a paid mutator transaction binding the contract method 0x11a65001.
//
// Solidity: function criarReservaEscrow(bytes32 id, address[] motoristas, uint256[] valores, uint8[] empresaIds, uint256[] horariosPartida) returns()
func (_VaiJuntoEscrow *VaiJuntoEscrowTransactor) CriarReservaEscrow(opts *bind.TransactOpts, id [32]byte, motoristas []common.Address, valores []*big.Int, empresaIds []uint8, horariosPartida []*big.Int) (*types.Transaction, error) {
	return _VaiJuntoEscrow.contract.Transact(opts, "criarReservaEscrow", id, motoristas, valores, empresaIds, horariosPartida)
}

// CriarReservaEscrow is a paid mutator transaction binding the contract method 0x11a65001.
//
// Solidity: function criarReservaEscrow(bytes32 id, address[] motoristas, uint256[] valores, uint8[] empresaIds, uint256[] horariosPartida) returns()
func (_VaiJuntoEscrow *VaiJuntoEscrowSession) CriarReservaEscrow(id [32]byte, motoristas []common.Address, valores []*big.Int, empresaIds []uint8, horariosPartida []*big.Int) (*types.Transaction, error) {
	return _VaiJuntoEscrow.Contract.CriarReservaEscrow(&_VaiJuntoEscrow.TransactOpts, id, motoristas, valores, empresaIds, horariosPartida)
}

// CriarReservaEscrow is a paid mutator transaction binding the contract method 0x11a65001.
//
// Solidity: function criarReservaEscrow(bytes32 id, address[] motoristas, uint256[] valores, uint8[] empresaIds, uint256[] horariosPartida) returns()
func (_VaiJuntoEscrow *VaiJuntoEscrowTransactorSession) CriarReservaEscrow(id [32]byte, motoristas []common.Address, valores []*big.Int, empresaIds []uint8, horariosPartida []*big.Int) (*types.Transaction, error) {
	return _VaiJuntoEscrow.Contract.CriarReservaEscrow(&_VaiJuntoEscrow.TransactOpts, id, motoristas, valores, empresaIds, horariosPartida)
}

// RegistrarNoShow is a paid mutator transaction binding the contract method 0x69669ca5.
//
// Solidity: function registrarNoShow(bytes32 id) returns()
func (_VaiJuntoEscrow *VaiJuntoEscrowTransactor) RegistrarNoShow(opts *bind.TransactOpts, id [32]byte) (*types.Transaction, error) {
	return _VaiJuntoEscrow.contract.Transact(opts, "registrarNoShow", id)
}

// RegistrarNoShow is a paid mutator transaction binding the contract method 0x69669ca5.
//
// Solidity: function registrarNoShow(bytes32 id) returns()
func (_VaiJuntoEscrow *VaiJuntoEscrowSession) RegistrarNoShow(id [32]byte) (*types.Transaction, error) {
	return _VaiJuntoEscrow.Contract.RegistrarNoShow(&_VaiJuntoEscrow.TransactOpts, id)
}

// RegistrarNoShow is a paid mutator transaction binding the contract method 0x69669ca5.
//
// Solidity: function registrarNoShow(bytes32 id) returns()
func (_VaiJuntoEscrow *VaiJuntoEscrowTransactorSession) RegistrarNoShow(id [32]byte) (*types.Transaction, error) {
	return _VaiJuntoEscrow.Contract.RegistrarNoShow(&_VaiJuntoEscrow.TransactOpts, id)
}

// VaiJuntoEscrowNoShowRegistradoIterator is returned from FilterNoShowRegistrado and is used to iterate over the raw logs and unpacked data for NoShowRegistrado events raised by the VaiJuntoEscrow contract.
type VaiJuntoEscrowNoShowRegistradoIterator struct {
	Event *VaiJuntoEscrowNoShowRegistrado // Event containing the contract specifics and raw log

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
func (it *VaiJuntoEscrowNoShowRegistradoIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VaiJuntoEscrowNoShowRegistrado)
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
		it.Event = new(VaiJuntoEscrowNoShowRegistrado)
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
func (it *VaiJuntoEscrowNoShowRegistradoIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VaiJuntoEscrowNoShowRegistradoIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VaiJuntoEscrowNoShowRegistrado represents a NoShowRegistrado event raised by the VaiJuntoEscrow contract.
type VaiJuntoEscrowNoShowRegistrado struct {
	ItinerarioId     [32]byte
	MotoristaRelator common.Address
	Passageiro       common.Address
	ValorRepassado   *big.Int
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterNoShowRegistrado is a free log retrieval operation binding the contract event 0x6b7fca162d5590f3ed2886573ab71a862d051cf9f9005a1a896e23c9261211cb.
//
// Solidity: event NoShowRegistrado(bytes32 indexed itinerarioId, address indexed motoristaRelator, address indexed passageiro, uint256 valorRepassado)
func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) FilterNoShowRegistrado(opts *bind.FilterOpts, itinerarioId [][32]byte, motoristaRelator []common.Address, passageiro []common.Address) (*VaiJuntoEscrowNoShowRegistradoIterator, error) {

	var itinerarioIdRule []interface{}
	for _, itinerarioIdItem := range itinerarioId {
		itinerarioIdRule = append(itinerarioIdRule, itinerarioIdItem)
	}
	var motoristaRelatorRule []interface{}
	for _, motoristaRelatorItem := range motoristaRelator {
		motoristaRelatorRule = append(motoristaRelatorRule, motoristaRelatorItem)
	}
	var passageiroRule []interface{}
	for _, passageiroItem := range passageiro {
		passageiroRule = append(passageiroRule, passageiroItem)
	}

	logs, sub, err := _VaiJuntoEscrow.contract.FilterLogs(opts, "NoShowRegistrado", itinerarioIdRule, motoristaRelatorRule, passageiroRule)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoEscrowNoShowRegistradoIterator{contract: _VaiJuntoEscrow.contract, event: "NoShowRegistrado", logs: logs, sub: sub}, nil
}

// WatchNoShowRegistrado is a free log subscription operation binding the contract event 0x6b7fca162d5590f3ed2886573ab71a862d051cf9f9005a1a896e23c9261211cb.
//
// Solidity: event NoShowRegistrado(bytes32 indexed itinerarioId, address indexed motoristaRelator, address indexed passageiro, uint256 valorRepassado)
func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) WatchNoShowRegistrado(opts *bind.WatchOpts, sink chan<- *VaiJuntoEscrowNoShowRegistrado, itinerarioId [][32]byte, motoristaRelator []common.Address, passageiro []common.Address) (event.Subscription, error) {

	var itinerarioIdRule []interface{}
	for _, itinerarioIdItem := range itinerarioId {
		itinerarioIdRule = append(itinerarioIdRule, itinerarioIdItem)
	}
	var motoristaRelatorRule []interface{}
	for _, motoristaRelatorItem := range motoristaRelator {
		motoristaRelatorRule = append(motoristaRelatorRule, motoristaRelatorItem)
	}
	var passageiroRule []interface{}
	for _, passageiroItem := range passageiro {
		passageiroRule = append(passageiroRule, passageiroItem)
	}

	logs, sub, err := _VaiJuntoEscrow.contract.WatchLogs(opts, "NoShowRegistrado", itinerarioIdRule, motoristaRelatorRule, passageiroRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VaiJuntoEscrowNoShowRegistrado)
				if err := _VaiJuntoEscrow.contract.UnpackLog(event, "NoShowRegistrado", log); err != nil {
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

// ParseNoShowRegistrado is a log parse operation binding the contract event 0x6b7fca162d5590f3ed2886573ab71a862d051cf9f9005a1a896e23c9261211cb.
//
// Solidity: event NoShowRegistrado(bytes32 indexed itinerarioId, address indexed motoristaRelator, address indexed passageiro, uint256 valorRepassado)
func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) ParseNoShowRegistrado(log types.Log) (*VaiJuntoEscrowNoShowRegistrado, error) {
	event := new(VaiJuntoEscrowNoShowRegistrado)
	if err := _VaiJuntoEscrow.contract.UnpackLog(event, "NoShowRegistrado", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VaiJuntoEscrowReservaCanceladaIterator is returned from FilterReservaCancelada and is used to iterate over the raw logs and unpacked data for ReservaCancelada events raised by the VaiJuntoEscrow contract.
type VaiJuntoEscrowReservaCanceladaIterator struct {
	Event *VaiJuntoEscrowReservaCancelada // Event containing the contract specifics and raw log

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
func (it *VaiJuntoEscrowReservaCanceladaIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VaiJuntoEscrowReservaCancelada)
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
		it.Event = new(VaiJuntoEscrowReservaCancelada)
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
func (it *VaiJuntoEscrowReservaCanceladaIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VaiJuntoEscrowReservaCanceladaIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VaiJuntoEscrowReservaCancelada represents a ReservaCancelada event raised by the VaiJuntoEscrow contract.
type VaiJuntoEscrowReservaCancelada struct {
	ItinerarioId             [32]byte
	Solicitante              common.Address
	StatusFinal              uint8
	ValorDevolvidoPassageiro *big.Int
	ValorRetidoMotoristas    *big.Int
	Raw                      types.Log // Blockchain specific contextual infos
}

// FilterReservaCancelada is a free log retrieval operation binding the contract event 0xc1e96c7afc1e4889d2478bd69e860f06350aae368423087a0bbed9280eae7366.
//
// Solidity: event ReservaCancelada(bytes32 indexed itinerarioId, address indexed solicitante, uint8 statusFinal, uint256 valorDevolvidoPassageiro, uint256 valorRetidoMotoristas)
func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) FilterReservaCancelada(opts *bind.FilterOpts, itinerarioId [][32]byte, solicitante []common.Address) (*VaiJuntoEscrowReservaCanceladaIterator, error) {

	var itinerarioIdRule []interface{}
	for _, itinerarioIdItem := range itinerarioId {
		itinerarioIdRule = append(itinerarioIdRule, itinerarioIdItem)
	}
	var solicitanteRule []interface{}
	for _, solicitanteItem := range solicitante {
		solicitanteRule = append(solicitanteRule, solicitanteItem)
	}

	logs, sub, err := _VaiJuntoEscrow.contract.FilterLogs(opts, "ReservaCancelada", itinerarioIdRule, solicitanteRule)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoEscrowReservaCanceladaIterator{contract: _VaiJuntoEscrow.contract, event: "ReservaCancelada", logs: logs, sub: sub}, nil
}

// WatchReservaCancelada is a free log subscription operation binding the contract event 0xc1e96c7afc1e4889d2478bd69e860f06350aae368423087a0bbed9280eae7366.
//
// Solidity: event ReservaCancelada(bytes32 indexed itinerarioId, address indexed solicitante, uint8 statusFinal, uint256 valorDevolvidoPassageiro, uint256 valorRetidoMotoristas)
func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) WatchReservaCancelada(opts *bind.WatchOpts, sink chan<- *VaiJuntoEscrowReservaCancelada, itinerarioId [][32]byte, solicitante []common.Address) (event.Subscription, error) {

	var itinerarioIdRule []interface{}
	for _, itinerarioIdItem := range itinerarioId {
		itinerarioIdRule = append(itinerarioIdRule, itinerarioIdItem)
	}
	var solicitanteRule []interface{}
	for _, solicitanteItem := range solicitante {
		solicitanteRule = append(solicitanteRule, solicitanteItem)
	}

	logs, sub, err := _VaiJuntoEscrow.contract.WatchLogs(opts, "ReservaCancelada", itinerarioIdRule, solicitanteRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VaiJuntoEscrowReservaCancelada)
				if err := _VaiJuntoEscrow.contract.UnpackLog(event, "ReservaCancelada", log); err != nil {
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

// ParseReservaCancelada is a log parse operation binding the contract event 0xc1e96c7afc1e4889d2478bd69e860f06350aae368423087a0bbed9280eae7366.
//
// Solidity: event ReservaCancelada(bytes32 indexed itinerarioId, address indexed solicitante, uint8 statusFinal, uint256 valorDevolvidoPassageiro, uint256 valorRetidoMotoristas)
func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) ParseReservaCancelada(log types.Log) (*VaiJuntoEscrowReservaCancelada, error) {
	event := new(VaiJuntoEscrowReservaCancelada)
	if err := _VaiJuntoEscrow.contract.UnpackLog(event, "ReservaCancelada", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VaiJuntoEscrowReservaCriadaIterator is returned from FilterReservaCriada and is used to iterate over the raw logs and unpacked data for ReservaCriada events raised by the VaiJuntoEscrow contract.
type VaiJuntoEscrowReservaCriadaIterator struct {
	Event *VaiJuntoEscrowReservaCriada // Event containing the contract specifics and raw log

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
func (it *VaiJuntoEscrowReservaCriadaIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VaiJuntoEscrowReservaCriada)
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
		it.Event = new(VaiJuntoEscrowReservaCriada)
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
func (it *VaiJuntoEscrowReservaCriadaIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VaiJuntoEscrowReservaCriadaIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VaiJuntoEscrowReservaCriada represents a ReservaCriada event raised by the VaiJuntoEscrow contract.
type VaiJuntoEscrowReservaCriada struct {
	ItinerarioId        [32]byte
	Passageiro          common.Address
	ValorTotal          *big.Int
	HorarioPartidaGeral *big.Int
	QtdTrechos          *big.Int
	Raw                 types.Log // Blockchain specific contextual infos
}

// FilterReservaCriada is a free log retrieval operation binding the contract event 0x8a5880cf43faafbe18c0d9e513abed37303c6ebcb8c9613f2b13ad08e5eb1511.
//
// Solidity: event ReservaCriada(bytes32 indexed itinerarioId, address indexed passageiro, uint256 valorTotal, uint256 horarioPartidaGeral, uint256 qtdTrechos)
func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) FilterReservaCriada(opts *bind.FilterOpts, itinerarioId [][32]byte, passageiro []common.Address) (*VaiJuntoEscrowReservaCriadaIterator, error) {

	var itinerarioIdRule []interface{}
	for _, itinerarioIdItem := range itinerarioId {
		itinerarioIdRule = append(itinerarioIdRule, itinerarioIdItem)
	}
	var passageiroRule []interface{}
	for _, passageiroItem := range passageiro {
		passageiroRule = append(passageiroRule, passageiroItem)
	}

	logs, sub, err := _VaiJuntoEscrow.contract.FilterLogs(opts, "ReservaCriada", itinerarioIdRule, passageiroRule)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoEscrowReservaCriadaIterator{contract: _VaiJuntoEscrow.contract, event: "ReservaCriada", logs: logs, sub: sub}, nil
}

// WatchReservaCriada is a free log subscription operation binding the contract event 0x8a5880cf43faafbe18c0d9e513abed37303c6ebcb8c9613f2b13ad08e5eb1511.
//
// Solidity: event ReservaCriada(bytes32 indexed itinerarioId, address indexed passageiro, uint256 valorTotal, uint256 horarioPartidaGeral, uint256 qtdTrechos)
func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) WatchReservaCriada(opts *bind.WatchOpts, sink chan<- *VaiJuntoEscrowReservaCriada, itinerarioId [][32]byte, passageiro []common.Address) (event.Subscription, error) {

	var itinerarioIdRule []interface{}
	for _, itinerarioIdItem := range itinerarioId {
		itinerarioIdRule = append(itinerarioIdRule, itinerarioIdItem)
	}
	var passageiroRule []interface{}
	for _, passageiroItem := range passageiro {
		passageiroRule = append(passageiroRule, passageiroItem)
	}

	logs, sub, err := _VaiJuntoEscrow.contract.WatchLogs(opts, "ReservaCriada", itinerarioIdRule, passageiroRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VaiJuntoEscrowReservaCriada)
				if err := _VaiJuntoEscrow.contract.UnpackLog(event, "ReservaCriada", log); err != nil {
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

// ParseReservaCriada is a log parse operation binding the contract event 0x8a5880cf43faafbe18c0d9e513abed37303c6ebcb8c9613f2b13ad08e5eb1511.
//
// Solidity: event ReservaCriada(bytes32 indexed itinerarioId, address indexed passageiro, uint256 valorTotal, uint256 horarioPartidaGeral, uint256 qtdTrechos)
func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) ParseReservaCriada(log types.Log) (*VaiJuntoEscrowReservaCriada, error) {
	event := new(VaiJuntoEscrowReservaCriada)
	if err := _VaiJuntoEscrow.contract.UnpackLog(event, "ReservaCriada", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VaiJuntoEscrowViagemConcluidaIterator is returned from FilterViagemConcluida and is used to iterate over the raw logs and unpacked data for ViagemConcluida events raised by the VaiJuntoEscrow contract.
type VaiJuntoEscrowViagemConcluidaIterator struct {
	Event *VaiJuntoEscrowViagemConcluida // Event containing the contract specifics and raw log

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
func (it *VaiJuntoEscrowViagemConcluidaIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VaiJuntoEscrowViagemConcluida)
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
		it.Event = new(VaiJuntoEscrowViagemConcluida)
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
func (it *VaiJuntoEscrowViagemConcluidaIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VaiJuntoEscrowViagemConcluidaIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VaiJuntoEscrowViagemConcluida represents a ViagemConcluida event raised by the VaiJuntoEscrow contract.
type VaiJuntoEscrowViagemConcluida struct {
	ItinerarioId     [32]byte
	ConfirmadoPor    common.Address
	ValorDistribuido *big.Int
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterViagemConcluida is a free log retrieval operation binding the contract event 0x429614981101b9c415dded278d6eb8bb59e2d368b16a2906c4c0efccf49bbbbd.
//
// Solidity: event ViagemConcluida(bytes32 indexed itinerarioId, address indexed confirmadoPor, uint256 valorDistribuido)
func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) FilterViagemConcluida(opts *bind.FilterOpts, itinerarioId [][32]byte, confirmadoPor []common.Address) (*VaiJuntoEscrowViagemConcluidaIterator, error) {

	var itinerarioIdRule []interface{}
	for _, itinerarioIdItem := range itinerarioId {
		itinerarioIdRule = append(itinerarioIdRule, itinerarioIdItem)
	}
	var confirmadoPorRule []interface{}
	for _, confirmadoPorItem := range confirmadoPor {
		confirmadoPorRule = append(confirmadoPorRule, confirmadoPorItem)
	}

	logs, sub, err := _VaiJuntoEscrow.contract.FilterLogs(opts, "ViagemConcluida", itinerarioIdRule, confirmadoPorRule)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoEscrowViagemConcluidaIterator{contract: _VaiJuntoEscrow.contract, event: "ViagemConcluida", logs: logs, sub: sub}, nil
}

// WatchViagemConcluida is a free log subscription operation binding the contract event 0x429614981101b9c415dded278d6eb8bb59e2d368b16a2906c4c0efccf49bbbbd.
//
// Solidity: event ViagemConcluida(bytes32 indexed itinerarioId, address indexed confirmadoPor, uint256 valorDistribuido)
func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) WatchViagemConcluida(opts *bind.WatchOpts, sink chan<- *VaiJuntoEscrowViagemConcluida, itinerarioId [][32]byte, confirmadoPor []common.Address) (event.Subscription, error) {

	var itinerarioIdRule []interface{}
	for _, itinerarioIdItem := range itinerarioId {
		itinerarioIdRule = append(itinerarioIdRule, itinerarioIdItem)
	}
	var confirmadoPorRule []interface{}
	for _, confirmadoPorItem := range confirmadoPor {
		confirmadoPorRule = append(confirmadoPorRule, confirmadoPorItem)
	}

	logs, sub, err := _VaiJuntoEscrow.contract.WatchLogs(opts, "ViagemConcluida", itinerarioIdRule, confirmadoPorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VaiJuntoEscrowViagemConcluida)
				if err := _VaiJuntoEscrow.contract.UnpackLog(event, "ViagemConcluida", log); err != nil {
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

// ParseViagemConcluida is a log parse operation binding the contract event 0x429614981101b9c415dded278d6eb8bb59e2d368b16a2906c4c0efccf49bbbbd.
//
// Solidity: event ViagemConcluida(bytes32 indexed itinerarioId, address indexed confirmadoPor, uint256 valorDistribuido)
func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) ParseViagemConcluida(log types.Log) (*VaiJuntoEscrowViagemConcluida, error) {
	event := new(VaiJuntoEscrowViagemConcluida)
	if err := _VaiJuntoEscrow.contract.UnpackLog(event, "ViagemConcluida", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
