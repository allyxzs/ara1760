# ARA 1760 — Planejador de Jiu-Jitsu Brasileiro

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1760 logo">

> Posições, guardas e um plano de jogo num tatame só.

## O que faz

Monta o plano de jogo de uma sessão de BJJ por faixa (1 branca – 5 preta), minutos, guarda preferida (fechada, aberta, meia ou borboleta) e objetivo (raspagens, finalizações, fugas ou controle). Um catálogo de 22 posições traz faixa mínima, minutos de drill e nota de controle; o plano parte da sua guarda, garante sempre ao menos duas fugas e encadeia posições do objetivo e da guarda dentro do tempo, entre aquecimento de movimento e respiração final. O herói mapeia a cadeia como nós numerados no tatame.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (offline, determinística)

```console
$ ./bin/ara1760 demo
ARA 1760 Brazilian Jiu-Jitsu Planner | positions=9 | minutes_used=60 | escapes=3 | chain_score=64
 1. pos_warmup_movement          5 min
 2. pos_closed_guard             8 min
 3. pos_guard_retention          6 min
 4. pos_bridge_escape            5 min
 5. pos_hip_bump_sweep           5 min
 6. pos_scissor_sweep            6 min
 7. pos_butterfly_sweep          6 min
 8. pos_old_school_sweep         6 min
 9. pos_triangle                 6 min
10. pos_hip_escape               5 min
11. pos_breathing                2 min
note: note_tap
note: note_hygiene
```

## Como rodar

```console
./bin/ara1760 serve        # http://127.0.0.1:17600
./bin/ara1760 plan exemplo/bjj.json
./bin/ara1760 grafico assets/grafico.svg
make check
```

Só local: o servidor escuta em `127.0.0.1:17600`. Sem rede, sem telemetria, sem dependências — só a biblioteca padrão de Go. A interface web é trilíngue completa (seletor EN/PT/ES, preferência salva no navegador, inglês padrão).

## API

`GET /api/health` → `{"ok":true,"agente":"ara1760","porta":17600}` · `GET /api/demo` · `POST /api/plan` com o JSON de exemplo.

## Testes

`make check` roda a suíte de testes (incluindo cobertura trilíngue de UI/READMEs), regenera o gráfico e confere byte a byte, e roda a demo e o comando principal no exemplo incluído.

## Privacidade

Tudo roda na sua máquina. Seus dados nunca saem de `127.0.0.1`; a única preferência guardada é o idioma da interface no localStorage.

## Limites honestos

Um planejador não sente pressão, timing nem a intenção do parceiro, e as notas são heurísticas didáticas. Treine com instrutor qualificado, bata cedo, respeite a higiene e nunca force finalizações — é ajuda de planejamento, não orientação médica nem de treinador.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
