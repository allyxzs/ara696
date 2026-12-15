// ARA 696 · Automações Sociais — aniversários, mensagens e encontros
// nunca esquecidos. Tudo local: sugestões de mensagem são só texto,
// nada é enviado a ninguém.
package main

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

const porta = 6960

// Referência fixa da demo.
var refDemo = time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)

type Contato struct {
	Nome          string `json:"nome"`
	Aniversario   string `json:"aniversario"` // "1990-03-04" ou "03-04"
	Relacao       string `json:"relacao"`
	Interesse     string `json:"interesse"`
	UltimoContato string `json:"ultimo_contato"` // "2026-11-02", opcional
}

type Encontro struct {
	Titulo        string   `json:"titulo"`
	Data          string   `json:"data"` // "2026-12-20"
	Participantes []string `json:"participantes"`
	Local         string   `json:"local"`
}

type Dados struct {
	Contatos  []Contato  `json:"contatos"`
	Encontros []Encontro `json:"encontros"`
}

type AniversarioProximo struct {
	Nome     string `json:"nome"`
	Data     string `json:"data"` // próxima ocorrência
	EmDias   int    `json:"em_dias"`
	FazAnos  int    `json:"faz_anos,omitempty"` // 0 se ano desconhecido
	Relacao  string `json:"relacao"`
	Sugestao string `json:"sugestao_mensagem"`
	Enviado  bool   `json:"enviado"` // sempre false: nada é enviado
}

// proximaOcorrencia calcula o próximo aniversário a partir de ref.
// 29/02 em ano não bissexto cai para 28/02.
func proximaOcorrencia(aniversario string, ref time.Time) (time.Time, int, error) {
	partes := strings.Split(aniversario, "-")
	var anoNasc, mes, dia int
	switch len(partes) {
	case 3:
		if _, err := fmt.Sscanf(aniversario, "%d-%d-%d", &anoNasc, &mes, &dia); err != nil {
			return time.Time{}, 0, fmt.Errorf("aniversário inválido: %q", aniversario)
		}
	case 2:
		if _, err := fmt.Sscanf(aniversario, "%d-%d", &mes, &dia); err != nil {
			return time.Time{}, 0, fmt.Errorf("aniversário inválido: %q", aniversario)
		}
	default:
		return time.Time{}, 0, fmt.Errorf("aniversário inválido: %q", aniversario)
	}
	if mes < 1 || mes > 12 || dia < 1 || dia > 31 {
		return time.Time{}, 0, fmt.Errorf("aniversário inválido: %q", aniversario)
	}
	ocorrencia := func(ano int) time.Time {
		d := dia
		if mes == 2 && dia == 29 && !anoBissexto(ano) {
			d = 28
		}
		return time.Date(ano, time.Month(mes), d, 0, 0, 0, 0, time.UTC)
	}
	prox := ocorrencia(ref.Year())
	if prox.Before(ref) {
		prox = ocorrencia(ref.Year() + 1)
	}
	fazAnos := 0
	if anoNasc > 0 {
		fazAnos = prox.Year() - anoNasc
	}
	return prox, fazAnos, nil
}

func anoBissexto(ano int) bool {
	return ano%4 == 0 && (ano%100 != 0 || ano%400 == 0)
}

func primeiroNome(nome string) string {
	if campos := strings.Fields(nome); len(campos) > 0 {
		return campos[0]
	}
	return nome
}

// sugestaoMensagem monta um texto de parabéns determinístico.
// É só sugestão para você copiar e adaptar — nada é enviado.
func sugestaoMensagem(c Contato, fazAnos int) string {
	nome := primeiroNome(c.Nome)
	var abertura string
	switch strings.ToLower(c.Relacao) {
	case "mãe", "mae", "pai":
		abertura = fmt.Sprintf("Feliz aniversário, %s! 🎂 Obrigado por tudo, sempre.", nome)
	case "amigo", "amiga":
		abertura = fmt.Sprintf("Parabéns, %s! 🎉 Que seu ano seja tão bom quanto nossas conversas.", nome)
	case "colega", "trabalho":
		abertura = fmt.Sprintf("Feliz aniversário, %s! 🎈 Tudo de bom no novo ciclo.", nome)
	default:
		abertura = fmt.Sprintf("Feliz aniversário, %s! 🎂 Muitas felicidades!", nome)
	}
	if fazAnos > 0 && fazAnos%10 == 0 {
		abertura += fmt.Sprintf(" %d anos merece comemoração em dobro!", fazAnos)
	}
	if c.Interesse != "" {
		abertura += fmt.Sprintf(" Que tal comemorarmos com %s em breve?", c.Interesse)
	}
	return abertura
}

// proximosAniversarios lista aniversários nos próximos `dias` dias.
func proximosAniversarios(contatos []Contato, ref time.Time, dias int) []AniversarioProximo {
	var lista []AniversarioProximo
	for _, c := range contatos {
		prox, fazAnos, err := proximaOcorrencia(c.Aniversario, ref)
		if err != nil {
			continue
		}
		emDias := int(prox.Sub(ref).Hours() / 24)
		if emDias > dias {
			continue
		}
		lista = append(lista, AniversarioProximo{
			Nome: c.Nome, Data: prox.Format("2006-01-02"), EmDias: emDias,
			FazAnos: fazAnos, Relacao: c.Relacao,
			Sugestao: sugestaoMensagem(c, fazAnos), Enviado: false,
		})
	}
	sort.Slice(lista, func(i, j int) bool {
		if lista[i].EmDias != lista[j].EmDias {
			return lista[i].EmDias < lista[j].EmDias
		}
		return lista[i].Nome < lista[j].Nome
	})
	return lista
}

type PlanoEncontros struct {
	Proximos  []Encontro `json:"proximos"`
	Conflitos []string   `json:"conflitos"`
}

// planejarEncontros ordena encontros futuros e aponta dias com 2+ eventos.
func planejarEncontros(encontros []Encontro, ref time.Time) PlanoEncontros {
	var futuros []Encontro
	porDia := map[string][]string{}
	for _, e := range encontros {
		data, err := time.Parse("2006-01-02", e.Data)
		if err != nil || data.Before(ref) {
			continue
		}
		futuros = append(futuros, e)
		porDia[e.Data] = append(porDia[e.Data], e.Titulo)
	}
	sort.Slice(futuros, func(i, j int) bool { return futuros[i].Data < futuros[j].Data })
	var conflitos []string
	for dia, titulos := range porDia {
		if len(titulos) > 1 {
			sort.Strings(titulos)
			conflitos = append(conflitos,
				fmt.Sprintf("%s: %d encontros no mesmo dia (%s)",
					dia, len(titulos), strings.Join(titulos, " + ")))
		}
	}
	sort.Strings(conflitos)
	return PlanoEncontros{Proximos: futuros, Conflitos: conflitos}
}

// semContatoHaMuito lista quem não recebe um "oi" há mais de `dias` dias.
func semContatoHaMuito(contatos []Contato, ref time.Time, dias int) []string {
	type item struct {
		nome string
		dias int
	}
	var itens []item
	for _, c := range contatos {
		if c.UltimoContato == "" {
			continue
		}
		ultimo, err := time.Parse("2006-01-02", c.UltimoContato)
		if err != nil {
			continue
		}
		passados := int(ref.Sub(ultimo).Hours() / 24)
		if passados > dias {
			itens = append(itens, item{c.Nome, passados})
		}
	}
	sort.Slice(itens, func(i, j int) bool { return itens[i].dias > itens[j].dias })
	var saida []string
	for _, it := range itens {
		saida = append(saida, fmt.Sprintf("%s — sem contato há %d dias", it.nome, it.dias))
	}
	return saida
}

func dadosDemo() Dados {
	return Dados{
		Contatos: []Contato{
			{Nome: "Dona Cida", Aniversario: "1956-12-15", Relacao: "mãe",
				Interesse: "um almoço em família", UltimoContato: "2026-12-14"},
			{Nome: "Rafael Souza", Aniversario: "1996-12-18", Relacao: "amigo",
				Interesse: "uma partida de futebol", UltimoContato: "2026-09-01"},
			{Nome: "Beatriz Lima", Aniversario: "12-25", Relacao: "amiga",
				Interesse: "um café", UltimoContato: "2026-12-01"},
			{Nome: "Carlos do Trabalho", Aniversario: "1988-01-10", Relacao: "colega",
				UltimoContato: "2026-08-20"},
			{Nome: "Tia Marta", Aniversario: "1960-02-29", Relacao: "família",
				Interesse: "um bolo de cenoura", UltimoContato: "2026-11-30"},
		},
		Encontros: []Encontro{
			{Titulo: "Almoço de aniversário da Dona Cida", Data: "2026-12-15",
				Participantes: []string{"Dona Cida", "Tia Marta"}, Local: "casa da mãe"},
			{Titulo: "Churrasco do Rafael", Data: "2026-12-20",
				Participantes: []string{"Rafael Souza", "Beatriz Lima"}, Local: "sítio"},
			{Titulo: "Confraternização do trabalho", Data: "2026-12-20",
				Participantes: []string{"Carlos do Trabalho"}, Local: "escritório"},
			{Titulo: "Café com a Beatriz", Data: "2026-12-27",
				Participantes: []string{"Beatriz Lima"}, Local: "padaria da esquina"},
			{Titulo: "Encontro passado", Data: "2026-12-01",
				Participantes: []string{"Rafael Souza"}, Local: "—"},
		},
	}
}

func relatorio(d Dados, ref time.Time) string {
	var b strings.Builder
	fmt.Fprintf(&b, "ARA 696 · Automações Sociais — referência %s\n\n", ref.Format("2006-01-02"))
	b.WriteString("🎂 Aniversários nos próximos 30 dias:\n")
	aniversarios := proximosAniversarios(d.Contatos, ref, 30)
	if len(aniversarios) == 0 {
		b.WriteString("  nenhum.\n")
	}
	for _, a := range aniversarios {
		quando := fmt.Sprintf("em %d dias", a.EmDias)
		if a.EmDias == 0 {
			quando = "HOJE! 🎉"
		} else if a.EmDias == 1 {
			quando = "amanhã"
		}
		idade := ""
		if a.FazAnos > 0 {
			idade = fmt.Sprintf(", faz %d anos", a.FazAnos)
		}
		fmt.Fprintf(&b, "  %s — %s (%s%s)\n", a.Data, a.Nome, quando, idade)
		fmt.Fprintf(&b, "    sugestão (nada é enviado): %s\n", a.Sugestao)
	}
	plano := planejarEncontros(d.Encontros, ref)
	b.WriteString("\n📅 Próximos encontros:\n")
	for _, e := range plano.Proximos {
		fmt.Fprintf(&b, "  %s — %s (%s) com %s\n", e.Data, e.Titulo, e.Local,
			strings.Join(e.Participantes, ", "))
	}
	if len(plano.Conflitos) > 0 {
		b.WriteString("\n⚠️ Conflitos de agenda:\n")
		for _, c := range plano.Conflitos {
			fmt.Fprintf(&b, "  %s\n", c)
		}
	}
	if esquecidos := semContatoHaMuito(d.Contatos, ref, 60); len(esquecidos) > 0 {
		b.WriteString("\n💬 Faz tempo que você não fala com:\n")
		for _, s := range esquecidos {
			fmt.Fprintf(&b, "  %s — que tal um \"oi\"?\n", s)
		}
	}
	b.WriteString("\nTudo local: nenhuma mensagem foi enviada a ninguém.")
	return b.String()
}

func demoTexto() string { return relatorio(dadosDemo(), refDemo) }
