package main

import (
	"fmt"
	"strings"
)

// graficoSVG: aniversários da demo por mês, determinístico byte a byte.
func graficoSVG() string {
	meses := []string{"jan", "fev", "mar", "abr", "mai", "jun",
		"jul", "ago", "set", "out", "nov", "dez"}
	contagem := make([]int, 12)
	for _, c := range dadosDemo().Contatos {
		prox, _, err := proximaOcorrencia(c.Aniversario, refDemo)
		if err == nil {
			contagem[int(prox.Month())-1]++
		}
	}
	topo := 1
	for _, v := range contagem {
		if v > topo {
			topo = v
		}
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="680" height="340" viewBox="0 0 680 340">` + "\n")
	b.WriteString(`<rect width="680" height="340" fill="#fdf3e3"/>` + "\n")
	b.WriteString(`<text x="32" y="44" font-family="Georgia,serif" font-size="23" fill="#5b3a1e">ARA 696 · aniversários por mês (demo)</text>` + "\n")
	cores := []string{"#c94f6d", "#e07b39", "#d9a62b", "#3e9c5f", "#2e7fb8", "#6b5b95"}
	for i, mes := range meses {
		x := 44 + i*52
		altura := 180 * contagem[i] / topo
		y := 270 - altura
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="34" height="%d" rx="5" fill="%s"/>`+"\n",
			x, y, altura, cores[i%len(cores)])
		if contagem[i] > 0 {
			// velinha acesa sobre a barra
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="6" height="18" fill="#fff7e0"/>`+"\n", x+14, y-18)
			fmt.Fprintf(&b, `<ellipse cx="%d" cy="%d" rx="5" ry="8" fill="#f2b13c"/>`+"\n", x+17, y-26)
			fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="Georgia,serif" font-size="15" fill="#5b3a1e">%d</text>`+"\n",
				x+11, y-40, contagem[i])
		}
		fmt.Fprintf(&b, `<text x="%d" y="294" font-family="Georgia,serif" font-size="14" fill="#5b3a1e">%s</text>`+"\n", x+4, mes)
	}
	b.WriteString(`<text x="32" y="326" font-family="Georgia,serif" font-size="13" fill="#9a7a55">referência fixa: 2026-12-15 · nada é enviado a ninguém</text></svg>` + "\n")
	return b.String()
}
