## Scrapper (Go)

Pequeño scrapper concurrente en Go que lee una lista de URLs, descarga su HTML, extrae el `<title>` y todos los enlaces `<a href="...">`, y escribe los resultados en un CSV.

### Objetivo y contexto

- **Dominio**: utilitario CLI de scraping ligero (IO‑bound).
- **Rol en el sistema**: herramienta standalone; recibe una lista de URLs (`urls.txt`) y produce `results.csv`.
- **Integraciones**: red (HTTP/HTTPS). No hay base de datos ni servicios externos adicionales.

### Estructura del proyecto

```
Scrapper/
  cmd/scrapper/main.go        # Orquestación: lectura de URLs, worker pool, CSV
  internal/fetcher/fetcher.go # HTTP client con timeout y validación de status
  internal/parser/parser.go   # Parseo HTML (goquery): título y enlaces
  internal/workerpool/...     # Pool de workers, canales jobs/results
  urls.txt                    # Entradas (una URL por línea)
```

### Arquitectura (vista de componentes)

```mermaid
graph TD
  A[CLI usuario] --> B[cmd/scrapper/main.go]
  B --> C[workerpool.Workerpool]
  C -->|jobs chan<- Job| D[Workers goroutines]
  D --> E[internal/fetcher.FetchURL]
  D --> F[internal/parser.ParseHTML]
  D -->|results chan<- Result| B
  B --> G[(results.csv)]

  subgraph Inputs/Outputs
    H[urls.txt]
    G
  end

  H --> B
```

### Flujo detallado (secuencia por URL)

```mermaid
sequenceDiagram
  autonumber
  participant U as Usuario
  participant M as main.go
  participant WP as Workerpool
  participant W as Worker[i]
  participant F as fetcher.FetchURL
  participant P as parser.ParseHTML
  participant CSV as results.csv

  U->>M: go run ./cmd/scrapper
  M->>M: readUrls() desde urls.txt
  M->>WP: iniciar N workers y canales jobs/results
  loop por cada URL
    M->>WP: jobs <- Job{URL}
  end
  WP->>W: Worker recibe Job
  W->>F: GET URL (timeout 10s)
  F-->>W: HTML o error
  alt HTML OK
    W->>P: ParseHTML(HTML)
    P-->>W: {Title, Links}
    W->>M: results <- Result{URL, Body, Err=nil}
  else error
    W->>M: (ver Notas de errores más abajo)
  end
  loop hasta consumir results
    M->>CSV: escribir fila {URL, Title, Links, Status}
  end
```

### Concurrencia y diseño del Worker Pool

- **Canales**: `jobs chan Job` para entradas y `results chan Result` para salidas.
- **Sincronización**: `sync.WaitGroup` para vida de workers.
- **Paralelismo**: `numWorkers` controla el grado de concurrencia (IO‑bound ⇒ puedes aumentar moderadamente).

### Manejo de errores y logging

- `fetcher.FetchURL`: timeout 10s; retorna error si status != 200 o si falla la lectura.
- `parser.ParseHTML`: retorna error ante HTML inválido.
- `workerpool`: loguea errores por worker.

Notas importantes del comportamiento actual:

- Cuando un worker falla en `FetchURL` o `ParseHTML`, hoy se hace `log.Printf(...)` y se `continue` sin enviar nada a `results`. Si alguna URL falla, el `main` espera igualmente `len(lines)` resultados y puede bloquearse.
- No se cierra explícitamente `results` ni se hace `wg.Wait()` antes de consumir resultados en `main`.

Recomendación para robustez (futuro refactor):

- Enviar siempre un `Result` por cada `Job` con `Err` poblado en caso de fallo. Así `main` puede consumir exactamente `len(lines)` resultados sin deadlock.
- Tras `wg.Wait()`, cerrar `results` desde el productor o administrar el conteo con precisión.
- Diferenciar mensajes de error: uno para usuario final (amigable) y otro para depuración (detallado) vía niveles de log.
- Añadir reintentos con backoff y respetar robots.txt/rate limiting.

### Rendimiento y consideraciones

- Este es un proceso IO‑bound. Aumentar `numWorkers` mejora throughput hasta topar límites de red/servidor.
- Evita saturar dominios: aplica rate‑limit por host si amplías el alcance.
- Costo de memoria bajo; `goquery` almacena el DOM por página procesada.

### Esquema de salida (CSV)

- Columnas: `URL`, `Title`, `Links`, `Status`.
- `Links`: valores separados por coma.
- `Status`: `ok` si no hubo error, `fail` si hubo error.

### Uso

1. Requisitos

- Go 1.23+

2. Preparar entradas

- Edita `urls.txt` en la raíz; una URL por línea.

3. Ejecutar

```bash
cd /Users/bue221/Documents/Test/Scrapper
go run ./cmd/scrapper
```

Salida: `results.csv` en el directorio actual de ejecución.

4. Compilar binario (opcional)

```bash
go build -o bin/scrapper ./cmd/scrapper
./bin/scrapper
```

5. Ajustar concurrencia

- Edita `numWorkers` en `cmd/scrapper/main.go`.

### Extensibilidad

- Para extraer más campos, amplía `parser.Result` y su llenado en `ParseHTML`.
- Mantén SRP: parsing en `parser`, red en `fetcher`, coordinación en `workerpool` y `main`.

### Buenas prácticas y principios aplicados

- **SOLID**: responsabilidades separadas por paquete; inversión de dependencias viable si abstraes `Fetcher`/`Parser` en interfaces.
- **DRY/KISS/YAGNI**: código conciso y sin duplicación innecesaria.
- **Testabilidad**: al extraer interfaces, podrás mockear `Fetcher` y probar `Worker`/`Parser` en aislamiento.

### Roadmap sugerido

- Enviar `Result` también en errores; esperar con `wg.Wait()` y cerrar `results` correctamente.
- Flags/vars: `--workers`, `--timeout`, `--out`.
- Rate limiting y respeto de `robots.txt`.
- Retries con backoff exponencial.
- Tests unitarios para `parser` y de integración con HTTP de pruebas.

### Convenciones de commits

- Formato: Conventional Commits (Commitizen‑friendly).
- Ejemplos:
  - `feat(scraper): add CLI flags for workers and timeout`
  - `fix(workerpool): always emit result on error to avoid deadlock`

### Aviso legal

- Respeta términos de uso y **robots.txt** de los sitios. No sobrecargues servidores ni ignores restricciones.
