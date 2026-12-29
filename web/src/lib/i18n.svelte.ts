import { ApiError } from './api'

export type Lang = 'de' | 'en'

// Each entry holds the German and the English text.
const texts = {
  overview: ['Übersicht', 'Overview'],
  reports: ['Auswertung', 'Reports'],
  settings: ['Einstellungen', 'Settings'],
  loading: ['Wird geladen', 'Loading'],
  retry: ['Erneut versuchen', 'Try again'],
  save: ['Speichern', 'Save'],
  saved: ['Gespeichert', 'Saved'],
  cancel: ['Abbrechen', 'Cancel'],
  close: ['Schließen', 'Close'],
  edit: ['Bearbeiten', 'Edit'],
  delete: ['Löschen', 'Delete'],
  optional: ['optional', 'optional'],
  back: ['Zurück', 'Back'],

  username: ['Benutzername', 'Username'],
  password: ['Passwort', 'Password'],
  signIn: ['Anmelden', 'Sign in'],
  signOut: ['Abmelden', 'Sign out'],
  signInWith: ['Mit {name} anmelden', 'Sign in with {name}'],
  or: ['oder', 'or'],
  setupTitle: ['Erstes Konto anlegen', 'Create the first account'],
  setupText: [
    'Dieses Konto wird Administrator und kann weitere Nutzer anlegen.',
    'This account becomes the administrator and can add more users.',
  ],
  setupButton: ['Konto anlegen', 'Create account'],
  passwordHint: ['Mindestens 10 Zeichen', 'At least 10 characters'],

  dueNone: ['Alle Ablesungen sind aktuell.', 'All readings are up to date.'],
  dueOne: ['1 Ablesung ist fällig.', '1 reading is due.'],
  dueMany: ['{n} Ablesungen sind fällig.', '{n} readings are due.'],
  due: ['Fällig', 'Due'],
  dueSince: ['Fällig seit {date}', 'Due since {date}'],
  dueToday: ['Heute fällig', 'Due today'],
  nextDue: ['Nächste Ablesung {date}', 'Next reading {date}'],
  noReadings: ['Noch keine Ablesung', 'No readings yet'],
  oneReading: [
    'Ab der zweiten Ablesung siehst du hier den Verbrauch.',
    'Consumption appears here after the second reading.',
  ],
  perDay: ['{value} pro Tag', '{value} per day'],
  noMeters: ['Noch keine Zähler', 'No meters yet'],
  noMetersText: [
    'Lege deinen ersten Zähler an, zum Beispiel für Strom, Gas oder Wasser.',
    'Add your first meter, for example for electricity, gas or water.',
  ],
  addMeter: ['Zähler anlegen', 'Add meter'],
  editMeter: ['Zähler bearbeiten', 'Edit meter'],
  archivedMeters: ['Archivierte Zähler ({n})', 'Archived meters ({n})'],
  archived: ['Archiviert', 'Archived'],
  archivedHint: [
    'Wird nicht mehr als fällig angezeigt, die Daten bleiben erhalten.',
    'No longer shown as due, the data is kept.',
  ],

  name: ['Name', 'Name'],
  kind: ['Art', 'Kind'],
  unit: ['Einheit', 'Unit'],
  serial: ['Zählernummer', 'Serial number'],
  location: ['Ort', 'Location'],
  interval: ['Ableserhythmus', 'Reading interval'],
  weekly: ['Wöchentlich', 'Weekly'],
  monthly: ['Monatlich', 'Monthly'],
  quarterly: ['Quartalsweise', 'Quarterly'],
  yearly: ['Jährlich', 'Yearly'],
  electricity: ['Strom', 'Electricity'],
  gas: ['Gas', 'Gas'],
  water: ['Wasser', 'Water'],
  heat: ['Wärme', 'Heat'],
  customKind: ['Eigene Art', 'Custom'],
  color: ['Rahmenfarbe', 'Frame color'],
  noColor: ['Keine Farbe', 'No color'],
  customColor: ['Eigene Farbe', 'Custom color'],
  red: ['Rot', 'Red'],
  orange: ['Orange', 'Orange'],
  yellow: ['Gelb', 'Yellow'],
  green: ['Grün', 'Green'],
  teal: ['Türkis', 'Teal'],
  blue: ['Blau', 'Blue'],
  purple: ['Lila', 'Purple'],
  pink: ['Pink', 'Pink'],
  customKindName: ['Name der Art', 'Name of the kind'],
  deleteMeter: ['Zähler löschen', 'Delete meter'],
  deleteMeterText: [
    '„{name}“ wird mit allen Ablesungen und Fotos gelöscht. Das lässt sich nicht rückgängig machen.',
    '“{name}” will be deleted with all readings and photos. This cannot be undone.',
  ],

  costs: ['Kosten', 'Costs'],
  costNone: ['Keine Kosten', 'No costs'],
  costPrice: ['Preis pro Einheit', 'Price per unit'],
  costBudget: ['Preis und Abschlag', 'Price and advance payments'],
  pricePer: ['Preis pro {unit}', 'Price per {unit}'],
  gasPriceHint: [
    'Steht auf der Rechnung ein Preis pro kWh, nimm ihn mal Brennwert mal Zustandszahl.',
    'If your bill has a price per kWh, multiply it by the calorific value and the correction factor.',
  ],
  inEuros: ['{cents} ct sind {euros} € pro {unit}.', '{cents} ct is €{euros} per {unit}.'],
  baseFee: ['Grundpreis im Monat', 'Base fee per month'],
  payment: ['Abschlag', 'Advance payment'],
  paymentsPerYear: ['Abschläge pro Jahr', 'Payments per year'],
  billingStart: ['Beginn des Abrechnungsjahres', 'Start of the billing year'],
  billingStartHint: [
    'Steht auf der letzten Rechnung und wiederholt sich jedes Jahr.',
    'Shown on your last bill, and repeats every year.',
  ],
  billingYear: ['Abrechnungsjahr {from} – {to}', 'Billing year {from} – {to}'],
  extraPayment: ['Nachzahlung etwa {value}', 'About {value} to pay'],
  credit: ['Guthaben etwa {value}', 'About {value} credit'],
  expectedCost: ['Erwartete Kosten', 'Expected costs'],
  costSoFar: ['davon {value} bis {date}', '{value} of it until {date}'],
  paymentsSum: ['Abschläge', 'Advance payments'],
  paymentsDetail: ['{n} × {value}', '{n} × {value}'],
  suggested: ['Passend wäre ein Abschlag von {value}.', 'A payment of {value} would fit.'],
  basisLastYear: [
    'Die restlichen Tage sind nach deinem Verbrauch im Vorjahr geschätzt.',
    'The remaining days are estimated from your consumption one year before.',
  ],
  basisAverage: [
    'Die fehlenden Tage sind nach deinem Durchschnitt geschätzt. Mit Werten aus dem Vorjahr wird die Schätzung genauer.',
    'The missing days are estimated from your average. The estimate improves with data from the year before.',
  ],

  read: ['Ablesen', 'Add reading'],
  newReading: ['Neue Ablesung', 'New reading'],
  editReading: ['Ablesung bearbeiten', 'Edit reading'],
  date: ['Datum', 'Date'],
  value: ['Zählerstand', 'Meter reading'],
  oldValue: ['Letzter Stand des alten Zählers', 'Final reading of the old meter'],
  newStart: ['Startwert des neuen Zählers', 'First reading of the new meter'],
  exchanged: ['Der Zähler wurde an diesem Tag gewechselt', 'The meter was exchanged on this day'],
  exchangedShort: ['Zählerwechsel, neu ab {value}', 'Meter exchanged, new from {value}'],
  note: ['Notiz', 'Note'],
  photos: ['Fotos', 'Photos'],
  addPhoto: ['Foto hinzufügen', 'Add photo'],
  removePhoto: ['Foto entfernen', 'Remove photo'],
  openPhoto: ['Foto vom {date} öffnen', 'Open photo from {date}'],
  photoFailed: [
    'Die Ablesung ist gespeichert, aber ein Foto konnte nicht hochgeladen werden: {error}',
    'The reading is saved, but a photo could not be uploaded: {error}',
  ],
  previous: ['Zuletzt {value} am {date}', 'Last {value} on {date}'],
  preview: ['Verbrauch seitdem: {value}', 'Consumption since then: {value}'],
  badNumber: ['Bitte gib eine Zahl ein.', 'Please enter a number.'],
  lowerThanPrevious: [
    'Der Stand ist niedriger als bei der Ablesung davor. Falls der Zähler gewechselt wurde, setze unten das Häkchen.',
    'The value is lower than the reading before. If the meter was exchanged, tick the box below.',
  ],
  higherThanNext: [
    'Der Stand ist höher als bei der Ablesung danach.',
    'The value is higher than the reading after it.',
  ],
  highConsumption: [
    'Der Verbrauch wäre ungewöhnlich hoch: {value}, das sind {pct} % mehr als üblich. Stimmt der Zählerstand?',
    'Consumption would be unusually high: {value}, which is {pct} % more than usual. Is the reading correct?',
  ],
  saveAnyway: ['Trotzdem speichern', 'Save anyway'],
  deleteReading: ['Ablesung löschen', 'Delete reading'],
  deleteReadingText: [
    'Die Ablesung vom {date} wird mit ihren Fotos gelöscht. Das lässt sich nicht rückgängig machen.',
    'The reading from {date} will be deleted with its photos. This cannot be undone.',
  ],

  import: ['Importieren', 'Import'],
  importTitle: ['Ablesungen importieren', 'Import readings'],
  chooseFile: ['CSV-Datei auswählen', 'Choose a CSV file'],
  chooseFileHint: [
    'Mit einer Spalte für das Datum und einer für den Zählerstand',
    'With one column for the date and one for the meter reading',
  ],
  otherFile: ['Andere Datei auswählen', 'Choose another file'],
  columnDate: ['Spalte Datum', 'Date column'],
  columnValue: ['Spalte Stand', 'Reading column'],
  columnNumber: ['Spalte {n}', 'Column {n}'],
  decimal: ['Dezimalzeichen', 'Decimal sign'],
  decimalComma: ['Komma', 'Comma'],
  decimalPoint: ['Punkt', 'Point'],
  importMeter: ['Zähler in der Datei', 'Meter in the file'],
  importPreview: ['Vorschau', 'Preview'],
  importRow: ['Ablesung vom {date} übernehmen', 'Import reading from {date}'],
  rowSkipped: ['wird ausgelassen', 'left out'],
  rowLower: ['niedriger als davor', 'lower than before'],
  rowExists: ['schon vorhanden', 'already stored'],
  rowDuplicate: ['Tag doppelt', 'same day twice'],
  rowUnreadable: ['nicht lesbar', 'not readable'],
  rowFuture: ['in der Zukunft', 'in the future'],
  importExists: ['{n} schon vorhanden, bleiben unverändert.', '{n} already stored, left unchanged.'],
  importDuplicate: ['{n} mit doppeltem Tag.', '{n} for the same day twice.'],
  importUnreadable: ['{n} nicht lesbar.', '{n} not readable.'],
  importFuture: ['{n} in der Zukunft.', '{n} in the future.'],
  importMore: ['{n} weitere Zeilen werden hier nicht angezeigt.', '{n} more rows are not shown here.'],
  importLowerOne: [
    'Ein Stand ist niedriger als der davor. Lass die Zeile aus, wenn es ein Tippfehler ist. Nach einem Zählerwechsel kannst du sie importieren und die Ablesung danach bearbeiten.',
    'One value is lower than the one before. Leave the row out if it is a typing error. After a meter exchange you can import it and edit the reading afterwards.',
  ],
  importLower: [
    '{n} Stände sind niedriger als der jeweils davor. Lass Zeilen mit Tippfehlern aus. Nach einem Zählerwechsel kannst du sie importieren und die Ablesung danach bearbeiten.',
    '{n} values are lower than the ones before them. Leave out rows with typing errors. After a meter exchange you can import them and edit the reading afterwards.',
  ],
  importOne: ['1 Ablesung importieren', 'Import 1 reading'],
  importMany: ['{n} Ablesungen importieren', 'Import {n} readings'],
  importAnyway: ['Trotzdem {n} importieren', 'Import {n} anyway'],
  importedOne: ['1 Ablesung wurde importiert.', '1 reading was imported.'],
  imported: ['{n} Ablesungen wurden importiert.', '{n} readings were imported.'],
  importNoData: [
    'In der Datei wurden keine Spalten mit Datum und Zählerstand gefunden.',
    'No columns with dates and meter readings were found in the file.',
  ],
  importExcel: [
    'Das ist eine Excel-Datei. Speichere sie in Excel mit „Speichern unter“ als CSV und wähle diese Datei aus.',
    'This is an Excel file. Save it as CSV in Excel with “Save as” and choose that file.',
  ],
  importTooLarge: [
    'Die Datei ist zu groß. Möglich sind bis zu 10.000 Ablesungen auf einmal.',
    'The file is too large. Up to 10,000 readings can be imported at once.',
  ],

  warnHigh: ['Warnung bei hohem Verbrauch', 'Warning for high consumption'],
  warnNever: ['Aus', 'Off'],
  warnAbove: ['Ab {n} % mehr als üblich', 'From {n} % more than usual'],
  warnHint: [
    'Verglichen wird mit dem Vorjahr und den letzten Ablesungen.',
    'Compared with last year and the latest readings.',
  ],
  warnHintSeasonal: [
    'Verglichen wird nur mit dem Vorjahr, weil der Verbrauch vom Wetter abhängt.',
    'Only compared with last year, because consumption depends on the weather.',
  ],
  high: ['Hoher Verbrauch', 'High consumption'],
  highTitle: ['Ungewöhnlich hoher Verbrauch', 'Unusually high consumption'],
  highText: [
    '{value} sind {pct} % mehr als üblich. Erwartet wären etwa {usual}. Prüfe den Zählerstand und ob irgendwo Wasser austritt.',
    '{value} is {pct} % more than usual. About {usual} would be expected. Check the reading and whether water is leaking somewhere.',
  ],
  highTextOther: [
    '{value} sind {pct} % mehr als üblich. Erwartet wären etwa {usual}. Prüfe den Zählerstand und ob ein Gerät ungewöhnlich viel verbraucht.',
    '{value} is {pct} % more than usual. About {usual} would be expected. Check the reading and whether a device uses more than it should.',
  ],
  moreThanUsual: ['{pct} % mehr als üblich', '{pct} % more than usual'],
  highOne: ['1 Zähler mit hohem Verbrauch.', '1 meter with high consumption.'],
  highMany: ['{n} Zähler mit hohem Verbrauch.', '{n} meters with high consumption.'],
  lastYear: ['Vorjahr', 'Last year'],
  thisYear: ['Aktuell', 'Current'],
  changeToLastYear: ['Zum Vorjahr', 'Compared with last year'],
  chartLastYear: ['Verbrauch gegenüber dem Vorjahr in {unit}', 'Consumption compared with last year in {unit}'],
  lastYearValue: ['Vorjahr {value}', 'Last year {value}'],
  noLastYear: ['Vorjahr nicht erfasst', 'No data for last year'],

  consumption: ['Verbrauch', 'Consumption'],
  lastPeriod: ['Letzter Verbrauch', 'Latest consumption'],
  change: ['Änderung', 'Change'],
  changeToBefore: ['Zum Zeitraum davor', 'Compared with before'],
  dailyAverage: ['Pro Tag', 'Per day'],
  days: ['{n} Tage', '{n} days'],
  day: ['1 Tag', '1 day'],
  readings: ['Ablesungen', 'Readings'],
  periods: ['Zeiträume', 'Periods'],
  years: ['Jahre', 'Years'],
  chartPeriods: ['Verbrauch je Zeitraum in {unit}', 'Consumption per period in {unit}'],
  chartYears: ['Verbrauch je Jahr in {unit}', 'Consumption per year in {unit}'],
  incomplete: ['unvollständig', 'incomplete'],
  incompleteDays: ['unvollständig, {n} Tage erfasst', 'incomplete, {n} days covered'],
  meter: ['Zähler', 'Meter'],
  allMeters: ['Alle Zähler', 'All meters'],
  year: ['Jahr', 'Year'],
  allYears: ['Alle Jahre', 'All years'],
  yearlyTitle: ['Jahreswerte', 'Yearly figures'],
  yearlyNote: [
    'Liegt eine Ablesung nicht am Jahreswechsel, wird der Verbrauch nach Tagen auf beide Jahre verteilt. Eine Änderung erscheint nur zwischen vollständigen Jahren.',
    'If a reading was not taken at New Year, the consumption is split between both years by days. A change is only shown between complete years.',
  ],
  noYears: [
    'Jahreswerte erscheinen, sobald ein Zähler zwei Ablesungen hat.',
    'Yearly figures appear once a meter has two readings.',
  ],
  exportReadings: ['Ablesungen exportieren', 'Export readings'],
  from: ['Von', 'From'],
  to: ['Bis', 'To'],
  download: ['{format} herunterladen', 'Download {format}'],

  account: ['Konto', 'Account'],
  displayName: ['Anzeigename', 'Display name'],
  appearance: ['Darstellung', 'Appearance'],
  theme: ['Design', 'Theme'],
  light: ['Hell', 'Light'],
  dark: ['Dunkel', 'Dark'],
  system: ['System', 'System'],
  switchTheme: ['Zwischen hell und dunkel wechseln', 'Switch between light and dark'],
  language: ['Sprache', 'Language'],
  changePassword: ['Passwort ändern', 'Change password'],
  currentPassword: ['Aktuelles Passwort', 'Current password'],
  newPassword: ['Neues Passwort', 'New password'],
  passwordChanged: [
    'Passwort geändert. Alle anderen Geräte wurden abgemeldet.',
    'Password changed. All other devices were signed out.',
  ],
  noPassword: [
    'Du meldest dich über SSO an. Ein Passwort kann ein Administrator vergeben.',
    'You sign in with SSO. An administrator can set a password.',
  ],

  apiKeys: ['API-Keys', 'API keys'],
  apiText: [
    'Mit einem API-Key greifen andere Dienste auf deine Zähler zu.',
    'With an API key, other services can access your meters.',
  ],
  apiDocs: ['Beschreibung der Schnittstelle (OpenAPI)', 'API description (OpenAPI)'],
  noKeys: ['Noch keine API-Keys', 'No API keys yet'],
  addKey: ['API-Key anlegen', 'Create API key'],
  scope: ['Rechte', 'Access'],
  scopeRead: ['Nur lesen', 'Read only'],
  scopeWrite: ['Lesen und schreiben', 'Read and write'],
  expires: ['Gültigkeit', 'Validity'],
  expires30: ['30 Tage', '30 days'],
  expires90: ['90 Tage', '90 days'],
  expires365: ['1 Jahr', '1 year'],
  expiresNever: ['Unbegrenzt', 'Unlimited'],
  expiresOn: ['gültig bis {date}', 'valid until {date}'],
  expired: ['abgelaufen', 'expired'],
  lastUsed: ['zuletzt genutzt am {date}', 'last used on {date}'],
  neverUsed: ['noch nicht genutzt', 'not used yet'],
  keyCreated: [
    'Kopiere den Key jetzt. Er wird nur dieses eine Mal angezeigt.',
    'Copy the key now. It is only shown this once.',
  ],
  copy: ['Kopieren', 'Copy'],
  copied: ['Kopiert', 'Copied'],
  revoke: ['Widerrufen', 'Revoke'],
  revokeText: [
    'Dienste, die „{name}“ verwenden, verlieren sofort den Zugriff.',
    'Services that use “{name}” lose access immediately.',
  ],

  users: ['Nutzer', 'Users'],
  addUser: ['Nutzer anlegen', 'Add user'],
  editUser: ['Nutzer bearbeiten', 'Edit user'],
  deleteUser: ['Nutzer löschen', 'Delete user'],
  deleteUserText: [
    '„{name}“ verliert den Zugang. Zähler und Ablesungen bleiben erhalten.',
    '“{name}” loses access. Meters and readings are kept.',
  ],
  role: ['Rolle', 'Role'],
  admin: ['Administrator', 'Administrator'],
  user: ['Nutzer', 'User'],
  email: ['E-Mail', 'Email'],
  emailHint: ['Darüber wird das Konto bei SSO zugeordnet.', 'Used to match the account for SSO.'],
  active: ['Darf sich anmelden', 'May sign in'],
  inactive: ['gesperrt', 'blocked'],
  passwordOptional: [
    'Ohne Passwort ist die Anmeldung nur über SSO möglich.',
    'Without a password, signing in only works with SSO.',
  ],
  passwordKeep: ['Leer lassen, um das Passwort zu behalten.', 'Leave empty to keep the password.'],
  you: ['du', 'you'],

  sso: ['SSO', 'SSO'],
  ssoText: [
    'Anmeldung über einen eigenen Dienst mit OpenID Connect, zum Beispiel Authentik, Keycloak oder Authelia.',
    'Sign in through your own service with OpenID Connect, such as Authentik, Keycloak or Authelia.',
  ],
  ssoEnabled: ['SSO aktivieren', 'Enable SSO'],
  callback: ['Weiterleitungs-URL', 'Redirect URL'],
  callbackHint: ['Diese Adresse beim Anbieter eintragen.', 'Enter this address at the provider.'],
  issuer: ['Issuer-URL', 'Issuer URL'],
  clientId: ['Client-ID', 'Client ID'],
  clientSecret: ['Client-Secret', 'Client secret'],
  secretKeep: ['Gespeichert. Leer lassen, um es zu behalten.', 'Stored. Leave empty to keep it.'],
  ssoLabel: ['Name auf dem Anmeldeknopf', 'Name on the sign-in button'],
  autoCreate: ['Unbekannte Personen automatisch als Nutzer anlegen', 'Add unknown people as users automatically'],
  autoCreateHint: [
    'Ohne Häkchen können sich nur Personen anmelden, die du unter „Nutzer“ mit E-Mail angelegt hast.',
    'If unticked, only people you added under “Users” with their email can sign in.',
  ],
  trustEmail: ['Unbestätigte E-Mail-Adressen akzeptieren', 'Accept unverified email addresses'],
  trustEmailHint: [
    'Nur einschalten, wenn Nutzer ihre Adresse beim Anbieter nicht selbst ändern können.',
    'Only enable this if users cannot change their address at the provider.',
  ],

  homeAssistant: ['Home Assistant', 'Home Assistant'],
  mqttText: [
    'Über deinen MQTT-Broker, zum Beispiel Mosquitto, erscheinen alle aktiven Zähler von selbst in Home Assistant.',
    'Through your MQTT broker, such as Mosquitto, all active meters appear in Home Assistant by themselves.',
  ],
  mqttEnabled: ['Zähler an Home Assistant senden', 'Send meters to Home Assistant'],
  mqttDisableHint: [
    'Beim Ausschalten verschwinden die Zähler wieder aus Home Assistant.',
    'When you turn this off, the meters disappear from Home Assistant.',
  ],
  mqttHost: ['Adresse des Brokers', 'Address of the broker'],
  mqttHostHint: [
    'Name oder IP-Adresse. Läuft Mosquitto als Add-on, ist es die Adresse von Home Assistant.',
    'Name or IP address. If Mosquitto runs as an add-on, this is the address of Home Assistant.',
  ],
  port: ['Port', 'Port'],
  mqttTls: ['Verschlüsselt verbinden (TLS)', 'Connect with encryption (TLS)'],
  connected: ['Mit dem Broker verbunden', 'Connected to the broker'],
  notConnected: ['Keine Verbindung zum Broker', 'Not connected to the broker'],
} satisfies Record<string, [string, string]>

const errors: Record<string, [string, string]> = {
  offline: ['Der Server ist nicht erreichbar.', 'The server is not reachable.'],
  internal: ['Da ist etwas schiefgelaufen.', 'Something went wrong.'],
  not_found: ['Nicht gefunden.', 'Not found.'],
  unauthorized: ['Bitte melde dich an.', 'Please sign in.'],
  forbidden: ['Dafür fehlt dir die Berechtigung.', 'You are not allowed to do this.'],
  weak_password: ['Das Passwort braucht 10 bis 200 Zeichen.', 'The password needs 10 to 200 characters.'],
  bad_credentials: ['Die Zugangsdaten stimmen nicht.', 'The credentials are wrong.'],
  too_many_attempts: [
    'Zu viele Versuche. Bitte warte ein paar Minuten.',
    'Too many attempts. Please wait a few minutes.',
  ],
  already_set_up: ['Das erste Konto gibt es schon.', 'The first account already exists.'],
  username_taken: ['Dieser Benutzername ist vergeben.', 'This username is taken.'],
  email_taken: ['Diese E-Mail-Adresse ist vergeben.', 'This email address is taken.'],
  last_admin: ['Mindestens ein Administrator muss bleiben.', 'At least one administrator must remain.'],
  date_taken: ['Für diesen Tag gibt es schon eine Ablesung.', 'There is already a reading for this day.'],
  date_in_future: ['Das Datum liegt in der Zukunft.', 'The date is in the future.'],
  bad_image: [
    'Dieses Bildformat geht nicht. Möglich sind JPEG, PNG und WebP.',
    'This image format is not supported. JPEG, PNG and WebP are.',
  ],
  too_large: ['Die Datei ist zu groß.', 'The file is too large.'],
  too_many_photos: ['Mehr als 10 Fotos je Ablesung gehen nicht.', 'A reading can have up to 10 photos.'],
  sso_unreachable: [
    'Der SSO-Anbieter antwortet nicht. Prüfe die Issuer-URL.',
    'The SSO provider does not answer. Check the issuer URL.',
  ],
  mqtt_unreachable: [
    'Der Broker antwortet nicht. Prüfe Adresse, Port und Verschlüsselung.',
    'The broker does not answer. Check the address, port and encryption.',
  ],
  mqtt_refused: [
    'Der Broker lehnt den Benutzernamen oder das Passwort ab.',
    'The broker does not accept the username or password.',
  ],
  sso_no_account: [
    'Für dich gibt es hier kein Konto. Bitte frage einen Administrator.',
    'There is no account for you here. Please ask an administrator.',
  ],
  sso_failed: ['Die SSO-Anmeldung hat nicht geklappt.', 'Signing in with SSO failed.'],
  sso_expired: ['Die SSO-Anmeldung ist abgelaufen. Bitte versuche es noch einmal.', 'The SSO sign-in expired. Please try again.'],
}

export type Key = keyof typeof texts

function initial(): Lang {
  const stored = localStorage.getItem('lang')
  if (stored === 'de' || stored === 'en') return stored
  return navigator.language.toLowerCase().startsWith('de') ? 'de' : 'en'
}

export const locale = $state<{ lang: Lang }>({ lang: initial() })

export function setLang(lang: Lang) {
  locale.lang = lang
  localStorage.setItem('lang', lang)
}

const pick = (pair: readonly string[]) => pair[locale.lang === 'de' ? 0 : 1]

export function t(key: Key, values: Record<string, string | number> = {}): string {
  return pick(texts[key]).replace(/\{(\w+)\}/g, (_, name) => String(values[name] ?? ''))
}

/** The text for an error, whether from the API or a bug. */
export function errorText(error: unknown): string {
  if (error instanceof ApiError) return errors[error.code] ? pick(errors[error.code]) : error.message
  console.error(error)
  return pick(errors.internal)
}

export const errorCodeText = (code: string) => pick(errors[code] ?? errors.internal)

/** Translates the built-in kinds, others are free text. */
export function kindName(kind: string): string {
  return kind === 'electricity' || kind === 'gas' || kind === 'water' || kind === 'heat' ? t(kind) : kind
}

const tag = () => (locale.lang === 'de' ? 'de-DE' : 'en-GB')

export function num(value: number, digits?: number): string {
  const max = digits ?? (Math.abs(value) >= 1000 ? 1 : Math.abs(value) >= 10 ? 2 : 3)
  return new Intl.NumberFormat(tag(), { maximumFractionDigits: max }).format(value)
}

/** An amount in euros, with cents unless told otherwise. */
export const money = (value: number, digits = 2) =>
  new Intl.NumberFormat(tag(), {
    style: 'currency',
    currency: 'EUR',
    minimumFractionDigits: digits,
    maximumFractionDigits: digits,
  }).format(value)

export const signed = (value: number, digits?: number) =>
  (value > 0 ? '+' : value < 0 ? '−' : '±') + num(Math.abs(value), digits)

/** Formats YYYY-MM-DD, or a timestamp in the local time zone. */
export function day(value: string, style: 'long' | 'short' = 'long'): string {
  const calendar = value.length === 10
  return new Intl.DateTimeFormat(tag(), {
    day: 'numeric',
    month: 'short',
    year: style === 'long' ? 'numeric' : undefined,
    timeZone: calendar ? 'UTC' : undefined,
  }).format(new Date(value))
}

export function monthYear(value: string): string {
  return new Intl.DateTimeFormat(tag(), { month: 'short', year: '2-digit', timeZone: 'UTC' }).format(new Date(value))
}

export const dayCount = (n: number) => (n === 1 ? t('day') : t('days', { n: num(n) }))

/** Today as YYYY-MM-DD in the local time zone. */
export function today(): string {
  const d = new Date()
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

/**
 * Reads a number the way people type it: "1.234,5", "1,234.5", "1234,5" and
 * "1234.5" all work. A lone separator before exactly three digits is ambiguous
 * and follows the language, so "1.234" is 1234 in German.
 */
export function parseNumber(input: string): number | null {
  let s = input.replace(/[\s'’]/g, '')
  if (!/^\d[\d.,]*$/.test(s)) return null
  const thousands = locale.lang === 'de' ? '.' : ','
  const comma = s.lastIndexOf(',')
  const dot = s.lastIndexOf('.')
  if (comma >= 0 && dot >= 0) {
    const group = comma > dot ? '.' : ','
    s = s.replaceAll(group, '')
  } else if (comma >= 0 || dot >= 0) {
    const sep = comma >= 0 ? ',' : '.'
    const grouped = new RegExp(`^[1-9]\\d{0,2}(\\${sep}\\d{3})+$`).test(s)
    if (s.split(sep).length > 2 || (sep === thousands && grouped)) {
      if (!grouped) return null
      s = s.replaceAll(sep, '')
    }
  }
  s = s.replace(',', '.')
  const value = Number(s)
  return Number.isFinite(value) ? value : null
}

/** A number for an input field, without grouping. */
export const inputNumber = (value: number) =>
  locale.lang === 'de' ? String(value).replace('.', ',') : String(value)
