# ARA 1760 — Planificador de Jiu-Jitsu Brasileño

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1760 logo">

> Posiciones, guardias y un plan de juego en un solo tatami.

## Qué hace

Arma el plan de juego de una sesión de BJJ por cinturón (1 blanco – 5 negro), minutos, guardia preferida (cerrada, abierta, media o mariposa) y objetivo (barridos, sumisiones, escapes o control). Un catálogo de 22 posiciones trae cinturón mínimo, minutos de drill y nota de control; el plan parte de tu guardia, garantiza siempre al menos dos escapes y encadena posiciones del objetivo y de la guardia dentro del tiempo, entre calentamiento de movimiento y respiración final. El héroe mapea la cadena como nodos numerados en el tatami.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (sin conexión, determinista)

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

## Cómo ejecutarlo

```console
./bin/ara1760 serve        # http://127.0.0.1:17600
./bin/ara1760 plan exemplo/bjj.json
./bin/ara1760 grafico assets/grafico.svg
make check
```

Solo local: el servidor escucha en `127.0.0.1:17600`. Sin red, sin telemetría, sin dependencias — solo la biblioteca estándar de Go. La interfaz web es trilingüe completa (selector EN/PT/ES, preferencia guardada en el navegador, inglés por defecto).

## API

`GET /api/health` → `{"ok":true,"agente":"ara1760","porta":17600}` · `GET /api/demo` · `POST /api/plan` con el JSON de ejemplo.

## Pruebas

`make check` ejecuta la suite de pruebas (incluida la cobertura trilingüe de UI/README), regenera el gráfico y lo compara byte a byte, y ejecuta la demo y el comando principal con el ejemplo incluido.

## Privacidad

Todo corre en tu máquina. Tus datos nunca salen de `127.0.0.1`; la única preferencia guardada es el idioma de la interfaz en localStorage.

## Límites honestos

Un planificador no siente la presión, el timing ni la intención del compañero, y las notas son heurísticas didácticas. Entrena con un instructor cualificado, toca temprano, respeta la higiene y nunca fuerces sumisiones — es ayuda de planificación, no consejo médico ni de entrenador.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
