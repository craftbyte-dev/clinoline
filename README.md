# clinoline

clinoline reduces cave survey data. It reads the tape, compass and clino
readings from a survey book, corrects them for the instruments, for
magnetic north and for the map grid, closes the loops by least squares, and
then reports on the result and draws it.

It is written in Go with nothing beyond the standard library, and it runs
the same on Linux, macOS and Windows.

```
go build ./cmd/clinoline
```

## What it does

| Command | What it is for |
| --- | --- |
| `check` | query anything in the book that looks wrong before the survey is drawn up |
| `reduce` | close the loops and list the position of every station |
| `loops` | list the loops, worst closure first, against a percentage limit |
| `blunders` | point at the leg most likely to be misread, and guess how |
| `stats` | surveyed length, depth, extent and passage volume, overall or by survey |
| `history` | length surveyed by trip, by year and by surveyor |
| `leads` | the leads, digs, avens and sumps still open, deepest first |
| `plan` | the plan as SVG, with walls, names and colouring by depth |
| `elevation` | the extended elevation, or a projected one, as SVG |
| `export` | stations as CSV, or the centre line as a layered DXF for CAD |
| `calib` | instrument corrections from a calibration course |
| `diff` | which stations a change to the survey moved |
| `station` | everything about one station and the legs that meet it |

`clinoline help <command>` lists a command's options, and `clinoline help
format` summarises the file format.

## The file format

A survey file is read a line at a time; `#` starts a comment. A line whose
first word is a directive sets something up, and any other line is a row of
readings, normally `from to tape compass clino`.

```
survey entrance
  date 2025-02-14
  team "Rhian Morgan" book
  team "Dev Patel" instruments
  declination -1.46
  fix e0 412530.00 318204.00 342.00

  e0 e1 12.02   -     DOWN          # a plumbed pitch
  e1 e2  6.38 117.9/298.1 -13.8/+13.6   # fore and back readings
  e2 -   1.92 044.0 +03.0           # a splay to the wall
  walls e2 1.2 0.8 2.5 0.3          # left, right, up, down
  mark lead e2 "draughting crawl on the left"
end entrance
```

Readings can be in metres, feet or yards, and degrees, grads, mils or
percent, set with `units`. Instrument errors are corrected with `calibrate`.
The declination can be given outright or looked up by survey date from a
`magnetic` table. Rows can also be diving data (`data diving`, with depth
gauge readings), offsets (`data cartesian`, for GPS legs between
entrances) or topofil counter readings (`data topofil`). Large surveys are
split into files joined with `include`, and the stations of different
surveys are joined with `equate`.

## How the loops are closed

Each leg is given a covariance from the standard deviations of its readings,
carried through the reduction. A leg read from both ends has the variance
of each angle it was backsighted on halved. The network is split into
traverses between junctions. The junctions are placed by weighted least
squares, solved by sparse elimination in minimum degree order, so a survey
of thousands of legs closes in a fraction of a second. Each traverse's
misclosure is then shared along it in proportion to the covariance built up
so far.

The same solution gives the covariance of every junction, which `blunders`
uses to standardise each traverse's residual. A traverse that disagrees
with the rest of the network scores high. Its legs are then tried for the
usual mistakes: a compass read from the wrong end, a clino sign lost,
stations swapped, a tape or compass misread.

## Examples

`examples/blackmoss` is a small made-up cave in four files. It has a
shaft, a streamway with an oxbow, a high level passage, a dived sump and a
second entrance tied in by GPS. `examples/course.svy` is a calibration
course with errors planted in it. Every command is run over both by the
tests.

```
clinoline loops examples/blackmoss/blackmoss.svy
clinoline plan -depth -names -o blackmoss.svg examples/blackmoss/blackmoss.svy
clinoline calib examples/course.svy
```

## Development

The tests live under `tests/`, one package for each package of the tool,
and include fuzz targets for the readers and for whole files. CI runs
gofmt, vet, staticcheck and the tests on all three platforms, with a
coverage floor and a short fuzzing run.

```
go test ./...
go test ./tests/svy -run '^$' -fuzz '^FuzzParse$' -fuzztime 30s
```
