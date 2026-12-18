# ARA 1804 · Commute Cost Calculator

[English](README.md) · [Português](README.pt-BR.md) · **Español**

![ARA 1804 Commute Cost Calculator demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1804 logo" width="96" align="left">

**Seis formas de ir al trabajo, lado a lado — coste, tiempo, comodidad y CO₂ en columnas honestas.**

<br clear="left">

![ARA 1804 page](assets/print.png)

## Qué hace

- **Seis modos comparados** — coche, autobús, metro, bicicleta, a pie y VTC, cada uno con coste mensual y anual, minutos por trayecto, horas mensuales, comodidad (0–10) y CO₂ mensual.
- **Puntuación de valor (0–100)** — combina comodidad, coste mensual y tiempo de viaje para que la opción más barata y lenta no gane por defecto.
- **Ahorro frente al coche** — cada modo muestra cuánto guardas al mes frente a conducir, además de los destacados más barato, más rápido y mejor valor.
- **Página de columnas trilingüe** — interfaz completa en inglés, portugués y español, con la elección guardada en esta máquina.

## Demo

Demo determinista sin conexión (datos ficticios fijos). Ejecútala con:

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

Gráfico generado por la propia herramienta (comando `grafico`, determinista byte a byte):

![ARA 1804 chart](assets/grafico.svg)

## Cómo ejecutarlo

Cero dependencias — solo la biblioteca estándar de Go. La página sirve únicamente en `127.0.0.1:18040`:

```sh
./bin/ara1804 serve   # http://127.0.0.1:18040
```

CLI: `demo`, `compare exemplo/commute.json`, `grafico [ruta]`, `serve`, `--version`. La `demo` acepta `--lang en|pt|es` en el encabezado.

## API

`GET /api/health` → JSON de salud · `GET /api/demo` → resultado de la demo · `POST /api/compare` con cuerpo JSON como `exemplo/commute.json` → JSON de resultado.

## Pruebas

```sh
make check
```

Las pruebas cubren las matemáticas del dominio, la API HTTP y los tres idiomas (mismo conjunto de claves i18n en EN/PT/ES, selector de idioma, tres README enlazados).

## Privacidad

Todo se ejecuta en tu máquina. Sin cuenta, sin telemetría, sin red externa, sin CDN. La única preferencia guardada es el idioma, en el localStorage del navegador.

## Límites honestos

Límites honestos: tarifas, costes por kilómetro, velocidades y comodidad son estimaciones fijas de planificación en el código, no precios en vivo ni tráfico. Caminar aparece incluso en distancias largas para que veas el coste en tiempo. Revisa las tarifas locales y tus costes reales del coche antes de decidir.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
