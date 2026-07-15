# Kaizen — Ciclo de auto-mejora con revisión para entornos agénticos

> **Nombre en clave provisional:** Kaizen (mejora continua). Cambiable.
> **Qué es en una línea:** un sistema personal que captura, clasifica y aplica mejoras a tu *harness* agéntico (permisos, instrucciones, skills, config de agentes) — un SkillOpt con humano en el loop, pero para todo el setup en vez de para un solo skill.
> **Qué NO es:** no es un sistema de memoria. No guarda eventos efímeros de código. Solo captura intenciones explícitas de mejora de *proceso y estructura*.

---

## 1. Motivación

Trabajando con agentes surgen constantemente fricciones: un subagente monta Docker + una base de datos sin pedir permiso, un agente salta a implementar antes de planear, una fase usa un modelo que no toca. En el momento en que pasa, estás en flow y **no quieres parar** a escribir una regla o reconfigurar nada — perderías el hilo de lo que estabas haciendo.

Kaizen resuelve exactamente ese hueco: te deja **capturar la fricción en caliente, sin fricción**, y **mejorar de forma deliberada más tarde**, cuando tengas la cabeza fría y el contexto completo. Separa el "me di cuenta de algo" del "arreglarlo bien".

Es la contraparte sana de la memoria automática que se rechazó en el análisis previo: aquella capturaba eventos irrelevantes de forma opaca; esta captura solo lo durable y de alto valor, y solo cuando tú lo señalas.

---

## 2. Principios de diseño (no negociables)

1. **Captura solo explícita.** Nada se guarda automáticamente. Dispara únicamente cuando el usuario señala una fricción o confirma que quiere registrar una mejora. Esta es la guardia contra el ruido.
2. **Captura el problema, no tu solución.** En caliente juzgas mal el mecanismo (estás frustrado, con contexto parcial). Se graba el hecho crudo — qué hizo el agente, qué querías en su lugar, el contexto — y **el mecanismo lo decide el triage**, no la captura.
3. **Enrutar al lever correcto, no todo a texto.** El error clásico de los sistemas de auto-mejora es meter todo como instrucción en el prompt. Kaizen sabe que una mejora puede resolverse mejor como *permiso*, como *instrucción en AGENTS.md*, como *skill*, o como *config de un agente*.
4. **Aplicación gateada por humano.** Capturar y clasificar es seguro. Aplicar cambios de permisos/config automáticamente no lo es. El triage **propone**; el humano **aprueba**; solo entonces se aplica.
5. **Todo cambio aplicado pasa por control de versiones.** Revisable y reversible. Es el gate de validación de SkillOpt, aplicado a config en vez de a un skill.md.
6. **Local-first.** SQLite local, scripts locales. Sin nube, sin auth, sin servicio persistente (ver §8).
7. **Las capturas nunca se commitean al repo de código.** Viven en la cola SQLite. Solo el diff *aprobado* toca tu proyecto y su git.

---

## 3. Arquitectura: tres etapas

```
   [ CAPTURA ]          [ TRIAGE ]              [ APLICACIÓN ]
  en caliente   ──►   diferido, clasifica  ──►   gateada por humano
  (skill+script)      y propone mecanismo        (diff aprobado → VCS)
        │                    │                          │
        └──────────► SQLite (cola de mejoras) ◄─────────┘
```

### 3.1 Captura
Ocurre en mitad del trabajo. El usuario suelta algo como *"esto quiero mejorarlo para la próxima"* (no requiere estar frustrado; basta la intención). El **skill Kaizen** invoca `kaizen capture`, subcomando de un CLI instalado globalmente, que escribe una entrada cruda en la SQLite con estado `pendiente`. Cero decisión de mecanismo aquí. Rápido y sin salir del flujo.

### 3.2 Triage (revisión / clasificación / enrutado)
En otro momento, a demanda, el usuario ejecuta un **comando de revisión** que invoca a un **agente de triage**. Por cada entrada pendiente, el agente:
- valora importancia y urgencia,
- comprueba si ya está resuelta o se parece a algo previo (ver §6, retrieval/dedup),
- **decide qué mecanismo le corresponde** (ver §5, tabla de levers),
- y produce una **propuesta**: mecanismo + el diff exacto + qué agentes/archivos afecta + por qué.

Antes de que una propuesta pueda avanzar, varios agentes especializados la evalúan desde perspectivas distintas (beneficio esperado, evidencia, compatibilidad con el estado actual, alcance, riesgo, reversibilidad y confianza). Un evaluador agrega los resultados en una **scorecard explicable**: cada dimensión conserva su puntuación y justificación; no se reduce la decisión a un número opaco.

El triage **no aplica nada**. Es donde vive la inteligencia del sistema, y es análogo al triage médico: clasifica y reparte al recurso adecuado, no opera.

### 3.3 Aplicación
Con la propuesta delante, el humano aprueba (o no). Al aprobar, el cambio se materializa como un diff real que **pasa por git**. La entrada en la cola cambia de estado a `aplicada`.

---

## 4. Ciclo de vida de una entrada

```
pendiente ──► triaged/propuesta ──► evaluada ──► aprobada ──► aplicada
                     │                  │
                     │                  └──► needs_revision ──► nueva propuesta / consulta al usuario
                     ├──► rechazada        (decisión explícita, con motivo → buffer de rechazados)
                     └──► superseded       (ya resuelta / duplicada de otra)
```

El **buffer de rechazados** (idea tomada de SkillOpt) evita que el triage vuelva a proponer lo mismo que ya se descartó. Una propuesta que no alcance la puntuación mínima **no se considera rechazada**: pasa a `needs_revision`, porque una versión corregida puede ser válida. `rechazada` queda reservado para decisiones explícitas de descarte.

---

## 5. Tabla de levers de OpenCode (el conocimiento del triage)

El agente de triage lleva esto en su prompt. Es lo que le permite enrutar bien en vez de meter todo como texto:

| Lever | Para qué | Naturaleza |
|---|---|---|
| **Permisos** (allow/ask/deny; por agente, por patrón de bash, por tool) | "¿se le permite HACER X, o pregunta primero?" — p. ej. Docker/DB pesados | *Enforced*, determinista |
| **AGENTS.md / archivos de instrucción** | convenciones durables, "siempre/nunca X" siempre relevantes | Guía, no enforcement |
| **Skill** | procedimiento voluminoso u ocasional; empaquetar un script | Cargado on-demand |
| **Config de agente/subagente** | acceso a tools por agente, modelo por agente, límite de iteraciones, prompt por agente | Estructural, por agente |
| **Orquestación / default_agent** | cambios mayores de estructura | Estructural, global |
| **Plugin del SDK de OpenCode** | comportamiento programático sobre eventos (OpenCode no tiene hooks estilo Claude Code; su extensibilidad programática vive en plugins) | Código |

Ejemplo de enrutado correcto (el caso Docker): *op peligrosa recurrente → permiso `ask` en `docker`/`docker-compose` para el agente builder y sus subagentes, NO para el planner*. Nota el **scope por agente**: no toca a todos por igual.

---

## 6. Retrieval / dedup contra historial

Antes de proponer, el triage consulta la SQLite para:
- ver si el cambio **ya fue ejecutado** (estado `aplicada`),
- detectar entradas **similares** a las ya resueltas o rechazadas (para no reimplementar ni chocar con decisiones previas),
- consultar **versiones anteriores** de un mismo lever (p. ej. cómo estaba un permiso antes).

**Fase temprana:** `kaizen search <query>` ofrece búsqueda por texto/tags y filtros estructurados sobre SQLite. Se prefiere FTS5 si no complica la distribución; en caso contrario, coincidencia textual simple es suficiente para empezar. La interfaz de búsqueda debe mantenerse estable y devolver IDs de entrada, independientemente del motor utilizado.

**Fase posterior (solo si el volumen lo justifica):** búsqueda semántica por embeddings locales o recuperación híbrida (keyword + semántica). Empezar por keywords no bloquea esta evolución siempre que se conserven el texto original, IDs estables y metadatos estructurados. La búsqueda exacta seguirá siendo útil como fallback incluso después de introducir embeddings. No se construye el grafo de dedup hasta que la revisión manual empiece a doler.

---

## 7. Modelo de datos (SQLite)

Esquema mínimo de la cola de mejoras (`improvements`):

| Campo | Tipo | Descripción |
|---|---|---|
| `id` | INTEGER PK | identificador |
| `created_at` | TEXT (ISO 8601) | cuándo se capturó |
| `observation` | TEXT | qué hizo el agente (hecho crudo) |
| `desired` | TEXT | qué querías en su lugar |
| `context` | TEXT | contexto libre o trigger que no encaje en los campos estructurados |
| `project` | TEXT NULL | proyecto donde se detectó; permite búsqueda transversal o filtrada |
| `agent` | TEXT NULL | agente implicado, si se conoce |
| `session` | TEXT NULL | sesión de origen, si está disponible |
| `tags` | TEXT NULL | etiquetas normalizadas para búsqueda temprana |
| `status` | TEXT | `pendiente` / `triaged` / `evaluada` / `needs_revision` / `aprobada` / `aplicada` / `rechazada` / `superseded` |
| `proposed_lever` | TEXT NULL | mecanismo propuesto por el triage |
| `proposed_diff` | TEXT NULL | diff exacto propuesto |
| `affected_agents` | TEXT NULL | scope: a qué agentes afecta |
| `rationale` | TEXT NULL | por qué ese mecanismo |
| `evaluation` | TEXT NULL | scorecard serializada: dimensiones, puntuaciones, justificaciones y evaluadores |
| `evaluation_score` | REAL NULL | puntuación agregada para filtrar; nunca sustituye la scorecard |
| `resolution_at` | TEXT NULL | cuándo se aplicó/rechazó |
| `superseded_by` | INTEGER NULL | id de la entrada que la resuelve, si aplica |

Tablas auxiliares posibles: `rejected_buffer` (motivos de rechazo) y `versions` (historial de un lever para el retrieval).

Ubicación de la DB: global y local al usuario. Se usa `KAIZEN_DB` como override, después `$XDG_DATA_HOME/kaizen/kaizen.db`, y como default `~/.local/share/kaizen/kaizen.db`. Cada entrada conserva su proyecto de origen para permitir consultas globales o filtradas. **No se commitea al repo de código.**

---

## 8. Decisiones técnicas

- **Lenguaje de la aplicación: Go.** Un binario único, sin runtime adicional, con arranque instantáneo y acceso robusto a SQLite. Salvedad: si algún día quieres que un agente *genere/reescriba* lógica sobre la marcha, esa parte puntual quizá convenga en un lenguaje que el modelo maneje con más soltura (JS/Python).
- **Build e instalación:** durante el desarrollo, `go install ./cmd/kaizen` instala normalmente el ejecutable en `~/go/bin/kaizen`. El ejecutable vive en `PATH`; no se duplica dentro de la skill. Si se distribuye, se compilan binarios por plataforma.
- **Un CLI con subcomandos:** Stage 1 expone `kaizen capture`, `kaizen list` y `kaizen search`. Fases posteriores pueden añadir `review`, `evaluate` y `apply` sin cambiar la integración base.
- **Skill, no MCP.** Captura y triage son locales, one-shot, sin auth ni servicio persistente → **skill + CLI**. MCP solo se justificaría si la DB pasara a ser un servicio compartido entre máquinas/personas. Para un log personal local, el skill gana.
  - La skill **Kaizen** indica cuándo capturar, listar o buscar e invoca el CLI instalado.
  - En fases posteriores, el comando de **triage** leerá la SQLite *y además* tu `opencode.json` / `AGENTS.md` actuales para proponer diffs con estado real.

---

## 9. Stages de implementación

El proyecto se construye en stages incrementales. Cada uno es funcional por sí solo y se apoya en el anterior. El **Stage 1 es lo único que se construye ahora**; los stages 2–4 replican el ciclo de auto-mejora de SkillOpt (reflexión → edición → validación), adaptado a un loop con humano en el loop.

### El ciclo de fondo (mapa mental para los stages 2–4)

SkillOpt organiza la mejora como un ciclo en espacio de texto. Kaizen lo reusa así:

```
   Stage 1              Stage 2               Stage 3                 Stage 4
  ┌────────┐          ┌─────────┐          ┌──────────┐           ┌───────────┐
  │CAPTURA │  ──────► │ CARGA + │  ──────► │ EDICIÓN +│  ──────►  │  CICLO Y  │
  │(datos) │          │ REFLEX. │          │ VALIDAC. │           │ CONVERG.  │
  └────────┘          └─────────┘          └──────────┘           └───────────┘
  recolección         analiza y            propone diff,          repite el loop,
  de "trayec-         clasifica →          compara vs             semi-auto para
  torias"             candidatos           versiones previas,     lo de bajo riesgo
  (SkillOpt:          (SkillOpt:           acepta si mejora       (SkillOpt:
   rollout)            reflect)             (SkillOpt: edit+validate) epochs)
```

---

### 🟢 Stage 1 — Captura (guardado) · *CONSTRUIR AHORA*

**Objetivo.** Registrar mejoras en caliente, sin fricción, sin decidir nada todavía. Es la capa de recolección de datos — el equivalente al *rollout* de SkillOpt, donde en vez de trayectorias automáticas recogemos fricciones señaladas por el humano.

**Qué se construye.**
- Un **skill Kaizen** (`kaizen`) con su `SKILL.md`.
- Un **CLI en Go** instalado como `kaizen`, cuyo subcomando `capture` inserta una entrada en SQLite con estado `pendiente`.
- El **esquema de la SQLite** (§7).
- Comandos mínimos `kaizen list` y `kaizen search <query>` para consultar lo capturado.

**Flujo.** Usuario suelta *"esto quiero mejorarlo"* → skill invoca `kaizen capture` → fila cruda en `improvements` (observación, qué querías, contexto, `status=pendiente`). Sin mecanismo, sin propuesta.

**Definición de hecho.**
- Puedo capturar una mejora en < 5 s sin salir del flujo de trabajo.
- La entrada persiste en la SQLite y nunca toca el git del proyecto.
- Existe un `kaizen list` mínimo para ver lo pendiente y búsqueda keyword por texto/tags, aunque el triage aún sea manual.
- Proyecto, agente y sesión se guardan como metadatos estructurados cuando estén disponibles, sin obligar al usuario a proporcionarlos.

**Mapeo SkillOpt:** *rollout / recolección de trayectorias.*

---

### 🟡 Stage 2 — Carga y reflexión (triage) · *SIGUIENTE*

**Objetivo.** Convertir las entradas crudas en **propuestas clasificadas**, sin aplicar nada. Es el *reflect* de SkillOpt: analizar lo recogido y generar candidatos de cambio ("gradiente textual").

**Qué se construye.**
- Un **comando de revisión** (`kaizen review`) que invoca a un **agente de triage**.
- El agente carga lo pendiente y responde preguntas tipo *"¿qué se pidió esta semana?"*, *"¿qué sigue sin implementar?"*.
- Por cada entrada: valora importancia, **enruta al lever correcto** (§5) y emite una **propuesta** (mecanismo + diff exacto + agentes afectados + rationale).
- Agentes especializados evalúan la propuesta por dimensiones y un evaluador persiste una scorecard explicable.
- Persiste la propuesta en la fila (`status=triaged`, `proposed_lever`, `proposed_diff`, …) y, tras evaluarla, guarda la scorecard y cambia a `status=evaluada`.

**Flujo.** `kaizen review` → agente lee `improvements` + tu `opencode.json`/`AGENTS.md` actuales → clasifica y propone (`triaged`) → evaluación especializada + scorecard (`evaluada`). **No aplica.**

**Definición de hecho.**
- El agente produce, por cada entrada pendiente, una propuesta con mecanismo justificado y scope por agente.
- Puedo filtrar por semana / por estado / por lever.
- Las propuestas quedan guardadas para revisarlas después.
- Cada propuesta evaluada conserva puntuaciones y justificaciones por dimensión, no solo una puntuación agregada.

**Mapeo SkillOpt:** *reflect (trayectorias → parches candidatos).*

---

### 🟠 Stage 3 — Edición y validación · *NÚCLEO CÍCLICO*

**Objetivo.** Aplicar una propuesta **solo tras compararla con el historial y pasar un gate**. Aquí vive el corazón de SkillOpt: *edit + validate* con aceptación condicional.

**Qué se construye.**
- **Retrieval / dedup** (§6): antes de proponer aplicar, comparar contra entradas `aplicadas` y `rechazadas`, y contra **versiones anteriores** del mismo lever, para no reimplementar ni chocar con decisiones previas.
- **Diff acotado** (estilo el "learning-rate textual" de SkillOpt: cambios pequeños, nada de reescrituras radicales).
- **Gate de puntuación**: la propuesta solo avanza si su scorecard alcanza el umbral configurado. Si no lo alcanza, pasa a `needs_revision` y vuelve al diseño o solicita criterio al usuario; no entra en el buffer de rechazados.
- **Gate de validación**: superado el umbral, el cambio se aprueba solo si (a) el humano lo confirma y (b) —cuando aplique— se prueba en un caso real y demuestra que mejora. Una puntuación alta nunca elimina la aprobación humana para levers de riesgo.
- **Aplicación vía git** + actualización de estado (`aplicada`) o registro en el **buffer de rechazados** con motivo.

**Flujo.** Propuesta `evaluada` → si no alcanza el umbral, `needs_revision` → nueva propuesta o consulta al usuario. Si lo alcanza: dedup vs historial → diff acotado → gate (humano ✔) → aplicar vía VCS → `aplicada`. Si el humano la descarta explícitamente → `rejected_buffer` (para no reproponerla).

**Definición de hecho.**
- Ninguna propuesta se aplica sin pasar por dedup + aprobación.
- Ninguna propuesta avanza al gate humano sin superar el umbral, y todo fallo conserva las razones de la scorecard para orientar la revisión.
- Todo cambio aplicado queda en git, reversible.
- Una propuesta rechazada no vuelve a aparecer como candidata.

**Mapeo SkillOpt:** *edit (parche acotado) + validate (gate de aceptación) + rejected buffer.*

---

### 🔮 Stage 4 — Ciclo y convergencia · *ASPIRACIONAL, CON CAUTELA*

**Objetivo.** Cerrar el loop y ejecutarlo de forma repetida, reduciendo supervisión **solo para levers de bajo riesgo**. Es el análogo a las *epochs / repeat-until-convergence* de SkillOpt.

**Qué se construye.**
- Ejecución periódica del ciclo Stage 2 → Stage 3.
- Para tipos de lever triviales y reversibles: aplicación semi-automática con gate de validación, **sin** intervención humana por cada cambio.
- Métricas de convergencia (¿bajan las capturas repetidas del mismo problema? señal de que las mejoras están "pegando").

**Distinción de supervisión (explícita).**
- *Supervisada por humano* — el usuario aprueba cada cambio. (Por defecto.)
- *Supervisada por agente* — un agente evaluador valida contra un criterio antes de aceptar; **nunca** sustituye la aprobación humana en levers de riesgo.
- *No supervisada* — solo para lo trivial y reversible; **jamás** para permisos ni estructura de agentes.

**Definición de hecho.**
- El loop corre a demanda o programado y reporta qué mejoró.
- Los cambios de permisos y config **siguen** requiriendo humano, sin excepción.

**Mapeo SkillOpt:** *epochs / meta-update / repeat-until-convergence.*

---

## 10. Seguridad y zona de peligro

- **Nunca** aplicar cambios de permisos o de config de agentes sin aprobación humana. Un agente editando `opencode.json` con un dedup imperfecto puede sobre-restringir un agente en silencio y no enterarte hasta tres tareas después.
- Todo cambio aplicado → **git**, revisable y reversible.
- La captura dispara **solo** con intención explícita. Si empieza a capturar eventos de código, se reinventa la memoria ruidosa que se rechazó — la disciplina de "solo intención explícita" es la línea roja.
- Empezar simple: captura + revisión manual. Complejizar (semántica, dedup, semi-auto) solo cuando el volumen lo justifique.

---

## 11. Relación con SkillOpt (inspiración y diferencia)

SkillOpt (Microsoft Research) optimiza **un** `skill.md` como parámetro entrenable de un agente congelado, con un bucle automático rollout → reflect → edit → validate y un gate de validación sobre un set de tareas.

Kaizen toma prestados el **gate de validación** y el **buffer de rechazados**, pero difiere en dos cosas clave: (1) optimiza **todo el harness** (permisos, instrucciones, skills, config), no un solo documento; y (2) su señal primaria de "esto mejora" es **feedback humano capturado**, no un benchmark automático. La evaluación multiagente puntúa la calidad y seguridad de la propuesta contra el estado actual, pero no inventa evidencia de que el cambio funcionó ni sustituye el juicio humano. Para un dev solo, es más práctico que SkillOpt precisamente por eso: no hay que montar un set de evaluación desde el primer día.

---

## 12. Preguntas / decisiones abiertas

- Nombre definitivo del proyecto (¿Kaizen u otro?).
- ¿Cómo obtener automáticamente agente/sesión cuando el harness los exponga? En Stage 1 son metadatos opcionales; el proyecto sí se obtiene del directorio de trabajo cuando no se proporciona.
- Umbral para pasar de búsqueda por texto a búsqueda semántica en el retrieval.
- Dimensiones, pesos y umbral mínimo de la scorecard; pueden variar por tipo de lever y deben calibrarse con propuestas reales antes de automatizar decisiones.
- Qué tipos de lever (si alguno) se consideran "bajo riesgo" para la Fase 4.
