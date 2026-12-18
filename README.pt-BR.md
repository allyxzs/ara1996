# ara1996 · Breakfast and Brunch Planner

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Ovos, café, pão e tempos para um brunch que chega todo de uma vez.**

## O que faz

Escolha um cardápio (continental, café reforçado, panquecas, shakshuka, bowls de smoothie), convidados, ovos e café por convidado: o planejador totaliza ovos para cozinhar e comprar (com margem), volume e grãos de café, suco, pão, fruta, minutos de preparo e levas na frigideira.

## Demo (determinística, offline)

```bash
./bin/ara1996 demo
./bin/ara1996 brunch exemplo/brunch.json
```

```json
{
  "menu": "cooked_breakfast",
  "guests": 6,
  "eggs_total": 12,
  "eggs_to_buy": 14,
  "coffee_ml": 2160,
  "coffee_beans_g": 129.6,
  "juice_ml": 900,
  "bread_slices": 9,
  "fruit_g": 480,
  "prep_min": 33,
  "pan_batches": 2,
  "warnings": [
    "egg_safety"
  ]
}
```

![Screenshot](assets/print.png)

Gráfico gerado pela própria ferramenta (`./bin/ara1996 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Como rodar

```bash
./bin/ara1996 serve        # http://127.0.0.1:19960
./bin/ara1996 --version
make check
```

Depois abra o endereço impresso (só 127.0.0.1). A interface é trilíngue: inglês padrão, com seletor PT/ES e preferência salva.

## API local

| Endpoint | Descrição |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1996","porta":19960}` |
| `GET /api/demo` | resultado determinístico da demo |
| `POST /api/brunch` | cálculo principal, corpo JSON como `exemplo/brunch.json` |

## Testes

```bash
make check
```

Os testes cobrem os cálculos do núcleo, validação, determinismo do gráfico, a página trilíngue (mesmas chaves i18n em EN/PT/ES) e os três READMEs.

## Privacidade

Local-first: escuta só em 127.0.0.1, zero dependências, sem CDN, sem telemetria, sem rede externa.

## Limites honestos

As porções são médias de planejamento, não apetites: ajuste aos seus convidados e necessidades alimentares. Cozinhe bem os ovos para quem precisa de cuidado extra, refrigere sobras logo e não deixe ovos cozidos fora por mais de 2 horas. Não é orientação médica ou nutricional.

## Licença

MIT © 2026 allyxzs. Parte da família ARA (19xx — Comida, Sabor & Origens).
