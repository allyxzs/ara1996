# ara1996 · Breakfast and Brunch Planner

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Huevos, café, pan y tiempos para un brunch que llega todo a la vez.**

## Qué hace

Elige un menú (continental, desayuno cocido, panqueques, shakshuka, bowls de smoothie), invitados, huevos y café por invitado: el planificador totaliza huevos para cocinar y comprar (con margen), volumen y granos de café, jugo, pan, fruta, minutos de preparación y tandas en sartén.

## Demo (determinista, sin conexión)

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

Gráfico generado por la propia herramienta (`./bin/ara1996 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```bash
./bin/ara1996 serve        # http://127.0.0.1:19960
./bin/ara1996 --version
make check
```

Luego abre la dirección impresa (solo 127.0.0.1). La interfaz es trilingüe: inglés por defecto, con selector PT/ES y preferencia guardada.

## API local

| Endpoint | Descripción |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1996","porta":19960}` |
| `GET /api/demo` | resultado determinista de la demo |
| `POST /api/brunch` | cálculo principal, cuerpo JSON como `exemplo/brunch.json` |

## Pruebas

```bash
make check
```

Las pruebas cubren los cálculos del núcleo, la validación, el determinismo del gráfico, la página trilingüe (mismas claves i18n en EN/PT/ES) y los tres README.

## Privacidad

Local-first: escucha solo en 127.0.0.1, cero dependencias, sin CDN, sin telemetría, sin red externa.

## Límites honestos

Las porciones son promedios de planificación, no apetitos: ajusta a tus invitados y necesidades alimentarias. Cocina bien los huevos para quien necesita cuidado extra, refrigera las sobras pronto y no dejes huevos cocidos fuera más de 2 horas. No es consejo médico ni nutricional.

## Licencia

MIT © 2026 allyxzs. Parte de la familia ARA (19xx — Comida, Sabor y Orígenes).
