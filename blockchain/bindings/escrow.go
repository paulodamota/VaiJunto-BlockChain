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
	Concluido      bool
}

// VaiJuntoEscrowMetaData contains all meta data concerning the VaiJuntoEscrow contract.
var VaiJuntoEscrowMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_reputacao\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_janelaCancelamentoGratuito\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_percentualRetencaoTardia\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"itinerarioId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"motoristaRelator\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"passageiro\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"valorRepassado\",\"type\":\"uint256\"}],\"name\":\"NoShowRegistrado\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"itinerarioId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"solicitante\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"enumVaiJuntoEscrow.StatusItinerario\",\"name\":\"statusFinal\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"valorDevolvidoPassageiro\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"valorRetidoMotoristas\",\"type\":\"uint256\"}],\"name\":\"ReservaCancelada\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"itinerarioId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"passageiro\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"valorTotal\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"horarioPartidaGeral\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"qtdTrechos\",\"type\":\"uint256\"}],\"name\":\"ReservaCriada\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"itinerarioId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"motorista\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"trechosConcluidos\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"totalTrechos\",\"type\":\"uint256\"}],\"name\":\"TrechoConcluido\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"itinerarioId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"confirmadoPor\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"valorDistribuido\",\"type\":\"uint256\"}],\"name\":\"ViagemConcluida\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"id\",\"type\":\"bytes32\"}],\"name\":\"cancelarPorMotorista\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"id\",\"type\":\"bytes32\"}],\"name\":\"cancelarPorPassageiro\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"id\",\"type\":\"bytes32\"}],\"name\":\"concluirViagem\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"id\",\"type\":\"bytes32\"},{\"internalType\":\"address[]\",\"name\":\"motoristas\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"valores\",\"type\":\"uint256[]\"},{\"internalType\":\"uint8[]\",\"name\":\"empresaIds\",\"type\":\"uint8[]\"},{\"internalType\":\"uint256[]\",\"name\":\"horariosPartida\",\"type\":\"uint256[]\"}],\"name\":\"criarReservaEscrow\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"name\":\"itinerarios\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"id\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"passageiro\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"valorTotal\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"horarioPartidaGeral\",\"type\":\"uint256\"},{\"internalType\":\"enumVaiJuntoEscrow.StatusItinerario\",\"name\":\"status\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"criadoEm\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"finalizadoEm\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"janelaCancelamentoGratuito\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"listaItinerarios\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"usuario\",\"type\":\"address\"}],\"name\":\"obterItinerariosDoUsuario\",\"outputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"id\",\"type\":\"bytes32\"}],\"name\":\"obterTrechos\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"motorista\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"valor\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"empresaId\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"horarioPartida\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"concluido\",\"type\":\"bool\"}],\"internalType\":\"structVaiJuntoEscrow.TrechoOnChain[]\",\"name\":\"\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"percentualRetencaoTardia\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"id\",\"type\":\"bytes32\"}],\"name\":\"registrarNoShow\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"reputacao\",\"outputs\":[{\"internalType\":\"contractVaiJuntoReputacao\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"token\",\"outputs\":[{\"internalType\":\"contractVaiJuntoToken\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalItinerarios\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"id\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"avaliador\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"avaliado\",\"type\":\"address\"}],\"name\":\"verificarParAvaliacao\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"valido\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"concluido\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"id\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"usuario\",\"type\":\"address\"}],\"name\":\"verificarParticipacao\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"participou\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"concluido\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x6101006040523480156200001257600080fd5b50604051620026053803806200260583398101604081905262000035916200013c565b6001600160a01b038416158015906200005657506001600160a01b03831615155b620000a85760405162461bcd60e51b815260206004820152601b60248201527f455343524f573a20636f6e747261746f7320696e76616c69646f73000000000060448201526064015b60405180910390fd5b6064811115620000fb5760405162461bcd60e51b815260206004820152601b60248201527f455343524f573a2070657263656e7475616c20696e76616c69646f000000000060448201526064016200009f565b6001600160a01b039384166080529190921660a05260c09190915260e05262000184565b80516001600160a01b03811681146200013757600080fd5b919050565b600080600080608085870312156200015357600080fd5b6200015e856200011f565b93506200016e602086016200011f565b6040860151606090960151949790965092505050565b60805160a05160c05160e0516123f3620002126000396000818161010a01526113670152600081816102b501526111d001526000818161022c01528181610c720152818161100501526116290152600081816102fc015281816107e501528181610b9101528181610e8b0152818161122f015281816113d401528181611546015261191601526123f36000f3fe608060405234801561001057600080fd5b50600436106101005760003560e01c8063809cf1fe11610097578063bd2aca3c11610066578063bd2aca3c146102b0578063f97494a8146102d7578063fc0c546a146102f7578063fdeb0e9d1461031e57600080fd5b8063809cf1fe1461021f57806396cbda4c14610227578063bb39c41e14610266578063bb7f9bf41461028657600080fd5b806369669ca5116100d357806369669ca5146101d35780636e6a1ea5146101e657806375241a43146101f95780637fef99161461020c57600080fd5b8063112e36031461010557806311a650011461013f5780631c3c0ac714610154578063647ed17214610167575b600080fd5b61012c7f000000000000000000000000000000000000000000000000000000000000000081565b6040519081526020015b60405180910390f35b61015261014d366004611e00565b610331565b005b610152610162366004611ed0565b610a94565b6101c0610175366004611ed0565b600060208190529081526040902080546001820154600283015460038401546004850154600586015460069096015494956001600160a01b03909416949293919260ff909116919087565b6040516101369796959493929190611f13565b6101526101e1366004611ed0565b610d30565b61012c6101f4366004611ed0565b6110c7565b610152610207366004611ed0565b6110e8565b61015261021a366004611ed0565b6116e6565b60025461012c565b61024e7f000000000000000000000000000000000000000000000000000000000000000081565b6040516001600160a01b039091168152602001610136565b610279610274366004611ed0565b611ac6565b6040516101369190611f59565b610299610294366004611ff1565b611b79565b604080519215158352901515602083015201610136565b61012c7f000000000000000000000000000000000000000000000000000000000000000081565b6102ea6102e536600461202d565b611c49565b604051610136919061204f565b61024e7f000000000000000000000000000000000000000000000000000000000000000081565b61029961032c366004612093565b611cb5565b60008981526020819052604081206004015460ff16600581111561035757610357611ee9565b146103a95760405162461bcd60e51b815260206004820152601c60248201527f455343524f573a206974696e65726172696f206a61206578697374650000000060448201526064015b60405180910390fd5b86806103f75760405162461bcd60e51b815260206004820152601e60248201527f455343524f573a206974696e65726172696f2073656d2074726563686f73000060448201526064016103a0565b858114801561040557508381145b801561041057508181145b61046d5760405162461bcd60e51b815260206004820152602860248201527f455343524f573a207665746f7265732064652074726563686f7320696e636f6d604482015267706174697665697360c01b60648201526084016103a0565b6000600019815b838110156107c85760008c8c83818110610490576104906120bf565b90506020020160208101906104a5919061202d565b6001600160a01b0316036104fb5760405162461bcd60e51b815260206004820152601a60248201527f455343524f573a206d6f746f726973746120696e76616c69646f00000000000060448201526064016103a0565b338c8c8381811061050e5761050e6120bf565b9050602002016020810190610523919061202d565b6001600160a01b0316036105955760405162461bcd60e51b815260206004820152603360248201527f455343524f573a207061737361676569726f206e616f20706f646520736572206044820152726f2070726f7072696f206d6f746f726973746160681b60648201526084016103a0565b60008a8a838181106105a9576105a96120bf565b905060200201351161060f5760405162461bcd60e51b815260206004820152602960248201527f455343524f573a2076616c6f7220646f2074726563686f20646576652073657260448201526820706f73697469766f60b81b60648201526084016103a0565b898982818110610621576106216120bf565b905060200201358361063391906120eb565b925081868683818110610648576106486120bf565b90506020020135101561067157858582818110610667576106676120bf565b9050602002013591505b600160008e81526020019081526020016000206040518060a001604052808e8e858181106106a1576106a16120bf565b90506020020160208101906106b6919061202d565b6001600160a01b031681526020018c8c858181106106d6576106d66120bf565b9050602002013581526020018a8a858181106106f4576106f46120bf565b905060200201602081019061070991906120fe565b60ff168152602001888885818110610723576107236120bf565b60209081029290920135835250600091810182905283546001818101865594835291819020835160059093020180546001600160a01b039093166001600160a01b031990931692909217825582015192810192909255604081015160028301805460ff90921660ff19928316179055606082015160038401556080909101516004909201805492151592909116919091179055806107c081612121565b915050610474565b5060405163bc60042160e01b8152336004820152602481018390527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063bc600421906044016020604051808303816000875af1158015610836573d6000803e3d6000fd5b505050506040513d601f19601f8201168201806040525081019061085a919061213a565b6108b15760405162461bcd60e51b815260206004820152602260248201527f455343524f573a2066616c686120616f20626c6f7175656172206372656469746044820152616f7360f01b60648201526084016103a0565b6040805160e0810182528d815233602082015290810183905260608101829052608081016001815242602080830191909152600060409283018190528f81528082528290208351815590830151600180830180546001600160a01b0319166001600160a01b039093169290921790915591830151600282015560608301516003820155608083015160048201805492939192909160ff199091169083600581111561095e5761095e611ee9565b021790555060a0820151600582015560c0909101516006909101556002805460018181019092557f405787fa12a823e0f2b7631cc41b3ba8828b3321ca811111fa75cd3aa3bb5ace018d9055336000908152600360209081526040822080549384018155825281209091018d90555b83811015610a4057600360008d8d848181106109eb576109eb6120bf565b9050602002016020810190610a00919061202d565b6001600160a01b0316815260208082019290925260400160009081208054600181018255908252919020018d905580610a3881612121565b9150506109cd565b50604080518381526020810183905290810184905233908d907f8a5880cf43faafbe18c0d9e513abed37303c6ebcb8c9613f2b13ad08e5eb15119060600160405180910390a3505050505050505050505050565b60008181526020819052604090206001600482015460ff166005811115610abd57610abd611ee9565b14610ada5760405162461bcd60e51b81526004016103a09061215c565b610ae48233611d3d565b610b4c5760405162461bcd60e51b815260206004820152603360248201527f455343524f573a206170656e6173206d6f746f726973746120706172746963696044820152723830b73a32903837b2329031b0b731b2b630b960691b60648201526084016103a0565b6004818101805460ff1916821790554260068301556001820154600283015460405163a9059cbb60e01b81526001600160a01b039283169381019390935260248301527f0000000000000000000000000000000000000000000000000000000000000000169063a9059cbb906044016020604051808303816000875af1158015610bda573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190610bfe919061213a565b610c5b5760405162461bcd60e51b815260206004820152602860248201527f455343524f573a2066616c6861206e61206465766f6c7563616f20616f207061604482015267737361676569726f60c01b60648201526084016103a0565b604051631f33666360e31b81526001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000169063f99b331890610cae908590339081906003906004016121b1565b600060405180830381600087803b158015610cc857600080fd5b505af1158015610cdc573d6000803e3d6000fd5b50505050336001600160a01b0316827fc1e96c7afc1e4889d2478bd69e860f06350aae368423087a0bbed9280eae7366600484600201546000604051610d2493929190612235565b60405180910390a35050565b60008181526020819052604090206001600482015460ff166005811115610d5957610d59611ee9565b14610d765760405162461bcd60e51b81526004016103a09061215c565b610d808233611d3d565b610df25760405162461bcd60e51b815260206004820152603c60248201527f455343524f573a206170656e6173206d6f746f7269737461207061727469636960448201527f70616e746520706f646520726567697374726172206e6f2d73686f770000000060648201526084016103a0565b8060030154421015610e5b5760405162461bcd60e51b815260206004820152602c60248201527f455343524f573a2061696e6461206e616f206174696e67697520686f7261726960448201526b6f206465207061727469646160a01b60648201526084016103a0565b60048101805460ff191660051790554260068201556000828152600160205260408120905b8154811015610fe8577f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031663a9059cbb838381548110610eca57610eca6120bf565b600091825260209091206005909102015484546001600160a01b0390911690859085908110610efb57610efb6120bf565b60009182526020909120600160059092020101546040516001600160e01b031960e085901b1681526001600160a01b03909216600483015260248201526044016020604051808303816000875af1158015610f5a573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190610f7e919061213a565b610fd65760405162461bcd60e51b815260206004820152602360248201527f455343524f573a2066616c6861206e6f2072657061737365206465206e6f2d73604482015262686f7760e81b60648201526084016103a0565b80610fe081612121565b915050610e80565b506001820154604051631f33666360e31b81526001600160a01b037f000000000000000000000000000000000000000000000000000000000000000081169263f99b3318926110439288923392911690600090600401612254565b600060405180830381600087803b15801561105d57600080fd5b505af1158015611071573d6000803e3d6000fd5b50505050600182015460028301546040519081526001600160a01b0390911690339085907f6b7fca162d5590f3ed2886573ab71a862d051cf9f9005a1a896e23c9261211cb9060200160405180910390a4505050565b600281815481106110d757600080fd5b600091825260209091200154905081565b60008181526020819052604090206001600482015460ff16600581111561111157611111611ee9565b1461112e5760405162461bcd60e51b81526004016103a09061215c565b60018101546001600160a01b031633146111a95760405162461bcd60e51b815260206004820152603660248201527f455343524f573a206170656e6173206f207061737361676569726f20706f64656044820152752063616e63656c61722065737461207265736572766160501b60648201526084016103a0565b60048101805460ff191660039081179091554260068301819055908201546000916111f5907f0000000000000000000000000000000000000000000000000000000000000000906120eb565b1180159150611347576001820154600283015460405163a9059cbb60e01b81526001600160a01b03928316600482015260248101919091527f00000000000000000000000000000000000000000000000000000000000000009091169063a9059cbb906044016020604051808303816000875af115801561127a573d6000803e3d6000fd5b505050506040513d601f19601f8201168201806040525081019061129e919061213a565b6112f65760405162461bcd60e51b815260206004820152602360248201527f455343524f573a2066616c6861206e61206465766f6c7563616f20696e7465676044820152621c985b60ea1b60648201526084016103a0565b336001600160a01b0316837fc1e96c7afc1e4889d2478bd69e860f06350aae368423087a0bbed9280eae736660038560020154600060405161133a93929190612235565b60405180910390a3505050565b600083815260016020526040812090805b825481101561150057600060647f0000000000000000000000000000000000000000000000000000000000000000858481548110611398576113986120bf565b9060005260206000209060050201600101546113b491906122d4565b6113be91906122eb565b905080156114ed576113d081846120eb565b92507f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031663a9059cbb858481548110611413576114136120bf565b600091825260209091206005909102015460405160e083901b6001600160e01b03191681526001600160a01b039091166004820152602481018490526044016020604051808303816000875af1158015611471573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190611495919061213a565b6114ed5760405162461bcd60e51b8152602060048201526024808201527f455343524f573a2066616c6861206e6f207265706173736520646520726574656044820152636e63616f60e01b60648201526084016103a0565b50806114f881612121565b915050611358565b506000818560020154611513919061230d565b9050801561160c57600185015460405163a9059cbb60e01b81526001600160a01b039182166004820152602481018390527f00000000000000000000000000000000000000000000000000000000000000009091169063a9059cbb906044016020604051808303816000875af1158015611591573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906115b5919061213a565b61160c5760405162461bcd60e51b815260206004820152602260248201527f455343524f573a2066616c6861206e61206465766f6c7563616f207061726369604482015261185b60f21b60648201526084016103a0565b600180860154604051631f33666360e31b81526001600160a01b037f000000000000000000000000000000000000000000000000000000000000000081169363f99b331893611665938c93339392169190600401612320565b600060405180830381600087803b15801561167f57600080fd5b505af1158015611693573d6000803e3d6000fd5b50505050336001600160a01b0316867fc1e96c7afc1e4889d2478bd69e860f06350aae368423087a0bbed9280eae7366600384866040516116d693929190612235565b60405180910390a3505050505050565b60008181526020819052604090206001600482015460ff16600581111561170f5761170f611ee9565b1461172c5760405162461bcd60e51b81526004016103a09061215c565b60008281526001602052604081209080805b835481101561183e57336001600160a01b0316848281548110611763576117636120bf565b60009182526020909120600590910201546001600160a01b03161480156117b05750838181548110611797576117976120bf565b600091825260209091206004600590920201015460ff16155b156117f05760018482815481106117c9576117c96120bf565b60009182526020909120600590910201600401805460ff1916911515919091179055600192505b838181548110611802576118026120bf565b600091825260209091206004600590920201015460ff161561182c578161182881612121565b9250505b8061183681612121565b91505061173e565b50816118ab5760405162461bcd60e51b815260206004820152603660248201527f455343524f573a206d6f746f72697374612073656d2074726563686f2070656e60448201527564656e7465206e65737465206974696e65726172696f60501b60648201526084016103a0565b8254604080518381526020810192909252339187917f86fb5baaafaa8e8072626fcaa3f1475e60fec4dc33f751a6c1a84820ef1cfa3c910160405180910390a382548103611abf5760048401805460ff1916600217905542600685015560005b8354811015611a75577f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031663a9059cbb858381548110611955576119556120bf565b600091825260209091206005909102015486546001600160a01b0390911690879085908110611986576119866120bf565b60009182526020909120600160059092020101546040516001600160e01b031960e085901b1681526001600160a01b03909216600483015260248201526044016020604051808303816000875af11580156119e5573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190611a09919061213a565b611a635760405162461bcd60e51b815260206004820152602560248201527f455343524f573a2066616c6861206e6f207265706173736520616f206d6f746f604482015264726973746160d81b60648201526084016103a0565b80611a6d81612121565b91505061190b565b50336001600160a01b0316857f429614981101b9c415dded278d6eb8bb59e2d368b16a2906c4c0efccf49bbbbd8660020154604051611ab691815260200190565b60405180910390a35b5050505050565b606060016000838152602001908152602001600020805480602002602001604051908101604052809291908181526020016000905b82821015611b6e5760008481526020908190206040805160a0810182526005860290920180546001600160a01b0316835260018082015484860152600282015460ff9081169385019390935260038201546060850152600490910154909116151560808301529083529092019101611afb565b505050509050919050565b6000838152602081905260408120819081600482015460ff166005811115611ba357611ba3611ee9565b03611bb5576000809250925050611c41565b6002600482015460ff166005811115611bd057611bd0611ee9565b6001830154911492506001600160a01b038681169116148015611bf85750611bf88685611d3d565b15611c07576001925050611c41565b611c118686611d3d565b8015611c2c575060018101546001600160a01b038581169116145b15611c3b576001925050611c41565b60009250505b935093915050565b6001600160a01b038116600090815260036020908152604091829020805483518184028101840190945280845260609392830182828015611ca957602002820191906000526020600020905b815481526020019060010190808311611c95575b50505050509050919050565b6000828152602081905260408120819081600482015460ff166005811115611cdf57611cdf611ee9565b03611cf1576000809250925050611d36565b60018101546001600160a01b0385811691161480611d145750611d148585611d3d565b92506002600482015460ff166005811115611d3157611d31611ee9565b149150505b9250929050565b6000828152600160205260408120815b8154811015611dae57836001600160a01b0316828281548110611d7257611d726120bf565b60009182526020909120600590910201546001600160a01b031603611d9c57600192505050611db5565b80611da681612121565b915050611d4d565b5060009150505b92915050565b60008083601f840112611dcd57600080fd5b50813567ffffffffffffffff811115611de557600080fd5b6020830191508360208260051b8501011115611d3657600080fd5b600080600080600080600080600060a08a8c031215611e1e57600080fd5b8935985060208a013567ffffffffffffffff80821115611e3d57600080fd5b611e498d838e01611dbb565b909a50985060408c0135915080821115611e6257600080fd5b611e6e8d838e01611dbb565b909850965060608c0135915080821115611e8757600080fd5b611e938d838e01611dbb565b909650945060808c0135915080821115611eac57600080fd5b50611eb98c828d01611dbb565b915080935050809150509295985092959850929598565b600060208284031215611ee257600080fd5b5035919050565b634e487b7160e01b600052602160045260246000fd5b60068110611f0f57611f0f611ee9565b9052565b8781526001600160a01b0387166020820152604081018690526060810185905260e08101611f446080830186611eff565b60a082019390935260c0015295945050505050565b602080825282518282018190526000919060409081850190868401855b82811015611fc857815180516001600160a01b0316855286810151878601528581015160ff16868601526060808201519086015260809081015115159085015260a09093019290850190600101611f76565b5091979650505050505050565b80356001600160a01b0381168114611fec57600080fd5b919050565b60008060006060848603121561200657600080fd5b8335925061201660208501611fd5565b915061202460408501611fd5565b90509250925092565b60006020828403121561203f57600080fd5b61204882611fd5565b9392505050565b6020808252825182820181905260009190848201906040850190845b818110156120875783518352928401929184019160010161206b565b50909695505050505050565b600080604083850312156120a657600080fd5b823591506120b660208401611fd5565b90509250929050565b634e487b7160e01b600052603260045260246000fd5b634e487b7160e01b600052601160045260246000fd5b80820180821115611db557611db56120d5565b60006020828403121561211057600080fd5b813560ff8116811461204857600080fd5b600060018201612133576121336120d5565b5060010190565b60006020828403121561214c57600080fd5b8151801515811461204857600080fd5b60208082526025908201527f455343524f573a206974696e65726172696f206e616f20657374612072657365604082015264727661646f60d81b606082015260800190565b60048110611f0f57611f0f611ee9565b8481526001600160a01b0384811660208301528316604082015260006121da60608301846121a1565b5060a0608082018190526030908201527f4d6f746f72697374612063616e63656c6f752076696167656d20636f6d20726560c08201526f736572766120636f6e6669726d61646160801b60e082015261010001949350505050565b606081016122438286611eff565b602082019390935260400152919050565b8481526001600160a01b03848116602083015283166040820152600061227d60608301846121a1565b5060a060808201819052602c908201527f417573656e63696120646f207061737361676569726f206e6f20656d6261727160c08201526b756520286e6f2d73686f772960a01b60e082015261010001949350505050565b8082028115828204841417611db557611db56120d5565b60008261230857634e487b7160e01b600052601260045260246000fd5b500490565b81810381811115611db557611db56120d5565b8481526001600160a01b03848116602083015283166040820152600061234960608301846121a1565b5060a0608082018190526042908201527f43616e63656c616d656e746f2074617264696f207265616c697a61646f20666f60c08201527f7261206461206a616e656c6120677261747569746120646f20636f6e736f726360e082015261696f60f01b6101008201526101200194935050505056fea26469706673582212208d8e189a6a23bad6f67b939cde69667b9c547b8366355432142e0c79f4a73ae164736f6c63430008140033",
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
// Solidity: function obterTrechos(bytes32 id) view returns((address,uint256,uint8,uint256,bool)[])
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
// Solidity: function obterTrechos(bytes32 id) view returns((address,uint256,uint8,uint256,bool)[])
func (_VaiJuntoEscrow *VaiJuntoEscrowSession) ObterTrechos(id [32]byte) ([]VaiJuntoEscrowTrechoOnChain, error) {
	return _VaiJuntoEscrow.Contract.ObterTrechos(&_VaiJuntoEscrow.CallOpts, id)
}

// ObterTrechos is a free data retrieval call binding the contract method 0xbb39c41e.
//
// Solidity: function obterTrechos(bytes32 id) view returns((address,uint256,uint8,uint256,bool)[])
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

// VaiJuntoEscrowTrechoConcluidoIterator is returned from FilterTrechoConcluido and is used to iterate over the raw logs and unpacked data for TrechoConcluido events raised by the VaiJuntoEscrow contract.
type VaiJuntoEscrowTrechoConcluidoIterator struct {
	Event *VaiJuntoEscrowTrechoConcluido // Event containing the contract specifics and raw log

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
func (it *VaiJuntoEscrowTrechoConcluidoIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VaiJuntoEscrowTrechoConcluido)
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
		it.Event = new(VaiJuntoEscrowTrechoConcluido)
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
func (it *VaiJuntoEscrowTrechoConcluidoIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VaiJuntoEscrowTrechoConcluidoIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VaiJuntoEscrowTrechoConcluido represents a TrechoConcluido event raised by the VaiJuntoEscrow contract.
type VaiJuntoEscrowTrechoConcluido struct {
	ItinerarioId      [32]byte
	Motorista         common.Address
	TrechosConcluidos *big.Int
	TotalTrechos      *big.Int
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterTrechoConcluido is a free log retrieval operation binding the contract event 0x86fb5baaafaa8e8072626fcaa3f1475e60fec4dc33f751a6c1a84820ef1cfa3c.
//
// Solidity: event TrechoConcluido(bytes32 indexed itinerarioId, address indexed motorista, uint256 trechosConcluidos, uint256 totalTrechos)
func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) FilterTrechoConcluido(opts *bind.FilterOpts, itinerarioId [][32]byte, motorista []common.Address) (*VaiJuntoEscrowTrechoConcluidoIterator, error) {

	var itinerarioIdRule []interface{}
	for _, itinerarioIdItem := range itinerarioId {
		itinerarioIdRule = append(itinerarioIdRule, itinerarioIdItem)
	}
	var motoristaRule []interface{}
	for _, motoristaItem := range motorista {
		motoristaRule = append(motoristaRule, motoristaItem)
	}

	logs, sub, err := _VaiJuntoEscrow.contract.FilterLogs(opts, "TrechoConcluido", itinerarioIdRule, motoristaRule)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoEscrowTrechoConcluidoIterator{contract: _VaiJuntoEscrow.contract, event: "TrechoConcluido", logs: logs, sub: sub}, nil
}

// WatchTrechoConcluido is a free log subscription operation binding the contract event 0x86fb5baaafaa8e8072626fcaa3f1475e60fec4dc33f751a6c1a84820ef1cfa3c.
//
// Solidity: event TrechoConcluido(bytes32 indexed itinerarioId, address indexed motorista, uint256 trechosConcluidos, uint256 totalTrechos)
func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) WatchTrechoConcluido(opts *bind.WatchOpts, sink chan<- *VaiJuntoEscrowTrechoConcluido, itinerarioId [][32]byte, motorista []common.Address) (event.Subscription, error) {

	var itinerarioIdRule []interface{}
	for _, itinerarioIdItem := range itinerarioId {
		itinerarioIdRule = append(itinerarioIdRule, itinerarioIdItem)
	}
	var motoristaRule []interface{}
	for _, motoristaItem := range motorista {
		motoristaRule = append(motoristaRule, motoristaItem)
	}

	logs, sub, err := _VaiJuntoEscrow.contract.WatchLogs(opts, "TrechoConcluido", itinerarioIdRule, motoristaRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VaiJuntoEscrowTrechoConcluido)
				if err := _VaiJuntoEscrow.contract.UnpackLog(event, "TrechoConcluido", log); err != nil {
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

// ParseTrechoConcluido is a log parse operation binding the contract event 0x86fb5baaafaa8e8072626fcaa3f1475e60fec4dc33f751a6c1a84820ef1cfa3c.
//
// Solidity: event TrechoConcluido(bytes32 indexed itinerarioId, address indexed motorista, uint256 trechosConcluidos, uint256 totalTrechos)
func (_VaiJuntoEscrow *VaiJuntoEscrowFilterer) ParseTrechoConcluido(log types.Log) (*VaiJuntoEscrowTrechoConcluido, error) {
	event := new(VaiJuntoEscrowTrechoConcluido)
	if err := _VaiJuntoEscrow.contract.UnpackLog(event, "TrechoConcluido", log); err != nil {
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
