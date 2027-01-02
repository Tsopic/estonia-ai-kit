# Kuidas kontrollida TSD-d, saldosid ja ettemaksukontot e-MTA käsureatööriistaga

`emta` näitab aasta deklaratsioonide loetelu ja valitud TSD koondvormi maksusummasid (koodid 110 kuni 119). Lisa 7 ja INF 1 lugemiseks sobib toetatud vaatamislink või kohalik tabel. Saldosid saad vaadata valitud kuupäeva seisuga ja nõuete koondsummasid tänase seisuga. Ettemaksukonto väljavõtte saad küsida e-MTA-st või lugeda kohalikust failist. Välja maksmata jäänud dividendi kohta saab luua paranduse mustandi. Esitada saab INF 14 aastadeklaratsiooni, kui täita tuleb ainult III osa. TSD andmete jaoks loeb tööriist e-MTA veebilehe HTML-i ja võib pärast lehe muutumist ridu vahele jätta.

## Võrdle Tehtu andmeid e-MTA andmetega

Alusta [Tehtu MCP-st](https://docs.tehtu.com/et/CLAUDE_GUIDE#estonia-ai-kit). Kui midagi jääb puudu, kontrolli Tehtu veebirakendust või kasuta Tehtu käsurida, kui sul on selleks õigused. Kui vajad kinnitust e-MTA-st, kasuta siin kirjeldatud tööriista või vaata andmeid ise portaalist. Tehtu ühendus ei anna ligipääsu e-MTA-le.

- **Ettevõte ja periood.** Kontrolli mõlemas süsteemis registrikoodi ja perioodi. Lisa päringule `--company`. Kui vahetad Tehtus ettevõtet, kontrolli ka e-MTA-s, keda esindad. Kui õigused puuduvad või registrikoodid erinevad, peatu.
- **Aasta lõpp.** Vaata käsuga `emta balance` saldot majandusaasta viimasel päeval ja käsuga `emta prepayment` ettemaksukonto liikumisi. Käsk `emta claims` näitab nõudeid tänase seisuga. Enne makse koostamist kontrolli maksu, perioodi ja kasutatavat ettemaksu.
- **KMD ja TSD.** Võrdle toetatud vormingus faile ning kontrolli e-MTA-s eraldi esitatud versiooni ja esitamise kinnitust. KMD-d ega TSD-d selle tööriistaga esitada ei saa.
- **INF 14 III osa.** Tehtu tööriist `get_inf14_status` kontrollib faili koostamise tingimusi. Käsk `emta inf14 status` võrdleb XML-faili e-MTA andmetega. Küsi impordiks ja esitamiseks eraldi nõusolekut. Kontrolli pärast esitamist vastuvõtukinnitust.

Kui toimingu tulemus jääb ebaselgeks, kontrolli enne uut katset seisu portaalis. Hoia ekspordifailid, Smart-ID koodid, QR-koodid ja sisselogimislingid vestlusest ja logidest väljas.

## 1. Ehita tööriist

Vaja on Giti, [Go versiooni 1.25.5 või uuemat](https://go.dev/dl/), Smart-ID-d, õigust ettevõtte deklaratsioone vaadata ja töötavat operatsioonisüsteemi võtmehoidlat. Linuxis sobib näiteks avatud GNOME Keyring.

```sh
git clone https://github.com/tehtu/estonia-ai-kit.git
cd estonia-ai-kit/cli/emta
go build -trimpath -o emta .
./emta --help
```

Abitekstis peaksid nägema käske `login`, `logout`, `company`, `inf14`, `tsd`, `balance`, `claims` ja `prepayment`. Kui sul on juba selle forki puhas `main`-haru, käivita kaustas `cli/emta` uuendamiseks `git pull --ff-only origin main` ja korda ehituskäsku.

## 2. Logi sisse ja vali ettevõte

T3 Code’is palu agendil avada Smart-ID QR-kood T3 brauseripaneelis. [T3 juhis](../../plugins/emta/skills/emta/references/t3.md) kasutab Unixis valikut `--qr-fd`, et edastada vaaturi ajutine aadress otse tööriistade vahel. QR-kood uueneb kuni kaks minutit. Kinnita ainult telefonis.

Kui käivitad tööriista ise, kasuta järgmist käsku.

```sh
./emta login --qr-window
```

Käivita käsk arvutis, mille brauserit näed. Smart-ID QR-kood avaneb vaikebrauseris ja uueneb automaatselt. Skanni kood Smart-ID rakendusega, kontrolli telefonis teenust ja kinnita ainult enda algatatud sisselogimine. Pärast autentimist kaob kood. Tulemus kuvatakse terminalis. Kui brauser ei avane, katkesta käsk ja kasuta terminalis käsku `./emta login`.

Kood luuakse samas arvutis. Vaatur kuulab ainult aadressil `127.0.0.1` ja töötab autentimise ajal. Ära jaga akna aadressi ega QR-koodi. Kui lehe uuesti laadid, alusta sisselogimist uuesti.

Kui esindatavaid on mitu, vali terminalis ettevõte nime ja registrikoodi järgi. Ainsa esindatava valib tööriist ise. Valiku saad ette anda käsuga `./emta login --qr-window --company 12345678`. Asenda näidiskood ettevõtte registrikoodiga. Kontrolli terminalis valitud ettevõtet ja jätka alles pärast seansi salvestamise kinnitust.

### Ettevõtte vahetamine sama Smart-ID seansi ajal

```sh
./emta company list
./emta company use --company 12345678
```

Asenda näidiskood ettevõtte registrikoodiga. Nimekirjas on ainult Eestis registreeritud juriidilised isikud, keda saad esindada. Hoia nimekiri enda teada. Mõlemad käsud toetavad valikut `--json`. Käsk `company use` kontrollib valitud ettevõtet e-MTAs ja salvestab valiku võtmehoidlasse alles pärast kontrolli.

Korraga saab esindada ühte ettevõtet. Deklaratsiooni esitamise ajal ära vaheta esindatavat teises aknas ega seadmes. Samas arvutis saab ühe kasutaja nimel korraga käivitada ühe e-MTA võrgukäsu. Kui vahetamine katkeb, võib e-MTAs olla valitud teine ettevõte kui võtmehoidlas. Korda käsku `company use` ja kontrolli tulemust. Aegunud seansi korral logi Smart-ID-ga uuesti sisse.

## 3. Leia õige kuu deklaratsioon

```sh
./emta tsd list --year 2026 --company 12345678
```

Kasuta näidetes oma ettevõtte registrikoodi. Valik `--company` kontrollib esindatavat e-MTA lehelt, ka vana seansi korral. Uue seansi puhul jätab tööriist valitud Eesti ettevõtte registrikoodi meelde. Kui esindatav ei klapi, vali õige ettevõte käsuga `company use`.

Vali väljamakse aasta. Ilma parameetrita `--year` kuvatakse jooksev aasta. Kontrolli esindatava nime, perioodi (`Period`), esitamisaega (`Submitted`) ja olekut (`Status`). Kui sama kuu kohta on mitu versiooni, kasuta kehtivat esitatud deklaratsiooni. Kahtluse korral kontrolli versiooni portaalis.

Kopeeri veerust `ID` deklaratsiooni tunnus. Asenda järgmises näites `123456` selle tunnusega.

```sh
./emta tsd show 123456 --company 12345678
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

Kontrolli enne lisa avamist sama tunnusega koondvormi.

```sh
./emta tsd annex7 123456 --company 12345678
./emta tsd inf1 123456 --company 12345678
```

Need katselised käsud kasutavad vaid sama deklaratsiooni üheselt tuvastatavat vaatamislinki. Tööriist võrdleb lisa ja koondvormi esindatavat, perioodi, olekut ja valuutat. Kui linki ei leita, salvesta e-MTA-st vastav tabel. Allolevad käsud töötavad ka ilma sisselogimiseta. Kontrolli failis ettevõtet ja perioodi.

```sh
./emta tsd annex7 --file lisa7.html
./emta tsd inf1 --file inf1.csv --json
./emta prepayment --file konto.csv --from 2026-07-01 --to 2026-10-31
```

Sobib UTF-8 CSV või HTML-tabel kuni 32 MiB. Kõik kolm käsku toetavad valikut `--json`. Failivorminguid on testitud näidisandmetega. Võrdle väljundit originaaliga.

- Lisa 7 real peavad olema kood ja summa. Kirjeldus võib asuda enne või pärast koodi. Mitmemõõtmelisi tabeleid käsk ei loe.
- INF 1 tabeli päis võib olla näiteks `13000;13020;13050;13060`. Tunnuste veerud on maskeeritud. Nimed ja summad jäävad nähtavaks.
- Ettemaksukonto tabeli päis võib olla näiteks `Kuupäev;Summa;Kande liik;Selgitus`. Kuupäevafilter hõlmab mõlemat piiri. Liik `unknown` tähendab, et rea põhjal ei saa eristada laekumist kohustuse katmisest. Väljund sisaldab ka algseid veerge.

Kood 114 üksi ei näita, kas konkreetsele dividendile rakendati maksuvabastust või kuidas pangamakse jaotati. Vaata ka [MTA juhendit dividendi maksustamise kohta](https://emta.ee/ariklient/maksud-ja-tasumine/tulumaks-ja-sotsiaalmaks/deklaratsiooni-tsd-esitamine/dividendi-maksustamine).

## 5. Vaata saldosid ja nõudeid

Kasuta sama ettevõtte salvestatud Smart-ID seanssi. Asenda näidiskood ettevõtte registrikoodiga. Käsud kontrollivad esindatavat ja loevad e-MTA andmeid neid muutmata.

```sh
./emta balance --company 12345678 --as-of 2026-12-31
./emta balance --company 12345678 --as-of 2026-12-31 --basis mta --json
./emta claims --company 12345678 --json
```

Käsk `balance` loeb e-MTA saldopäringu valitud kuupäeva seisuga. Tulemus sisaldab ettemaksukontode saldosid kontoliikide kaupa ning nõudeid koos kogusummaga. Vaikimisi kasutatakse tekkepõhist vaadet (`--basis accrual`), kus intress kuvatakse eraldi. Valik `--basis mta` kasutab Maksu- ja Tolliameti aruandekuu sulgemise järgset vaadet ega kuva eraldi intressisummat. Saldopäring ei ole allkirjastatud tõend.

Aasta lõpu võrdluseks vali majandusaasta viimane päev. Tekkepõhine päring arvestab ka hilisemaid parandusi, mis puudutavad varasemat perioodi. MTA aruandekuu vaates kajastuvad pärast kuu sulgemist tehtud parandused esimeses avatud perioodis. Kui deklaratsioone hiljem parandatakse, korda enne aastaaruande kinnitamist tekkepõhist päringut.

Käsk `claims` näitab e-MTA töölaua ametlikke koondsummasid tänase seisuga, sealhulgas saabunud ja tulevase tähtpäevaga nõudeid ning intressi. See ei näita varasema kuupäeva seisu. Ära kasuta seda käsu `balance` kuupäeva nõuete saldo tõendamiseks.

## 6. Küsi ettemaksukonto väljavõte

```sh
./emta prepayment --company 12345678 --from 2026-07-01 --to 2026-10-31
./emta prepayment --company 12345678 --from 2026-07-01 --to 2026-10-31 --account R --json
./emta prepayment --company 12345678 --from 2026-07-01 --to 2026-10-31 --account E --pdf valjavote.pdf
```

Käsk loeb valitud kontoliigi väljavõtte e-MTA-st. Kuupäevavahemik hõlmab mõlemat piiri. Vaikimisi küsitakse ettemaksukonto (`E`) väljavõtet. Riigilõivu ja tagatise konto jaoks kasuta `--account R`. Teiste kontoliikide koodid leiad käsu `balance` tulemusest.

Valik `--json` tagastab andmed JSON-vormingus. Valik `--pdf UUSFAIL` salvestab e-MTA-st saadud PDF-i uude kohalikku faili. Olemasolevat faili üle ei kirjutata. Vali kas `--json` või `--pdf`. Need käsud ei muuda portaalis andmeid.

Kohaliku väljavõtte lugemiseks kasuta endiselt valikut `--file`. See töötab ilma sisselogimiseta ning seda ei saa kombineerida valikutega `--company`, `--account` ega `--pdf`. Kontrolli ettevõtet ja kuupäevi algsest failist.

## 7. Valmista ette dividendiparandus

Käsk toetab eestikeelses e-MTA-s perioode alates 2025. aastast. INF 1 vormil peab olema üks Eesti residendist füüsiline isik ja üks maksustatav dividend (DK). Kontrolli pangakontosid ja muid arveldusi. Küsi omanikult kinnitust, et kogu väljamakse jäi sel kuul tegemata nii rahas, muus varas kui ka tasaarvestusena.

Asenda näidisandmed tegelike väärtustega. Käivita esmalt eelvaade ja kontrolli maksusummasid. Valik `--create-draft` loob e-MTA-s esitatud deklaratsiooni koopia põhjusega „Väljamakset tegelikult ei toimunud“ (VET).

```sh
set -- tsd prepare-dividend-correction 123456 --company 12345678 --period 2026-02 --amount 1234.56
./emta "$@"
./emta "$@" --create-draft --confirm-no-payout
```

Kasuta numbri `234567` asemel vastuses olevat tunnust `draft_id`. Esimene käsk võrdleb koopiat algse deklaratsiooniga. Teine tühjendab lisa 7 koodi 7008, eemaldab vormilt INF 1 sama väljamakse ja käivitab e-MTA kontrolli. Kui e-MTA loeb alles jäänud tühja INF 1 vormi veaks, eemaldab käsk selle ja kordab kontrolli.

```sh
./emta "$@" --draft-id 234567
./emta "$@" --draft-id 234567 --update-draft --confirm-no-payout
```

Muudatused salvestuvad mitmes etapis. Tõrke korral vaata enne jätkamist olemasolev mustand e-MTA-s üle. Juba muudetud mustandi kontrollimiseks kasuta valiku `--update-draft` asemel `--check-draft`. Mõlemad käivitavad toimingu e-MTA-s. Olek `draft_verified_not_submitted` tähendab, et kontrollitud mustand on esitamata. Vaata muud lisad enne eraldi esitamist üle. Paranduse jõustumiseni kehtib algne deklaratsioon.

## 8. Esita INF 14 III osa

Kontrolli, et deklareerida tuleb ainult tervise edendamise kulud. XML-faili juurelemendi `inf14` all peavad olema registrikood (`regKood`), aasta (`aasta`), kulu täiseurodes (`c22200_kulud_kokku`) ja töötajate arv (`c22210_tootajate_arv`). Iga töötaja loe üks kord. e-MTA näitab aastadeklaratsiooni neljandas kvartalis.

```sh
set -- --company 12345678 --year 2026 --file inf14.xml
./emta inf14 check "$@"
./emta inf14 status "$@"
```

Esimene käsk kontrollib faili kohalikus arvutis. Teine küsib e-MTA-st deklaratsiooni oleku ja võrdleb olemasolevat deklaratsiooni algfailiga. Veendu, et keegi teine samal ajal deklaratsiooni ei muuda. Ainult oleku `No records` korral loo mustand käsuga `./emta inf14 import "$@"`. Kui aasta kohta on juba kirje olemas, siis import peatub.

Kontrolli mustandi olekut `In preparation`, summat ja töötajate arvu. Asenda näidises `123` mustandi tunnusega `id`. **Järgmine käsk esitab deklaratsiooni.**

```sh
./emta inf14 submit "$@" --draft-id 123
```

Esitamist kinnitab olek `Confirmed`. Säilita registreerimisnumber. Tõrke korral kontrolli esmalt olekut käsuga `./emta inf14 status "$@"`, kasutades sama algfaili. Tööriist ei toeta parandamist, mitut sama aasta kirjet ega muid INF 14 osi.

## 9. Eemalda kohalik seanss

```sh
./emta logout
```

Käsk eemaldab salvestatud seansi arvuti võtmehoidlast, kuid ei tühista seda e-MTA serveris. Kui soovid vahetada ettevõtet sama seansi ajal, kasuta enne väljalogimist käsku `company use`. Ära jaga QR-koodi, seansiandmeid, deklaratsioone ega töötlemata veateateid avalikes kanalites.

## Võrdle deklaratsiooni e-MTA ekspordiga

Hoia mõlemad failid privaatsena. Käsud töötavad võrguühenduseta ja väljastavad võrreldud summad JSON-vormingus. Esitamise olekut kontrolli eraldi e-MTAs.

```sh
./emta kmd compare --company 12345678 --period 2026-11 --file sisend.xml --export pohivorm.zip
./emta tsd compare-contribution --company 12345678 --period 2026-03 --file sissemakse.xml --export tsd.xml
```

Laadi KMD6 põhivorm alla e-MTA ingliskeelsest vaatest ZIP- või CSV-failina. Võrdlus hõlmab 24% määraga maksustatavaid tehinguid, sisendkäibemaksu, võimalikku kauba ühendusesisest soetamist ning tasumisele kuuluvat või enammakstud käibemaksu. Kontrolli KMD INF-i eraldi. TSD puhul laadi koondvormilt alla XML-fail. Võrrelda saab ainult üht esmast omakapitali sissemakset lisal 7, kui varasem saldo ja maksukohustus puuduvad. Erinevuse või toetamata vormingu korral lõpetab käsk töö veateatega.

## Litsents ja kontaktid

[Tehtu](https://tehtu.com/et/) (OÜ HMB tech) haldab seda [Stefano Amorelli loodud projekti](https://github.com/stefanoamorelli/estonia-ai-kit) edasiarendust. Tarkvara litsents on [GNU AGPLv3](./LICENSE). Vaata [autorluse ja litsentsi teavet](../../NOTICE.md). Litsentsi kohta kirjuta aadressil [legal@tehtu.com](mailto:legal@tehtu.com) ja turvaprobleemidest teata aadressil [security@tehtu.com](mailto:security@tehtu.com).
