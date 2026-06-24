# pmetrics

Prompt collections grow by copy paste, so the same boilerplate phrase ends up
in dozens of entries. pmetrics reads newline delimited prompt files and reports
the ones that are long, redundant, or both.

## what it does

- streams every `*.txt` file in a directory with a `bufio.Scanner` and a 1 MiB line cap
- per prompt: rune length, word count, unique word count, repeat ratio (1 - unique/words)
- repeated two word phrases across the whole collection, sorted by count
- table output sorted longest first, ties broken by file then line
- blank lines and `#` comment lines are skipped

## usage

go run . prompts/ --top 10

    rank  file:line        chars  words  uniq  repeat
    1     webhooks.txt:42   1180   210    96    0.54
    2     support.txt:7     902    160    88    0.45

Repeated phrases instead of the size table:

go run . prompts/ --repeats --min 3 --top 5

    7  please summarize the
    4  the following webhook payload

## flags

- `--top` rows to print, default 10
- `--min` minimum occurrences for a repeated phrase, default 2
- `--repeats` switch to phrase output

## caveats

- word splitting is lowercase letters and digits, so punctuation is ignored
- the repeat ratio is a blunt signal: short prompts full of filler score high
- bigrams only; longer phrases show up as several overlapping pairs
- one prompt per line, so a multi line prompt has to be flattened first

## tests

go test ./...
