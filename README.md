# ARA 696 · Automações Sociais

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> **Aniversários, mensagens e encontros nunca esquecidos.** Família ARA 6xx · Automação & Integrações.

No centro da página, um **bolo de aniversário de três camadas com velas acesas** — clique numa vela para apagar, clique de novo para reacender. Ao redor, **cartões de parabéns** levemente tortos, um para cada aniversário próximo, com a sugestão de mensagem pronta para você copiar e adaptar. **Nada é enviado a ninguém**: quem manda a mensagem é você, do seu jeito.

## O que faz

- **Aniversários próximos** (janela configurável, padrão 30 dias): próxima ocorrência, dias restantes, idade que a pessoa faz — aceita data completa (`1956-12-15`) ou só mês-dia (`12-25`); quem nasceu em 29/02 comemora em 28/02 nos anos não bissextos.
- **Sugestões de mensagem** por relação (mãe/pai, amigo/a, colega…), com toque extra em aniversários redondos (30, 70…) e convite ligado ao interesse da pessoa. Sempre marcadas como sugestão, `enviado: false`.
- **Planejamento de encontros**: próximos eventos ordenados e **conflitos** apontados (dois encontros no mesmo dia).
- **"Faz tempo que você não fala com…"**: quem está há mais de 60 dias sem contato, para um "oi" antes que vire esquecimento.

## Exemplo conferido (demo determinística, referência 2026-12-15)

```text
$ ./bin/ara696 demo
ARA 696 · Automações Sociais — referência 2026-12-15

🎂 Aniversários nos próximos 30 dias:
  2026-12-15 — Dona Cida (HOJE! 🎉, faz 70 anos)
    sugestão (nada é enviado): Feliz aniversário, Dona! 🎂 Obrigado por tudo, sempre. 70 anos merece comemoração em dobro! Que tal comemorarmos com um almoço em família em breve?
  2026-12-18 — Rafael Souza (em 3 dias, faz 30 anos)
  2026-12-25 — Beatriz Lima (em 10 dias)
  2027-01-10 — Carlos do Trabalho (em 26 dias, faz 39 anos)
...
⚠️ Conflitos de agenda:
  2026-12-20: 2 encontros no mesmo dia (Churrasco do Rafael + Confraternização do trabalho)

💬 Faz tempo que você não fala com:
  Carlos do Trabalho — sem contato há 117 dias — que tal um "oi"?
  Rafael Souza — sem contato há 105 dias — que tal um "oi"?

Tudo local: nenhuma mensagem foi enviada a ninguém.
```

![print do bolo com cartões](assets/print.png)

![gráfico de aniversários por mês](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (só biblioteca padrão, zero dependências).

```bash
./bin/ara696 demo                            # demo offline
./bin/ara696 agenda exemplo/contatos.json    # sua agenda social
./bin/ara696 grafico assets/grafico.svg      # gráfico determinístico
./bin/ara696 serve                           # http://127.0.0.1:6960
make check                                   # testes + diff do gráfico
```

Formato de entrada: veja [`exemplo/contatos.json`](exemplo/contatos.json) — chaves `contatos` e `encontros`.

## API local (127.0.0.1:6960)

| Rota | Descrição |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara696","porta":6960}` |
| `GET /api/demo` | aniversários, encontros, sem-contato e texto da demo |
| `POST /api/agenda` | `{"dados":{...}}` (ou os dados direto) → mesmo resumo com seus contatos |

## Testes

```bash
go vet ./... && go test ./... -count=1
```

Cobrem próxima ocorrência (hoje, ano que vem, sem ano, 29/02), sugestões por relação, conflitos de encontros, sem-contato, determinismo e o servidor (health, demo, página, POST).

## Privacidade

100% local e privado: servidor só em `127.0.0.1:6960`, sem rede externa, sem CDN, sem telemetria. Seus contatos e datas ficam na sua máquina, e nenhuma mensagem sai daqui.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
