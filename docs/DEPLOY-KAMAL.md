# Deploy en Kamal — bulbasaur

Liquida corre en `bulbasaur` (Hetzner, tailscale `100.95.17.80`, pública
`178.105.175.165`) junto a Knowable. No hay conflicto: el `kamal-proxy` que ya
corre en 80/443 rutea por `Host`, así que Liquida suma hosts propios y su TLS
sin tocar Knowable.

## Piezas

| Archivo | Qué hace |
|---|---|
| `Dockerfile` | Build Node (`npm run build`) + Go (`CGO_ENABLED=0`, SQLite modernc) + runtime Debian slim |
| `docker-entrypoint.sh` | Crea dirs de `storage/` y corre `migrate --force` solo en el rol web |
| `config/deploy.yml` | Kamal 2: roles `web`, `worker` (`queue:work --concurrency=2`) y `scheduler` (`schedule:work`), proxy SSL, volumen `liquida_storage` |
| `.github/workflows/ci.yml` | Al mergear a `main`, si pasan los checks, deploya con [Solarbeam](https://github.com/husseymarcos/solarbeam) |
| `.env.deploy.example` | Plantilla de secretos locales (copiar a `.env.deploy`, gitignoreado) |

Todo el estado vive en el volumen `liquida_storage:/app/storage` (SQLite en
`storage/database.sqlite` + uploads). La imagen es descartable; el volumen no.

## Antes del primer deploy

1. **Comprar el dominio** y crear DNS:
   - `A` — `@` → `178.105.175.165`
   - `CNAME` — `www` → `@` (o el A del raíz)
   Esperar propagación (`dig +short liquida.click`). El proxy pide el certificado
   Let's Encrypt al deployar, así que el DNS tiene que resolver **antes**.
2. **Secretos**: `cp .env.deploy.example .env.deploy` y completar:
   - `LIQUIDA_DOMAIN` — el dominio comprado (default `liquida.click`)
   - `KAMAL_REGISTRY_PASSWORD` — el mismo token de Knowable, con `write:packages`
   - `APP_KEY` — `go run . key:generate --show` (clave nueva, solo producción)
   - `RESEND_API_KEY` — la clave de Resend para los mails
3. **Disco en bulbasaur**: está al 89% (4,3 GB libres). Antes del primer
   deploy, podar imágenes viejas de Knowable: `kamal prune` desde el proyecto
   Knowable, o `docker image prune -a` filtrando tags `knowable` viejos.

## Deploy

Cada merge a `main` deploya solo: el job `deploy` de `ci.yml` espera a los
checks y llama a Solarbeam, que buildea en el runner, sube a GHCR y corre
`kamal deploy`. Las corridas en `main` nunca se cancelan, porque un deploy
cortado a la mitad deja tomado el lock de Kamal.

### Configurar una sola vez

- **Secretos del repo** (Settings > Secrets and variables > Actions):
  `KAMAL_SSH_KEY` (la clave de deploy de bulbasaur, root en el servidor),
  `APP_KEY` y `RESEND_API_KEY`, con los mismos valores que producción. Si falta
  alguno, Solarbeam corta antes de deployar. `KAMAL_REGISTRY_PASSWORD` no va: lo
  completa con el `GITHUB_TOKEN` de la corrida.
- **Imagen en GHCR**: se llama `husseymarcos/liquida/app`, un paquete que crea el
  primer deploy y por eso ya acepta a este repo. El paquete viejo, `liquida`, se
  subió a mano y no lo acepta.

### A mano

Requiere que `bulbasaur` resuelva por SSH (Tailscale o `~/.ssh/config`) y Kamal
2.12.0, el último que acepta el `kamal-proxy` del servidor.

```sh
set -a; . ./.env.deploy; set +a
kamal _2.12.0_ deploy
```

Verificar: `curl https://liquida.click/up` → 200, y `kamal app containers`.

## Operación

```sh
kamal logs                        # logs de web (seguir)
kamal shell                       # sh adentro del contenedor web
kamal migrate                     # migrar a mano si hace falta
kamal app exec --reuse "./liquida queue:restart"

# Backup rápido de la base (SQLite, un solo archivo):
kamal app exec --reuse "sh -c 'cat /app/storage/database.sqlite'" > backup-$(date +%F).sqlite
```

Rollback: `kamal rollback <VERSION>` (la versión es el tag de imagen anterior).

## Notas

- `APP_URL` y los hosts del proxy salen de `LIQUIDA_DOMAIN` en
  `config/deploy.yml`. Cambiar de dominio = cambiar esa variable y el DNS.
- El scheduler corre `schedule:work` en su propio rol; hoy solo agenda el
  `inspire` horario de ejemplo. Borrar el rol `scheduler` de `deploy.yml`
  cuando no haya tareas agendadas.
- Lock trabado por una corrida cortada: `kamal lock release`.
- Si el certificado no sale, revisar que el DNS apunte a bulbasaur y que
  `kamal-proxy` siga con 80/443 (no tocar el deploy de Knowable).
