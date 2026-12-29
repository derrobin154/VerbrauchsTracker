<p align="center"><img src="web/public/icon.svg" width="96" alt=""></p>
<h1 align="center">VerbrauchsTracker</h1>
<p align="center">
  Self-hosted tracking of electricity, gas, water and other meters.<br>
  English · <a href="README.de.md">Deutsch</a>
</p>

![Overview with four meters](docs/images/overview.en.png)

VerbrauchsTracker reminds you which meters to read, stores the readings with photos, and shows how your consumption changes. It runs on your own server and works in the browser on phones, tablets and computers.

- **Meters** for electricity, gas, water, heat or anything else you count, read weekly, monthly, quarterly or yearly
- **Readings** with photos and notes, support for exchanged meters, and a warning when a value looks wrong
- **Evaluation** of the consumption since the last reading, the change to the period before, the daily average and whole years
- **Comparison with last year** for the same days, and a warning when consumption is unusually high
- **Costs** with a price per unit, or with advance payments and a forecast of what the yearly bill leaves to pay
- **Import** of older readings from CSV files
- **Export** of readings and yearly reports as CSV and PDF
- **Users** created by administrators only, with optional single sign-on through OpenID Connect
- **Home Assistant** shows your meters by itself through MQTT
- **REST API** with API keys for other services
- German and English, light and dark

All users of an installation share the same meters, like the members of a household.

<p>
  <img src="docs/images/meter-dark.en.png" width="69%" alt="A meter with its chart in dark mode">
  <img src="docs/images/phone.en.png" width="27%" alt="The overview on a phone">
</p>

## Installation

### Docker

```sh
mkdir verbrauchstracker && cd verbrauchstracker
curl -fsSLO https://raw.githubusercontent.com/derrobin154/VerbrauchsTracker/main/docker-compose.yml
echo "POSTGRES_PASSWORD=$(openssl rand -hex 24)" > .env
docker compose up -d
```

Open `http://<server>:8080` and create the first account, which becomes the administrator. Do this right away, because until then anyone who can reach the page can do it.

Update with `docker compose pull && docker compose up -d`. Images exist for amd64 and arm64.

### Proxmox VE

Run this in the shell of the Proxmox host:

```sh
bash -c "$(curl -fsSL https://raw.githubusercontent.com/derrobin154/VerbrauchsTracker/main/deploy/proxmox/install.sh)"
```

The installer creates an unprivileged Debian container with the app and PostgreSQL, without Docker. The default settings use 1 CPU core, 512 MB of memory and a 4 GB disk. *Advanced* lets you choose the ID, resources, storage and network yourself.

Inside the container, `update` installs the latest version and backs up the database first. From the host, use `pct exec <id> -- update`.

## Settings

With Docker, set these in `.env` (see [.env.example](.env.example)). On Proxmox, edit `/etc/verbrauchstracker.env` in the container and run `systemctl restart verbrauchstracker`.

| Variable | Meaning |
| --- | --- |
| `BASE_URL` | Public address such as `https://meters.example.org`. Needed for SSO behind a reverse proxy. |
| `TRUST_PROXY` | `true` if all requests come through a reverse proxy that sets `X-Forwarded-For` and `X-Forwarded-Proto`. |
| `TZ` | Time zone that decides when a reading is due. |
| `PORT` | Port on the host, Docker only. |
| `DATABASE_URL` or `PGHOST`, `PGUSER`, `PGPASSWORD`, `PGDATABASE` | Your own PostgreSQL server. With Docker, change these in `docker-compose.yml`. |

Use HTTPS through a reverse proxy such as Caddy, Traefik or nginx if the app is reachable from the internet. For nginx, allow uploads with `client_max_body_size 25m`.

## Single sign-on

Administrators set up SSO under **Settings → SSO**. It works with any OpenID Connect provider, such as Authentik, Keycloak or Authelia.

1. Create a confidential client (authorization code flow) at your provider. Use the redirect URL shown on the settings page, which ends in `/api/v1/auth/sso/callback`.
2. Enter the issuer URL, client ID and client secret in VerbrauchsTracker and enable SSO.
3. Add each person under **Settings → Users** with the email address they have at the provider.

The first login links the account by its email address, which the provider must mark as verified. Two options relax this: adding unknown people automatically, and accepting unverified addresses.

## Home Assistant

You need an MQTT broker such as Mosquitto, and the *MQTT* integration in Home Assistant connected to it. Administrators enter the broker under **Settings → Home Assistant**. Each active meter then appears by itself as a device with its reading, total consumption, last and next reading, and whether a reading is due.

For the energy dashboard, choose the sensor *Total consumption*. It equals the meter reading but continues after a meter exchange. Home Assistant counts consumption at the time you enter the reading and does not import older readings.

## API

Create a key under **Settings → API keys** and send it with each request:

```sh
# List all meters with their latest consumption
curl -H "Authorization: Bearer vt_..." http://localhost:8080/api/v1/meters

# Add a reading
curl -H "Authorization: Bearer vt_..." -d '{"date": "2026-12-01", "value": 30757.5}' \
  http://localhost:8080/api/v1/meters/1/readings
```

Your installation serves the full description at `/api/v1/openapi.yaml` ([source](internal/server/openapi.yaml)). Keys either only read or also write, can expire, and cannot manage users or settings.

## Backup

You need the database and the photos.

```sh
# Docker, in the directory with docker-compose.yml
docker compose exec -T db pg_dump -U verbrauchstracker -Fc verbrauchstracker > database.dump
docker compose cp app:/data ./photos

# Restore into a new installation
docker compose exec -T db pg_restore -U verbrauchstracker -d verbrauchstracker --clean --if-exists < database.dump
docker compose cp ./photos/. app:/data
docker compose exec -u root app chown -R 10001:10001 /data
docker compose restart app
```

On Proxmox, back up the whole container with the built-in backup.

## Forgotten password

An administrator can set a new password for others. If nobody can sign in anymore:

```sh
docker compose exec app verbrauchstracker reset-password <username>   # Docker
verbrauchstracker reset-password <username>                           # Proxmox, in the container
```

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Please report security problems as described in [SECURITY.md](SECURITY.md).

## License

[MIT](LICENSE), including the icon. Licenses of the included libraries are in [THIRD_PARTY_LICENSES.txt](THIRD_PARTY_LICENSES.txt).
