package main

import (
	"strings"
	"testing"
	"time"
)

func TestProximaOcorrenciaHoje(t *testing.T) {
	prox, fazAnos, err := proximaOcorrencia("1956-12-15", refDemo)
	if err != nil || prox.Format("2006-01-02") != "2026-12-15" || fazAnos != 70 {
		t.Fatalf("prox=%v fazAnos=%d err=%v", prox, fazAnos, err)
	}
}

func TestProximaOcorrenciaAnoQueVem(t *testing.T) {
	prox, fazAnos, _ := proximaOcorrencia("1988-01-10", refDemo)
	if prox.Format("2006-01-02") != "2027-01-10" || fazAnos != 39 {
		t.Fatalf("prox=%v fazAnos=%d", prox, fazAnos)
	}
}

func TestSemAnoE29DeFevereiro(t *testing.T) {
	prox, fazAnos, _ := proximaOcorrencia("12-25", refDemo)
	if prox.Format("2006-01-02") != "2026-12-25" || fazAnos != 0 {
		t.Fatalf("prox=%v fazAnos=%d", prox, fazAnos)
	}
	// 2027 não é bissexto: 29/02 cai para 28/02
	ref := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	prox, fazAnos, _ = proximaOcorrencia("1960-02-29", ref)
	if prox.Format("2006-01-02") != "2027-02-28" || fazAnos != 67 {
		t.Fatalf("29/02: prox=%v fazAnos=%d", prox, fazAnos)
	}
	if _, _, err := proximaOcorrencia("ontem", refDemo); err == nil {
		t.Fatal("data inválida deveria dar erro")
	}
}

func TestProximosAniversariosDemo(t *testing.T) {
	lista := proximosAniversarios(dadosDemo().Contatos, refDemo, 30)
	if len(lista) != 4 { // Cida, Rafael, Beatriz, Carlos (10/01 = 26 dias)
		t.Fatalf("esperava 4, veio %d: %+v", len(lista), lista)
	}
	if lista[0].Nome != "Dona Cida" || lista[0].EmDias != 0 || lista[0].FazAnos != 70 {
		t.Fatalf("primeiro errado: %+v", lista[0])
	}
	for _, a := range lista {
		if a.Enviado {
			t.Fatal("nada pode constar como enviado")
		}
		if a.Sugestao == "" {
			t.Fatal("sugestão vazia")
		}
	}
}

func TestSugestaoPorRelacao(t *testing.T) {
	mae := sugestaoMensagem(Contato{Nome: "Dona Cida", Relacao: "mãe"}, 70)
	if !strings.Contains(mae, "70 anos") || !strings.Contains(mae, "Dona") {
		t.Fatalf("sugestão mãe: %q", mae)
	}
	amigo := sugestaoMensagem(Contato{Nome: "Rafael Souza", Relacao: "amigo",
		Interesse: "uma partida de futebol"}, 30)
	if !strings.Contains(amigo, "Rafael") || !strings.Contains(amigo, "futebol") {
		t.Fatalf("sugestão amigo: %q", amigo)
	}
}

func TestEncontrosEConflitos(t *testing.T) {
	plano := planejarEncontros(dadosDemo().Encontros, refDemo)
	if len(plano.Proximos) != 4 { // passado fora
		t.Fatalf("próximos=%d", len(plano.Proximos))
	}
	if len(plano.Conflitos) != 1 || !strings.Contains(plano.Conflitos[0], "2026-12-20") {
		t.Fatalf("conflitos=%v", plano.Conflitos)
	}
}

func TestSemContato(t *testing.T) {
	lista := semContatoHaMuito(dadosDemo().Contatos, refDemo, 60)
	if len(lista) != 2 || !strings.Contains(lista[0], "Carlos") {
		t.Fatalf("lista=%v", lista)
	}
}

func TestDemoEGraficoDeterministicos(t *testing.T) {
	if demoTexto() != demoTexto() || graficoSVG() != graficoSVG() {
		t.Fatal("demo/gráfico devem ser determinísticos")
	}
	if !strings.Contains(demoTexto(), "HOJE!") ||
		!strings.Contains(demoTexto(), "nenhuma mensagem foi enviada") {
		t.Fatalf("demo inesperada:\n%s", demoTexto())
	}
	if !strings.HasPrefix(graficoSVG(), "<svg") {
		t.Fatal("gráfico não é SVG")
	}
}
