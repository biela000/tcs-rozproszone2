# Rozproszony BFS Zhu i Cheunga: wersja asynchroniczna

Implementacja algorytmu z pracy Y. Zhu, T.-Y. Cheung, *A new distributed
breadth-first-search algorithm*, Information Processing Letters 25 (1987).

## Struktura

| Plik           | Zawartość                                                                                                      |
| -------------- | -------------------------------------------------------------------------------------------------------------- |
| `main.go`      | flagi, wczytanie lub wygenerowanie sieci, uruchomienie, podsumowanie                                           |
| `network.go`   | asynchroniczna sieć: jedna gorutyna = jeden węzeł, kanały z buforem 1, kolejka FIFO na każde łącze, logi, statystyki |
| `message.go`   | typy wiadomości: `INIT`, `LABEL(k, lev)`, `ECHO(k, status)` ze statusem `keepon` / `stop` / `end`              |
| `node.go`      | **stan węzła (`BFSNode`) i kod obsługi jednej wiadomości (`HandleMessage`)**: tu jest algorytm                 |
| `graph.go`     | graf: wczytywanie listy krawędzi, generatory, sekwencyjny BFS do sprawdzania                                   |
| `verify.go`    | sprawdzenie wyniku ze specyfikacją                                                                             |
| `bfs_test.go`  | testy                                                                                                          |
| `examples/`    | graf z prezentacji, trójkąt                                                                                    |

Cały algorytm jest w `node.go`; reszta to sieć i uruchamianie.

## Model w kodzie

- Węzeł zna tylko listę swoich sąsiadów. Stan węzła to zmienne z artykułu:
  `Labeled`, `Parent`, `Level`, `SendTo`, `Child`, `Echoed(j)`. Mapa `Echoed`
  pamięta, od kogo jeszcze czekamy na `ECHO`.
- `HandleMessage(m)` to dokładnie trzy sekcje pseudokodu: *on receiving INIT / LABEL / ECHO*.
  Węzeł obsługuje jedną wiadomość naraz i zwraca wiadomości do wysłania.
- Każdy węzeł działa we własnej gorutynie i dostaje wiadomości kanałem z buforem 1.
- **Asynchroniczność.** Każde łącze `u->v` ma własną kolejkę FIFO wiadomości w drodze, tak jak w modelu.
  W każdym kroku sieć (w `main` przez `Network.Run`) wybiera jedno niepuste łącze, dostarcza pierwszą
  wiadomość z jego kolejki kanałem gorutynie odbiorcy i czeka na wiadomości, które ta wyśle.
  Wiadomości z różnych łączy mogą się więc dowolnie wyprzedzać, ale na jednym łączu kolejność jest zachowana.
  - `-order random` (domyślnie): łącze wybierane pseudolosowo; ten sam `-seed` daje ten sam przebieg,
    różne seedy dają różne dopuszczalne wykonania asynchroniczne.
  - `-order fifo`: zawsze najstarsza wiadomość w całej sieci, co odpowiada równym opóźnieniom
    (przebieg jak na slajdach).
- **Czas** liczymy zegarem Lamporta: wiadomość dociera 1 jednostkę po chwili, w której nadawca ją wysłał,
  a węzeł przesuwa zegar do najpóźniejszej otrzymanej wiadomości. To długość najdłuższego łańcucha
  przyczynowego; przy `-order fifo` jest to czas przy równych opóźnieniach.

## Uruchomienie

Wymagany Go zgodny z wersją w `go.mod`.

```sh
go run . -order fifo                            # graf z prezentacji: przebieg jak na slajdach, 24 wiadomości
go run . -seed 3                                # losowa kolejność: tu LABEL od C wyprzedza LABEL od B, rodzicem D jest C
go run . -graph examples/slajdy.txt -root D     # ten sam graf, inny korzeń
go run . -graph examples/trojkat.txt            # 12 wiadomości, ograniczenie z artykułu to 10
go run . -gen grid -n 25 -v=false
go run . -gen random -n 300 -p 0.03 -seed 5 -v=false
go run . -delay 500ms                           # śledzenie na żywo, 0,5 s między krokami
go test ./...                                   # testy
```

### Flagi

| Flaga | Domyślnie | Znaczenie |
|---|---|---|
| `-graph` | | plik z listą krawędzi `u v` (nazwy dowolne, `#` to komentarz) |
| `-gen` | `example` | `example`, `path`, `cycle`, `star`, `grid`, `complete` lub `random` |
| `-n`, `-p` | 10, 0.2 | liczba wierzchołków; dla `random` prawdopodobieństwo dodatkowej krawędzi |
| `-root` | pierwszy | nazwa korzenia |
| `-order` | `random` | `random` (losowe niepuste łącze) lub `fifo` (najstarsza wiadomość w sieci) |
| `-seed` | 0 | seed kolejności i `-gen random`; `0` oznacza losowy seed (wypisywany w podsumowaniu) |
| `-delay` | 0 | opóźnienie między uruchomieniami węzłów, np. `500ms` |
| `-v` | true | logi `krok N`, `X wysłał M do Y` i zdarzenia w węzłach |
| `-maxsteps` | 10 000 000 | limit kroków |

### Wyjście

Przy `-v` program loguje każdy krok (`=== krok N: Y odbiera M od X ===`), każdą wysłaną wiadomość
(`X wysłał M do Y`) i zdarzenia w węzłach (oznaczenie, nowa iteracja, `COMPLETED`). Na końcu wypisuje:

- liczbę kroków i iteracji korzenia oraz głębokość drzewa,
- **liczbę wiadomości** według typu i statusu, z ograniczeniem z artykułu i poprawionym,
- **czas**: najdłuższy łańcuch przyczynowy,
- drzewo BFS (dla małych grafów),
- sprawdzenie specyfikacji: poziomy równe odległościom z sekwencyjnego BFS, spójne zbiory `Parent` i `Child`,
  `COMPLETED` w korzeniu, brak wiadomości w drodze po `COMPLETED` (fakt D), dokładnie 4 wiadomości
  na każdej krawędzi spoza drzewa.

## Uwaga o ograniczeniu z artykułu

Dowód twierdzenia liczy D iteracji. Jeśli jednak liście drzewa mają innych sąsiadów, potrzebna jest
iteracja D+1: liście wysyłają LABEL, dostają `stop` i dopiero wtedy odpowiadają `end`. Ta iteracja
przechodzi po całym drzewie, więc kosztuje dodatkowo do 2(|V| − 1) wiadomości. Najmniejszy
przykład to trójkąt: 12 wiadomości, a wzór z artykułu daje 10. Rząd O(|V|²) się nie zmienia.
`verify.go` sprawdza poprawione ograniczenie |V|(|V| − 1) + 2(|V| − 1) + 4(|E| − |E_B|).
