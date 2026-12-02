// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

interface IEscrowConsulta {
    function verificarParticipacao(bytes32 itinerarioId, address usuario) external view returns (bool participou, bool concluido);
    function verificarParAvaliacao(bytes32 itinerarioId, address avaliador, address avaliado) external view returns (bool valido, bool concluido);
}

/// @title VaiJuntoReputacao
/// @notice Registro publico, permanente e append-only de avaliacoes, no-shows, cancelamentos tardios e denuncias.
/// @dev Vinculado ao endereco criptografico do usuario (nao a empresa). Nenhuma empresa pode editar, ocultar ou apagar registros.
contract VaiJuntoReputacao {
    enum TipoOcorrencia {
        NO_SHOW,
        CANCELAMENTO_TARDIO,
        DENUNCIA,
        CANCELAMENTO_MOTORISTA
    }

    struct Avaliacao {
        bytes32 itinerarioId;
        address avaliador;
        address avaliado;
        uint8 nota; // 1 a 5
        string comentario;
        uint256 timestamp;
    }

    struct Ocorrencia {
        bytes32 itinerarioId;
        address autor;
        address alvo;
        TipoOcorrencia tipo;
        string descricao;
        uint256 timestamp;
    }

    address public immutable deployer;
    address public escrowContract;

    // Historico publico e imutavel por endereco do usuario (append-only)
    mapping(address => Avaliacao[]) private avaliacoesRecebidas;
    mapping(address => Ocorrencia[]) private ocorrenciasRecebidas;

    // Soma de notas para consulta rapida de media
    mapping(address => uint256) public somaNotas;

    // Evita avaliacao duplicada para o mesmo (itinerario, avaliador, avaliado)
    mapping(bytes32 => mapping(address => mapping(address => bool))) public jaAvaliou;

    event EscrowVinculado(address indexed escrow);
    event AvaliacaoRegistrada(
        bytes32 indexed itinerarioId,
        address indexed avaliador,
        address indexed avaliado,
        uint8 nota,
        string comentario,
        uint256 timestamp
    );
    event OcorrenciaRegistrada(
        bytes32 indexed itinerarioId,
        address indexed autor,
        address indexed alvo,
        TipoOcorrencia tipo,
        string descricao,
        uint256 timestamp
    );

    constructor() {
        deployer = msg.sender;
    }

    /// @notice Vincula o contrato de Escrow uma unica vez apos o deploy (imutavel depois)
    function vincularEscrow(address _escrow) external {
        require(msg.sender == deployer, "REP: apenas deployer pode vincular escrow");
        require(escrowContract == address(0), "REP: escrow ja vinculado");
        require(_escrow != address(0), "REP: endereco escrow invalido");
        escrowContract = _escrow;
        emit EscrowVinculado(_escrow);
    }

    /// @notice Registra avaliacao imutavel (1 a 5) de um participante sobre outro em um itinerario concluido.
    /// @dev Garante atribuicao criptografica: msg.sender precisa ter participado do itinerario no Escrow.
    function avaliar(
        bytes32 itinerarioId,
        address avaliado,
        uint8 nota,
        string calldata comentario
    ) external {
        require(escrowContract != address(0), "REP: escrow nao configurado");
        require(nota >= 1 && nota <= 5, "REP: nota deve ser entre 1 e 5");
        require(avaliado != address(0) && avaliado != msg.sender, "REP: avaliado invalido");
        require(!jaAvaliou[itinerarioId][msg.sender][avaliado], "REP: avaliacao ja registrada");

        (bool valido, bool concluido) = IEscrowConsulta(escrowContract).verificarParAvaliacao(
            itinerarioId,
            msg.sender,
            avaliado
        );
        require(valido, "REP: usuario nao participou deste itinerario com o avaliado");
        require(concluido, "REP: itinerario ainda nao foi concluido");

        jaAvaliou[itinerarioId][msg.sender][avaliado] = true;
        somaNotas[avaliado] += nota;

        avaliacoesRecebidas[avaliado].push(
            Avaliacao({
                itinerarioId: itinerarioId,
                avaliador: msg.sender,
                avaliado: avaliado,
                nota: nota,
                comentario: comentario,
                timestamp: block.timestamp
            })
        );

        emit AvaliacaoRegistrada(itinerarioId, msg.sender, avaliado, nota, comentario, block.timestamp);
    }

    /// @notice Registra denuncia publica e permanente feita por um participante real do itinerario.
    function registrarDenuncia(
        bytes32 itinerarioId,
        address acusado,
        string calldata descricao
    ) external {
        require(escrowContract != address(0), "REP: escrow nao configurado");
        require(acusado != address(0) && acusado != msg.sender, "REP: acusado invalido");
        require(bytes(descricao).length > 0, "REP: descricao obrigatoria");

        (bool autorParticipou, ) = IEscrowConsulta(escrowContract).verificarParticipacao(itinerarioId, msg.sender);
        (bool acusadoParticipou, ) = IEscrowConsulta(escrowContract).verificarParticipacao(itinerarioId, acusado);
        require(autorParticipou && acusadoParticipou, "REP: apenas participantes do itinerario podem denunciar");

        ocorrenciasRecebidas[acusado].push(
            Ocorrencia({
                itinerarioId: itinerarioId,
                autor: msg.sender,
                alvo: acusado,
                tipo: TipoOcorrencia.DENUNCIA,
                descricao: descricao,
                timestamp: block.timestamp
            })
        );

        emit OcorrenciaRegistrada(
            itinerarioId,
            msg.sender,
            acusado,
            TipoOcorrencia.DENUNCIA,
            descricao,
            block.timestamp
        );
    }

    /// @notice Registra ocorrencias automaticas (NO_SHOW, CANCELAMENTO_TARDIO, CANCELAMENTO_MOTORISTA) disparadas pelo Escrow.
    function registrarOcorrenciaAutomatica(
        bytes32 itinerarioId,
        address autor,
        address alvo,
        TipoOcorrencia tipo,
        string calldata descricao
    ) external {
        require(msg.sender == escrowContract, "REP: apenas contrato Escrow pode registrar ocorrencia automatica");

        ocorrenciasRecebidas[alvo].push(
            Ocorrencia({
                itinerarioId: itinerarioId,
                autor: autor,
                alvo: alvo,
                tipo: tipo,
                descricao: descricao,
                timestamp: block.timestamp
            })
        );

        emit OcorrenciaRegistrada(itinerarioId, autor, alvo, tipo, descricao, block.timestamp);
    }

    // ==================== FUNCOES PUBLICAS DE AUDITORIA ====================

    function obterAvaliacoes(address usuario) external view returns (Avaliacao[] memory) {
        return avaliacoesRecebidas[usuario];
    }

    function obterOcorrencias(address usuario) external view returns (Ocorrencia[] memory) {
        return ocorrenciasRecebidas[usuario];
    }

    function obterResumoReputacao(address usuario)
        external
        view
        returns (
            uint256 _somaNotas,
            uint256 totalAvaliacoes,
            uint256 totalOcorrencias
        )
    {
        return (
            somaNotas[usuario],
            avaliacoesRecebidas[usuario].length,
            ocorrenciasRecebidas[usuario].length
        );
    }
}
