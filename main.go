package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

const versao = "1.0.0"

const ajuda = `ARA 696 · Automações Sociais
uso:
  ara696 demo                          demo determinística offline
  ara696 agenda exemplo/contatos.json  aniversários, encontros e sugestões
  ara696 grafico [arquivo.svg]         gráfico determinístico
  ara696 serve                         bolo em 127.0.0.1:6960
  ara696 --version`

func main() {
	args := os.Args[1:]
	comando := ""
	if len(args) > 0 {
		comando = args[0]
	}
	switch comando {
	case "", "-h", "--help", "ajuda":
		fmt.Println(ajuda)
	case "--version":
		fmt.Println("ara696", versao)
	case "demo":
		fmt.Println(demoTexto())
	case "agenda":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "uso: ara696 agenda <arquivo.json>")
			os.Exit(2)
		}
		bruto, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro ao ler:", err)
			os.Exit(2)
		}
		var dados Dados
		if err := json.Unmarshal(bruto, &dados); err != nil {
			fmt.Fprintln(os.Stderr, "JSON inválido:", err)
			os.Exit(2)
		}
		fmt.Println(relatorio(dados, refDemo))
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "erro ao escrever:", err)
			os.Exit(2)
		}
		fmt.Println("gráfico escrito em", destino)
	case "serve":
		servir()
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n%s\n", comando, ajuda)
		os.Exit(2)
	}
}

func escreverJSON(w http.ResponseWriter, codigo int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	_ = json.NewEncoder(w).Encode(valor)
}

func resumoJSON(d Dados) map[string]any {
	return map[string]any{
		"referencia":   refDemo.Format("2006-01-02"),
		"aniversarios": proximosAniversarios(d.Contatos, refDemo, 30),
		"encontros":    planejarEncontros(d.Encontros, refDemo),
		"sem_contato":  semContatoHaMuito(d.Contatos, refDemo, 60),
		"texto":        relatorio(d, refDemo),
	}
}

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, 200, map[string]any{"ok": true, "agente": "ara696", "porta": porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, 200, resumoJSON(dadosDemo()))
	})
	mux.HandleFunc("/api/agenda", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			escreverJSON(w, 405, map[string]any{"erro": "use POST"})
			return
		}
		var corpo struct {
			Dados        *Dados `json:"dados"`
			DadosDiretos Dados
		}
		// aceita {"dados": {...}} ou os dados direto no corpo
		var bruto json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&bruto); err != nil {
			escreverJSON(w, 400, map[string]any{"erro": "JSON inválido"})
			return
		}
		_ = json.Unmarshal(bruto, &corpo)
		dados := corpo.DadosDiretos
		if corpo.Dados != nil {
			dados = *corpo.Dados
		} else {
			_ = json.Unmarshal(bruto, &dados)
		}
		escreverJSON(w, 200, resumoJSON(dados))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/index.html" {
			escreverJSON(w, 404, map[string]any{"erro": "não encontrado"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(pagina))
	})
	return mux
}

func servir() {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 696 em http://%s (Ctrl+C para parar)\n", endereco)
	if err := http.ListenAndServe(endereco, novoMux()); err != nil {
		fmt.Fprintln(os.Stderr, "erro no servidor:", err)
		os.Exit(2)
	}
}
