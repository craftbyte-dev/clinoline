# clinoline

clinoline reduces cave survey data. It reads the tape, compass and clino
readings from a survey book, corrects them for the instruments and for
magnetic north, closes the loops by least squares, and reports and draws
the result.

It is written in Go with no dependencies beyond the standard library.

## Building

```
go build ./cmd/clinoline
```

## A first survey

```
survey entrance
  date 2025-02-14
  team "A. Rees" tape
  declination -1.8
  fix e0 451203.2 5402311.7 312.4
  e0 1 12.40 041.5 -05.0
  1  2  8.20 090/270.5 -10/+10
  2  3  4.00 - DOWN
end
```

```
clinoline reduce entrance.svy
clinoline loops entrance.svy
```

Run `clinoline help` for the list of commands.
