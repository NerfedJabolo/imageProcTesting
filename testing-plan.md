# Testimisplaan - Image Processing Project

## Projekti kirjeldus

Projekt on lihtne pilditöötluse rakendus Go keeles, mis võimaldab:

- Laadida pilte failist
- Rakendada heleduse transformatsiooni pikslitele
- Kvantiseerida pildi värve (vähendada värvitasemete arvu)
- Salvestada töödeldud pilte PNG formaadis

## Testimise eesmärk

Eesmärk on kontrollida pilditöötluse põhifunktsionaalsusi, et veenduda:

- Piltide laadimine ja salvestamine töötab korrektselt
- Transformatsioonid rakenduvad õigesti pikslitele
- Kvantiseerimine vähendab värve ootuspäraselt

## Testitavad funktsionaalsused

| Testi nr | Funktsionaalsus                     | Miks testida                                      | Oodatav tulemus                                      |
| -------- | ----------------------------------- | ------------------------------------------------- | ---------------------------------------------------- |
| 1        | `LoadImage` funktsioon              | Kontrollida, et pilt laetakse failist õigesti     | Funktsioon tagastab image.Image objekti ilma veata   |
| 2        | `SavePNG` funktsioon                | Kontrollida, et pilt salvestatakse PNG formaadis  | PNG fail luuakse ja kirjutatakse kettale             |
| 3        | `Transform` funktsioon (factor=4.0) | Kontrollida, et heleduse suurendamine töötab      | Kõik värviväärtused on kahekordistatud (klambritult) |
| 4        | `Quantize` funktsioon (levels=4)    | Kontrollida, et kvantiseerimine 4 tasemele töötab | Värvid on ainult 0, 85, 170, või 255                 |
| 5        | `ProcessImage` funktsioon           | Kontrollida, et kombineeritud töötlus töötab      | Transform ja Quantize rakenduvad järjestikku         |
| 6        | `clamp` funktsioon                  | Kontrollida, et väärtuste piiramine töötab        | Negatiivsed → 0, üle 255 → 255                       |

## Testimisraamistik

- Kasutatakse Go sisseehitatud **testing** paketti
- Testide käivitamiseks: `go test`
- Kattevuse raport: `go test -cover`

## Testimise sammud

1. Käivita testid käsuga `go test ./...`
2. Veendu, et kõik testid läbivad (`PASS`)
3. Vaata kattevust: `go test -cover ./...`

## Oodatavad tulemused

- Kõik testid peaksid läbima edukalt
- Koodikate peaks olema vähemalt 80%
- Servajuhtumid peaksid olema käsitletud (nt. tühi pilt, negatiivsed väärtused, jne.)
