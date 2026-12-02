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

// VaiJuntoReputacaoAvaliacao is an auto generated low-level Go binding around an user-defined struct.
type VaiJuntoReputacaoAvaliacao struct {
	ItinerarioId [32]byte
	Avaliador    common.Address
	Avaliado     common.Address
	Nota         uint8
	Comentario   string
	Timestamp    *big.Int
}

// VaiJuntoReputacaoOcorrencia is an auto generated low-level Go binding around an user-defined struct.
type VaiJuntoReputacaoOcorrencia struct {
	ItinerarioId [32]byte
	Autor        common.Address
	Alvo         common.Address
	Tipo         uint8
	Descricao    string
	Timestamp    *big.Int
}

// VaiJuntoReputacaoMetaData contains all meta data concerning the VaiJuntoReputacao contract.
var VaiJuntoReputacaoMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"itinerarioId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"avaliador\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"avaliado\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"nota\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"comentario\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"name\":\"AvaliacaoRegistrada\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"escrow\",\"type\":\"address\"}],\"name\":\"EscrowVinculado\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"itinerarioId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"autor\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"alvo\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"enumVaiJuntoReputacao.TipoOcorrencia\",\"name\":\"tipo\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"descricao\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"name\":\"OcorrenciaRegistrada\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"itinerarioId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"avaliado\",\"type\":\"address\"},{\"internalType\":\"uint8\",\"name\":\"nota\",\"type\":\"uint8\"},{\"internalType\":\"string\",\"name\":\"comentario\",\"type\":\"string\"}],\"name\":\"avaliar\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"deployer\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"escrowContract\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"jaAvaliou\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"usuario\",\"type\":\"address\"}],\"name\":\"obterAvaliacoes\",\"outputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"itinerarioId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"avaliador\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"avaliado\",\"type\":\"address\"},{\"internalType\":\"uint8\",\"name\":\"nota\",\"type\":\"uint8\"},{\"internalType\":\"string\",\"name\":\"comentario\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"internalType\":\"structVaiJuntoReputacao.Avaliacao[]\",\"name\":\"\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"usuario\",\"type\":\"address\"}],\"name\":\"obterOcorrencias\",\"outputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"itinerarioId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"autor\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"alvo\",\"type\":\"address\"},{\"internalType\":\"enumVaiJuntoReputacao.TipoOcorrencia\",\"name\":\"tipo\",\"type\":\"uint8\"},{\"internalType\":\"string\",\"name\":\"descricao\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"internalType\":\"structVaiJuntoReputacao.Ocorrencia[]\",\"name\":\"\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"usuario\",\"type\":\"address\"}],\"name\":\"obterResumoReputacao\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"_somaNotas\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"totalAvaliacoes\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"totalOcorrencias\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"itinerarioId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"acusado\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"descricao\",\"type\":\"string\"}],\"name\":\"registrarDenuncia\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"itinerarioId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"autor\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"alvo\",\"type\":\"address\"},{\"internalType\":\"enumVaiJuntoReputacao.TipoOcorrencia\",\"name\":\"tipo\",\"type\":\"uint8\"},{\"internalType\":\"string\",\"name\":\"descricao\",\"type\":\"string\"}],\"name\":\"registrarOcorrenciaAutomatica\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"somaNotas\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_escrow\",\"type\":\"address\"}],\"name\":\"vincularEscrow\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	Bin: "0x60a060405234801561001057600080fd5b50336080526080516117cd610037600039600081816101c50152610dcc01526117cd6000f3fe608060405234801561001057600080fd5b50600436106100a95760003560e01c8063d5f3948811610071578063d5f39488146101c0578063dbfe1121146101ff578063e42a96e714610214578063e5abc1b914610227578063ed05ee5e1461023a578063f99b33181461024d57600080fd5b80632a96baba146100ae5780633c400d121461010e578063669099f01461012e5780638450d74d1461015c5780639732651c146101a0575b600080fd5b6100ee6100bc36600461117d565b6001600160a01b0316600090815260036020908152604080832054600183528184205460029093529220549192909190565b604080519384526020840192909252908201526060015b60405180910390f35b61012161011c36600461117d565b610260565b60405161010591906111e5565b61014e61013c36600461117d565b60036020526000908152604090205481565b604051908152602001610105565b61019061016a366004611298565b600460209081526000938452604080852082529284528284209052825290205460ff1681565b6040519015158152602001610105565b6101b36101ae36600461117d565b6103b4565b604051610105919061130c565b6101e77f000000000000000000000000000000000000000000000000000000000000000081565b6040516001600160a01b039091168152602001610105565b61021261020d366004611400565b61051c565b005b6000546101e7906001600160a01b031681565b61021261023536600461145a565b610915565b61021261024836600461117d565b610dc1565b61021261025b3660046114d1565b610f42565b6001600160a01b0381166000908152600160209081526040808320805482518185028101850190935280835260609492939192909184015b828210156103a95760008481526020908190206040805160c081018252600586029092018054835260018101546001600160a01b0390811694840194909452600281015493841691830191909152600160a01b90920460ff16606082015260038201805491929160808401919061030e90611556565b80601f016020809104026020016040519081016040528092919081815260200182805461033a90611556565b80156103875780601f1061035c57610100808354040283529160200191610387565b820191906000526020600020905b81548152906001019060200180831161036a57829003601f168201915b5050505050815260200160048201548152505081526020019060010190610298565b505050509050919050565b6001600160a01b0381166000908152600260209081526040808320805482518185028101850190935280835260609492939192909184015b828210156103a95760008481526020908190206040805160c081018252600586029092018054835260018101546001600160a01b039081169484019490945260028101549384169183019190915290916060830190600160a01b900460ff16600381111561045c5761045c6112d4565b600381111561046d5761046d6112d4565b815260200160038201805461048190611556565b80601f01602080910402602001604051908101604052809291908181526020018280546104ad90611556565b80156104fa5780601f106104cf576101008083540402835291602001916104fa565b820191906000526020600020905b8154815290600101906020018083116104dd57829003601f168201915b50505050508152602001600482015481525050815260200190600101906103ec565b6000546001600160a01b03166105795760405162461bcd60e51b815260206004820152601b60248201527f5245503a20657363726f77206e616f20636f6e666967757261646f000000000060448201526064015b60405180910390fd5b6001600160a01b0383161580159061059a57506001600160a01b0383163314155b6105de5760405162461bcd60e51b81526020600482015260156024820152745245503a206163757361646f20696e76616c69646f60581b6044820152606401610570565b8061062b5760405162461bcd60e51b815260206004820152601a60248201527f5245503a2064657363726963616f206f6272696761746f7269610000000000006044820152606401610570565b6000805460405163fdeb0e9d60e01b8152600481018790523360248201526001600160a01b039091169063fdeb0e9d906044016040805180830381865afa15801561067a573d6000803e3d6000fd5b505050506040513d601f19601f8201168201806040525081019061069e91906115a0565b506000805460405163fdeb0e9d60e01b8152600481018990526001600160a01b0388811660248301529394509192169063fdeb0e9d906044016040805180830381865afa1580156106f3573d6000803e3d6000fd5b505050506040513d601f19601f8201168201806040525081019061071791906115a0565b5090508180156107245750805b6107965760405162461bcd60e51b815260206004820152603760248201527f5245503a206170656e6173207061727469636970616e74657320646f2069746960448201527f6e65726172696f20706f64656d2064656e756e636961720000000000000000006064820152608401610570565b6001600160a01b038516600081815260026020818152604092839020835160c0810185528b815233818401528085019590955260608501929092528251601f8801829004820281018201909352868352909291608083019188908890819084018382808284376000920182905250938552505042602093840152508354600180820186559482529082902083516005909202019081559082015192810180546001600160a01b03199081166001600160a01b0395861617909155604083015160028301805492831691909516908117855560608401519394929392916001600160a81b03191617600160a01b836003811115610894576108946112d4565b0217905550608082015160038201906108ad9082611638565b5060a082015181600401555050846001600160a01b0316336001600160a01b0316877f6d3b263b7ed81d14c62254d4702f92a8ee6f752de62d8c06fdd4a9ce3560741d60028888426040516109059493929190611721565b60405180910390a4505050505050565b6000546001600160a01b031661096d5760405162461bcd60e51b815260206004820152601b60248201527f5245503a20657363726f77206e616f20636f6e666967757261646f00000000006044820152606401610570565b60018360ff1610158015610985575060058360ff1611155b6109d15760405162461bcd60e51b815260206004820152601e60248201527f5245503a206e6f746120646576652073657220656e74726520312065203500006044820152606401610570565b6001600160a01b038416158015906109f257506001600160a01b0384163314155b610a375760405162461bcd60e51b81526020600482015260166024820152755245503a206176616c6961646f20696e76616c69646f60501b6044820152606401610570565b600085815260046020908152604080832033845282528083206001600160a01b038816845290915290205460ff1615610ab25760405162461bcd60e51b815260206004820152601c60248201527f5245503a206176616c696163616f206a612072656769737472616461000000006044820152606401610570565b60008054604051632edfe6fd60e21b8152600481018890523360248201526001600160a01b0387811660448301528392169063bb7f9bf4906064016040805180830381865afa158015610b09573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190610b2d91906115a0565b9150915081610ba45760405162461bcd60e51b815260206004820152603b60248201527f5245503a207573756172696f206e616f2070617274696369706f75206465737460448201527f65206974696e65726172696f20636f6d206f206176616c6961646f00000000006064820152608401610570565b80610c015760405162461bcd60e51b815260206004820152602760248201527f5245503a206974696e65726172696f2061696e6461206e616f20666f6920636f6044820152666e636c7569646f60c81b6064820152608401610570565b600087815260046020908152604080832033845282528083206001600160a01b038a1684528252808320805460ff1916600117905560039091528120805460ff88169290610c50908490611753565b90915550506001600160a01b038616600081815260016020908152604091829020825160c0810184528b815233818401528084019490945260ff891660608501528251601f88018390048302810183019093528683529291608083019188908890819084018382808284376000920182905250938552505042602093840152508354600181810186559482529082902083516005909202019081559082015192810180546001600160a01b039485166001600160a01b03199091161790556040820151600282018054606085015160ff16600160a01b026001600160a81b031990911692909516919091179390931790925560808101519091906003820190610d599082611638565b5060a082015181600401555050856001600160a01b0316336001600160a01b0316887f155effa9529455cabb20c4973bae97ed85c0ef153be62989a0d94c99fc75b52f88888842604051610db0949392919061177a565b60405180910390a450505050505050565b336001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001614610e4b5760405162461bcd60e51b815260206004820152602960248201527f5245503a206170656e6173206465706c6f79657220706f64652076696e63756c604482015268617220657363726f7760b81b6064820152608401610570565b6000546001600160a01b031615610ea45760405162461bcd60e51b815260206004820152601860248201527f5245503a20657363726f77206a612076696e63756c61646f00000000000000006044820152606401610570565b6001600160a01b038116610efa5760405162461bcd60e51b815260206004820152601d60248201527f5245503a20656e64657265636f20657363726f7720696e76616c69646f0000006044820152606401610570565b600080546001600160a01b0319166001600160a01b038316908117825560405190917fe3c9ae2f6b86a6886aff34884819236ee4c7a03b618823c18f5b2763ad19a77a91a250565b6000546001600160a01b03163314610fc4576040805162461bcd60e51b81526020600482015260248101919091527f5245503a206170656e617320636f6e747261746f20457363726f7720706f646560448201527f20726567697374726172206f636f7272656e636961206175746f6d61746963616064820152608401610570565b60026000856001600160a01b03166001600160a01b031681526020019081526020016000206040518060c00160405280888152602001876001600160a01b03168152602001866001600160a01b0316815260200185600381111561102a5761102a6112d4565b815260200184848080601f0160208091040260200160405190810160405280939291908181526020018383808284376000920182905250938552505042602093840152508354600180820186559482529082902083516005909202019081559082015192810180546001600160a01b03199081166001600160a01b0395861617909155604083015160028301805492831691909516908117855560608401519394929392916001600160a81b03191617600160a01b8360038111156110f1576110f16112d4565b02179055506080820151600382019061110a9082611638565b5060a082015181600401555050836001600160a01b0316856001600160a01b0316877f6d3b263b7ed81d14c62254d4702f92a8ee6f752de62d8c06fdd4a9ce3560741d868686426040516109059493929190611721565b80356001600160a01b038116811461117857600080fd5b919050565b60006020828403121561118f57600080fd5b61119882611161565b9392505050565b6000815180845260005b818110156111c5576020818501810151868301820152016111a9565b506000602082860101526020601f19601f83011685010191505092915050565b60006020808301818452808551808352604092508286019150828160051b87010184880160005b8381101561128a57888303603f19018552815180518452878101516001600160a01b039081168986015287820151168785015260608082015160ff169085015260808082015160c082870181905291906112688388018261119f565b60a094850151979094019690965250509487019492509086019060010161120c565b509098975050505050505050565b6000806000606084860312156112ad57600080fd5b833592506112bd60208501611161565b91506112cb60408501611161565b90509250925092565b634e487b7160e01b600052602160045260246000fd5b6004811061130857634e487b7160e01b600052602160045260246000fd5b9052565b60006020808301818452808551808352604092508286019150828160051b87010184880160005b8381101561128a57888303603f19018552815180518452878101516001600160a01b039081168986015287820151168785015260608082015160c0919061137c828801826112ea565b505060808083015182828801526113958388018261119f565b60a0948501519790940196909652505094870194925090860190600101611333565b60008083601f8401126113c957600080fd5b50813567ffffffffffffffff8111156113e157600080fd5b6020830191508360208285010111156113f957600080fd5b9250929050565b6000806000806060858703121561141657600080fd5b8435935061142660208601611161565b9250604085013567ffffffffffffffff81111561144257600080fd5b61144e878288016113b7565b95989497509550505050565b60008060008060006080868803121561147257600080fd5b8535945061148260208701611161565b9350604086013560ff8116811461149857600080fd5b9250606086013567ffffffffffffffff8111156114b457600080fd5b6114c0888289016113b7565b969995985093965092949392505050565b60008060008060008060a087890312156114ea57600080fd5b863595506114fa60208801611161565b945061150860408801611161565b935060608701356004811061151c57600080fd5b9250608087013567ffffffffffffffff81111561153857600080fd5b61154489828a016113b7565b979a9699509497509295939492505050565b600181811c9082168061156a57607f821691505b60208210810361158a57634e487b7160e01b600052602260045260246000fd5b50919050565b8051801515811461117857600080fd5b600080604083850312156115b357600080fd5b6115bc83611590565b91506115ca60208401611590565b90509250929050565b634e487b7160e01b600052604160045260246000fd5b601f82111561163357600081815260208120601f850160051c810160208610156116105750805b601f850160051c820191505b8181101561162f5782815560010161161c565b5050505b505050565b815167ffffffffffffffff811115611652576116526115d3565b611666816116608454611556565b846115e9565b602080601f83116001811461169b57600084156116835750858301515b600019600386901b1c1916600185901b17855561162f565b600085815260208120601f198616915b828110156116ca578886015182559484019460019091019084016116ab565b50858210156116e85787850151600019600388901b60f8161c191681555b5050505050600190811b01905550565b81835281816020850137506000828201602090810191909152601f909101601f19169091010190565b61172b81866112ea565b6060602082015260006117426060830185876116f8565b905082604083015295945050505050565b8082018082111561177457634e487b7160e01b600052601160045260246000fd5b92915050565b60ff851681526060602082015260006117426060830185876116f856fea2646970667358221220cb314c5c78b23410ce95d59fd3509d5c947946c02fb23c452e2e7388e4ac8e4d64736f6c63430008140033",
}

// VaiJuntoReputacaoABI is the input ABI used to generate the binding from.
// Deprecated: Use VaiJuntoReputacaoMetaData.ABI instead.
var VaiJuntoReputacaoABI = VaiJuntoReputacaoMetaData.ABI

// VaiJuntoReputacaoBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use VaiJuntoReputacaoMetaData.Bin instead.
var VaiJuntoReputacaoBin = VaiJuntoReputacaoMetaData.Bin

// DeployVaiJuntoReputacao deploys a new Ethereum contract, binding an instance of VaiJuntoReputacao to it.
func DeployVaiJuntoReputacao(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *VaiJuntoReputacao, error) {
	parsed, err := VaiJuntoReputacaoMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(VaiJuntoReputacaoBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &VaiJuntoReputacao{VaiJuntoReputacaoCaller: VaiJuntoReputacaoCaller{contract: contract}, VaiJuntoReputacaoTransactor: VaiJuntoReputacaoTransactor{contract: contract}, VaiJuntoReputacaoFilterer: VaiJuntoReputacaoFilterer{contract: contract}}, nil
}

// VaiJuntoReputacao is an auto generated Go binding around an Ethereum contract.
type VaiJuntoReputacao struct {
	VaiJuntoReputacaoCaller     // Read-only binding to the contract
	VaiJuntoReputacaoTransactor // Write-only binding to the contract
	VaiJuntoReputacaoFilterer   // Log filterer for contract events
}

// VaiJuntoReputacaoCaller is an auto generated read-only Go binding around an Ethereum contract.
type VaiJuntoReputacaoCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VaiJuntoReputacaoTransactor is an auto generated write-only Go binding around an Ethereum contract.
type VaiJuntoReputacaoTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VaiJuntoReputacaoFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type VaiJuntoReputacaoFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VaiJuntoReputacaoSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type VaiJuntoReputacaoSession struct {
	Contract     *VaiJuntoReputacao // Generic contract binding to set the session for
	CallOpts     bind.CallOpts      // Call options to use throughout this session
	TransactOpts bind.TransactOpts  // Transaction auth options to use throughout this session
}

// VaiJuntoReputacaoCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type VaiJuntoReputacaoCallerSession struct {
	Contract *VaiJuntoReputacaoCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts            // Call options to use throughout this session
}

// VaiJuntoReputacaoTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type VaiJuntoReputacaoTransactorSession struct {
	Contract     *VaiJuntoReputacaoTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts            // Transaction auth options to use throughout this session
}

// VaiJuntoReputacaoRaw is an auto generated low-level Go binding around an Ethereum contract.
type VaiJuntoReputacaoRaw struct {
	Contract *VaiJuntoReputacao // Generic contract binding to access the raw methods on
}

// VaiJuntoReputacaoCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type VaiJuntoReputacaoCallerRaw struct {
	Contract *VaiJuntoReputacaoCaller // Generic read-only contract binding to access the raw methods on
}

// VaiJuntoReputacaoTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type VaiJuntoReputacaoTransactorRaw struct {
	Contract *VaiJuntoReputacaoTransactor // Generic write-only contract binding to access the raw methods on
}

// NewVaiJuntoReputacao creates a new instance of VaiJuntoReputacao, bound to a specific deployed contract.
func NewVaiJuntoReputacao(address common.Address, backend bind.ContractBackend) (*VaiJuntoReputacao, error) {
	contract, err := bindVaiJuntoReputacao(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoReputacao{VaiJuntoReputacaoCaller: VaiJuntoReputacaoCaller{contract: contract}, VaiJuntoReputacaoTransactor: VaiJuntoReputacaoTransactor{contract: contract}, VaiJuntoReputacaoFilterer: VaiJuntoReputacaoFilterer{contract: contract}}, nil
}

// NewVaiJuntoReputacaoCaller creates a new read-only instance of VaiJuntoReputacao, bound to a specific deployed contract.
func NewVaiJuntoReputacaoCaller(address common.Address, caller bind.ContractCaller) (*VaiJuntoReputacaoCaller, error) {
	contract, err := bindVaiJuntoReputacao(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoReputacaoCaller{contract: contract}, nil
}

// NewVaiJuntoReputacaoTransactor creates a new write-only instance of VaiJuntoReputacao, bound to a specific deployed contract.
func NewVaiJuntoReputacaoTransactor(address common.Address, transactor bind.ContractTransactor) (*VaiJuntoReputacaoTransactor, error) {
	contract, err := bindVaiJuntoReputacao(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoReputacaoTransactor{contract: contract}, nil
}

// NewVaiJuntoReputacaoFilterer creates a new log filterer instance of VaiJuntoReputacao, bound to a specific deployed contract.
func NewVaiJuntoReputacaoFilterer(address common.Address, filterer bind.ContractFilterer) (*VaiJuntoReputacaoFilterer, error) {
	contract, err := bindVaiJuntoReputacao(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoReputacaoFilterer{contract: contract}, nil
}

// bindVaiJuntoReputacao binds a generic wrapper to an already deployed contract.
func bindVaiJuntoReputacao(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := VaiJuntoReputacaoMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VaiJuntoReputacao *VaiJuntoReputacaoRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VaiJuntoReputacao.Contract.VaiJuntoReputacaoCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VaiJuntoReputacao *VaiJuntoReputacaoRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VaiJuntoReputacao.Contract.VaiJuntoReputacaoTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VaiJuntoReputacao *VaiJuntoReputacaoRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VaiJuntoReputacao.Contract.VaiJuntoReputacaoTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VaiJuntoReputacao *VaiJuntoReputacaoCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VaiJuntoReputacao.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VaiJuntoReputacao *VaiJuntoReputacaoTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VaiJuntoReputacao.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VaiJuntoReputacao *VaiJuntoReputacaoTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VaiJuntoReputacao.Contract.contract.Transact(opts, method, params...)
}

// Deployer is a free data retrieval call binding the contract method 0xd5f39488.
//
// Solidity: function deployer() view returns(address)
func (_VaiJuntoReputacao *VaiJuntoReputacaoCaller) Deployer(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VaiJuntoReputacao.contract.Call(opts, &out, "deployer")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Deployer is a free data retrieval call binding the contract method 0xd5f39488.
//
// Solidity: function deployer() view returns(address)
func (_VaiJuntoReputacao *VaiJuntoReputacaoSession) Deployer() (common.Address, error) {
	return _VaiJuntoReputacao.Contract.Deployer(&_VaiJuntoReputacao.CallOpts)
}

// Deployer is a free data retrieval call binding the contract method 0xd5f39488.
//
// Solidity: function deployer() view returns(address)
func (_VaiJuntoReputacao *VaiJuntoReputacaoCallerSession) Deployer() (common.Address, error) {
	return _VaiJuntoReputacao.Contract.Deployer(&_VaiJuntoReputacao.CallOpts)
}

// EscrowContract is a free data retrieval call binding the contract method 0xe42a96e7.
//
// Solidity: function escrowContract() view returns(address)
func (_VaiJuntoReputacao *VaiJuntoReputacaoCaller) EscrowContract(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VaiJuntoReputacao.contract.Call(opts, &out, "escrowContract")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// EscrowContract is a free data retrieval call binding the contract method 0xe42a96e7.
//
// Solidity: function escrowContract() view returns(address)
func (_VaiJuntoReputacao *VaiJuntoReputacaoSession) EscrowContract() (common.Address, error) {
	return _VaiJuntoReputacao.Contract.EscrowContract(&_VaiJuntoReputacao.CallOpts)
}

// EscrowContract is a free data retrieval call binding the contract method 0xe42a96e7.
//
// Solidity: function escrowContract() view returns(address)
func (_VaiJuntoReputacao *VaiJuntoReputacaoCallerSession) EscrowContract() (common.Address, error) {
	return _VaiJuntoReputacao.Contract.EscrowContract(&_VaiJuntoReputacao.CallOpts)
}

// JaAvaliou is a free data retrieval call binding the contract method 0x8450d74d.
//
// Solidity: function jaAvaliou(bytes32 , address , address ) view returns(bool)
func (_VaiJuntoReputacao *VaiJuntoReputacaoCaller) JaAvaliou(opts *bind.CallOpts, arg0 [32]byte, arg1 common.Address, arg2 common.Address) (bool, error) {
	var out []interface{}
	err := _VaiJuntoReputacao.contract.Call(opts, &out, "jaAvaliou", arg0, arg1, arg2)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// JaAvaliou is a free data retrieval call binding the contract method 0x8450d74d.
//
// Solidity: function jaAvaliou(bytes32 , address , address ) view returns(bool)
func (_VaiJuntoReputacao *VaiJuntoReputacaoSession) JaAvaliou(arg0 [32]byte, arg1 common.Address, arg2 common.Address) (bool, error) {
	return _VaiJuntoReputacao.Contract.JaAvaliou(&_VaiJuntoReputacao.CallOpts, arg0, arg1, arg2)
}

// JaAvaliou is a free data retrieval call binding the contract method 0x8450d74d.
//
// Solidity: function jaAvaliou(bytes32 , address , address ) view returns(bool)
func (_VaiJuntoReputacao *VaiJuntoReputacaoCallerSession) JaAvaliou(arg0 [32]byte, arg1 common.Address, arg2 common.Address) (bool, error) {
	return _VaiJuntoReputacao.Contract.JaAvaliou(&_VaiJuntoReputacao.CallOpts, arg0, arg1, arg2)
}

// ObterAvaliacoes is a free data retrieval call binding the contract method 0x3c400d12.
//
// Solidity: function obterAvaliacoes(address usuario) view returns((bytes32,address,address,uint8,string,uint256)[])
func (_VaiJuntoReputacao *VaiJuntoReputacaoCaller) ObterAvaliacoes(opts *bind.CallOpts, usuario common.Address) ([]VaiJuntoReputacaoAvaliacao, error) {
	var out []interface{}
	err := _VaiJuntoReputacao.contract.Call(opts, &out, "obterAvaliacoes", usuario)

	if err != nil {
		return *new([]VaiJuntoReputacaoAvaliacao), err
	}

	out0 := *abi.ConvertType(out[0], new([]VaiJuntoReputacaoAvaliacao)).(*[]VaiJuntoReputacaoAvaliacao)

	return out0, err

}

// ObterAvaliacoes is a free data retrieval call binding the contract method 0x3c400d12.
//
// Solidity: function obterAvaliacoes(address usuario) view returns((bytes32,address,address,uint8,string,uint256)[])
func (_VaiJuntoReputacao *VaiJuntoReputacaoSession) ObterAvaliacoes(usuario common.Address) ([]VaiJuntoReputacaoAvaliacao, error) {
	return _VaiJuntoReputacao.Contract.ObterAvaliacoes(&_VaiJuntoReputacao.CallOpts, usuario)
}

// ObterAvaliacoes is a free data retrieval call binding the contract method 0x3c400d12.
//
// Solidity: function obterAvaliacoes(address usuario) view returns((bytes32,address,address,uint8,string,uint256)[])
func (_VaiJuntoReputacao *VaiJuntoReputacaoCallerSession) ObterAvaliacoes(usuario common.Address) ([]VaiJuntoReputacaoAvaliacao, error) {
	return _VaiJuntoReputacao.Contract.ObterAvaliacoes(&_VaiJuntoReputacao.CallOpts, usuario)
}

// ObterOcorrencias is a free data retrieval call binding the contract method 0x9732651c.
//
// Solidity: function obterOcorrencias(address usuario) view returns((bytes32,address,address,uint8,string,uint256)[])
func (_VaiJuntoReputacao *VaiJuntoReputacaoCaller) ObterOcorrencias(opts *bind.CallOpts, usuario common.Address) ([]VaiJuntoReputacaoOcorrencia, error) {
	var out []interface{}
	err := _VaiJuntoReputacao.contract.Call(opts, &out, "obterOcorrencias", usuario)

	if err != nil {
		return *new([]VaiJuntoReputacaoOcorrencia), err
	}

	out0 := *abi.ConvertType(out[0], new([]VaiJuntoReputacaoOcorrencia)).(*[]VaiJuntoReputacaoOcorrencia)

	return out0, err

}

// ObterOcorrencias is a free data retrieval call binding the contract method 0x9732651c.
//
// Solidity: function obterOcorrencias(address usuario) view returns((bytes32,address,address,uint8,string,uint256)[])
func (_VaiJuntoReputacao *VaiJuntoReputacaoSession) ObterOcorrencias(usuario common.Address) ([]VaiJuntoReputacaoOcorrencia, error) {
	return _VaiJuntoReputacao.Contract.ObterOcorrencias(&_VaiJuntoReputacao.CallOpts, usuario)
}

// ObterOcorrencias is a free data retrieval call binding the contract method 0x9732651c.
//
// Solidity: function obterOcorrencias(address usuario) view returns((bytes32,address,address,uint8,string,uint256)[])
func (_VaiJuntoReputacao *VaiJuntoReputacaoCallerSession) ObterOcorrencias(usuario common.Address) ([]VaiJuntoReputacaoOcorrencia, error) {
	return _VaiJuntoReputacao.Contract.ObterOcorrencias(&_VaiJuntoReputacao.CallOpts, usuario)
}

// ObterResumoReputacao is a free data retrieval call binding the contract method 0x2a96baba.
//
// Solidity: function obterResumoReputacao(address usuario) view returns(uint256 _somaNotas, uint256 totalAvaliacoes, uint256 totalOcorrencias)
func (_VaiJuntoReputacao *VaiJuntoReputacaoCaller) ObterResumoReputacao(opts *bind.CallOpts, usuario common.Address) (struct {
	SomaNotas        *big.Int
	TotalAvaliacoes  *big.Int
	TotalOcorrencias *big.Int
}, error) {
	var out []interface{}
	err := _VaiJuntoReputacao.contract.Call(opts, &out, "obterResumoReputacao", usuario)

	outstruct := new(struct {
		SomaNotas        *big.Int
		TotalAvaliacoes  *big.Int
		TotalOcorrencias *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.SomaNotas = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.TotalAvaliacoes = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.TotalOcorrencias = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// ObterResumoReputacao is a free data retrieval call binding the contract method 0x2a96baba.
//
// Solidity: function obterResumoReputacao(address usuario) view returns(uint256 _somaNotas, uint256 totalAvaliacoes, uint256 totalOcorrencias)
func (_VaiJuntoReputacao *VaiJuntoReputacaoSession) ObterResumoReputacao(usuario common.Address) (struct {
	SomaNotas        *big.Int
	TotalAvaliacoes  *big.Int
	TotalOcorrencias *big.Int
}, error) {
	return _VaiJuntoReputacao.Contract.ObterResumoReputacao(&_VaiJuntoReputacao.CallOpts, usuario)
}

// ObterResumoReputacao is a free data retrieval call binding the contract method 0x2a96baba.
//
// Solidity: function obterResumoReputacao(address usuario) view returns(uint256 _somaNotas, uint256 totalAvaliacoes, uint256 totalOcorrencias)
func (_VaiJuntoReputacao *VaiJuntoReputacaoCallerSession) ObterResumoReputacao(usuario common.Address) (struct {
	SomaNotas        *big.Int
	TotalAvaliacoes  *big.Int
	TotalOcorrencias *big.Int
}, error) {
	return _VaiJuntoReputacao.Contract.ObterResumoReputacao(&_VaiJuntoReputacao.CallOpts, usuario)
}

// SomaNotas is a free data retrieval call binding the contract method 0x669099f0.
//
// Solidity: function somaNotas(address ) view returns(uint256)
func (_VaiJuntoReputacao *VaiJuntoReputacaoCaller) SomaNotas(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _VaiJuntoReputacao.contract.Call(opts, &out, "somaNotas", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SomaNotas is a free data retrieval call binding the contract method 0x669099f0.
//
// Solidity: function somaNotas(address ) view returns(uint256)
func (_VaiJuntoReputacao *VaiJuntoReputacaoSession) SomaNotas(arg0 common.Address) (*big.Int, error) {
	return _VaiJuntoReputacao.Contract.SomaNotas(&_VaiJuntoReputacao.CallOpts, arg0)
}

// SomaNotas is a free data retrieval call binding the contract method 0x669099f0.
//
// Solidity: function somaNotas(address ) view returns(uint256)
func (_VaiJuntoReputacao *VaiJuntoReputacaoCallerSession) SomaNotas(arg0 common.Address) (*big.Int, error) {
	return _VaiJuntoReputacao.Contract.SomaNotas(&_VaiJuntoReputacao.CallOpts, arg0)
}

// Avaliar is a paid mutator transaction binding the contract method 0xe5abc1b9.
//
// Solidity: function avaliar(bytes32 itinerarioId, address avaliado, uint8 nota, string comentario) returns()
func (_VaiJuntoReputacao *VaiJuntoReputacaoTransactor) Avaliar(opts *bind.TransactOpts, itinerarioId [32]byte, avaliado common.Address, nota uint8, comentario string) (*types.Transaction, error) {
	return _VaiJuntoReputacao.contract.Transact(opts, "avaliar", itinerarioId, avaliado, nota, comentario)
}

// Avaliar is a paid mutator transaction binding the contract method 0xe5abc1b9.
//
// Solidity: function avaliar(bytes32 itinerarioId, address avaliado, uint8 nota, string comentario) returns()
func (_VaiJuntoReputacao *VaiJuntoReputacaoSession) Avaliar(itinerarioId [32]byte, avaliado common.Address, nota uint8, comentario string) (*types.Transaction, error) {
	return _VaiJuntoReputacao.Contract.Avaliar(&_VaiJuntoReputacao.TransactOpts, itinerarioId, avaliado, nota, comentario)
}

// Avaliar is a paid mutator transaction binding the contract method 0xe5abc1b9.
//
// Solidity: function avaliar(bytes32 itinerarioId, address avaliado, uint8 nota, string comentario) returns()
func (_VaiJuntoReputacao *VaiJuntoReputacaoTransactorSession) Avaliar(itinerarioId [32]byte, avaliado common.Address, nota uint8, comentario string) (*types.Transaction, error) {
	return _VaiJuntoReputacao.Contract.Avaliar(&_VaiJuntoReputacao.TransactOpts, itinerarioId, avaliado, nota, comentario)
}

// RegistrarDenuncia is a paid mutator transaction binding the contract method 0xdbfe1121.
//
// Solidity: function registrarDenuncia(bytes32 itinerarioId, address acusado, string descricao) returns()
func (_VaiJuntoReputacao *VaiJuntoReputacaoTransactor) RegistrarDenuncia(opts *bind.TransactOpts, itinerarioId [32]byte, acusado common.Address, descricao string) (*types.Transaction, error) {
	return _VaiJuntoReputacao.contract.Transact(opts, "registrarDenuncia", itinerarioId, acusado, descricao)
}

// RegistrarDenuncia is a paid mutator transaction binding the contract method 0xdbfe1121.
//
// Solidity: function registrarDenuncia(bytes32 itinerarioId, address acusado, string descricao) returns()
func (_VaiJuntoReputacao *VaiJuntoReputacaoSession) RegistrarDenuncia(itinerarioId [32]byte, acusado common.Address, descricao string) (*types.Transaction, error) {
	return _VaiJuntoReputacao.Contract.RegistrarDenuncia(&_VaiJuntoReputacao.TransactOpts, itinerarioId, acusado, descricao)
}

// RegistrarDenuncia is a paid mutator transaction binding the contract method 0xdbfe1121.
//
// Solidity: function registrarDenuncia(bytes32 itinerarioId, address acusado, string descricao) returns()
func (_VaiJuntoReputacao *VaiJuntoReputacaoTransactorSession) RegistrarDenuncia(itinerarioId [32]byte, acusado common.Address, descricao string) (*types.Transaction, error) {
	return _VaiJuntoReputacao.Contract.RegistrarDenuncia(&_VaiJuntoReputacao.TransactOpts, itinerarioId, acusado, descricao)
}

// RegistrarOcorrenciaAutomatica is a paid mutator transaction binding the contract method 0xf99b3318.
//
// Solidity: function registrarOcorrenciaAutomatica(bytes32 itinerarioId, address autor, address alvo, uint8 tipo, string descricao) returns()
func (_VaiJuntoReputacao *VaiJuntoReputacaoTransactor) RegistrarOcorrenciaAutomatica(opts *bind.TransactOpts, itinerarioId [32]byte, autor common.Address, alvo common.Address, tipo uint8, descricao string) (*types.Transaction, error) {
	return _VaiJuntoReputacao.contract.Transact(opts, "registrarOcorrenciaAutomatica", itinerarioId, autor, alvo, tipo, descricao)
}

// RegistrarOcorrenciaAutomatica is a paid mutator transaction binding the contract method 0xf99b3318.
//
// Solidity: function registrarOcorrenciaAutomatica(bytes32 itinerarioId, address autor, address alvo, uint8 tipo, string descricao) returns()
func (_VaiJuntoReputacao *VaiJuntoReputacaoSession) RegistrarOcorrenciaAutomatica(itinerarioId [32]byte, autor common.Address, alvo common.Address, tipo uint8, descricao string) (*types.Transaction, error) {
	return _VaiJuntoReputacao.Contract.RegistrarOcorrenciaAutomatica(&_VaiJuntoReputacao.TransactOpts, itinerarioId, autor, alvo, tipo, descricao)
}

// RegistrarOcorrenciaAutomatica is a paid mutator transaction binding the contract method 0xf99b3318.
//
// Solidity: function registrarOcorrenciaAutomatica(bytes32 itinerarioId, address autor, address alvo, uint8 tipo, string descricao) returns()
func (_VaiJuntoReputacao *VaiJuntoReputacaoTransactorSession) RegistrarOcorrenciaAutomatica(itinerarioId [32]byte, autor common.Address, alvo common.Address, tipo uint8, descricao string) (*types.Transaction, error) {
	return _VaiJuntoReputacao.Contract.RegistrarOcorrenciaAutomatica(&_VaiJuntoReputacao.TransactOpts, itinerarioId, autor, alvo, tipo, descricao)
}

// VincularEscrow is a paid mutator transaction binding the contract method 0xed05ee5e.
//
// Solidity: function vincularEscrow(address _escrow) returns()
func (_VaiJuntoReputacao *VaiJuntoReputacaoTransactor) VincularEscrow(opts *bind.TransactOpts, _escrow common.Address) (*types.Transaction, error) {
	return _VaiJuntoReputacao.contract.Transact(opts, "vincularEscrow", _escrow)
}

// VincularEscrow is a paid mutator transaction binding the contract method 0xed05ee5e.
//
// Solidity: function vincularEscrow(address _escrow) returns()
func (_VaiJuntoReputacao *VaiJuntoReputacaoSession) VincularEscrow(_escrow common.Address) (*types.Transaction, error) {
	return _VaiJuntoReputacao.Contract.VincularEscrow(&_VaiJuntoReputacao.TransactOpts, _escrow)
}

// VincularEscrow is a paid mutator transaction binding the contract method 0xed05ee5e.
//
// Solidity: function vincularEscrow(address _escrow) returns()
func (_VaiJuntoReputacao *VaiJuntoReputacaoTransactorSession) VincularEscrow(_escrow common.Address) (*types.Transaction, error) {
	return _VaiJuntoReputacao.Contract.VincularEscrow(&_VaiJuntoReputacao.TransactOpts, _escrow)
}

// VaiJuntoReputacaoAvaliacaoRegistradaIterator is returned from FilterAvaliacaoRegistrada and is used to iterate over the raw logs and unpacked data for AvaliacaoRegistrada events raised by the VaiJuntoReputacao contract.
type VaiJuntoReputacaoAvaliacaoRegistradaIterator struct {
	Event *VaiJuntoReputacaoAvaliacaoRegistrada // Event containing the contract specifics and raw log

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
func (it *VaiJuntoReputacaoAvaliacaoRegistradaIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VaiJuntoReputacaoAvaliacaoRegistrada)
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
		it.Event = new(VaiJuntoReputacaoAvaliacaoRegistrada)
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
func (it *VaiJuntoReputacaoAvaliacaoRegistradaIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VaiJuntoReputacaoAvaliacaoRegistradaIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VaiJuntoReputacaoAvaliacaoRegistrada represents a AvaliacaoRegistrada event raised by the VaiJuntoReputacao contract.
type VaiJuntoReputacaoAvaliacaoRegistrada struct {
	ItinerarioId [32]byte
	Avaliador    common.Address
	Avaliado     common.Address
	Nota         uint8
	Comentario   string
	Timestamp    *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterAvaliacaoRegistrada is a free log retrieval operation binding the contract event 0x155effa9529455cabb20c4973bae97ed85c0ef153be62989a0d94c99fc75b52f.
//
// Solidity: event AvaliacaoRegistrada(bytes32 indexed itinerarioId, address indexed avaliador, address indexed avaliado, uint8 nota, string comentario, uint256 timestamp)
func (_VaiJuntoReputacao *VaiJuntoReputacaoFilterer) FilterAvaliacaoRegistrada(opts *bind.FilterOpts, itinerarioId [][32]byte, avaliador []common.Address, avaliado []common.Address) (*VaiJuntoReputacaoAvaliacaoRegistradaIterator, error) {

	var itinerarioIdRule []interface{}
	for _, itinerarioIdItem := range itinerarioId {
		itinerarioIdRule = append(itinerarioIdRule, itinerarioIdItem)
	}
	var avaliadorRule []interface{}
	for _, avaliadorItem := range avaliador {
		avaliadorRule = append(avaliadorRule, avaliadorItem)
	}
	var avaliadoRule []interface{}
	for _, avaliadoItem := range avaliado {
		avaliadoRule = append(avaliadoRule, avaliadoItem)
	}

	logs, sub, err := _VaiJuntoReputacao.contract.FilterLogs(opts, "AvaliacaoRegistrada", itinerarioIdRule, avaliadorRule, avaliadoRule)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoReputacaoAvaliacaoRegistradaIterator{contract: _VaiJuntoReputacao.contract, event: "AvaliacaoRegistrada", logs: logs, sub: sub}, nil
}

// WatchAvaliacaoRegistrada is a free log subscription operation binding the contract event 0x155effa9529455cabb20c4973bae97ed85c0ef153be62989a0d94c99fc75b52f.
//
// Solidity: event AvaliacaoRegistrada(bytes32 indexed itinerarioId, address indexed avaliador, address indexed avaliado, uint8 nota, string comentario, uint256 timestamp)
func (_VaiJuntoReputacao *VaiJuntoReputacaoFilterer) WatchAvaliacaoRegistrada(opts *bind.WatchOpts, sink chan<- *VaiJuntoReputacaoAvaliacaoRegistrada, itinerarioId [][32]byte, avaliador []common.Address, avaliado []common.Address) (event.Subscription, error) {

	var itinerarioIdRule []interface{}
	for _, itinerarioIdItem := range itinerarioId {
		itinerarioIdRule = append(itinerarioIdRule, itinerarioIdItem)
	}
	var avaliadorRule []interface{}
	for _, avaliadorItem := range avaliador {
		avaliadorRule = append(avaliadorRule, avaliadorItem)
	}
	var avaliadoRule []interface{}
	for _, avaliadoItem := range avaliado {
		avaliadoRule = append(avaliadoRule, avaliadoItem)
	}

	logs, sub, err := _VaiJuntoReputacao.contract.WatchLogs(opts, "AvaliacaoRegistrada", itinerarioIdRule, avaliadorRule, avaliadoRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VaiJuntoReputacaoAvaliacaoRegistrada)
				if err := _VaiJuntoReputacao.contract.UnpackLog(event, "AvaliacaoRegistrada", log); err != nil {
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

// ParseAvaliacaoRegistrada is a log parse operation binding the contract event 0x155effa9529455cabb20c4973bae97ed85c0ef153be62989a0d94c99fc75b52f.
//
// Solidity: event AvaliacaoRegistrada(bytes32 indexed itinerarioId, address indexed avaliador, address indexed avaliado, uint8 nota, string comentario, uint256 timestamp)
func (_VaiJuntoReputacao *VaiJuntoReputacaoFilterer) ParseAvaliacaoRegistrada(log types.Log) (*VaiJuntoReputacaoAvaliacaoRegistrada, error) {
	event := new(VaiJuntoReputacaoAvaliacaoRegistrada)
	if err := _VaiJuntoReputacao.contract.UnpackLog(event, "AvaliacaoRegistrada", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VaiJuntoReputacaoEscrowVinculadoIterator is returned from FilterEscrowVinculado and is used to iterate over the raw logs and unpacked data for EscrowVinculado events raised by the VaiJuntoReputacao contract.
type VaiJuntoReputacaoEscrowVinculadoIterator struct {
	Event *VaiJuntoReputacaoEscrowVinculado // Event containing the contract specifics and raw log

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
func (it *VaiJuntoReputacaoEscrowVinculadoIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VaiJuntoReputacaoEscrowVinculado)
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
		it.Event = new(VaiJuntoReputacaoEscrowVinculado)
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
func (it *VaiJuntoReputacaoEscrowVinculadoIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VaiJuntoReputacaoEscrowVinculadoIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VaiJuntoReputacaoEscrowVinculado represents a EscrowVinculado event raised by the VaiJuntoReputacao contract.
type VaiJuntoReputacaoEscrowVinculado struct {
	Escrow common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterEscrowVinculado is a free log retrieval operation binding the contract event 0xe3c9ae2f6b86a6886aff34884819236ee4c7a03b618823c18f5b2763ad19a77a.
//
// Solidity: event EscrowVinculado(address indexed escrow)
func (_VaiJuntoReputacao *VaiJuntoReputacaoFilterer) FilterEscrowVinculado(opts *bind.FilterOpts, escrow []common.Address) (*VaiJuntoReputacaoEscrowVinculadoIterator, error) {

	var escrowRule []interface{}
	for _, escrowItem := range escrow {
		escrowRule = append(escrowRule, escrowItem)
	}

	logs, sub, err := _VaiJuntoReputacao.contract.FilterLogs(opts, "EscrowVinculado", escrowRule)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoReputacaoEscrowVinculadoIterator{contract: _VaiJuntoReputacao.contract, event: "EscrowVinculado", logs: logs, sub: sub}, nil
}

// WatchEscrowVinculado is a free log subscription operation binding the contract event 0xe3c9ae2f6b86a6886aff34884819236ee4c7a03b618823c18f5b2763ad19a77a.
//
// Solidity: event EscrowVinculado(address indexed escrow)
func (_VaiJuntoReputacao *VaiJuntoReputacaoFilterer) WatchEscrowVinculado(opts *bind.WatchOpts, sink chan<- *VaiJuntoReputacaoEscrowVinculado, escrow []common.Address) (event.Subscription, error) {

	var escrowRule []interface{}
	for _, escrowItem := range escrow {
		escrowRule = append(escrowRule, escrowItem)
	}

	logs, sub, err := _VaiJuntoReputacao.contract.WatchLogs(opts, "EscrowVinculado", escrowRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VaiJuntoReputacaoEscrowVinculado)
				if err := _VaiJuntoReputacao.contract.UnpackLog(event, "EscrowVinculado", log); err != nil {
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
func (_VaiJuntoReputacao *VaiJuntoReputacaoFilterer) ParseEscrowVinculado(log types.Log) (*VaiJuntoReputacaoEscrowVinculado, error) {
	event := new(VaiJuntoReputacaoEscrowVinculado)
	if err := _VaiJuntoReputacao.contract.UnpackLog(event, "EscrowVinculado", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VaiJuntoReputacaoOcorrenciaRegistradaIterator is returned from FilterOcorrenciaRegistrada and is used to iterate over the raw logs and unpacked data for OcorrenciaRegistrada events raised by the VaiJuntoReputacao contract.
type VaiJuntoReputacaoOcorrenciaRegistradaIterator struct {
	Event *VaiJuntoReputacaoOcorrenciaRegistrada // Event containing the contract specifics and raw log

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
func (it *VaiJuntoReputacaoOcorrenciaRegistradaIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VaiJuntoReputacaoOcorrenciaRegistrada)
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
		it.Event = new(VaiJuntoReputacaoOcorrenciaRegistrada)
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
func (it *VaiJuntoReputacaoOcorrenciaRegistradaIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VaiJuntoReputacaoOcorrenciaRegistradaIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VaiJuntoReputacaoOcorrenciaRegistrada represents a OcorrenciaRegistrada event raised by the VaiJuntoReputacao contract.
type VaiJuntoReputacaoOcorrenciaRegistrada struct {
	ItinerarioId [32]byte
	Autor        common.Address
	Alvo         common.Address
	Tipo         uint8
	Descricao    string
	Timestamp    *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterOcorrenciaRegistrada is a free log retrieval operation binding the contract event 0x6d3b263b7ed81d14c62254d4702f92a8ee6f752de62d8c06fdd4a9ce3560741d.
//
// Solidity: event OcorrenciaRegistrada(bytes32 indexed itinerarioId, address indexed autor, address indexed alvo, uint8 tipo, string descricao, uint256 timestamp)
func (_VaiJuntoReputacao *VaiJuntoReputacaoFilterer) FilterOcorrenciaRegistrada(opts *bind.FilterOpts, itinerarioId [][32]byte, autor []common.Address, alvo []common.Address) (*VaiJuntoReputacaoOcorrenciaRegistradaIterator, error) {

	var itinerarioIdRule []interface{}
	for _, itinerarioIdItem := range itinerarioId {
		itinerarioIdRule = append(itinerarioIdRule, itinerarioIdItem)
	}
	var autorRule []interface{}
	for _, autorItem := range autor {
		autorRule = append(autorRule, autorItem)
	}
	var alvoRule []interface{}
	for _, alvoItem := range alvo {
		alvoRule = append(alvoRule, alvoItem)
	}

	logs, sub, err := _VaiJuntoReputacao.contract.FilterLogs(opts, "OcorrenciaRegistrada", itinerarioIdRule, autorRule, alvoRule)
	if err != nil {
		return nil, err
	}
	return &VaiJuntoReputacaoOcorrenciaRegistradaIterator{contract: _VaiJuntoReputacao.contract, event: "OcorrenciaRegistrada", logs: logs, sub: sub}, nil
}

// WatchOcorrenciaRegistrada is a free log subscription operation binding the contract event 0x6d3b263b7ed81d14c62254d4702f92a8ee6f752de62d8c06fdd4a9ce3560741d.
//
// Solidity: event OcorrenciaRegistrada(bytes32 indexed itinerarioId, address indexed autor, address indexed alvo, uint8 tipo, string descricao, uint256 timestamp)
func (_VaiJuntoReputacao *VaiJuntoReputacaoFilterer) WatchOcorrenciaRegistrada(opts *bind.WatchOpts, sink chan<- *VaiJuntoReputacaoOcorrenciaRegistrada, itinerarioId [][32]byte, autor []common.Address, alvo []common.Address) (event.Subscription, error) {

	var itinerarioIdRule []interface{}
	for _, itinerarioIdItem := range itinerarioId {
		itinerarioIdRule = append(itinerarioIdRule, itinerarioIdItem)
	}
	var autorRule []interface{}
	for _, autorItem := range autor {
		autorRule = append(autorRule, autorItem)
	}
	var alvoRule []interface{}
	for _, alvoItem := range alvo {
		alvoRule = append(alvoRule, alvoItem)
	}

	logs, sub, err := _VaiJuntoReputacao.contract.WatchLogs(opts, "OcorrenciaRegistrada", itinerarioIdRule, autorRule, alvoRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VaiJuntoReputacaoOcorrenciaRegistrada)
				if err := _VaiJuntoReputacao.contract.UnpackLog(event, "OcorrenciaRegistrada", log); err != nil {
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

// ParseOcorrenciaRegistrada is a log parse operation binding the contract event 0x6d3b263b7ed81d14c62254d4702f92a8ee6f752de62d8c06fdd4a9ce3560741d.
//
// Solidity: event OcorrenciaRegistrada(bytes32 indexed itinerarioId, address indexed autor, address indexed alvo, uint8 tipo, string descricao, uint256 timestamp)
func (_VaiJuntoReputacao *VaiJuntoReputacaoFilterer) ParseOcorrenciaRegistrada(log types.Log) (*VaiJuntoReputacaoOcorrenciaRegistrada, error) {
	event := new(VaiJuntoReputacaoOcorrenciaRegistrada)
	if err := _VaiJuntoReputacao.contract.UnpackLog(event, "OcorrenciaRegistrada", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
