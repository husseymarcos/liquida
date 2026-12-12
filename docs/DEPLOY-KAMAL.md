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
   - `GHCR_TOKEN` — el mismo token de Knowable, con `write:packages`
   - `APP_KEY` — `go run . key:generate --show` (clave nueva, solo producción)
3. **Disco en bulbasaur**: está al 89% (4,3 GB libres). Antes del primer
   deploy, podar imágenes viejas de Knowable: `kamal prune` desde el proyecto
   Knowable, o `docker image prune -a` filtrando tags `knowable` viejos.

## Deploy

```sh
kamal setup    # primera vez: bootstrapea el proxy (ya existe) y deploya
kamal deploy   # siguientes veces
```

Verificar: `curl https://liquida.click/up` → 200, y `kamal app containers`.

## Deploy continuo

`.github/workflows/deploy.yml` corre `kamal deploy` cada vez que CI pasa en un
push a `main` (también a mano desde Actions → Deploy → Run workflow). Los
deploys van de a uno; nunca se cancela uno a medias. El runner entra a la
tailnet como `tag:ci` y llega a bulbasaur por `100.95.17.80`, sin abrir SSH a
internet.

Secretos del repo (Settings → Secrets and variables → Actions):

| Secreto | De dónde sale |
|---|---|
| `GHCR_TOKEN` | El de `.env.deploy` |
| `APP_KEY` | El de `.env.deploy` |
| `DEPLOY_SSH_KEY` | Clave privada nueva (`ssh-keygen -t ed25519 -f liquida-ci -N ''`); la pública va a `~/.ssh/authorized_keys` de root en bulbasaur |
| `DEPLOY_KNOWN_HOSTS` | `ssh-keyscan 100.95.17.80` corrido desde una máquina de la tailnet |
| `TS_OAUTH_CLIENT_ID`, `TS_OAUTH_SECRET` | Cliente OAuth de Tailscale con scope `auth_keys` (writable) y tag `tag:ci` |

En la política de Tailscale, `tag:ci` necesita dueño (`tagOwners`) y permiso
para llegar a bulbasaur por el puerto 22.

Crear el environment `production` en Settings → Environments permite exigir
aprobación antes de cada deploy si algún día hace falta.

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
- Si el certificado no sale, revisar que el DNS apunte a bulbasaur y que
  `kamal-proxy` siga con 80/443 (no tocar el deploy de Knowable).
