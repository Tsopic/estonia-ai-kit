# Majandusaasta aruanne e-äriregistris

Käsureatööriist ja MCP kasutavad samu kontrolle. Avaliku registrikaardi päringuks pole vaja andmebaasi ega sisselogimist. Aruande koostamiseks jäävad andmed kohalikku protsessi. MCP kasutamisel näeb sisendit ka MCP klient. Ära saada isikuandmeid, ligipääsuvõtmeid ega brauseri sisu logidesse.

## Kontrolli Tehtus koostatud aruannet

Vaata esmalt [Tehtus](https://docs.tehtu.com/et/ANNUAL_REPORT_GUIDE) aruande ajalugu ja valmidust. Tehtu MCP tööriistad `list_annual_report_years` ja `get_annual_report_readiness` aitavad valida perioodi ning leida koostamist takistavad vead. Kui vajad avaliku registri kinnitust, kasuta siin kirjeldatud tööriista `get_annual_report_status` sama registrikoodi ning majandusaasta algus- ja lõppkuupäevaga.

Kui Andmesild on mustandi juba saatnud, ava see e-äriregistris ning kontrolli ka pooleliolevaid ja menetluses olevaid aruandeid. Ära loo teist mustandit. Võrdle mõlema aasta näitajaid portaali salvestatud andmetega. Juhatuse liige kontrollib ja allkirjastab aruande ise. Esitamine on eraldi toiming. Säilita lõplik aruanne ja registri vastuvõtukinnitus.

[Tehtu](https://tehtu.com/et/) haldab seda edasiarendust [AGPLv3 litsentsi](../../NOTICE.md) alusel.

## Paigaldamine

Kasuta Node.js 22.12 või uuemat versiooni. Käivita hoidla juurkaustas järgmised käsud.

```sh
npm ci --ignore-scripts --no-audit --no-fund
npm run build --workspace mcp/rik
node mcp/rik/dist/annual/cli.js annual --help
```

Allpool tähistab `rik` käsku `node mcp/rik/dist/annual/cli.js`. MCP käivitub käsuga `node mcp/rik/dist/index.js --annual-only`. Ilma selle valikuta on saadaval ka ülejäänud RIK tööriistad, sealhulgas `get_annual_reports`. [Agendi tööjuhend](../../plugins/rik/skills/rik-annual/SKILL.md) kirjeldab T3 brauseris vormide täitmist.

## Kontroll ja ettevalmistus

```sh
umask 077
rik annual status --company "$CODE" --start "$START" --end "$END"
rik annual prepare --file mcp/rik/examples/micro.json
rik annual prepare --file "$REPORT" --output "$PLAN"
rik annual portal
rik annual plan --file "$REPORT" --draft "$SECTION"
rik annual compare --file "$REPORT" --observed "$READBACK"
rik annual receipt --company "$CODE" --start "$START" --end "$END" --output "$RECEIPT"
```

| MCP tööriist | Sisend | Tulemus |
|---|---|---|
| `get_annual_report_status` | `registryCode`, `start`, `end` | Ühe perioodi olek, esitamise kuupäev või tähtaeg ja allikas |
| `prepare_micro_report` | [Aruande näidis](examples/micro.json) | Vormide kirjed täiseurodes, mõlema aasta summad ja kasumi jaotamise ettepanek |
| `plan_micro_report_fields` | `report`, `draft` | Ühe vormi tühjade väljade täitmise plaan või vastuolud |
| `compare_micro_report` | `report`, `observed` | Portaalist eraldi loetud andmete erinevused väljanimede järgi |

Registrikood on kaheksakohaline tekst ja kuupäevad kujul AAAA-KK-PP. `VALID` tähendab ühte kehtivat aruannet koos esitamise kuupäevaga. `NOT_FILED` tähendab registrikaardil olekut „Esitamata“. Kontrolli portaalis ka pooleliolevaid aruandeid. `UNKNOWN` või päringu tõrke korral peatu. Avalikku seisu tõendav `receipt` loob faili ainult olekus `VALID`. Säilita lisaks registri enda vastuvõtukinnitus ja lõplik aruanne.

## Millal näidist kasutada

Näidisandmed on väljamõeldud. Tööriist katab kalendriaastaga mikroettevõtja lühendatud aruande, kasumiaruande skeemi 1, ühe müügitulu tegevusala ja kogu kasumi jaotamata jätmise ettepaneku. Kasuta seda ainult siis, kui kõik kirjed mahuvad näidise väljadele. Mõlema aasta bilansis on varadena üksnes raha ja finantsinvesteeringud. Muud omakapitali muutused, täiendavad kululiigid, tulumaks ja muud eraldi avalikustamist nõudvad asjaolud vajavad eraldi käsitlust.

Kontrolli enne sisestamist ettevõtja liigitust mõlemal aastal ja kinnita selle aasta mikroaruande õigus väljaga `microEligibilityVerified`. Programm ei otsusta liigitust ega EMTAK koodi õigsust. Täida muud kinnitused juhtkonna tegelike andmete järgi. Tegevusala kood on viiekohaline tekst. Töötajate arv on aasta keskmine. Kõik rahasummad väljal `current` ja `previous` on märgiga täisarvud sentides. Kulud ja sissemaksmata osakapital on miinusega. Kui võrdlusandmed on korrigeeritud, märgi `restated` tõeseks ja lisa `correctionNote`. Ära kasuta parandamata automaateksporti. Ümardamisel võib põhjendatud ühe euro suuruse erinevuse märkida vastava aasta väljale `otherFinanceRoundingEUR` väärtusega 1 või -1. See mõjutab ainult täiseurodes esitatavaid muid finantstulusid ja -kulusid.

## Kavandi täitmine ja kontroll

`portal` annab ametliku sisenemislingi. Logi sisse brauseris. Vali õige ettevõte ja kontrolli perioodi. `plan` kasutab ühte värskest brauserivaatest loetud vormiosa. Siin on väljamõeldud näide.

```json
{
  "registryCode": "10000000",
  "start": "2026-01-01", "end": "2026-12-31",
  "previousStart": "2025-01-01", "previousEnd": "2025-12-31",
  "template": "MICRO_EUR_SCHEME_1",
  "state": "EDITABLE_DRAFT", "matchingDrafts": 1,
  "section": "balance",
  "fields": [
    {"key": "current.cash", "ref": "e12", "value": null},
    {"key": "previous.cash", "ref": "e13", "value": 2100}
  ]
}
```

Vormi osad on `balance`, `income`, `notes`, `activity` ja `proposal`. Võta väljade nimed tulemuse `forms` struktuurist. Kasuta tühja välja jaoks väärtust `null`. Null eurot on arv 0. Tööriist kontrollib avalikku seisu ja kasutaja antud välju. Brauseriseanssi ta ise ei loe ega muuda. Vastuolu korral on kogu vormiosa täitmise plaan tühi.

Pärast salvestamist loe portaali andmed uuesti. `compare` ootab täpselt `forms` kujul sõltumatult loetud väärtusi täiseurodes. Puuduvad või üleliigsed väljad annavad vea. Kontrolli ka kõiki muid kohustuslikke välju. Osanik otsustab kasumi jaotamise eraldi. Allkirjastamine ja esitamine toimuvad portaalis.

Käsu väljumiskood 1 tähendab viga. Kood 2 tähistab ebaselget olekut, kehtiva aruande puudumist tõendi küsimisel, vastuolu või erinevust. `--output` loob uue omanikuõigustega faili ega kirjuta vana üle. `--file -` loeb aruande standardsisendist.
