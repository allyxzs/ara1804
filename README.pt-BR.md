# ARA 1804 · Commute Cost Calculator

[English](README.md) · **Português** · [Español](README.es.md)

![ARA 1804 Commute Cost Calculator demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1804 logo" width="96" align="left">

**Seis jeitos de ir ao trabalho, lado a lado — custo, tempo, conforto e CO₂ em colunas honestas.**

<br clear="left">

![ARA 1804 page](assets/print.png)

## O que faz

- **Seis modos comparados** — carro, ônibus, metrô, bicicleta, a pé e aplicativo, cada um com custo mensal e anual, minutos por trecho, horas mensais, conforto (0–10) e CO₂ mensal.
- **Pontuação de valor (0–100)** — mistura conforto, custo mensal e tempo de viagem para a opção mais barata e lenta não vencer por padrão.
- **Economia vs carro** — cada modo mostra quanto você guarda por mês em relação a dirigir, além dos destaques mais barato, mais rápido e melhor valor.
- **Página de colunas trilíngue** — interface completa em inglês, português e espanhol, com a escolha salva nesta máquina.

## Demo

Demo determinística offline (dados fictícios fixos). Rode com:

```sh
./bin/ara1804 demo
```

```text
ARA 1804 Commute Cost Calculator — demo (12 km, 22 days/month)
car        $  466.40/month   25.5 min one-way  comfort 9/10  score 63
bus        $  198.00/month   47.0 min one-way  comfort 6/10  score 55
metro      $  220.00/month   23.9 min one-way  comfort 7/10  score 81
bike       $   26.40/month   47.0 min one-way  comfort 5/10  score 68
walk       $    0.00/month  144.0 min one-way  comfort 4/10  score 55
rideshare  $ 1161.60/month   28.0 min one-way  comfort 8/10  score 0
cheapest=walk fastest=metro best_value=metro
```

Gráfico gerado pela própria ferramenta (comando `grafico`, determinístico byte a byte):

![ARA 1804 chart](assets/grafico.svg)

## Como rodar

Zero dependências — só a biblioteca padrão de Go. A página serve apenas em `127.0.0.1:18040`:

```sh
./bin/ara1804 serve   # http://127.0.0.1:18040
```

CLI: `demo`, `compare exemplo/commute.json`, `grafico [caminho]`, `serve`, `--version`. A `demo` aceita `--lang en|pt|es` no cabeçalho.

## API

`GET /api/health` → JSON de saúde · `GET /api/demo` → resultado da demo · `POST /api/compare` com corpo JSON como `exemplo/commute.json` → JSON de resultado.

## Testes

```sh
make check
```

Os testes cobrem a matemática do domínio, a API HTTP e os três idiomas (mesmo conjunto de chaves i18n em EN/PT/ES, seletor de idioma, três READMEs linkados).

## Privacidade

Tudo roda na sua máquina. Sem conta, sem telemetria, sem rede externa, sem CDN. A única preferência salva é o idioma, no localStorage do navegador.

## Limites honestos

Limites honestos: tarifas, custos por quilômetro, velocidades e conforto são estimativas fixas de planejamento no código, não preços ao vivo nem trânsito. Caminhar aparece mesmo em distâncias longas para você ver o custo em tempo. Confira as tarifas locais e seus custos reais do carro antes de decidir.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
