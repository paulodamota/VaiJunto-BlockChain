// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

/// @title VaiJuntoToken (VJT)
/// @notice Moeda digital do consorcio VaiJunto para pagamento de caronas e remuneracao de motoristas.
/// @dev Implementa saldo imutavel no ledger distribuido com prevencao nativa de gasto duplo pela EVM.
///      Usa 2 casas decimais (100 unidades = 1.00 VJT) para mapear centavos sem erro de ponto flutuante.
contract VaiJuntoToken {
    string public constant name = "VaiJunto Token";
    string public constant symbol = "VJT";
    uint8 public constant decimals = 2;

    uint256 public totalSupply;

    // Saldos e permissoes padrao ERC-20
    mapping(address => uint256) public balanceOf;
    mapping(address => mapping(address => uint256)) public allowance;

    // Empresas do consorcio (validadores SE, BA, MG) autorizadas a emitir creditos (recarga)
    mapping(address => bool) public emissoresAutorizados;

    // Endereco do contrato de Escrow (definido uma unica vez no deploy)
    address public escrowContract;
    address public immutable deployer;

    event Transfer(address indexed from, address indexed to, uint256 value);
    event Approval(address indexed owner, address indexed spender, uint256 value);
    event CreditosEmitidos(address indexed emissor, address indexed destino, uint256 valor);
    event EscrowVinculado(address indexed escrow);

    modifier apenasEmissor() {
        require(emissoresAutorizados[msg.sender], "VJT: apenas emissores autorizados do consorcio");
        _;
    }

    /// @param _emissores Lista de enderecos das empresas do consorcio autorizadas a emitir VJT
    constructor(address[] memory _emissores) {
        deployer = msg.sender;
        emissoresAutorizados[msg.sender] = true;
        for (uint256 i = 0; i < _emissores.length; i++) {
            if (_emissores[i] != address(0)) {
                emissoresAutorizados[_emissores[i]] = true;
            }
        }
    }

    /// @notice Vincula o contrato de Escrow uma unica vez apos o deploy (imutavel depois)
    function vincularEscrow(address _escrow) external {
        require(msg.sender == deployer, "VJT: apenas deployer pode vincular escrow");
        require(escrowContract == address(0), "VJT: escrow ja vinculado");
        require(_escrow != address(0), "VJT: endereco escrow invalido");
        escrowContract = _escrow;
        emit EscrowVinculado(_escrow);
    }

    /// @notice Emite novos creditos VJT para um usuario (recarga realizada via empresa do consorcio)
    function mint(address destino, uint256 valor) external apenasEmissor {
        require(destino != address(0), "VJT: destino invalido");
        require(valor > 0, "VJT: valor deve ser positivo");
        totalSupply += valor;
        balanceOf[destino] += valor;
        emit CreditosEmitidos(msg.sender, destino, valor);
        emit Transfer(address(0), destino, valor);
    }

    /// @notice Transferencia direta entre contas (exige assinatura ECDSA do remetente)
    function transfer(address para, uint256 valor) external returns (bool) {
        return _transfer(msg.sender, para, valor);
    }

    /// @notice Aprova um gastador no padrao ERC-20
    function approve(address gastador, uint256 valor) external returns (bool) {
        require(gastador != address(0), "VJT: gastador invalido");
        allowance[msg.sender][gastador] = valor;
        emit Approval(msg.sender, gastador, valor);
        return true;
    }

    /// @notice Transferencia delegada padrao ERC-20
    function transferFrom(address de, address para, uint256 valor) external returns (bool) {
        uint256 permitido = allowance[de][msg.sender];
        require(permitido >= valor, "VJT: permissao insuficiente");
        allowance[de][msg.sender] = permitido - valor;
        return _transfer(de, para, valor);
    }

    /// @notice Bloqueia creditos do passageiro diretamente no contrato de Escrow em 1 transacao atomica.
    /// @dev So pode ser chamado pelo VaiJuntoEscrow, que valida que `passageiro == msg.sender` original.
    function bloquearNoEscrow(address passageiro, uint256 valor) external returns (bool) {
        require(msg.sender == escrowContract, "VJT: apenas contrato Escrow pode bloquear");
        return _transfer(passageiro, escrowContract, valor);
    }

    function _transfer(address de, address para, uint256 valor) internal returns (bool) {
        require(de != address(0) && para != address(0), "VJT: endereco zero");
        require(balanceOf[de] >= valor, "VJT: saldo insuficiente");
        balanceOf[de] -= valor;
        balanceOf[para] += valor;
        emit Transfer(de, para, valor);
        return true;
    }
}
