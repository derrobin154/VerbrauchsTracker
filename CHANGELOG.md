# Changelog

## 1.1.3

- The price per unit is entered in cents, as on most bills. Prices that are already stored keep their value

## 1.1.2

- Meters can have a price per unit, and consumption then shows its cost, also in reports and exports
- With a base fee and advance payments, the app estimates whether money has to be paid on top or comes back

## 1.1.1

- Readings can be imported from CSV files, with a preview that points out mistakes
- Consumption is compared with the same days last year, in the overview, the figures and a new chart
- A warning appears when consumption is unusually high, with a threshold for each meter

## 1.1.0

- Meters can have a frame color, which makes them easier to tell apart in the overview
- Meters appear in Home Assistant by themselves, through an MQTT broker such as Mosquitto

## 1.0.0

First release.

- Meters for electricity, gas, water, heat or any other kind, read weekly, monthly, quarterly or yearly
- Readings with photos and notes, meter exchange, and a warning for implausible values
- Consumption and change since the previous reading, charts and yearly figures
- Export of readings and yearly reports as CSV and PDF
- Users managed by administrators, single sign-on with OpenID Connect
- REST API with API keys
- German and English, light and dark
- Docker image and Proxmox VE installer
