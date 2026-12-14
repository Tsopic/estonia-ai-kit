# Kuidas kontrollida TSD koondandmeid e-MTA käsureatööriistaga

`emta` näitab aasta deklaratsioonide loetelu ja valitud TSD koondvormi maksusummasid (koodid 110 kuni 119). Selle versiooniga ei saa deklaratsioone muuta ega esitada. Tööriist loeb e-MTA veebilehe HTML-i ja võib pärast lehe muutumist ridu vahele jätta.

## 1. Ehita tööriist

Vaja on Giti, [Go versiooni 1.25.5 või uuemat](https://go.dev/dl/), Smart-ID-d, õigust ettevõtte deklaratsioone vaadata ja töötavat operatsioonisüsteemi võtmehoidlat. Linuxis sobib näiteks avatud GNOME Keyring.

```sh
git clone https://github.com/Tsopic/estonia-ai-kit.git
cd estonia-ai-kit/cli/emta
go build -trimpath -o emta .
./emta --help
```

Abitekstis peaksid nägema käske `login`, `logout` ja `tsd`. Kui sul on juba selle forki puhas `main`-haru, käivita kaustas `cli/emta` uuendamiseks `git pull --ff-only origin main` ja korda ehituskäsku.

## 2. Logi sisse ja vali ettevõte

```sh
./emta login
```

Skanni terminalis kuvatav QR-kood Smart-ID rakendusega. Kontrolli teenust ja kinnita sisselogimine telefonis. Kui esindatavaid on mitu, vali nime ja registrikoodi järgi õige ettevõtte järjekorranumber. Ainsa esindatava valib tööriist ise.

Kui näed hoiatust esindatava valiku või TSD avamise kohta, katkesta kontroll ka siis, kui tööriist teatab sisselogimise õnnestumisest. Logi välja ja proovi uuesti. Kui hoiatus kordub, kasuta [e-MTA portaali](https://www.emta.ee/).

## 3. Leia õige kuu deklaratsioon

```sh
./emta tsd list --year 2026
```

Vali väljamakse aasta. Ilma parameetrita `--year` kuvatakse jooksev aasta. Kontrolli esindatava nime, perioodi (`Period`), esitamisaega (`Submitted`) ja olekut (`Status`). Kui sama kuu kohta on mitu versiooni, kasuta kehtivat esitatud deklaratsiooni. Kahtluse korral kontrolli versiooni portaalis.

Kopeeri veerust `ID` deklaratsiooni tunnus. Asenda järgmises näites `123456` selle tunnusega.

```sh
./emta tsd show 123456
```

Kontrolli koondvormil uuesti ettevõtet, perioodi, olekut ja valuutat. Kui esindatav puudub või ei klapi, ära kasuta tulemust. **Tühi loetelu või puuduv maksukood ei tõenda, et deklaratsioon puudub või summa on null.** Kontrolli puuduvaid andmeid portaalis.

## 4. Võrdle dividende ja makseid

Alusta dividendi väljamakse kuust. Näiteks juunis makstud dividendi puhul ava juuni TSD ka siis, kui ettevõte kandis maksu MTA-le üle juulis.

| Mida kontrollid                           | Kust vaadata                                                                      |
| ----------------------------------------- | --------------------------------------------------------------------------------- |
| Lisa 7 alusel deklareeritud tulumaks      | TSD koondvormi kood 114. See näitab koondsummat.                                  |
| Maksustatav dividend ja tulumaks          | e-MTA-s lisa 7 koodid 7008 ja 7200 ning vajaduse korral maksuvaba väljamakse read |
| Saaja ja talle tehtud väljamakse          | e-MTA-s vorm INF 1                                                                |
| Millise kohustuse katteks pangamakse läks | e-MTA-s ettemaksukonto tehingud ja nõuded                                         |

Käsurealt näeb neist ainult koondvormi. Kood 114 üksi ei näita, kas konkreetsele dividendile rakendati maksuvabastust või kuidas pangamakse jaotati. Vaata ka [MTA juhendit dividendi maksustamise kohta](https://emta.ee/ariklient/maksud-ja-tasumine/tulumaks-ja-sotsiaalmaks/deklaratsiooni-tsd-esitamine/dividendi-maksustamine).

## 5. Eemalda kohalik seanss

```sh
./emta logout
```

Käsk eemaldab salvestatud seansi arvuti võtmehoidlast, kuid ei tühista seda e-MTA serveris. Ettevõtte vahetamiseks logi uuesti sisse. Ära jaga QR-koodi, seansiandmeid, deklaratsioone ega töötlemata veateateid avalikes kanalites.
