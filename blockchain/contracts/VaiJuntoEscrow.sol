// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import "./VaiJuntoToken.sol";
import "./VaiJuntoReputacao.sol";

/// @title VaiJuntoEscrow
/// @notice Custodia de creditos (escrow), distribuicao atomica entre motoristas de empresas distintas
///         e aplicacao on-chain das regras de cancelamento e no-show.
contract VaiJuntoEscrow {
    enum StatusItinerario {
        INEXISTENTE,
        RESERVADO,
        CONCLUIDO,
        CANCELADO_PASSAGEIRO,
        CANCELADO_MOTORISTA,
        NO_SHOW
    }

    struct TrechoOnChain {
        address motorista;
        uint256 valor;         // em centavos de VJT (decimals = 2)
        uint8 empresaId;       // 1=SE, 2=BA, 3=MG
        uint256 horarioPartida; // Unix timestamp
        bool concluido;        // marcado quando o motorista deste trecho conclui sua parte
    }

    struct Itinerario {
        bytes32 id;
        address passageiro;
        uint256 valorTotal;
        uint256 horarioPartidaGeral;
        StatusItinerario status;
        uint256 criadoEm;
        uint256 finalizadoEm;
    }

    VaiJuntoToken public immutable token;
    VaiJuntoReputacao public immutable reputacao;

    // Regras acordadas pelo consorcio (imutaveis apos deploy)
    uint256 public immutable janelaCancelamentoGratuito; // segundos antes da partida para devolucao de 100%
    uint256 public immutable percentualRetencaoTardia;   // ex.: 30 = 30% retido para motoristas, 70% devolvido

    mapping(bytes32 => Itinerario) public itinerarios;
    mapping(bytes32 => TrechoOnChain[]) private trechosPorItinerario;
    bytes32[] public listaItinerarios;
    mapping(address => bytes32[]) private itinerariosPorUsuario;

    event ReservaCriada(
        bytes32 indexed itinerarioId,
        address indexed passageiro,
        uint256 valorTotal,
        uint256 horarioPartidaGeral,
        uint256 qtdTrechos
    );
    event TrechoConcluido(
        bytes32 indexed itinerarioId,
        address indexed motorista,
        uint256 trechosConcluidos,
        uint256 totalTrechos
    );
    event ViagemConcluida(
        bytes32 indexed itinerarioId,
        address indexed confirmadoPor,
        uint256 valorDistribuido
    );
    event ReservaCancelada(
        bytes32 indexed itinerarioId,
        address indexed solicitante,
        StatusItinerario statusFinal,
        uint256 valorDevolvidoPassageiro,
        uint256 valorRetidoMotoristas
    );
    event NoShowRegistrado(
        bytes32 indexed itinerarioId,
        address indexed motoristaRelator,
        address indexed passageiro,
        uint256 valorRepassado
    );

    constructor(
        address _token,
        address _reputacao,
        uint256 _janelaCancelamentoGratuito,
        uint256 _percentualRetencaoTardia
    ) {
        require(_token != address(0) && _reputacao != address(0), "ESCROW: contratos invalidos");
        require(_percentualRetencaoTardia <= 100, "ESCROW: percentual invalido");
        token = VaiJuntoToken(_token);
        reputacao = VaiJuntoReputacao(_reputacao);
        janelaCancelamentoGratuito = _janelaCancelamentoGratuito;
        percentualRetencaoTardia = _percentualRetencaoTardia;
    }

    /// @notice Cria uma reserva com bloqueio imediato (escrow) dos creditos do passageiro.
    /// @dev Deve ser assinada pelo proprio passageiro (msg.sender). Se o saldo for insuficiente, reverte atomicamente.
    function criarReservaEscrow(
        bytes32 id,
        address[] calldata motoristas,
        uint256[] calldata valores,
        uint8[] calldata empresaIds,
        uint256[] calldata horariosPartida
    ) external {
        require(itinerarios[id].status == StatusItinerario.INEXISTENTE, "ESCROW: itinerario ja existe");
        uint256 n = motoristas.length;
        require(n > 0, "ESCROW: itinerario sem trechos");
        require(
            valores.length == n && empresaIds.length == n && horariosPartida.length == n,
            "ESCROW: vetores de trechos incompativeis"
        );

        uint256 total = 0;
        uint256 menorHorario = type(uint256).max;

        for (uint256 i = 0; i < n; i++) {
            require(motoristas[i] != address(0), "ESCROW: motorista invalido");
            require(motoristas[i] != msg.sender, "ESCROW: passageiro nao pode ser o proprio motorista");
            require(valores[i] > 0, "ESCROW: valor do trecho deve ser positivo");
            total += valores[i];
            if (horariosPartida[i] < menorHorario) {
                menorHorario = horariosPartida[i];
            }
            trechosPorItinerario[id].push(
                TrechoOnChain({
                    motorista: motoristas[i],
                    valor: valores[i],
                    empresaId: empresaIds[i],
                    horarioPartida: horariosPartida[i],
                    concluido: false
                })
            );
        }

        // Bloqueia o valor total em VJT do passageiro neste contrato (falha se saldo insuficiente -> sem gasto duplo)
        require(token.bloquearNoEscrow(msg.sender, total), "ESCROW: falha ao bloquear creditos");

        itinerarios[id] = Itinerario({
            id: id,
            passageiro: msg.sender,
            valorTotal: total,
            horarioPartidaGeral: menorHorario,
            status: StatusItinerario.RESERVADO,
            criadoEm: block.timestamp,
            finalizadoEm: 0
        });

        listaItinerarios.push(id);
        itinerariosPorUsuario[msg.sender].push(id);
        for (uint256 i = 0; i < n; i++) {
            itinerariosPorUsuario[motoristas[i]].push(id);
        }

        emit ReservaCriada(id, msg.sender, total, menorHorario, n);
    }

    /// @notice Marca os trechos do motorista chamador como concluidos.
    /// @dev Os creditos permanecem retidos no Escrow ate que TODOS os trechos do itinerario sejam concluidos.
    ///      Quando o ultimo motorista conclui seu trecho, o pagamento e distribuido ATOMICAMENTE a todos.
    function concluirViagem(bytes32 id) external {
        Itinerario storage it = itinerarios[id];
        require(it.status == StatusItinerario.RESERVADO, "ESCROW: itinerario nao esta reservado");

        TrechoOnChain[] storage trechos = trechosPorItinerario[id];
        bool marcouAlgum = false;
        uint256 qtdConcluidos = 0;

        for (uint256 i = 0; i < trechos.length; i++) {
            if (trechos[i].motorista == msg.sender && !trechos[i].concluido) {
                trechos[i].concluido = true;
                marcouAlgum = true;
            }
            if (trechos[i].concluido) {
                qtdConcluidos++;
            }
        }

        require(marcouAlgum, "ESCROW: motorista sem trecho pendente neste itinerario");
        emit TrechoConcluido(id, msg.sender, qtdConcluidos, trechos.length);

        // So libera os creditos quando TODOS os trechos do itinerario estiverem concluidos
        if (qtdConcluidos == trechos.length) {
            it.status = StatusItinerario.CONCLUIDO;
            it.finalizadoEm = block.timestamp;

            // Distribuicao atomica: ou todos os motoristas recebem juntos, ou a transacao inteira reverte
            for (uint256 i = 0; i < trechos.length; i++) {
                require(token.transfer(trechos[i].motorista, trechos[i].valor), "ESCROW: falha no repasse ao motorista");
            }

            emit ViagemConcluida(id, msg.sender, it.valorTotal);
        }
    }

    /// @notice Cancela a reserva por iniciativa do passageiro aplicando as regras do consorcio on-chain.
    /// @dev Dentro do prazo: devolve 100%. Cancelamento tardio: retem percentualRetencaoTardia% para os motoristas e registra na reputacao.
    function cancelarPorPassageiro(bytes32 id) external {
        Itinerario storage it = itinerarios[id];
        require(it.status == StatusItinerario.RESERVADO, "ESCROW: itinerario nao esta reservado");
        require(msg.sender == it.passageiro, "ESCROW: apenas o passageiro pode cancelar esta reserva");

        it.status = StatusItinerario.CANCELADO_PASSAGEIRO;
        it.finalizadoEm = block.timestamp;

        bool dentroDoPrazo = (block.timestamp + janelaCancelamentoGratuito <= it.horarioPartidaGeral);

        if (dentroDoPrazo) {
            require(token.transfer(it.passageiro, it.valorTotal), "ESCROW: falha na devolucao integral");
            emit ReservaCancelada(id, msg.sender, StatusItinerario.CANCELADO_PASSAGEIRO, it.valorTotal, 0);
            return;
        }

        // Cancelamento tardio: retencao proporcional para cada motorista + registro na reputacao
        TrechoOnChain[] storage trechos = trechosPorItinerario[id];
        uint256 totalRetido = 0;
        for (uint256 i = 0; i < trechos.length; i++) {
            uint256 retencaoTrecho = (trechos[i].valor * percentualRetencaoTardia) / 100;
            if (retencaoTrecho > 0) {
                totalRetido += retencaoTrecho;
                require(
                    token.transfer(trechos[i].motorista, retencaoTrecho),
                    "ESCROW: falha no repasse de retencao"
                );
            }
        }

        uint256 devolucao = it.valorTotal - totalRetido;
        if (devolucao > 0) {
            require(token.transfer(it.passageiro, devolucao), "ESCROW: falha na devolucao parcial");
        }

        reputacao.registrarOcorrenciaAutomatica(
            id,
            msg.sender,
            it.passageiro,
            VaiJuntoReputacao.TipoOcorrencia.CANCELAMENTO_TARDIO,
            "Cancelamento tardio realizado fora da janela gratuita do consorcio"
        );

        emit ReservaCancelada(id, msg.sender, StatusItinerario.CANCELADO_PASSAGEIRO, devolucao, totalRetido);
    }

    /// @notice Cancela a viagem por iniciativa de um dos motoristas: devolve 100% ao passageiro e registra ocorrencia.
    function cancelarPorMotorista(bytes32 id) external {
        Itinerario storage it = itinerarios[id];
        require(it.status == StatusItinerario.RESERVADO, "ESCROW: itinerario nao esta reservado");
        require(_ehMotoristaDoItinerario(id, msg.sender), "ESCROW: apenas motorista participante pode cancelar");

        it.status = StatusItinerario.CANCELADO_MOTORISTA;
        it.finalizadoEm = block.timestamp;

        require(token.transfer(it.passageiro, it.valorTotal), "ESCROW: falha na devolucao ao passageiro");

        reputacao.registrarOcorrenciaAutomatica(
            id,
            msg.sender,
            msg.sender,
            VaiJuntoReputacao.TipoOcorrencia.CANCELAMENTO_MOTORISTA,
            "Motorista cancelou viagem com reserva confirmada"
        );

        emit ReservaCancelada(id, msg.sender, StatusItinerario.CANCELADO_MOTORISTA, it.valorTotal, 0);
    }

    /// @notice Registra ausencia do passageiro no embarque (no-show) apos o horario de partida.
    function registrarNoShow(bytes32 id) external {
        Itinerario storage it = itinerarios[id];
        require(it.status == StatusItinerario.RESERVADO, "ESCROW: itinerario nao esta reservado");
        require(_ehMotoristaDoItinerario(id, msg.sender), "ESCROW: apenas motorista participante pode registrar no-show");
        require(block.timestamp >= it.horarioPartidaGeral, "ESCROW: ainda nao atingiu horario de partida");

        it.status = StatusItinerario.NO_SHOW;
        it.finalizadoEm = block.timestamp;

        // Repassa os valores retidos aos motoristas afetados
        TrechoOnChain[] storage trechos = trechosPorItinerario[id];
        for (uint256 i = 0; i < trechos.length; i++) {
            require(token.transfer(trechos[i].motorista, trechos[i].valor), "ESCROW: falha no repasse de no-show");
        }

        reputacao.registrarOcorrenciaAutomatica(
            id,
            msg.sender,
            it.passageiro,
            VaiJuntoReputacao.TipoOcorrencia.NO_SHOW,
            "Ausencia do passageiro no embarque (no-show)"
        );

        emit NoShowRegistrado(id, msg.sender, it.passageiro, it.valorTotal);
    }

    // ==================== FUNCOES DE VERIFICACAO E AUDITORIA ====================

    function _ehMotoristaDoItinerario(bytes32 id, address conta) internal view returns (bool) {
        TrechoOnChain[] storage trechos = trechosPorItinerario[id];
        for (uint256 i = 0; i < trechos.length; i++) {
            if (trechos[i].motorista == conta) {
                return true;
            }
        }
        return false;
    }

    function verificarParticipacao(bytes32 id, address usuario)
        external
        view
        returns (bool participou, bool concluido)
    {
        Itinerario storage it = itinerarios[id];
        if (it.status == StatusItinerario.INEXISTENTE) {
            return (false, false);
        }
        participou = (usuario == it.passageiro) || _ehMotoristaDoItinerario(id, usuario);
        concluido = (it.status == StatusItinerario.CONCLUIDO);
    }

    function verificarParAvaliacao(bytes32 id, address avaliador, address avaliado)
        external
        view
        returns (bool valido, bool concluido)
    {
        Itinerario storage it = itinerarios[id];
        if (it.status == StatusItinerario.INEXISTENTE) {
            return (false, false);
        }
        concluido = (it.status == StatusItinerario.CONCLUIDO);
        // Passageiro avalia motorista de um trecho, ou motorista avalia o passageiro
        if (avaliador == it.passageiro && _ehMotoristaDoItinerario(id, avaliado)) {
            return (true, concluido);
        }
        if (_ehMotoristaDoItinerario(id, avaliador) && avaliado == it.passageiro) {
            return (true, concluido);
        }
        return (false, concluido);
    }

    function obterTrechos(bytes32 id) external view returns (TrechoOnChain[] memory) {
        return trechosPorItinerario[id];
    }

    function obterItinerariosDoUsuario(address usuario) external view returns (bytes32[] memory) {
        return itinerariosPorUsuario[usuario];
    }

    function totalItinerarios() external view returns (uint256) {
        return listaItinerarios.length;
    }
}
