<p align="center"><img src="web/public/icon.svg" width="96" alt=""></p>
<h1 align="center">VerbrauchsTracker</h1>
<p align="center">
  Strom, Gas, Wasser und andere Zähler auf dem eigenen Server erfassen.<br>
  <a href="README.md">English</a> · Deutsch
</p>

![Übersicht mit vier Zählern](docs/images/overview.de.png)

VerbrauchsTracker zeigt dir, welche Zähler du ablesen solltest, speichert die Stände mit Fotos und wertet aus, wie sich dein Verbrauch verändert. Die App läuft auf deinem eigenen Server und im Browser auf Handy, Tablet und PC.

- **Zähler** für Strom, Gas, Wasser, Wärme oder alles andere, was du zählst, wöchentlich, monatlich, quartalsweise oder jährlich abgelesen
- **Ablesungen** mit Fotos und Notizen, Unterstützung für Zählerwechsel und eine Warnung bei auffälligen Werten
- **Auswertung** mit Verbrauch seit der letzten Ablesung, Änderung zum Zeitraum davor, Tagesdurchschnitt und Jahresvergleich
- **Vergleich mit dem Vorjahr** für dieselben Tage und eine Warnung bei ungewöhnlich hohem Verbrauch
- **Kosten** mit Preis pro Einheit oder mit Abschlag und einer Prognose, ob eine Nachzahlung droht
- **Import** älterer Ablesungen aus CSV-Dateien
- **Export** von Ablesungen und Jahresberichten als CSV und PDF
- **Nutzer** legen nur Administratoren an, auf Wunsch mit SSO über OpenID Connect
- **Home Assistant** zeigt deine Zähler über MQTT von selbst an
- **REST-Schnittstelle** mit API-Keys für andere Dienste
- Deutsch und Englisch, hell und dunkel

Alle Nutzer einer Installation sehen dieselben Zähler, so wie die Mitglieder eines Haushalts.

<p>
  <img src="docs/images/meter-dark.de.png" width="69%" alt="Ein Zähler mit Diagramm im dunklen Design">
  <img src="docs/images/phone.de.png" width="27%" alt="Die Übersicht auf dem Handy">
</p>

## Installation

### Docker

```sh
mkdir verbrauchstracker && cd verbrauchstracker
curl -fsSLO https://raw.githubusercontent.com/derrobin154/VerbrauchsTracker/main/docker-compose.yml
echo "POSTGRES_PASSWORD=$(openssl rand -hex 24)" > .env
docker compose up -d
```

Öffne `http://<server>:8080` und lege das erste Konto an, das zum Administrator wird. Mach das gleich, denn bis dahin kann es jeder tun, der die Seite erreicht.

Aktualisieren geht mit `docker compose pull && docker compose up -d`. Es gibt Images für amd64 und arm64.

### Proxmox VE

Führe das in der Konsole des Proxmox-Hosts aus:

```sh
bash -c "$(curl -fsSL https://raw.githubusercontent.com/derrobin154/VerbrauchsTracker/main/deploy/proxmox/install.sh)"
```

Der Installer legt einen unprivilegierten Debian-Container mit der App und PostgreSQL an, ohne Docker. Die Standardwerte sind 1 CPU-Kern, 512 MB Arbeitsspeicher und 4 GB Speicherplatz. Unter *Advanced* wählst du ID, Ressourcen, Speicher und Netzwerk selbst.

Im Container installiert `update` die neueste Version und sichert vorher die Datenbank. Vom Host aus geht es mit `pct exec <id> -- update`.

## Einstellungen

Bei Docker stehen sie in `.env` (siehe [.env.example](.env.example)). Bei Proxmox bearbeitest du `/etc/verbrauchstracker.env` im Container und führst danach `systemctl restart verbrauchstracker` aus.

| Variable | Bedeutung |
| --- | --- |
| `BASE_URL` | Öffentliche Adresse wie `https://verbrauch.example.org`. Nötig für SSO hinter einem Reverse Proxy. |
| `TRUST_PROXY` | `true`, wenn alle Anfragen über einen Reverse Proxy kommen, der `X-Forwarded-For` und `X-Forwarded-Proto` setzt. |
| `TZ` | Zeitzone, nach der sich richtet, wann eine Ablesung fällig ist. |
| `PORT` | Port auf dem Host, nur bei Docker. |
| `DATABASE_URL` oder `PGHOST`, `PGUSER`, `PGPASSWORD`, `PGDATABASE` | Eigener PostgreSQL-Server. Bei Docker änderst du das in `docker-compose.yml`. |

Ist die App aus dem Internet erreichbar, nutze HTTPS über einen Reverse Proxy wie Caddy, Traefik oder nginx. Bei nginx muss `client_max_body_size 25m` gesetzt sein, damit Fotos durchkommen.

## SSO

Administratoren richten SSO unter **Einstellungen → SSO** ein. Es funktioniert mit jedem Anbieter für OpenID Connect, etwa Authentik, Keycloak oder Authelia.

1. Lege beim Anbieter einen vertraulichen Client (Authorization Code Flow) an. Trage dort die Weiterleitungs-URL ein, die auf der Einstellungsseite steht und auf `/api/v1/auth/sso/callback` endet.
2. Trage Issuer-URL, Client-ID und Client-Secret in VerbrauchsTracker ein und aktiviere SSO.
3. Lege jede Person unter **Einstellungen → Nutzer** mit der E-Mail-Adresse an, die sie beim Anbieter hat.

Die erste Anmeldung verknüpft das Konto über die E-Mail-Adresse, die der Anbieter als bestätigt melden muss. Zwei Optionen lockern das: Unbekannte Personen automatisch anlegen und unbestätigte Adressen akzeptieren.

## Home Assistant

Du brauchst einen MQTT-Broker wie Mosquitto und in Home Assistant die Integration *MQTT*, die damit verbunden ist. Administratoren tragen den Broker unter **Einstellungen → Home Assistant** ein. Danach erscheint jeder aktive Zähler von selbst als Gerät mit Zählerstand, Gesamtverbrauch, letzter und nächster Ablesung und der Angabe, ob eine Ablesung fällig ist.

Wähle für das Energie-Dashboard den Sensor *Verbrauch gesamt*. Er entspricht dem Zählerstand, läuft aber nach einem Zählerwechsel weiter. Home Assistant rechnet den Verbrauch dem Zeitpunkt zu, zu dem du die Ablesung einträgst, und übernimmt keine älteren Ablesungen.

## Schnittstelle

Lege unter **Einstellungen → API-Keys** einen Key an und sende ihn bei jeder Anfrage mit:

```sh
# Alle Zähler mit ihrem letzten Verbrauch
curl -H "Authorization: Bearer vt_..." http://localhost:8080/api/v1/meters

# Ablesung eintragen
curl -H "Authorization: Bearer vt_..." -d '{"date": "2026-12-01", "value": 30757.5}' \
  http://localhost:8080/api/v1/meters/1/readings
```

Die vollständige Beschreibung liefert deine Installation unter `/api/v1/openapi.yaml` ([Quelle](internal/server/openapi.yaml)). Keys dürfen nur lesen oder auch schreiben, können ablaufen und haben keinen Zugriff auf Nutzer und Einstellungen.

## Backup

Du brauchst die Datenbank und die Fotos.

```sh
# Docker, im Ordner mit docker-compose.yml
docker compose exec -T db pg_dump -U verbrauchstracker -Fc verbrauchstracker > database.dump
docker compose cp app:/data ./photos

# In einer neuen Installation wiederherstellen
docker compose exec -T db pg_restore -U verbrauchstracker -d verbrauchstracker --clean --if-exists < database.dump
docker compose cp ./photos/. app:/data
docker compose exec -u root app chown -R 10001:10001 /data
docker compose restart app
```

Bei Proxmox sicherst du am besten den ganzen Container mit der eingebauten Backup-Funktion.

## Passwort vergessen

Ein Administrator kann anderen ein neues Passwort geben. Kommt niemand mehr hinein, hilft dieser Befehl:

```sh
docker compose exec app verbrauchstracker reset-password <benutzername>   # Docker
verbrauchstracker reset-password <benutzername>                           # Proxmox, im Container
```

## Mitmachen

Hinweise stehen in [CONTRIBUTING.md](CONTRIBUTING.md) (Englisch). Sicherheitslücken meldest du bitte wie in [SECURITY.md](SECURITY.md) beschrieben.

## Lizenz

[MIT](LICENSE), auch für das Icon. Die Lizenzen der enthaltenen Bibliotheken stehen in [THIRD_PARTY_LICENSES.txt](THIRD_PARTY_LICENSES.txt).
